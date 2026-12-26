package service

import (
	"DBAssistant/internal/change-service/model"
	"DBAssistant/internal/change-service/repository"
	instance "DBAssistant/internal/instance-service/repository"
	"DBAssistant/pkg/audit"
	"DBAssistant/pkg/constant"
	"DBAssistant/pkg/utils"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// AuditService 脚本服务接口
type AuditService interface {
	CreateAuditTask(ctx context.Context, params *model.AuditTaskCreateParams, createdBy string) (*model.AuditTask, error)
	GetAuditTaskById(id int64) (*model.AuditTask, error)
	ListAuditTask(params *model.AuditTaskQueryParams) ([]*model.AuditTask, int64, error)
	ListAuditTaskDetail(params *model.AuditTaskDetailQueryParams) ([]*model.AuditTaskDetail, int64, error)
	ListAuditTaskRuleHits(ctx context.Context, auditTaskId int64) ([]*model.AuditRuleHit, error)
	ListAuditTaskRuleSQLs(ctx context.Context, params *model.AuditRuleSQLQueryParams) ([]*model.AuditTaskDetail, int64, error)
	AuditScript(id int64, auditRequest *model.AuditRequest, auditedBy string) error
	RunAuditTask(ctx context.Context, id int64, auditedBy string) (*model.AuditTask, error)
	ListAuditRules(ctx context.Context, dbType string, enabledOnly bool) ([]*audit.Rule, error)
	DeleteScript(id int64) error
}

// scriptServiceImpl 脚本服务实现
type scriptServiceImpl struct {
	scriptRepo   repository.AuditRepository
	instanceRepo instance.InstanceRepository
	lockTask     taskLockFunc
}

// NewScriptService 创建脚本服务实例
func NewScriptService() AuditService {
	return &scriptServiceImpl{
		scriptRepo:   repository.NewScriptRepository(),
		instanceRepo: instance.NewInstanceRepository(),
		lockTask:     acquireTaskOperationLock,
	}
}

// UploadScriptFile 上传脚本文件
func (s *scriptServiceImpl) CreateAuditTask(ctx context.Context, params *model.AuditTaskCreateParams, createdBy string) (*model.AuditTask, error) {
	if params == nil || params.File == nil {
		return nil, errors.New("请上传 SQL 脚本文件")
	}
	instance, err := s.instanceRepo.GetInstanceByInstanceID(params.InstanceID)
	if err != nil || instance == nil {
		return nil, constant.ErrInstanceNotFound
	}
	// 验证文件类型
	ext := strings.ToLower(filepath.Ext(params.File.Filename))
	maxSize := 1024 * 1024 * 100 // 限制文件大小为100MB
	if params.File.Size > int64(maxSize) {
		return nil, constant.UploadFileTooLarger
	}
	if ext != ".sql" && ext != ".txt" {
		return nil, errors.New("仅支持上传 .sql 或 .txt 文件")
	}

	// 保存文件
	src, err := params.File.Open()
	if err != nil {
		return nil, fmt.Errorf("打开上传文件失败: %w", err)
	}
	defer src.Close()
	// 读取文件内容到内存
	fileContent, err := io.ReadAll(src)
	if err != nil {
		return nil, fmt.Errorf("读取上传文件失败: %w", err)
	}
	if strings.TrimSpace(params.SchemaName) == "" {
		return nil, errors.New("请选择要变更的数据库")
	}
	if strings.TrimSpace(params.Title) == "" {
		params.Title = params.File.Filename
	}
	if len([]rune(params.Remark)) > 500 {
		return nil, errors.New("变更说明不能超过 500 字")
	}

	// 使用数据库方言解析脚本。后续接入其他数据库时只需注册对应方言，
	// 上传、审核、执行共用同一套 SQL 解析边界。
	engine, err := newSQLAuditEngine()
	if err != nil {
		return nil, fmt.Errorf("初始化 SQL 解析器失败: %w", err)
	}
	statements, err := engine.Parse(ctx, instance.DBType, string(fileContent))
	if err != nil {
		return nil, fmt.Errorf("解析 SQL 文件失败: %w", err)
	}
	if len(statements) == 0 {
		return nil, errors.New("文件内容不包含有效的 SQL 语句")
	}

	auditTaskId := utils.MustGetUID()
	// 创建当前时间的指针
	now := time.Now()
	auditTask := model.AuditTask{
		ID:           auditTaskId,
		Title:        params.Title,
		InstanceID:   instance.InstanceID,
		InstanceName: instance.InstanceName,
		DBType:       instance.DBType,
		InstanceIp:   instance.IP,
		SchemaName:   params.SchemaName,
		FileName:     params.File.Filename,
		FileSize:     params.File.Size,
		Remark:       params.Remark,
		Created_time: &now,
		Updated_time: &now,
		AuditStatus:  model.AuditStatusPending,
		CreatedBy:    createdBy,
	}

	_, err = s.scriptRepo.CreateAuditTask(&auditTask)
	if err != nil {
		return nil, err
	}
	scripts := make([]*model.AuditTaskDetail, 0, len(statements))
	for _, statement := range statements {
		scripts = append(scripts, &model.AuditTaskDetail{
			ID:              utils.MustGetUID(),
			AuditTaskId:     auditTaskId,
			Statement:       statement.Text,
			SQLType:         model.SQLType(statement.Type),
			DatabaseName:    params.SchemaName,
			AuditStatus:     model.AuditStatusPending,
			RiskLevel:       model.RiskLevelNotAudit,
			ExecutionStatus: model.ExecutionStatusPending,
			CreatedBy:       auditTask.CreatedBy,
		})
	}

	// 分批处理SQL信息
	const batchSize = 3000
	totalCount := len(scripts)
	for i := 0; i < totalCount; i += batchSize {
		end := i + batchSize
		if end > totalCount {
			end = totalCount
		}

		// 创建当前批次的SQL信息
		batch := scripts[i:end]
		_, err := s.scriptRepo.CreateAuditDetail(batch)
		if err != nil {
			return nil, err
		}
	}

	return &auditTask, nil
}

// GetScriptByID 根据ID获取脚本
func (s *scriptServiceImpl) GetAuditTaskById(id int64) (*model.AuditTask, error) {
	script, err := s.scriptRepo.GetAuditTaskById(id)
	if err != nil {
		return nil, err
	}
	if script == nil {
		return nil, errors.New("脚本不存在")
	}
	return script, nil
}

// ListScripts 获取脚本列表
func (s *scriptServiceImpl) ListAuditTask(params *model.AuditTaskQueryParams) ([]*model.AuditTask, int64, error) {
	// 设置默认分页参数
	if params.PageNum <= 0 {
		params.PageNum = 1
	}
	if params.PageSize <= 0 || params.PageSize > 100 {
		params.PageSize = 10
	}

	return s.scriptRepo.ListAuditTask(params)
}

func (s *scriptServiceImpl) ListAuditTaskDetail(params *model.AuditTaskDetailQueryParams) ([]*model.AuditTaskDetail, int64, error) {
	// 参数校验
	if params == nil || params.AuditTaskId <= 0 {
		return nil, 0, errors.New("无效的审核任务ID")
	}

	// 设置默认分页参数
	if params.Page <= 0 {
		params.Page = 1
	}
	if params.PageSize <= 0 {
		params.PageSize = 10
	}

	// 调用仓库方法获取审核任务详情
	details, total, err := s.scriptRepo.ListAuditTaskDetail(params)
	if err != nil {
		return nil, 0, fmt.Errorf("获取审核任务详情失败: %w", err)
	}

	return details, total, nil
}

// ListAuditTaskRuleHits 汇总任务中所有 SQL 命中的审核规则。
func (s *scriptServiceImpl) ListAuditTaskRuleHits(ctx context.Context, auditTaskId int64) ([]*model.AuditRuleHit, error) {
	task, err := s.scriptRepo.GetAuditTaskById(auditTaskId)
	if err != nil {
		return nil, err
	}
	if task == nil {
		return nil, errors.New("审核任务不存在")
	}

	results, err := s.scriptRepo.ListAuditTaskRuleResults(ctx, auditTaskId)
	if err != nil {
		return nil, fmt.Errorf("获取审核规则结果失败: %w", err)
	}

	return aggregateAuditRuleHits(results), nil
}

// aggregateAuditRuleHits 将各 SQL 的审核结果按“级别+规则消息”聚合，
// 统计命中 SQL 数量，并按错误、警告、提示、命中次数降序排列。
func aggregateAuditRuleHits(results []string) []*model.AuditRuleHit {
	hitsByKey := make(map[string]*model.AuditRuleHit)
	for _, result := range results {
		for _, line := range strings.Split(result, "\n") {
			line = strings.TrimSpace(line)
			if line == "" {
				continue
			}
			level, message := parseAuditRuleLine(line)
			key := level + "\x00" + message
			hit, ok := hitsByKey[key]
			if !ok {
				hit = &model.AuditRuleHit{Level: level, Message: message}
				hitsByKey[key] = hit
			}
			hit.Count++
		}
	}

	hits := make([]*model.AuditRuleHit, 0, len(hitsByKey))
	for _, hit := range hitsByKey {
		hits = append(hits, hit)
	}
	sort.SliceStable(hits, func(i, j int) bool {
		leftRank := auditRuleLevelRank(hits[i].Level)
		rightRank := auditRuleLevelRank(hits[j].Level)
		if leftRank != rightRank {
			return leftRank < rightRank
		}
		if hits[i].Count != hits[j].Count {
			return hits[i].Count > hits[j].Count
		}
		return hits[i].Message < hits[j].Message
	})
	return hits
}

// ListAuditTaskRuleSQLs 返回命中某条规则的具体 SQL 明细。
func (s *scriptServiceImpl) ListAuditTaskRuleSQLs(ctx context.Context, params *model.AuditRuleSQLQueryParams) ([]*model.AuditTaskDetail, int64, error) {
	if params == nil || params.AuditTaskId <= 0 {
		return nil, 0, errors.New("无效的审核任务ID")
	}
	if strings.TrimSpace(params.Message) == "" {
		return nil, 0, errors.New("规则消息不能为空")
	}
	if params.Page <= 0 {
		params.Page = 1
	}
	if params.PageSize <= 0 || params.PageSize > 100 {
		params.PageSize = 10
	}

	details, err := s.scriptRepo.ListAuditTaskRuleDetails(ctx, int64(params.AuditTaskId), params.Message)
	if err != nil {
		return nil, 0, fmt.Errorf("获取规则命中 SQL 失败: %w", err)
	}
	level := strings.ToUpper(strings.TrimSpace(params.Level))
	keyword := strings.ToLower(strings.TrimSpace(params.Keyword))
	matches := make([]*model.AuditTaskDetail, 0, len(details))
	for _, detail := range details {
		matched := false
		for _, line := range strings.Split(detail.AuditResult, "\n") {
			gotLevel, gotMessage := parseAuditRuleLine(strings.TrimSpace(line))
			if gotLevel == level && gotMessage == params.Message {
				matched = true
				break
			}
		}
		if !matched {
			continue
		}
		if keyword != "" {
			haystack := strings.ToLower(detail.Statement + " " + detail.TableName)
			if !strings.Contains(haystack, keyword) {
				continue
			}
		}
		matches = append(matches, detail)
	}

	total := int64(len(matches))
	start := (params.Page - 1) * params.PageSize
	if start >= len(matches) {
		return []*model.AuditTaskDetail{}, total, nil
	}
	end := start + params.PageSize
	if end > len(matches) {
		end = len(matches)
	}
	return matches[start:end], total, nil
}

func parseAuditRuleLine(line string) (string, string) {
	prefixes := []struct {
		prefix string
		level  string
	}{
		{"[错误]", "ERROR"},
		{"[警告]", "WARNING"},
		{"[提示]", "NOTICE"},
	}
	for _, item := range prefixes {
		if strings.HasPrefix(line, item.prefix) {
			return item.level, strings.TrimSpace(strings.TrimPrefix(line, item.prefix))
		}
	}
	return "INFO", line
}

func auditRuleLevelRank(level string) int {
	switch level {
	case "ERROR":
		return 0
	case "WARNING":
		return 1
	case "NOTICE":
		return 2
	default:
		return 3
	}
}

// AuditScript 审核脚本
func (s *scriptServiceImpl) AuditScript(id int64, auditRequest *model.AuditRequest, auditedBy string) error {
	// 验证脚本是否存在
	script, err := s.scriptRepo.GetAuditTaskById(id)
	if err != nil {
		return err
	}
	if script == nil {
		return errors.New("脚本不存在")
	}

	// 只有待审核状态的脚本才能审核
	if script.AuditStatus != model.ScriptStatusPending {
		return errors.New("只有待审核状态的脚本才能审核")
	}

	// 更新脚本状态
	return s.scriptRepo.UpdateStatus(id, auditRequest.Status, auditRequest.AuditResult, auditedBy)
}

// DeleteScript 删除脚本
func (s *scriptServiceImpl) DeleteScript(id int64) error {
	// 验证脚本是否存在
	script, err := s.scriptRepo.GetAuditTaskById(id)
	if err != nil {
		return err
	}
	if script == nil {
		return errors.New("脚本不存在")
	}

	// 如果是上传的文件，删除物理文件
	if script.Type == model.ScriptTypeFile && script.FilePath != "" {
		if err := os.Remove(script.FilePath); err != nil {
			// 记录错误但继续删除数据库记录
			fmt.Printf("删除脚本文件失败: %v\n", err)
		}
	}

	// 删除数据库记录
	return s.scriptRepo.Delete(id)
}

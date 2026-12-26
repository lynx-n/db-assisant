package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"DBAssistant/internal/change-service/model"
	"DBAssistant/pkg/audit"
	auditmysql "DBAssistant/pkg/audit/mysql"
	auditstore "DBAssistant/pkg/audit/store"
	dbhelper "DBAssistant/pkg/middlerware/db"
)

// newSQLAuditEngine 组装 change-service 使用的审核引擎，
// 也是注册数据库方言和规则 Handler 的统一入口；新增数据库时在这里注册。
func newSQLAuditEngine() (*audit.Engine, error) {
	if dbhelper.DB == nil {
		return nil, errors.New("数据库未初始化")
	}

	engine := audit.NewEngine(auditstore.NewGormRuleStore(dbhelper.DB))
	if err := engine.RegisterDialect(auditmysql.NewDialect()); err != nil {
		return nil, err
	}
	if err := engine.RegisterHandlers(auditmysql.DBType, auditmysql.Handlers()); err != nil {
		return nil, err
	}
	return engine, nil
}

// ListAuditRules 列出数据库中的审核规则。
func (s *scriptServiceImpl) ListAuditRules(ctx context.Context, dbType string, enabledOnly bool) ([]*audit.Rule, error) {
	if dbhelper.DB == nil {
		return nil, errors.New("数据库未初始化")
	}
	return auditstore.NewGormRuleStore(dbhelper.DB).ListRules(ctx, dbType, enabledOnly)
}

// RunAuditTask 用审核引擎检查某个审核任务的全部 SQL 明细，
// 并把风险等级、审核状态和命中规则写回数据库。
func (s *scriptServiceImpl) RunAuditTask(ctx context.Context, id int64, auditedBy string) (*model.AuditTask, error) {
	release, err := s.lockTaskOperation(ctx, id)
	if err != nil {
		return nil, err
	}
	defer release()

	task, err := s.scriptRepo.GetAuditTaskById(id)
	if err != nil {
		return nil, err
	}
	if task == nil {
		return nil, errors.New("审核任务不存在")
	}
	active, err := s.scriptRepo.HasActiveExecutionTask(ctx, id)
	if err != nil {
		return nil, err
	}
	if active {
		return nil, ErrExecutionTaskActive
	}

	details, _, err := s.scriptRepo.ListAuditTaskDetail(&model.AuditTaskDetailQueryParams{AuditTaskId: int(id)})
	if err != nil {
		return nil, fmt.Errorf("获取审核明细失败: %w", err)
	}
	if len(details) == 0 {
		return nil, errors.New("审核任务中没有 SQL 明细")
	}

	engine, err := newSQLAuditEngine()
	if err != nil {
		return nil, err
	}

	session, err := engine.OpenSession(ctx, audit.Request{
		DBType:     task.DBType,
		InstanceID: task.InstanceID,
		Schema:     task.SchemaName,
	})
	if err != nil {
		return nil, fmt.Errorf("连接实例失败，请确认实例已存在并初始化 db_query 系统账号: %w", err)
	}
	if closer, ok := session.(interface{ Close() error }); ok {
		defer func() { _ = closer.Close() }()
	}

	mode := audit.ModeOnline
	if task.InstanceID == "" {
		mode = audit.ModeOffline
	}
	if strings.TrimSpace(auditedBy) == "" {
		auditedBy = "system"
	}

	now := time.Now()
	rejectedCount, approvedCount := 0, 0
	errorHits, warnHits, noticeHits := 0, 0, 0

	for _, detail := range details {
		report, auditErr := engine.Audit(ctx, audit.Request{
			DBType:     task.DBType,
			SQL:        detail.Statement,
			Schema:     task.SchemaName,
			InstanceID: task.InstanceID,
			Mode:       mode,
			Session:    session,
		})
		if auditErr == nil && len(report.MissingHandlers) > 0 {
			auditErr = fmt.Errorf("审核规则未实现: %s", strings.Join(report.MissingHandlers, ", "))
		}

		detail.AuditedBy = auditedBy
		detail.AuditedTime = &now

		if auditErr != nil {
			detail.RiskLevel = model.RiskLevelHigh
			detail.AuditStatus = model.AuditStatusRejected
			detail.AuditResult = "审核失败: " + auditErr.Error()
			rejectedCount++
		} else {
			detail.RiskLevel = highestRisk(report.Results)
			detail.AuditResult = formatAuditResults(report.Results)
			if hasBlockingResult(report.Results) {
				detail.AuditStatus = model.AuditStatusRejected
				rejectedCount++
			} else {
				detail.AuditStatus = model.AuditStatusApproved
				approvedCount++
			}
			for _, result := range report.Results {
				switch result.Level {
				case audit.RuleLevelError:
					errorHits++
				case audit.RuleLevelWarn:
					warnHits++
				case audit.RuleLevelNotice:
					noticeHits++
				}
			}
		}

	}

	taskStatus := model.AuditStatusApproved
	if rejectedCount > 0 {
		taskStatus = model.AuditStatusRejected
	}
	summary := fmt.Sprintf(
		"共 %d 条 SQL：通过 %d 条，未通过 %d 条；命中规则 %d 条（错误 %d，警告 %d，提示 %d）",
		len(details), approvedCount, rejectedCount, errorHits+warnHits+noticeHits, errorHits, warnHits, noticeHits,
	)
	if err := s.scriptRepo.SaveAuditResults(ctx, id, details, taskStatus, summary, auditedBy); err != nil {
		return nil, err
	}

	return s.scriptRepo.GetAuditTaskById(id)
}

func highestRisk(results []*audit.AuditResult) model.RiskLevel {
	highest := model.RiskLevelNone
	for _, result := range results {
		if result == nil {
			continue
		}
		if riskRank(result.RiskLevel) > riskRank(string(highest)) {
			highest = model.RiskLevel(result.RiskLevel)
		}
	}
	return highest
}

func riskRank(level string) int {
	switch strings.ToUpper(level) {
	case string(model.RiskLevelCritical):
		return 5
	case string(model.RiskLevelHigh):
		return 4
	case string(model.RiskLevelMedium):
		return 3
	case string(model.RiskLevelLow):
		return 2
	case string(model.RiskLevelNone):
		return 1
	default:
		return 0
	}
}

func hasBlockingResult(results []*audit.AuditResult) bool {
	for _, result := range results {
		if result != nil && result.Level == audit.RuleLevelError {
			return true
		}
	}
	return false
}

func formatAuditResults(results []*audit.AuditResult) string {
	if len(results) == 0 {
		return "未命中审核规则"
	}

	lines := make([]string, 0, len(results))
	for _, result := range results {
		if result == nil {
			continue
		}
		lines = append(lines, fmt.Sprintf("[%s] %s: %s", auditLevelLabel(result.Level), result.RuleName, result.Message))
	}
	if len(lines) == 0 {
		return "未命中审核规则"
	}
	return strings.Join(lines, "\n")
}

func auditLevelLabel(level audit.RuleLevel) string {
	switch level {
	case audit.RuleLevelError:
		return "错误"
	case audit.RuleLevelWarn:
		return "警告"
	case audit.RuleLevelNotice:
		return "提示"
	case audit.RuleLevelNormal:
		return "信息"
	default:
		return string(level)
	}
}

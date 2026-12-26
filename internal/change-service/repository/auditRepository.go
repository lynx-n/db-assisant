package repository

import (
	"DBAssistant/internal/change-service/model"
	"DBAssistant/pkg/middlerware/db"
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var (
	// ErrExecutionTaskActive 表示审核任务已经有一条执行中或等待执行的记录。
	ErrExecutionTaskActive = errors.New("该任务正在执行中")
	// ErrExecutionTaskNotRunning 表示执行任务当前不在运行状态。
	ErrExecutionTaskNotRunning = errors.New("执行任务不在运行状态")
)

type AuditRepository interface {
	CreateAuditTask(script *model.AuditTask) (*model.AuditTask, error)
	CreateAuditDetail(script []*model.AuditTaskDetail) (int, error)
	GetAuditTaskById(id int64) (*model.AuditTask, error)
	ListAuditTask(params *model.AuditTaskQueryParams) ([]*model.AuditTask, int64, error)
	ListAuditTaskDetail(params *model.AuditTaskDetailQueryParams) ([]*model.AuditTaskDetail, int64, error)
	ListAuditTaskRuleResults(ctx context.Context, auditTaskId int64) ([]string, error)
	ListAuditTaskRuleDetails(ctx context.Context, auditTaskId int64, message string) ([]*model.AuditTaskDetail, error)
	Update(script *model.AuditTaskDetail) error
	UpdateStatus(id int64, status model.AuditStatus, auditResult string, auditedBy string) error
	SaveAuditResults(ctx context.Context, taskID int64, details []*model.AuditTaskDetail, status model.AuditStatus, summary, auditedBy string) error
	Delete(id int64) error

	CreateExecutionTask(ctx context.Context, task *model.AuditExecutionTask) error
	GetExecutionTaskById(ctx context.Context, id int64) (*model.AuditExecutionTask, error)
	ListExecutionTasks(ctx context.Context, auditTaskId int64) ([]*model.AuditExecutionTask, error)
	ListActiveExecutionTasks(ctx context.Context) ([]*model.AuditExecutionTask, error)
	HasActiveExecutionTask(ctx context.Context, auditTaskId int64) (bool, error)
	MarkExecutionCancelRequested(ctx context.Context, id int64, killedBy string) error
	IsExecutionCancelRequested(ctx context.Context, id int64) (bool, error)
	UpdateExecutionTaskProgress(ctx context.Context, id int64, executed, success, failed, cancelled int) error
	FinishExecutionTask(ctx context.Context, id int64, status model.ExecutionStatus, executed, success, failed, cancelled int, errorMessage string, finishedAt time.Time) error
}

type auditRepository struct {
	db *gorm.DB
}

func (r *auditRepository) tableName(name string) string {
	if r != nil && r.db != nil && r.db.Config != nil && r.db.Config.NamingStrategy != nil {
		return r.db.Config.NamingStrategy.TableName(name)
	}
	return "t_db_" + name
}

func (r *auditRepository) ListAuditTaskDetail(params *model.AuditTaskDetailQueryParams) ([]*model.AuditTaskDetail, int64, error) {
	var details []*model.AuditTaskDetail
	var total int64

	// 构建查询
	query := r.db.Model(&model.AuditTaskDetail{})

	// 按审核任务ID过滤
	if params.AuditTaskId > 0 {
		query = query.Where("audit_task_id = ?", params.AuditTaskId)
	}
	if keyword := strings.TrimSpace(params.Keyword); keyword != "" {
		like := "%" + keyword + "%"
		if id, err := strconv.ParseInt(keyword, 10, 64); err == nil {
			query = query.Where("(statement LIKE ? OR table_name LIKE ? OR id = ?)", like, like, id)
		} else {
			query = query.Where("(statement LIKE ? OR table_name LIKE ?)", like, like)
		}
	}
	if values := splitDetailFilterValues(params.SQLType); len(values) > 0 {
		query = query.Where("sql_type IN ?", values)
	}
	if values := splitDetailFilterValues(params.RiskLevel); len(values) > 0 {
		query = query.Where("risk_level IN ?", values)
	}
	if values := splitDetailFilterValues(params.AuditStatus); len(values) > 0 {
		query = query.Where("audit_status IN ?", values)
	}
	if values := splitDetailFilterValues(params.ExecutionStatus); len(values) > 0 {
		query = query.Where("execution_status IN ?", values)
	}

	// 获取总数
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 分页查询
	if params.Page > 0 && params.PageSize > 0 {
		offset := (params.Page - 1) * params.PageSize
		query = query.Offset(offset).Limit(params.PageSize)
	}

	// 按语句在脚本中的顺序返回
	query = query.Order("id ASC")

	// 执行查询
	if err := query.Find(&details).Error; err != nil {
		return nil, 0, err
	}

	return details, total, nil
}

func splitDetailFilterValues(raw string) []string {
	if strings.TrimSpace(raw) == "" {
		return nil
	}
	parts := strings.Split(raw, ",")
	values := make([]string, 0, len(parts))
	for _, part := range parts {
		if value := strings.TrimSpace(part); value != "" {
			values = append(values, value)
		}
	}
	return values
}

func (r *auditRepository) ListAuditTaskRuleResults(ctx context.Context, auditTaskId int64) ([]string, error) {
	var results []string
	err := r.db.WithContext(ctx).
		Model(&model.AuditTaskDetail{}).
		Where("audit_task_id = ?", auditTaskId).
		Where("audit_result <> ''").
		Pluck("audit_result", &results).Error
	return results, err
}

// ListAuditTaskRuleDetails 返回 audit_result 中包含指定规则消息的 SQL 明细。
// 先按消息做字面量匹配缩小范围，再由 service 按级别逐行确认。
func (r *auditRepository) ListAuditTaskRuleDetails(ctx context.Context, auditTaskId int64, message string) ([]*model.AuditTaskDetail, error) {
	var details []*model.AuditTaskDetail
	err := r.db.WithContext(ctx).
		Model(&model.AuditTaskDetail{}).
		Where("audit_task_id = ?", auditTaskId).
		Where("audit_result <> ''").
		Where("INSTR(audit_result, ?) > 0", message).
		Order("id ASC").
		Find(&details).Error
	if err != nil {
		return nil, err
	}
	return details, nil
}

func (r *auditRepository) CreateAuditDetail(auditInfos []*model.AuditTaskDetail) (int, error) {
	if len(auditInfos) == 0 {
		return 0, nil
	}

	// 开启事务
	tx := r.db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// 批量创建审核信息
	if err := tx.CreateInBatches(auditInfos, 500).Error; err != nil {
		tx.Rollback()
		return 0, fmt.Errorf("创建审核信息失败: %w", err)
	}

	// 提交事务
	if err := tx.Commit().Error; err != nil {
		return 0, fmt.Errorf("提交事务失败: %w", err)
	}

	return len(auditInfos), nil
}

// NewScriptRepository 创建脚本仓库实例
func NewScriptRepository() AuditRepository {
	return &auditRepository{
		db: db.DB,
	}
}

// Create 创建脚本
func (r *auditRepository) CreateAuditTask(script *model.AuditTask) (*model.AuditTask, error) {
	if err := r.db.Create(script).Error; err != nil {
		return nil, fmt.Errorf("创建脚本失败: %w", err)
	}
	return script, nil
}

// GetByID 根据ID获取脚本
func (r *auditRepository) GetAuditTaskById(id int64) (*model.AuditTask, error) {
	var script model.AuditTask
	if err := r.db.First(&script, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, fmt.Errorf("get audit task failed: %w", err)
	}
	return &script, nil
}

// List 获取脚本列表
func (r *auditRepository) ListAuditTask(params *model.AuditTaskQueryParams) ([]*model.AuditTask, int64, error) {
	var scripts []*model.AuditTask
	var count int64

	taskTable := r.tableName("audit_task")
	execTable := r.tableName("audit_execution_task")
	query := r.db.Model(&model.AuditTask{})

	// 应用过滤条件
	if params.Type != "" {
		query = query.Where("type = ?", params.Type)
	}
	if params.Status != "" {
		query = query.Where("audit_status = ?", params.Status)
	}
	if params.CreatedBy != "" {
		query = query.Where("created_by = ?", params.CreatedBy)
	}
	if keyword := strings.TrimSpace(params.Keyword); keyword != "" {
		like := "%" + keyword + "%"
		query = query.Where(
			"(title LIKE ? OR instance_name LIKE ? OR instance_id LIKE ? OR schema_name LIKE ? OR file_name LIKE ? OR created_by LIKE ?)",
			like, like, like, like, like, like,
		)
	}
	if values := splitDetailFilterValues(params.TaskStatus); len(values) > 0 {
		conditions := make([]string, 0, len(values))
		args := make([]any, 0, len(values))
		for _, value := range values {
			switch strings.ToUpper(value) {
			case "PENDING":
				conditions = append(conditions, "audit_status = ?")
				args = append(args, string(model.AuditStatusPending))
			case "REJECTED":
				conditions = append(conditions, "audit_status = ?")
				args = append(args, string(model.AuditStatusRejected))
			case "WAITING":
				conditions = append(conditions, fmt.Sprintf("audit_status = ? AND NOT EXISTS (SELECT 1 FROM %s e WHERE e.audit_task_id = %s.id)", execTable, taskTable))
				args = append(args, string(model.AuditStatusApproved))
			case "RUNNING", "COMPLETED", "FAILED", "CANCELLED":
				conditions = append(conditions, fmt.Sprintf("EXISTS (SELECT 1 FROM %s e WHERE e.audit_task_id = %s.id AND e.status = ? AND e.id = (SELECT MAX(e2.id) FROM %s e2 WHERE e2.audit_task_id = %s.id))", execTable, taskTable, execTable, taskTable))
				args = append(args, strings.ToUpper(value))
			}
		}
		if len(conditions) > 0 {
			query = query.Where("("+strings.Join(conditions, " OR ")+")", args...)
		}
	}
	if params.StartDate != "" {
		startDate, err := time.Parse("2006-01-02", params.StartDate)
		if err == nil {
			query = query.Where("created_time >= ?", startDate)
		}
	}
	if params.EndDate != "" {
		endDate, err := time.Parse("2006-01-02", params.EndDate)
		if err == nil {
			// 添加一天，使查询包含结束日期当天
			endDate = endDate.AddDate(0, 0, 1)
			query = query.Where("created_time < ?", endDate)
		}
	}

	// 计算总数
	if err := query.Count(&count).Error; err != nil {
		return nil, 0, fmt.Errorf("计算脚本总数失败: %w", err)
	}

	// 分页查询
	offset := (params.PageNum - 1) * params.PageSize
	if err := query.Order("created_time DESC").
		Offset(offset).
		Limit(params.PageSize).
		Find(&scripts).Error; err != nil {
		return nil, 0, fmt.Errorf("查询脚本列表失败: %w", err)
	}

	// 列表展示当前任务状态：附带每条任务最近一次执行状态。
	if len(scripts) > 0 {
		ids := make([]int64, 0, len(scripts))
		for _, script := range scripts {
			ids = append(ids, script.ID)
		}
		type executionStatusRow struct {
			AuditTaskId int64  `gorm:"column:audit_task_id"`
			Status      string `gorm:"column:status"`
		}
		var rows []executionStatusRow
		if err := r.db.Raw(fmt.Sprintf(`
			SELECT e.audit_task_id, e.status
			FROM %s e
			JOIN (
				SELECT audit_task_id, MAX(id) AS max_id
				FROM %s
				WHERE audit_task_id IN ?
				GROUP BY audit_task_id
			) latest ON latest.max_id = e.id
		`, execTable, execTable), ids).Scan(&rows).Error; err != nil {
			return nil, 0, fmt.Errorf("查询任务执行状态失败: %w", err)
		}
		latestByTask := make(map[int64]string, len(rows))
		for _, row := range rows {
			latestByTask[row.AuditTaskId] = row.Status
		}
		for _, script := range scripts {
			script.ExecutionStatus = latestByTask[script.ID]
		}
	}

	return scripts, count, nil
}

// Update 更新脚本
func (r *auditRepository) Update(script *model.AuditTaskDetail) error {
	if err := r.db.Save(script).Error; err != nil {
		return fmt.Errorf("更新脚本失败: %w", err)
	}
	return nil
}

// SaveAuditResults 在一个事务中写回全部审核明细和任务审核状态。
// 避免审核中途失败时出现“任务仍是旧的 APPROVED、明细却只更新了一部分”的状态。
func (r *auditRepository) SaveAuditResults(ctx context.Context, taskID int64, details []*model.AuditTaskDetail, status model.AuditStatus, summary, auditedBy string) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for _, detail := range details {
			result := tx.Model(&model.AuditTaskDetail{}).
				Where("id = ?", detail.ID).
				Updates(map[string]any{
					"audit_status": detail.AuditStatus,
					"risk_level":   detail.RiskLevel,
					"audit_result": detail.AuditResult,
					"audited_by":   detail.AuditedBy,
					"audited_time": detail.AuditedTime,
				})
			if result.Error != nil {
				return fmt.Errorf("保存审核明细 %d 失败: %w", detail.ID, result.Error)
			}
		}
		now := time.Now()
		if err := tx.Model(&model.AuditTask{}).Where("id = ?", taskID).Updates(map[string]any{
			"audit_status": status,
			"audit_result": summary,
			"audited_by":   auditedBy,
			"audited_time": now,
			"updated_time": now,
		}).Error; err != nil {
			return fmt.Errorf("保存审核任务状态失败: %w", err)
		}
		return nil
	})
}

// UpdateStatus 更新审核任务的状态与审核结果。
func (r *auditRepository) UpdateStatus(id int64, status model.AuditStatus, auditResult string, auditedBy string) error {
	now := time.Now()
	updates := map[string]interface{}{
		"audit_status": status,
		"audit_result": auditResult,
		"audited_by":   auditedBy,
		"audited_time": now,
		"updated_time": now,
	}

	if err := r.db.Model(&model.AuditTask{}).Where("id = ?", id).Updates(updates).Error; err != nil {
		return fmt.Errorf("更新审核任务状态失败: %w", err)
	}
	return nil
}

// Delete 删除脚本
func (r *auditRepository) Delete(id int64) error {
	if err := r.db.Delete(&model.AuditTaskDetail{}, id).Error; err != nil {
		return fmt.Errorf("删除脚本失败: %w", err)
	}
	return nil
}

// CreateExecutionTask 创建执行任务。创建前锁定审核任务，保证同一时刻只有一条活动执行记录。
func (r *auditRepository) CreateExecutionTask(ctx context.Context, task *model.AuditExecutionTask) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var auditTask model.AuditTask
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("id = ?", task.AuditTaskId).First(&auditTask).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return errors.New("审核任务不存在")
			}
			return fmt.Errorf("锁定审核任务失败: %w", err)
		}

		var active int64
		if err := tx.Model(&model.AuditExecutionTask{}).
			Where("audit_task_id = ? AND status IN ?", task.AuditTaskId,
				[]model.ExecutionStatus{model.ExecutionStatusPending, model.ExecutionStatusRunning}).
			Count(&active).Error; err != nil {
			return fmt.Errorf("检查执行任务失败: %w", err)
		}
		if active > 0 {
			return ErrExecutionTaskActive
		}
		if err := tx.Create(task).Error; err != nil {
			return fmt.Errorf("创建执行任务失败: %w", err)
		}
		return nil
	})
}

func (r *auditRepository) ListActiveExecutionTasks(ctx context.Context) ([]*model.AuditExecutionTask, error) {
	var tasks []*model.AuditExecutionTask
	if err := r.db.WithContext(ctx).
		Where("status IN ?", []model.ExecutionStatus{model.ExecutionStatusPending, model.ExecutionStatusRunning}).
		Order("id ASC").
		Find(&tasks).Error; err != nil {
		return nil, fmt.Errorf("查询活动执行任务失败: %w", err)
	}
	return tasks, nil
}

func (r *auditRepository) GetExecutionTaskById(ctx context.Context, id int64) (*model.AuditExecutionTask, error) {
	var task model.AuditExecutionTask
	if err := r.db.WithContext(ctx).First(&task, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, fmt.Errorf("查询执行任务失败: %w", err)
	}
	return &task, nil
}

func (r *auditRepository) ListExecutionTasks(ctx context.Context, auditTaskId int64) ([]*model.AuditExecutionTask, error) {
	var tasks []*model.AuditExecutionTask
	if err := r.db.WithContext(ctx).
		Where("audit_task_id = ?", auditTaskId).
		Order("id DESC").
		Find(&tasks).Error; err != nil {
		return nil, fmt.Errorf("查询执行任务列表失败: %w", err)
	}
	return tasks, nil
}

func (r *auditRepository) HasActiveExecutionTask(ctx context.Context, auditTaskId int64) (bool, error) {
	var count int64
	if err := r.db.WithContext(ctx).Model(&model.AuditExecutionTask{}).
		Where("audit_task_id = ? AND status IN ?", auditTaskId,
			[]model.ExecutionStatus{model.ExecutionStatusPending, model.ExecutionStatusRunning}).
		Count(&count).Error; err != nil {
		return false, fmt.Errorf("检查活动执行任务失败: %w", err)
	}
	return count > 0, nil
}

// MarkExecutionCancelRequested 记录终止请求。查询条件保证不覆盖已结束的任务。
func (r *auditRepository) MarkExecutionCancelRequested(ctx context.Context, id int64, killedBy string) error {
	now := time.Now()
	result := r.db.WithContext(ctx).Model(&model.AuditExecutionTask{}).
		Where("id = ? AND status = ?", id, model.ExecutionStatusRunning).
		Updates(map[string]interface{}{
			"cancel_requested":    true,
			"cancel_requested_by": killedBy,
			"cancel_requested_at": now,
		})
	if result.Error != nil {
		return fmt.Errorf("记录终止请求失败: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return ErrExecutionTaskNotRunning
	}
	return nil
}

func (r *auditRepository) IsExecutionCancelRequested(ctx context.Context, id int64) (bool, error) {
	var requested bool
	if err := r.db.WithContext(ctx).Model(&model.AuditExecutionTask{}).
		Select("cancel_requested").
		Where("id = ?", id).
		Scan(&requested).Error; err != nil {
		return false, fmt.Errorf("查询终止标记失败: %w", err)
	}
	return requested, nil
}

func (r *auditRepository) UpdateExecutionTaskProgress(ctx context.Context, id int64, executed, success, failed, cancelled int) error {
	if err := r.db.WithContext(ctx).Model(&model.AuditExecutionTask{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"executed_statements":  executed,
			"success_statements":   success,
			"failed_statements":    failed,
			"cancelled_statements": cancelled,
		}).Error; err != nil {
		return fmt.Errorf("更新执行任务进度失败: %w", err)
	}
	return nil
}

func (r *auditRepository) FinishExecutionTask(ctx context.Context, id int64, status model.ExecutionStatus, executed, success, failed, cancelled int, errorMessage string, finishedAt time.Time) error {
	if err := r.db.WithContext(ctx).Model(&model.AuditExecutionTask{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"status":               status,
			"executed_statements":  executed,
			"success_statements":   success,
			"failed_statements":    failed,
			"cancelled_statements": cancelled,
			"error_message":        errorMessage,
			"finished_at":          finishedAt,
		}).Error; err != nil {
		return fmt.Errorf("结束执行任务失败: %w", err)
	}
	return nil
}

package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"DBAssistant/internal/change-service/model"
	"DBAssistant/internal/change-service/repository"
	"DBAssistant/pkg/constant"
	"DBAssistant/pkg/executor"
	"DBAssistant/pkg/logging"
	"DBAssistant/pkg/utils"
)

var (
	// ErrAuditTaskNotFound 表示要执行的审核任务不存在。
	ErrAuditTaskNotFound = errors.New("审核任务不存在")
	// ErrAuditNotApproved 表示审核任务还未通过审核。
	ErrAuditNotApproved = errors.New("审核尚未通过，不能执行 SQL")
	// ErrNoExecutableStatements 表示没有需要继续执行的语句。
	ErrNoExecutableStatements = errors.New("没有待执行的 SQL")
	// ErrExecutionTaskActive 表示该审核任务已有执行中的任务。
	ErrExecutionTaskActive = errors.New("该任务正在执行中")
	// ErrExecutionTaskNotFound 表示执行任务不存在。
	ErrExecutionTaskNotFound = errors.New("执行任务不存在")
	// ErrExecutionTaskNotRunning 表示当前执行任务不在运行中。
	ErrExecutionTaskNotRunning = errors.New("只有执行中的任务可以终止会话")
	// ErrExecutionSessionMissing 表示执行任务没有记录数据库会话 ID。
	ErrExecutionSessionMissing = errors.New("执行任务没有数据库会话ID，无法终止")
)

// ExecutionService 负责 SQL 变更任务的执行与执行会话管理。
// 执行以一次 audit task 为单位，创建一条 execution task 记录，并固定一条数据库连接。
type ExecutionService interface {
	ExecuteAuditTask(ctx context.Context, auditTaskId int64, executedBy string) (*model.AuditExecutionTask, error)
	RecoverStaleExecutions(ctx context.Context) error
	ListExecutionTasks(ctx context.Context, auditTaskId int64) ([]*model.AuditExecutionTask, error)
	GetExecutionTask(ctx context.Context, executionTaskId int64) (*model.AuditExecutionTask, error)
	KillExecutionTask(ctx context.Context, executionTaskId int64, killedBy string) (*model.AuditExecutionTask, error)
}

type executionSessionOpener func(ctx context.Context, instanceID, schema, accountType string) (executor.Session, error)
type executionSessionKiller func(ctx context.Context, instanceID, sessionID string) error

// executionStore 是执行服务依赖的持久化能力。抽取成接口便于单元测试。
type executionStore interface {
	GetAuditTaskById(id int64) (*model.AuditTask, error)
	ListAuditTaskDetail(params *model.AuditTaskDetailQueryParams) ([]*model.AuditTaskDetail, int64, error)
	Update(script *model.AuditTaskDetail) error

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

type executionServiceImpl struct {
	repo          executionStore
	openSession   executionSessionOpener
	killSession   executionSessionKiller
	lockTask      taskLockFunc
	sessionExists func(ctx context.Context, instanceID, sessionID string) (bool, error)
}

// NewExecutionService 创建 SQL 执行服务。
func NewExecutionService() ExecutionService {
	return &executionServiceImpl{
		repo:          repository.NewScriptRepository(),
		openSession:   executor.OpenSession,
		killSession:   executor.KillSession,
		lockTask:      acquireTaskOperationLock,
		sessionExists: executor.SessionExists,
	}
}

func newExecutionServiceWithDeps(repo executionStore, open executionSessionOpener, kill executionSessionKiller) *executionServiceImpl {
	return &executionServiceImpl{
		repo: repo, openSession: open, killSession: kill, lockTask: noopTaskOperationLock,
		sessionExists: func(context.Context, string, string) (bool, error) { return true, nil },
	}
}

// ExecuteAuditTask 以审核任务为粒度启动执行。
// 同一审核任务同一时间只允许一个活动执行任务；执行会话会固定到底层连接，
// 任务记录中保存该连接的真实 session ID，供后续 KILL。
func (s *executionServiceImpl) ExecuteAuditTask(ctx context.Context, auditTaskId int64, executedBy string) (*model.AuditExecutionTask, error) {
	release, err := s.lockTaskOperation(ctx, auditTaskId)
	if err != nil {
		return nil, err
	}
	defer release()

	task, err := s.repo.GetAuditTaskById(auditTaskId)
	if err != nil {
		return nil, err
	}
	if task == nil {
		return nil, ErrAuditTaskNotFound
	}
	if task.AuditStatus != model.AuditStatusApproved {
		return nil, ErrAuditNotApproved
	}
	if strings.TrimSpace(task.InstanceID) == "" || strings.TrimSpace(task.SchemaName) == "" || strings.TrimSpace(task.DBType) == "" {
		return nil, errors.New("审核任务缺少目标实例、数据库或数据库类型，无法执行")
	}

	active, err := s.repo.HasActiveExecutionTask(ctx, auditTaskId)
	if err != nil {
		return nil, err
	}
	if active {
		return nil, ErrExecutionTaskActive
	}

	details, _, err := s.repo.ListAuditTaskDetail(&model.AuditTaskDetailQueryParams{AuditTaskId: int(auditTaskId)})
	if err != nil {
		return nil, err
	}
	if len(details) == 0 {
		return nil, ErrNoExecutableStatements
	}
	if !hasExecutableStatement(details) {
		return nil, ErrNoExecutableStatements
	}

	// 打开执行会话需要连接目标数据库，使用独立超时避免长时间占用请求。
	openCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	session, err := s.openSession(openCtx, task.InstanceID, task.SchemaName, constant.ACCOUNT_CHANGE_TYPE)
	if err != nil {
		return nil, fmt.Errorf("打开数据库执行会话失败: %w", err)
	}
	if strings.TrimSpace(session.ID()) == "" {
		_ = session.Close()
		return nil, errors.New("未获取数据库会话ID，无法记录可终止的执行会话")
	}

	launched := false
	defer func() {
		if !launched {
			_ = session.Close()
		}
	}()

	if strings.TrimSpace(executedBy) == "" {
		executedBy = "system"
	}
	now := time.Now()
	executionTask := &model.AuditExecutionTask{
		ID:              utils.MustGetUID(),
		AuditTaskId:     auditTaskId,
		InstanceID:      task.InstanceID,
		SchemaName:      task.SchemaName,
		DBType:          task.DBType,
		Status:          model.ExecutionStatusRunning,
		SessionId:       session.ID(),
		TotalStatements: len(details),
		ExecutedBy:      executedBy,
		StartedAt:       &now,
		CreatedTime:     now,
		UpdatedTime:     now,
	}
	if err := s.repo.CreateExecutionTask(ctx, executionTask); err != nil {
		if errors.Is(err, repository.ErrExecutionTaskActive) {
			return nil, ErrExecutionTaskActive
		}
		return nil, err
	}

	launched = true
	go s.runExecution(executionTask, details, session)
	return executionTask, nil
}

// runExecution 在后台按顺序执行未完成语句。执行失败时立即停止，
// 用户终止会话时当前语句或下一条语句会得到错误，并按 CANCELLED 收尾。
func (s *executionServiceImpl) runExecution(task *model.AuditExecutionTask, details []*model.AuditTaskDetail, session executor.Session) {
	ctx := context.Background()
	executed, success, failed, cancelled := 0, 0, 0, 0
	finished := false

	defer func() {
		if r := recover(); r != nil {
			if !finished {
				s.finishExecution(ctx, task.ID, model.ExecutionStatusFailed, executed, success, failed, cancelled, fmt.Sprintf("执行异常: %v", r))
			}
		}
		_ = session.Close()
	}()

	for i, detail := range details {
		if detail.ExecutionStatus == model.ExecutionStatusCompleted {
			continue
		}
		if s.cancelRequested(ctx, task.ID) {
			s.finishExecution(ctx, task.ID, model.ExecutionStatusCancelled, executed, success, failed, cancelled, "执行被用户终止")
			finished = true
			return
		}

		now := time.Now()
		detail.ExecutionStatus = model.ExecutionStatusRunning
		detail.ExecutionTaskId = task.ID
		detail.ExecutedBy = task.ExecutedBy
		detail.ExecutedTime = &now
		detail.ExecutionResult = ""
		if err := s.updateDetailWithRetry(ctx, detail); err != nil {
			logging.Errorf("update execution detail before execute, task=%d detail=%d: %v", task.ID, detail.ID, err)
			s.finishExecution(ctx, task.ID, model.ExecutionStatusFailed, executed, success, failed, cancelled, fmt.Sprintf("保存执行状态失败: %v", err))
			finished = true
			return
		}

		start := time.Now()
		result, execErr := session.Exec(ctx, detail.Statement)
		detail.ExecutionTime = time.Since(start).Milliseconds()
		finishTime := time.Now()
		detail.ExecutedTime = &finishTime
		executed++

		if execErr != nil {
			cancel := s.cancelRequested(ctx, task.ID)
			if cancel {
				detail.ExecutionStatus = model.ExecutionStatusCancelled
				detail.ExecutionResult = "执行被用户终止"
				cancelled++
			} else {
				detail.ExecutionStatus = model.ExecutionStatusFailed
				detail.ExecutionResult = execErr.Error()
				failed++
			}
			if err := s.updateDetailWithRetry(ctx, detail); err != nil {
				logging.Errorf("update execution detail after error, task=%d detail=%d: %v", task.ID, detail.ID, err)
			}
			status := model.ExecutionStatusFailed
			message := fmt.Sprintf("第 %d 条 SQL 执行失败: %v", i+1, execErr)
			if cancel {
				status = model.ExecutionStatusCancelled
				message = "执行被用户终止"
			}
			s.finishExecution(ctx, task.ID, status, executed, success, failed, cancelled, message)
			finished = true
			return
		}

		detail.ExecutionStatus = model.ExecutionStatusCompleted
		detail.ExecutionResult = formatExecutionResult(result)
		if err := s.updateDetailWithRetry(ctx, detail); err != nil {
			logging.Errorf("update execution detail after success, task=%d detail=%d: %v", task.ID, detail.ID, err)
			s.finishExecution(ctx, task.ID, model.ExecutionStatusFailed, executed, success, failed+1, cancelled, fmt.Sprintf("保存执行结果失败: %v", err))
			finished = true
			return
		}
		success++
		if err := s.repo.UpdateExecutionTaskProgress(ctx, task.ID, executed, success, failed, cancelled); err != nil {
			logging.Errorf("update execution task progress, task=%d: %v", task.ID, err)
		}
	}

	s.finishExecution(ctx, task.ID, model.ExecutionStatusCompleted, executed, success, failed, cancelled, "")
	finished = true
}

const executionStateWriteAttempts = 3

func (s *executionServiceImpl) updateDetailWithRetry(ctx context.Context, detail *model.AuditTaskDetail) error {
	var err error
	for attempt := 0; attempt < executionStateWriteAttempts; attempt++ {
		if err = s.repo.Update(detail); err == nil {
			return nil
		}
		if attempt == executionStateWriteAttempts-1 {
			break
		}
		select {
		case <-ctx.Done():
			return err
		case <-time.After(20 * time.Millisecond):
		}
	}
	return err
}

func (s *executionServiceImpl) finishExecution(ctx context.Context, id int64, status model.ExecutionStatus, executed, success, failed, cancelled int, message string) {
	var err error
	for attempt := 0; attempt < executionStateWriteAttempts; attempt++ {
		err = s.repo.FinishExecutionTask(ctx, id, status, executed, success, failed, cancelled, message, time.Now())
		if err == nil {
			return
		}
		if attempt < executionStateWriteAttempts-1 {
			time.Sleep(20 * time.Millisecond)
		}
	}
	logging.Errorf("finish execution task, task=%d status=%s: %v", id, status, err)
}

func (s *executionServiceImpl) cancelRequested(ctx context.Context, id int64) bool {
	requested, err := s.repo.IsExecutionCancelRequested(ctx, id)
	if err != nil {
		logging.Errorf("query execution cancel flag, task=%d: %v", id, err)
		return false
	}
	return requested
}

func hasExecutableStatement(details []*model.AuditTaskDetail) bool {
	for _, detail := range details {
		if detail != nil && detail.ExecutionStatus != model.ExecutionStatusCompleted {
			return true
		}
	}
	return false
}

func formatExecutionResult(result interface{ RowsAffected() (int64, error) }) string {
	if result == nil {
		return "执行成功"
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return "执行成功"
	}
	return fmt.Sprintf("执行成功，影响行数: %d", affected)
}

func (s *executionServiceImpl) ListExecutionTasks(ctx context.Context, auditTaskId int64) ([]*model.AuditExecutionTask, error) {
	tasks, err := s.repo.ListExecutionTasks(ctx, auditTaskId)
	if tasks == nil {
		tasks = []*model.AuditExecutionTask{}
	}
	return tasks, err
}

func (s *executionServiceImpl) GetExecutionTask(ctx context.Context, executionTaskId int64) (*model.AuditExecutionTask, error) {
	task, err := s.repo.GetExecutionTaskById(ctx, executionTaskId)
	if err != nil {
		return nil, err
	}
	if task == nil {
		return nil, ErrExecutionTaskNotFound
	}
	return task, nil
}

// KillExecutionTask 记录终止请求并终止数据库侧会话。
// 任务最终状态由后台执行协程根据实际中断结果更新，避免与正常结束发生竞态。
func (s *executionServiceImpl) KillExecutionTask(ctx context.Context, executionTaskId int64, killedBy string) (*model.AuditExecutionTask, error) {
	task, err := s.repo.GetExecutionTaskById(ctx, executionTaskId)
	if err != nil {
		return nil, err
	}
	if task == nil {
		return nil, ErrExecutionTaskNotFound
	}
	if task.Status != model.ExecutionStatusRunning {
		return nil, ErrExecutionTaskNotRunning
	}
	if strings.TrimSpace(task.SessionId) == "" {
		return nil, ErrExecutionSessionMissing
	}
	if strings.TrimSpace(killedBy) == "" {
		killedBy = "system"
	}
	if err := s.repo.MarkExecutionCancelRequested(ctx, executionTaskId, killedBy); err != nil {
		if errors.Is(err, repository.ErrExecutionTaskNotRunning) {
			return nil, ErrExecutionTaskNotRunning
		}
		return nil, err
	}
	if err := s.killSession(ctx, task.InstanceID, task.SessionId); err != nil {
		latest, _ := s.repo.GetExecutionTaskById(ctx, executionTaskId)
		if latest != nil && latest.Status != model.ExecutionStatusRunning {
			return latest, nil
		}
		return nil, fmt.Errorf("终止数据库会话失败: %w", err)
	}
	latest, err := s.repo.GetExecutionTaskById(ctx, executionTaskId)
	if err != nil || latest == nil {
		return task, nil
	}
	return latest, nil
}

package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"DBAssistant/internal/change-service/model"
	"DBAssistant/pkg/logging"
)

// RecoverStaleExecutions 核对并恢复失去数据库会话的活动执行记录。
// 服务重启后，原执行协程已经不存在；如果目标会话也已断开，说明执行被中断，
// 需要将 RUNNING 明细和任务转为失败，允许用户再次执行剩余 SQL。
// 如果目标会话仍存在（另一个实例还在执行），保持原状。
func (s *executionServiceImpl) RecoverStaleExecutions(ctx context.Context) error {
	tasks, err := s.repo.ListActiveExecutionTasks(ctx)
	if err != nil {
		return err
	}
	var errs []error
	for _, task := range tasks {
		if err := s.recoverExecution(ctx, task); err != nil {
			logging.Errorf("recover stale execution %d (audit task %d): %v", task.ID, task.AuditTaskId, err)
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}

func (s *executionServiceImpl) recoverExecution(ctx context.Context, task *model.AuditExecutionTask) error {
	release, err := s.lockTaskOperation(ctx, task.AuditTaskId)
	if err != nil {
		if errors.Is(err, ErrTaskOperationInProgress) {
			return nil
		}
		return err
	}
	defer release()

	latest, err := s.repo.GetExecutionTaskById(ctx, task.ID)
	if err != nil {
		return err
	}
	if latest == nil || (latest.Status != model.ExecutionStatusPending && latest.Status != model.ExecutionStatusRunning) {
		return nil
	}
	if s.sessionExists == nil {
		return errors.New("session existence checker is not configured")
	}
	if latest.SessionId != "" {
		exists, err := s.sessionExists(ctx, latest.InstanceID, latest.SessionId)
		if err != nil {
			return fmt.Errorf("检查执行会话 %s 失败: %w", latest.SessionId, err)
		}
		if exists {
			return nil
		}
	}

	details, _, err := s.repo.ListAuditTaskDetail(&model.AuditTaskDetailQueryParams{AuditTaskId: int(latest.AuditTaskId)})
	if err != nil {
		return fmt.Errorf("查询执行明细失败: %w", err)
	}
	success, failed, cancelled := 0, 0, 0
	for _, detail := range details {
		switch detail.ExecutionStatus {
		case model.ExecutionStatusCompleted:
			success++
		case model.ExecutionStatusFailed:
			failed++
		case model.ExecutionStatusCancelled:
			cancelled++
		case model.ExecutionStatusRunning:
			detail.ExecutionStatus = model.ExecutionStatusFailed
			detail.ExecutionResult = "服务重启，执行结果未知"
			if err := s.updateDetailWithRetry(ctx, detail); err != nil {
				return fmt.Errorf("恢复执行明细 %d 失败: %w", detail.ID, err)
			}
			failed++
		}
	}
	executed := success + failed + cancelled
	status := model.ExecutionStatusFailed
	message := "服务重启，恢复未完成执行"
	if len(details) > 0 && success == len(details) {
		status = model.ExecutionStatusCompleted
		message = "服务重启，恢复为已完成"
	}

	var lastErr error
	for attempt := 0; attempt < executionStateWriteAttempts; attempt++ {
		lastErr = s.repo.FinishExecutionTask(ctx, latest.ID, status, executed, success, failed, cancelled, message, time.Now())
		if lastErr == nil {
			return nil
		}
		if attempt < executionStateWriteAttempts-1 {
			time.Sleep(20 * time.Millisecond)
		}
	}
	return fmt.Errorf("恢复执行任务 %d 状态失败: %w", latest.ID, lastErr)
}

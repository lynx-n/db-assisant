package operation

import (
	"DBAssistant/internal/instance-service/repository"
)

// operationTaskRecorder 把 Runner 的步骤事件写入 t_db_instance_operation_step。
// 操作头状态由 operation service 负责更新。
type operationTaskRecorder struct {
	steps repository.InstanceOperationStepRepository
}

func (r *operationTaskRecorder) TaskRunning(string, string) error { return nil }
func (r *operationTaskRecorder) StepStarted(taskID string, seq int) error {
	return r.steps.StepStarted(taskID, seq)
}
func (r *operationTaskRecorder) StepSucceeded(taskID string, seq int, output string) error {
	return r.steps.StepSucceeded(taskID, seq, output)
}
func (r *operationTaskRecorder) StepSkipped(taskID string, seq int, reason string) error {
	return r.steps.StepSkipped(taskID, seq, reason)
}
func (r *operationTaskRecorder) StepFailed(taskID string, seq int, output, errMsg string) error {
	return r.steps.StepFailed(taskID, seq, output, errMsg)
}
func (r *operationTaskRecorder) TaskSucceeded(string) error            { return nil }
func (r *operationTaskRecorder) TaskFailed(string, string, bool) error { return nil }

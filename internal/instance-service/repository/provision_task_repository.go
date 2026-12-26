package repository

import (
	"errors"
	"time"

	model "DBAssistant/internal/instance-service/models"
	"DBAssistant/pkg/middlerware/db"

	"gorm.io/gorm"
)

// ProvisionTaskRepository 负责任务与步骤流水的持久化，同时实现 provision.TaskRecorder。
type ProvisionTaskRepository interface {
	CreateTask(task *model.ProvisionTask, steps []model.ProvisionTaskStep) error
	GetTask(taskID string) (*model.ProvisionTask, error)
	ListTasks(statuses []string, limit int, projectID int64) ([]model.ProvisionTask, error)
	GetTaskSteps(taskID string) ([]model.ProvisionTaskStep, error)
	FindByClientToken(token string) (*model.ProvisionTask, error)

	TaskRunning(taskID, stepName string) error
	StepStarted(taskID string, seq int) error
	StepSucceeded(taskID string, seq int, output string) error
	StepSkipped(taskID string, seq int, reason string) error
	StepFailed(taskID string, seq int, output, errMsg string) error
	TaskSucceeded(taskID string) error
	TaskFailed(taskID, errMsg string, rollbackFailed bool) error
	MarkInterrupted() error
}

type provisionTaskRepositoryImpl struct {
	db *gorm.DB
}

func NewProvisionTaskRepository() ProvisionTaskRepository {
	return &provisionTaskRepositoryImpl{db: db.DB}
}

func (r *provisionTaskRepositoryImpl) CreateTask(task *model.ProvisionTask, steps []model.ProvisionTaskStep) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(task).Error; err != nil {
			return err
		}
		if len(steps) == 0 {
			return nil
		}
		return tx.Create(&steps).Error
	})
}

func (r *provisionTaskRepositoryImpl) GetTask(taskID string) (*model.ProvisionTask, error) {
	var task model.ProvisionTask
	result := r.db.Where("task_id = ?", taskID).First(&task)
	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if result.Error != nil {
		return nil, result.Error
	}
	return &task, nil
}

func (r *provisionTaskRepositoryImpl) ListTasks(statuses []string, limit int, projectID int64) ([]model.ProvisionTask, error) {
	query := r.db.Model(&model.ProvisionTask{}).Order("id DESC")
	if len(statuses) > 0 {
		query = query.Where("status IN ?", statuses)
	}
	if projectID > 0 {
		query = query.Where("project_id = ?", projectID)
	}
	if limit > 0 {
		query = query.Limit(limit)
	}
	var tasks []model.ProvisionTask
	if err := query.Find(&tasks).Error; err != nil {
		return nil, err
	}
	return tasks, nil
}

func (r *provisionTaskRepositoryImpl) GetTaskSteps(taskID string) ([]model.ProvisionTaskStep, error) {
	var steps []model.ProvisionTaskStep
	if err := r.db.Where("task_id = ?", taskID).Order("seq asc").Find(&steps).Error; err != nil {
		return nil, err
	}
	return steps, nil
}

func (r *provisionTaskRepositoryImpl) FindByClientToken(token string) (*model.ProvisionTask, error) {
	if token == "" {
		return nil, nil
	}
	var task model.ProvisionTask
	result := r.db.Where("client_token = ?", token).First(&task)
	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if result.Error != nil {
		return nil, result.Error
	}
	return &task, nil
}

func (r *provisionTaskRepositoryImpl) TaskRunning(taskID, stepName string) error {
	now := time.Now()
	return r.db.Model(&model.ProvisionTask{}).
		Where("task_id = ?", taskID).
		Updates(map[string]any{
			"status":       model.ProvisionStatusRunning,
			"current_step": stepName,
			"updated_at":   now,
		}).Error
}

func (r *provisionTaskRepositoryImpl) StepStarted(taskID string, seq int) error {
	now := time.Now()
	return r.db.Model(&model.ProvisionTaskStep{}).
		Where("task_id = ? AND seq = ?", taskID, seq).
		Updates(map[string]any{
			"status":     model.StepStatusRunning,
			"started_at": now,
		}).Error
}

func (r *provisionTaskRepositoryImpl) StepSucceeded(taskID string, seq int, output string) error {
	now := time.Now()
	return r.db.Model(&model.ProvisionTaskStep{}).
		Where("task_id = ? AND seq = ?", taskID, seq).
		Updates(map[string]any{
			"status":        model.StepStatusSucceeded,
			"output_json":   output,
			"error_message": "",
			"finished_at":   now,
		}).Error
}

func (r *provisionTaskRepositoryImpl) StepSkipped(taskID string, seq int, reason string) error {
	now := time.Now()
	return r.db.Model(&model.ProvisionTaskStep{}).
		Where("task_id = ? AND seq = ?", taskID, seq).
		Updates(map[string]any{
			"status":        model.StepStatusSkipped,
			"error_message": reason,
			"started_at":    now,
			"finished_at":   now,
		}).Error
}

func (r *provisionTaskRepositoryImpl) StepFailed(taskID string, seq int, output, errMsg string) error {
	now := time.Now()
	return r.db.Model(&model.ProvisionTaskStep{}).
		Where("task_id = ? AND seq = ?", taskID, seq).
		Updates(map[string]any{
			"status":        model.StepStatusFailed,
			"output_json":   output,
			"error_message": errMsg,
			"finished_at":   now,
		}).Error
}

func (r *provisionTaskRepositoryImpl) TaskSucceeded(taskID string) error {
	now := time.Now()
	return r.db.Model(&model.ProvisionTask{}).
		Where("task_id = ?", taskID).
		Updates(map[string]any{
			"status":        model.ProvisionStatusSucceeded,
			"current_step":  "",
			"error_message": "",
			"finished_at":   now,
			"updated_at":    now,
		}).Error
}

func (r *provisionTaskRepositoryImpl) TaskFailed(taskID, errMsg string, rollbackFailed bool) error {
	status := model.ProvisionStatusFailed
	if rollbackFailed {
		status = model.ProvisionStatusRollbackFailed
	}
	now := time.Now()
	return r.db.Model(&model.ProvisionTask{}).
		Where("task_id = ?", taskID).
		Updates(map[string]any{
			"status":        status,
			"error_message": errMsg,
			"finished_at":   now,
			"updated_at":    now,
		}).Error
}

func (r *provisionTaskRepositoryImpl) MarkInterrupted() error {
	now := time.Now()
	return r.db.Model(&model.ProvisionTask{}).
		Where("status IN ?", []string{model.ProvisionStatusPending, model.ProvisionStatusRunning}).
		Updates(map[string]any{
			"status":        model.ProvisionStatusInterrupted,
			"error_message": "服务重启，创建任务已中断，请到云控制台确认资源状态",
			"finished_at":   now,
			"updated_at":    now,
		}).Error
}

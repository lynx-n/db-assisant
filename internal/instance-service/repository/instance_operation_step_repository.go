package repository

import (
	"time"

	model "DBAssistant/internal/instance-service/models"
	"DBAssistant/pkg/middlerware/db"

	"gorm.io/gorm"
)

type InstanceOperationStepRepository interface {
	CreateSteps(operationID string, steps []model.InstanceOperationStep) error
	GetSteps(operationID string) ([]model.InstanceOperationStep, error)
	StepStarted(operationID string, seq int) error
	StepSucceeded(operationID string, seq int, output string) error
	StepSkipped(operationID string, seq int, reason string) error
	StepFailed(operationID string, seq int, output, errMsg string) error
}

type instanceOperationStepRepositoryImpl struct{ db *gorm.DB }

func NewInstanceOperationStepRepository() InstanceOperationStepRepository {
	return &instanceOperationStepRepositoryImpl{db: db.DB}
}

func (r *instanceOperationStepRepositoryImpl) CreateSteps(operationID string, steps []model.InstanceOperationStep) error {
	if len(steps) == 0 {
		return nil
	}
	for i := range steps {
		steps[i].OperationID = operationID
	}
	return r.db.Create(&steps).Error
}

func (r *instanceOperationStepRepositoryImpl) GetSteps(operationID string) ([]model.InstanceOperationStep, error) {
	var steps []model.InstanceOperationStep
	err := r.db.Where("operation_id = ?", operationID).Order("seq asc").Find(&steps).Error
	return steps, err
}

func (r *instanceOperationStepRepositoryImpl) StepStarted(taskID string, seq int) error {
	return r.db.Model(&model.InstanceOperationStep{}).
		Where("operation_id = ? AND seq = ?", taskID, seq).
		Updates(map[string]any{"status": model.StepStatusRunning, "started_at": time.Now()}).Error
}

func (r *instanceOperationStepRepositoryImpl) StepSucceeded(taskID string, seq int, output string) error {
	return r.db.Model(&model.InstanceOperationStep{}).
		Where("operation_id = ? AND seq = ?", taskID, seq).
		Updates(map[string]any{"status": model.StepStatusSucceeded, "output_json": output, "error_message": "", "finished_at": time.Now()}).Error
}

func (r *instanceOperationStepRepositoryImpl) StepSkipped(taskID string, seq int, reason string) error {
	return r.db.Model(&model.InstanceOperationStep{}).
		Where("operation_id = ? AND seq = ?", taskID, seq).
		Updates(map[string]any{"status": model.StepStatusSkipped, "error_message": reason, "finished_at": time.Now()}).Error
}

func (r *instanceOperationStepRepositoryImpl) StepFailed(taskID string, seq int, output, errMsg string) error {
	return r.db.Model(&model.InstanceOperationStep{}).
		Where("operation_id = ? AND seq = ?", taskID, seq).
		Updates(map[string]any{"status": model.StepStatusFailed, "output_json": output, "error_message": errMsg, "finished_at": time.Now()}).Error
}

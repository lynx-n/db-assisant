package repository

import (
	"errors"

	model "DBAssistant/internal/instance-service/models"
	"DBAssistant/pkg/middlerware/db"

	"gorm.io/gorm"
)

type InstanceOperationRepository interface {
	Create(operation *model.InstanceOperation) error
	Update(operation *model.InstanceOperation) error
	GetByOperationID(operationID string) (*model.InstanceOperation, error)
	ListByInstance(instanceID string, page, pageSize int) ([]model.InstanceOperation, int, error)
	HasRunning(instanceID string) (bool, error)
}

type instanceOperationRepositoryImpl struct{ db *gorm.DB }

func NewInstanceOperationRepository() InstanceOperationRepository {
	return &instanceOperationRepositoryImpl{db: db.DB}
}

func (r *instanceOperationRepositoryImpl) Create(operation *model.InstanceOperation) error {
	return r.db.Create(operation).Error
}

func (r *instanceOperationRepositoryImpl) Update(operation *model.InstanceOperation) error {
	return r.db.Save(operation).Error
}

func (r *instanceOperationRepositoryImpl) GetByOperationID(operationID string) (*model.InstanceOperation, error) {
	var operation model.InstanceOperation
	err := r.db.Where("operation_id = ?", operationID).First(&operation).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &operation, nil
}

func (r *instanceOperationRepositoryImpl) ListByInstance(instanceID string, page, pageSize int) ([]model.InstanceOperation, int, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 || pageSize > 100 {
		pageSize = 20
	}
	query := r.db.Model(&model.InstanceOperation{}).Where("instance_id = ?", instanceID)
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var operations []model.InstanceOperation
	if err := query.Order("id desc").Offset((page - 1) * pageSize).Limit(pageSize).Find(&operations).Error; err != nil {
		return nil, 0, err
	}
	return operations, int(total), nil
}

func (r *instanceOperationRepositoryImpl) HasRunning(instanceID string) (bool, error) {
	var total int64
	err := r.db.Model(&model.InstanceOperation{}).
		Where("instance_id = ? AND status IN ?", instanceID, []string{model.OperationStatusPending, model.OperationStatusRunning}).
		Count(&total).Error
	return total > 0, err
}

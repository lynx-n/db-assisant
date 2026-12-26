package repository

import (
	model "DBAssistant/internal/instance-service/models"
	"DBAssistant/pkg/middlerware/db"
	"errors"

	"gorm.io/gorm"
)

var errCreateInstanceFailed = errors.New("创建实例失败")

// InstanceRepository 封装实例的增删改查接口
type InstanceRepository interface {
	ImportInstance(instance *model.Instance) error
	CreateInstance(instance *model.Instance) error
	GetInstanceByInstanceID(instanceID string) (*model.Instance, error)
	GetInstanceNodes(instanceID string) ([]model.InstanceNode, error)               // 根据实例ID查询节点信息
	ListInstances(queryParams model.InstanceRequest) ([]model.Instance, int, error) // 带总数的查询
	UpdateInstance(instance *model.Instance) error
	DeleteInstance(instanceID string) error
	SaveNodes(instanceID string, nodes []model.InstanceNode) error
}

// instanceRepositoryImpl 实例仓库实现
type instanceRepositoryImpl struct {
	db *gorm.DB
}

// NewInstanceRepository 创建实例仓库
func NewInstanceRepository() InstanceRepository {
	return &instanceRepositoryImpl{db: db.DB}
}

// GetInstanceNodes 根据实例ID查询节点信息
func (d *instanceRepositoryImpl) GetInstanceNodes(instanceID string) ([]model.InstanceNode, error) {
	var nodes []model.InstanceNode
	result := d.db.Where("instance_id = ?", instanceID).Find(&nodes)
	if result.Error != nil {
		return nil, result.Error
	}
	return nodes, nil
}

// ImportInstance 管理实例
func (i *instanceRepositoryImpl) ImportInstance(instance *model.Instance) error {
	return i.db.Create(instance).Error
}

// CreateInstance 创建实例
func (i *instanceRepositoryImpl) CreateInstance(instance *model.Instance) error {
	result := i.db.Create(instance)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return errCreateInstanceFailed
	}
	return nil
}

// GetInstanceByInstanceID 根据实例ID获取实例
func (i *instanceRepositoryImpl) GetInstanceByInstanceID(instanceID string) (*model.Instance, error) {
	var instance model.Instance
	result := i.db.Where("instance_id = ?", instanceID).First(&instance)
	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if result.Error != nil {
		return nil, result.Error
	}
	return &instance, nil
}

// ListInstances 根据请求参数获取实例列表和总数
func (i *instanceRepositoryImpl) ListInstances(queryParams model.InstanceRequest) ([]model.Instance, int, error) {
	var instances []model.Instance
	var total int64
	query := i.db

	// 根据查询参数构建查询条件
	if len(queryParams.InstanceIDs) > 0 {
		query = query.Where("instance_id IN ?", queryParams.InstanceIDs)
	}
	if queryParams.ProjectID > 0 {
		query = query.Where("project_id = ?", queryParams.ProjectID)
	}
	if queryParams.Keyword != "" {
		like := "%" + queryParams.Keyword + "%"
		query = query.Where(
			"instance_id LIKE ? OR cloud_instance_id LIKE ? OR instance_name LIKE ?",
			like, like, like,
		)
	}
	if queryParams.DBType != "" {
		query = query.Where("db_type = ?", queryParams.DBType)
	}
	if queryParams.IP != "" {
		query = query.Where("ip = ?", queryParams.IP)
	}
	if queryParams.Port != 0 {
		query = query.Where("port = ?", queryParams.Port)
	}
	if queryParams.Version != "" {
		query = query.Where("version = ?", queryParams.Version)
	}
	if queryParams.InstanceName != "" {
		query = query.Where("instance_name = ?", queryParams.InstanceName)
	}
	if queryParams.Status != "" {
		query = query.Where("status = ?", queryParams.Status)
	}

	// 先查询总数
	err := query.Model(&model.Instance{}).Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	// 然后查询分页数据
	err = query.Offset((queryParams.Page - 1) * queryParams.PageSize).Limit(queryParams.PageSize).Find(&instances).Error
	if err != nil {
		return nil, 0, err
	}

	return instances, int(total), nil
}

// UpdateInstance 更新实例
func (i *instanceRepositoryImpl) UpdateInstance(instance *model.Instance) error {
	return i.db.Save(instance).Error
}

// DeleteInstance 删除实例
func (i *instanceRepositoryImpl) DeleteInstance(instanceID string) error {
	return i.db.Where("instance_id = ?", instanceID).Delete(&model.Instance{}).Error
}

// SaveNodes 用最新节点快照替换实例节点，保证重复同步幂等。
func (i *instanceRepositoryImpl) SaveNodes(instanceID string, nodes []model.InstanceNode) error {
	return i.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("instance_id = ?", instanceID).Delete(&model.InstanceNode{}).Error; err != nil {
			return err
		}
		if len(nodes) == 0 {
			return nil
		}
		return tx.Create(&nodes).Error
	})
}

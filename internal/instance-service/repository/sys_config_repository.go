package repository

import (
	model "DBAssistant/internal/instance-service/models"
	"DBAssistant/pkg/middlerware/db"
	"errors"

	"gorm.io/gorm"
)

// SysConfigRepository 定义系统配置仓库接口
type SysConfigRepository interface {
	CreateSysConfig(config *model.SysConfig) error
	UpdateSysConfig(config *model.SysConfig) error
	DeleteSysConfigByID(id string) error
	GetSysConfigByConfigCode(code string) (*model.SysConfig, error)
	ListSysConfigByModel(configModel string) ([]model.SysConfig, error)
}

// sysConfigRepositoryImpl 系统配置仓库实现
type sysConfigRepositoryImpl struct {
	db *gorm.DB
}

// NewSysConfigRepository 创建系统配置仓库
func NewSysConfigRepository() SysConfigRepository {
	return &sysConfigRepositoryImpl{db: db.DB}
}

// CreateSysConfig 创建系统配置
func (r *sysConfigRepositoryImpl) CreateSysConfig(config *model.SysConfig) error {
	return r.db.Create(config).Error
}

// UpdateSysConfig 更新系统配置
func (r *sysConfigRepositoryImpl) UpdateSysConfig(config *model.SysConfig) error {
	return r.db.Save(config).Error
}

// DeleteSysConfigByID 根据ID删除系统配置
func (r *sysConfigRepositoryImpl) DeleteSysConfigByID(id string) error {
	return r.db.Delete(&model.SysConfig{}, id).Error
}

// GetSysConfigByConfigCode 根据配置代码获取系统配置
func (r *sysConfigRepositoryImpl) GetSysConfigByConfigCode(code string) (*model.SysConfig, error) {
	var config model.SysConfig
	result := r.db.Where("config_code = ?", code).First(&config)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return nil, nil // 返回 nil 和 nil 错误表示没有找到记录
		}
		return nil, result.Error // 返回 nil 和错误表示查询出错
	}
	return &config, nil
}

// ListSysConfigByModel 按配置模型批量查询，用于云厂商元数据接口。
func (r *sysConfigRepositoryImpl) ListSysConfigByModel(configModel string) ([]model.SysConfig, error) {
	var configs []model.SysConfig
	result := r.db.Where("config_model = ? AND (is_deleted = 0 OR is_deleted IS NULL)", configModel).Find(&configs)
	if result.Error != nil {
		return nil, result.Error
	}
	return configs, nil
}

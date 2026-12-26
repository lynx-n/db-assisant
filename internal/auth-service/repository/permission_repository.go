package repository

import (
	"DBAssistant/internal/auth-service/models"
	"DBAssistant/pkg/middlerware/db"
	"fmt"
	"gorm.io/gorm"
	"time"
)

// PermissionRepository 权限仓库接口
type PermissionRepository interface {
	// 创建权限
	CreatePermission(permission *models.Permission) error
	// 更新权限
	UpdatePermission(permission *models.Permission) error
	// 删除权限
	DeletePermission(id int64) error
	// 根据ID获取权限
	GetPermissionById(id int64) (*models.Permission, error)
	// 根据编码获取权限
	GetPermissionByCode(code string) (*models.Permission, error)
	// 列出权限
	ListPermissions(request models.ListPermissionRequest) ([]models.Permission, int64, error)
}

// permissionRepositoryImpl 权限仓库实现
type permissionRepositoryImpl struct {
	db *gorm.DB
}

// NewPermissionRepository 创建权限仓库
func NewPermissionRepository() PermissionRepository {
	return &permissionRepositoryImpl{
		db: db.DB,
	}
}

// CreatePermission 创建权限
func (r *permissionRepositoryImpl) CreatePermission(permission *models.Permission) error {
	// 插入权限记录
	result := r.db.Create(permission)
	if result.Error != nil {
		return fmt.Errorf("创建权限失败: %w", result.Error)
	}
	return nil
}

// UpdatePermission 更新权限
func (r *permissionRepositoryImpl) UpdatePermission(permission *models.Permission) error {
	// 更新权限记录
	result := r.db.Model(&models.Permission{}).
		Where("id = ?", permission.ID).
		Updates(permission)
	if result.Error != nil {
		return fmt.Errorf("更新权限失败: %w", result.Error)
	}
	return nil
}

// DeletePermission 删除权限
func (r *permissionRepositoryImpl) DeletePermission(id int64) error {
	// 删除权限记录
	result := r.db.Model(&models.Permission{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"is_deleted":   1,
			"updated_time": time.Now(),
		})
	if result.Error != nil {
		return fmt.Errorf("delete permission failed: %w", result.Error)
	}
	return nil
}

// GetPermissionByID 根据ID获取权限
func (r *permissionRepositoryImpl) GetPermissionById(id int64) (*models.Permission, error) {
	var permission models.Permission
	result := r.db.Where("id = ?", id).First(&permission)
	if result.Error != nil {
		if result.Error == gorm.ErrRecordNotFound {
			return nil, nil // 未找到权限
		}
		return nil, fmt.Errorf("查询权限失败: %w", result.Error)
	}
	return &permission, nil
}

// GetPermissionByCode 根据编码获取权限
func (r *permissionRepositoryImpl) GetPermissionByCode(code string) (*models.Permission, error) {
	var permission models.Permission
	result := r.db.Where("code = ?", code).First(&permission)
	if result.Error != nil {
		if result.Error == gorm.ErrRecordNotFound {
			return nil, nil // 未找到权限
		}
		return nil, fmt.Errorf("查询权限失败: %w", result.Error)
	}
	return &permission, nil
}

// ListPermissions 列出权限
func (r *permissionRepositoryImpl) ListPermissions(req models.ListPermissionRequest) ([]models.Permission, int64, error) {
	var permissions []models.Permission
	var total int64
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.PageSize <= 0 {
		req.PageSize = 10
	}
	query := r.db.Model(&models.Permission{})

	if req.Code != "" {
		query = query.Where("code = ?", req.Code)
	}
	if req.Name != "" {
		query = query.Where("name LIKE ?", "%"+req.Name+"%")
	}
	if req.Resource != "" {
		query = query.Where("resource = ?", req.Resource)
	}

	if req.Module != "" {
		query = query.Where("module = ?", req.Module)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("get total err: %w", err)
	}

	// 分页查询
	offset := (req.Page - 1) * req.PageSize
	result := query.Order("created_time DESC").Offset(offset).Limit(req.PageSize).Find(&permissions)
	if result.Error != nil {
		return nil, 0, fmt.Errorf("查询权限列表失败: %w", result.Error)
	}

	return permissions, total, nil
}

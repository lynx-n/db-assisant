package repository

import (
	"DBAssistant/internal/auth-service/models"
	"DBAssistant/pkg/constant"
	"DBAssistant/pkg/middlerware/db"
	"errors"
	"fmt"
	"gorm.io/gorm"
	"time"
)

// RoleRepository 角色仓库接口
type RoleRepository interface {
	// 创建角色
	CreateRole(role *models.Role) error
	// 更新角色
	UpdateRole(role *models.Role) error
	// 删除角色
	DeleteRole(id int64) error
	// 根据ID获取角色
	GetRoleById(id int64) (*models.Role, error)
	// 列出角色
	ListRole(req models.ListRoleRequest) ([]models.Role, int64, error)
	GetRoleByProjectIdAndName(id int64, name string) (*models.Role, error)
	GetRoleByCode(code string) (*models.Role, error)
}

// roleRepositoryImpl 角色仓库实现
type roleRepositoryImpl struct {
	db *gorm.DB
}

func (r *roleRepositoryImpl) GetRoleByCode(code string) (*models.Role, error) {
	var role models.Role
	result := r.db.Where("code = ? ", code).First(&role)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, fmt.Errorf("query role failed: %w", result.Error)
	}

	return &role, nil
}

func (r *roleRepositoryImpl) GetRoleByProjectIdAndName(id int64, name string) (*models.Role, error) {
	var role models.Role
	result := r.db.Where("project_id = ? AND name = ?", id, name).First(&role)
	if result.Error != nil {
		if result.Error == gorm.ErrRecordNotFound {
			return nil, constant.AUTH_ERROR_ROLE_NOT_EXIST
		}
		return nil, fmt.Errorf("query role failed: %w", result.Error)
	}

	return &role, nil
}

// NewRoleRepository 创建角色仓库
func NewRoleRepository() RoleRepository {
	return &roleRepositoryImpl{
		db: db.DB,
	}
}

// CreateRole 创建角色
func (r *roleRepositoryImpl) CreateRole(role *models.Role) error {
	// 使用GORM创建角色记录
	result := r.db.Create(role)
	if result.Error != nil {
		return fmt.Errorf("create role failed: %w", result.Error)
	}
	return nil
}

// UpdateRole 更新角色
func (r *roleRepositoryImpl) UpdateRole(role *models.Role) error {
	// 更新角色记录
	result := r.db.Model(&models.Role{}).
		Where("id = ?", role.ID).
		Updates(role)
	if result.Error != nil {
		return fmt.Errorf("update role failed: %w", result.Error)
	}
	return nil
}

// DeleteRole 删除角色
func (r *roleRepositoryImpl) DeleteRole(id int64) error {
	res := r.db.Model(&models.Role{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"is_deleted":   1,
			"updated_time": time.Now(),
		})
	if res.Error != nil {
		return fmt.Errorf("soft delete role failed: %w", res.Error)
	}
	if res.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

// GetRoleByID 根据ID获取角色
func (r *roleRepositoryImpl) GetRoleById(id int64) (*models.Role, error) {
	var role models.Role
	result := r.db.Where("id = ?", id).First(&role)
	if result.Error != nil {
		if result.Error == gorm.ErrRecordNotFound {
			return nil, nil // 未找到角色
		}
		return nil, fmt.Errorf("查询角色失败: %w", result.Error)
	}
	return &role, nil
}

// ListRoles 列出角色
func (r *roleRepositoryImpl) ListRole(req models.ListRoleRequest) ([]models.Role, int64, error) {
	var roles []models.Role
	var total int64
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.PageSize <= 0 {
		req.PageSize = 10
	}
	query := r.db.Model(&models.Role{})

	// 计算总记录数
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("get total failed: %w", err)
	}
	if req.Name != "" {
		query = query.Where("name LIKE ?", "%"+req.Name+"%")
	}

	if req.Code != "" {
		query = query.Where("code = ?", req.Code)
	}

	if req.Type != "" {
		query = query.Where("type = ?", req.Type)
	}

	if req.Scope != "" {
		query = query.Where("scope = ?", req.Scope)
	}

	// 分页查询
	offset := (req.Page - 1) * req.PageSize
	result := query.Order("created_time DESC").Offset(offset).Limit(req.PageSize).Find(&roles)
	if result.Error != nil {
		return nil, 0, fmt.Errorf("query role failed: %w", result.Error)
	}

	return roles, total, nil
}

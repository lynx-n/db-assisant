package repository

import (
	"DBAssistant/internal/auth-service/models"
	"DBAssistant/pkg/middlerware/db"
	"fmt"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type RolePermissionRepository interface {
	CreateRolePermission(items []models.RolePermission) error
	UpdateRolePermission(roleId int64, items []models.RolePermission) error
	DeleteRolePermission(roleId, permissionId int64) error
	ListPermissionByRole(roleId int64, page, pageSize int) ([]models.Permission, int64, error)
	ListRoleByPermission(permissionId int64, page, pageSize int) ([]models.Role, int64, error)
}

type rolePermissionRepositoryImpl struct {
	db *gorm.DB
}

func (r rolePermissionRepositoryImpl) CreateRolePermission(items []models.RolePermission) error {
	if len(items) == 0 {
		return nil
	}
	res := r.db.Clauses(clause.OnConflict{DoNothing: true}).Create(&items)
	if res.Error != nil {
		return fmt.Errorf("create role_permissions failed: %w", res.Error)
	}
	return nil
}

func (r rolePermissionRepositoryImpl) UpdateRolePermission(roleId int64, items []models.RolePermission) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("role_id = ?", roleId).Delete(&models.RolePermission{}).Error; err != nil {
			return fmt.Errorf("clear role permissions failed: %w", err)
		}
		if len(items) == 0 {
			return nil
		}
		if err := tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&items).Error; err != nil {
			return fmt.Errorf("insert role permissions failed: %w", err)
		}
		return nil
	})
}

func (r rolePermissionRepositoryImpl) DeleteRolePermission(roleId, permissionId int64) error {
	res := r.db.Where("role_id = ? AND permission_id = ?", roleId, permissionId).Delete(&models.RolePermission{})
	if res.Error != nil {
		return fmt.Errorf("delete role_permission failed: %w", res.Error)
	}
	return nil
}

func (r rolePermissionRepositoryImpl) ListPermissionByRole(roleId int64, page, pageSize int) ([]models.Permission, int64, error) {
	var total int64
	// 统计总数
	countRes := r.db.Model(&models.RolePermission{}).Where("role_id = ?", roleId).Count(&total)
	if countRes.Error != nil {
		return nil, 0, fmt.Errorf("count role permissions failed: %w", countRes.Error)
	}
	if total == 0 {
		return []models.Permission{}, 0, nil
	}
	// 查询权限ID子查询
	sub := r.db.Model(&models.RolePermission{}).Select("permission_id").Where("role_id = ?", roleId)
	offset := (page - 1) * pageSize
	var permissions []models.Permission
	res := r.db.Where("id IN (?)", sub).Order("created_time DESC").Offset(offset).Limit(pageSize).Find(&permissions)
	if res.Error != nil {
		return nil, 0, fmt.Errorf("list permissions by role failed: %w", res.Error)
	}
	return permissions, total, nil
}

func (r rolePermissionRepositoryImpl) ListRoleByPermission(permissionId int64, page, pageSize int) ([]models.Role, int64, error) {
	var total int64
	// 统计总数
	countRes := r.db.Model(&models.RolePermission{}).Where("permission_id = ?", permissionId).Count(&total)
	if countRes.Error != nil {
		return nil, 0, fmt.Errorf("count roles by permission failed: %w", countRes.Error)
	}
	if total == 0 {
		return []models.Role{}, 0, nil
	}
	// 角色ID子查询
	sub := r.db.Model(&models.RolePermission{}).Select("role_id").Where("permission_id = ?", permissionId)
	// 分页
	offset := (page - 1) * pageSize
	var roles []models.Role
	res := r.db.Where("id IN (?)", sub).Order("created_time DESC").Offset(offset).Limit(pageSize).Find(&roles)
	if res.Error != nil {
		return nil, 0, fmt.Errorf("list roles by permission failed: %w", res.Error)
	}
	return roles, total, nil
}

func NewRolePermissionRepository() RolePermissionRepository {
	return &rolePermissionRepositoryImpl{
		db: db.DB,
	}
}

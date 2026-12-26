package repository

import (
	"DBAssistant/internal/auth-service/models"
	"DBAssistant/pkg/middlerware/db"
	"fmt"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type RoleMenuRepository interface {
	CreateRoleMenu(items []models.RoleMenu) error
	UpdateRoleMenu(roleId int64, items []models.RoleMenu) error
	DeleteRoleMenu(roleId, permissionId int64) error
	ListMenuByRole(roleId int64, page, pageSize int) ([]models.Menu, int64, error)
	ListRoleByMenu(permissionId int64, page, pageSize int) ([]models.Role, int64, error)
}

type roleMenuRepositoryImpl struct {
	db *gorm.DB
}

func (r roleMenuRepositoryImpl) CreateRoleMenu(items []models.RoleMenu) error {
	if len(items) == 0 {
		return nil
	}
	res := r.db.Clauses(clause.OnConflict{DoNothing: true}).Create(&items)
	if res.Error != nil {
		return fmt.Errorf("create role menu failed: %w", res.Error)
	}
	return nil
}

func (r roleMenuRepositoryImpl) UpdateRoleMenu(roleId int64, items []models.RoleMenu) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("role_id = ?", roleId).Delete(&models.RoleMenu{}).Error; err != nil {
			return fmt.Errorf("clear role Menu failed: %w", err)
		}
		if len(items) == 0 {
			return nil
		}
		if err := tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&items).Error; err != nil {
			return fmt.Errorf("insert role Menu failed: %w", err)
		}
		return nil
	})
}

func (r roleMenuRepositoryImpl) DeleteRoleMenu(roleId, permissionId int64) error {
	res := r.db.Where("role_id = ? AND menu_id = ?", roleId, permissionId).Delete(&models.RoleMenu{})
	if res.Error != nil {
		return fmt.Errorf("delete role_permission failed: %w", res.Error)
	}
	return nil
}

func (r roleMenuRepositoryImpl) ListMenuByRole(roleId int64, page, pageSize int) ([]models.Menu, int64, error) {
	var total int64
	// 统计总数
	countRes := r.db.Model(&models.RoleMenu{}).Where("role_id = ?", roleId).Count(&total)
	if countRes.Error != nil {
		return nil, 0, fmt.Errorf("count role Menu failed: %w", countRes.Error)
	}
	if total == 0 {
		return []models.Menu{}, 0, nil
	}
	// 查询权限ID子查询
	sub := r.db.Model(&models.RoleMenu{}).Select("menu_id").Where("role_id = ?", roleId)
	offset := (page - 1) * pageSize
	var Menu []models.Menu
	res := r.db.Where("id IN (?)", sub).Order("created_time DESC").Offset(offset).Limit(pageSize).Find(&Menu)
	if res.Error != nil {
		return nil, 0, fmt.Errorf("list Menu by role failed: %w", res.Error)
	}
	return Menu, total, nil
}

func (r roleMenuRepositoryImpl) ListRoleByMenu(permissionId int64, page, pageSize int) ([]models.Role, int64, error) {
	var total int64
	// 统计总数
	countRes := r.db.Model(&models.RoleMenu{}).Where("menu_id = ?", permissionId).Count(&total)
	if countRes.Error != nil {
		return nil, 0, fmt.Errorf("count roles by permission failed: %w", countRes.Error)
	}
	if total == 0 {
		return []models.Role{}, 0, nil
	}
	// 角色ID子查询
	sub := r.db.Model(&models.RoleMenu{}).Select("role_id").Where("menu_id = ?", permissionId)
	// 分页
	offset := (page - 1) * pageSize
	var roles []models.Role
	res := r.db.Where("id IN (?)", sub).Order("created_time DESC").Offset(offset).Limit(pageSize).Find(&roles)
	if res.Error != nil {
		return nil, 0, fmt.Errorf("list roles by permission failed: %w", res.Error)
	}
	return roles, total, nil
}

func NewRoleMenuRepository() RoleMenuRepository {
	return &roleMenuRepositoryImpl{
		db: db.DB,
	}
}

package repository

import (
	"DBAssistant/internal/auth-service/models"
	"DBAssistant/pkg/middlerware/db"
	"fmt"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// UserRoleBindingRepository 作用域角色绑定（t_db_user_role_binding）
type UserRoleBindingRepository interface {
	Create(items []models.UserRoleBinding) error
	Delete(userId int64, scopeType string, scopeId, roleId int64) error
	ListByUser(userId int64) ([]models.UserRoleBinding, error)
	ListByScope(scopeType string, scopeId int64) ([]models.UserRoleBinding, error)
	ListRows(req *models.ListRoleBindingRequest) ([]models.RoleBindingRow, int64, error)
}

type userRoleBindingRepositoryImpl struct {
	db *gorm.DB
}

func NewUserRoleBindingRepository() UserRoleBindingRepository {
	return &userRoleBindingRepositoryImpl{db: db.DB}
}

func (r *userRoleBindingRepositoryImpl) Create(items []models.UserRoleBinding) error {
	if len(items) == 0 {
		return nil
	}
	res := r.db.Clauses(clause.OnConflict{DoNothing: true}).Create(&items)
	if res.Error != nil {
		return fmt.Errorf("create role binding failed: %w", res.Error)
	}
	return nil
}

func (r *userRoleBindingRepositoryImpl) Delete(userId int64, scopeType string, scopeId, roleId int64) error {
	res := r.db.Where(
		"user_id = ? AND scope_type = ? AND scope_id = ? AND role_id = ?",
		userId, scopeType, scopeId, roleId,
	).Delete(&models.UserRoleBinding{})
	if res.Error != nil {
		return fmt.Errorf("delete role binding failed: %w", res.Error)
	}
	return nil
}

func (r *userRoleBindingRepositoryImpl) ListByUser(userId int64) ([]models.UserRoleBinding, error) {
	var rows []models.UserRoleBinding
	res := r.db.Where("user_id = ? AND deleted_at IS NULL", userId).Find(&rows)
	if res.Error != nil {
		return nil, fmt.Errorf("list role binding failed: %w", res.Error)
	}
	return rows, nil
}

func (r *userRoleBindingRepositoryImpl) ListByScope(scopeType string, scopeId int64) ([]models.UserRoleBinding, error) {
	var rows []models.UserRoleBinding
	res := r.db.Where(
		"scope_type = ? AND scope_id = ? AND deleted_at IS NULL",
		scopeType, scopeId,
	).Find(&rows)
	if res.Error != nil {
		return nil, fmt.Errorf("list role binding by scope failed: %w", res.Error)
	}
	return rows, nil
}

// ListRows 授权总览：join 用户 / 角色 / 作用域名称
func (r *userRoleBindingRepositoryImpl) ListRows(req *models.ListRoleBindingRequest) ([]models.RoleBindingRow, int64, error) {
	base := `
		FROM t_db_user_role_binding b
		LEFT JOIN t_db_user u ON u.id = b.user_id
		LEFT JOIN t_db_role r ON r.id = b.role_id
		LEFT JOIN t_db_organization o ON b.scope_type IN ('tenant','organization') AND o.id = b.scope_id
		LEFT JOIN t_db_project p ON b.scope_type = 'project' AND p.id = b.scope_id
		WHERE b.deleted_at IS NULL`

	args := make([]interface{}, 0, 4)
	if req.UserID != 0 {
		base += " AND b.user_id = ?"
		args = append(args, req.UserID)
	}
	if req.ScopeType != "" {
		base += " AND b.scope_type = ?"
		args = append(args, req.ScopeType)
	}
	if req.Keyword != "" {
		base += " AND (u.username LIKE ? OR r.name LIKE ? OR o.name LIKE ? OR p.name LIKE ?)"
		like := "%" + req.Keyword + "%"
		args = append(args, like, like, like, like)
	}

	var total int64
	if err := r.db.Raw("SELECT COUNT(*) "+base, args...).Scan(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("count role binding failed: %w", err)
	}

	page := req.Page
	if page <= 0 {
		page = 1
	}
	pageSize := req.PageSize
	if pageSize <= 0 || pageSize > 200 {
		pageSize = 10
	}

	sql := `SELECT b.id, b.user_id, COALESCE(u.username,'') AS username,
			b.scope_type, b.scope_id,
			COALESCE(o.name, p.name, '') AS scope_name,
			b.role_id, COALESCE(r.name,'') AS role_name, COALESCE(r.code,'') AS role_code,
			b.granted_by, b.created_at ` + base + `
		ORDER BY b.created_at DESC LIMIT ? OFFSET ?`
	args = append(args, pageSize, (page-1)*pageSize)

	var rows []models.RoleBindingRow
	if err := r.db.Raw(sql, args...).Scan(&rows).Error; err != nil {
		return nil, 0, fmt.Errorf("list role binding failed: %w", err)
	}
	return rows, total, nil
}

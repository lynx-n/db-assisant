package models

import "time"

type UserRole struct {
	ID          int64     `gorm:"column:id" json:"Id"`
	UserID      int64     `gorm:"column:user_id" json:"UserId"`
	RoleId      int64     `gorm:"column:role_id" json:"RoleId"`
	CreatedTime time.Time `gorm:"column:created_time" json:"CreatedTime"`
}

type AssignUserRoleRequest struct {
	UserID  int64   `json:"UserId" binding:"required"`  // 角色ID
	RoleIds []int64 `json:"MenuIds" binding:"required"` // 待授权的角色ID列表
}

type ListUserRoleRequest struct {
	UserID   int64 `json:"UserId" form:"UserId" binding:"required"`
	Page     int   `json:"Page" form:"Page"`
	PageSize int   `json:"PageSize" form:"PageSize"`
}

type ListRolesByUserRequest struct {
	UserID   int64 `json:"UserId" form:"UserId" binding:"required"`
	Page     int   `json:"Page" form:"Page"`
	PageSize int   `json:"PageSize" form:"PageSize"`
}

type DeleteRoleFromUserRequest struct {
	UserID int64 `json:"UserId" binding:"required"` // 角色ID
	RoleId int64 `json:"RoleId" binding:"required"` // 权限ID
}

type UpdateUserRoleRequest struct {
	UserID  int64   `json:"UserId" binding:"required"`  // 角色ID
	RoleIds []int64 `json:"RoleIds" binding:"required"` // 待授权的权限ID列表
}

// UserRoleBinding 作用域角色绑定
// 表：t_db_user_role_binding (user_id, scope_type, scope_id, role_id)
type UserRoleBinding struct {
	ID        int64  `gorm:"column:id" json:"id"`
	UserID    int64  `gorm:"column:user_id" json:"userId"`
	ScopeType string `gorm:"column:scope_type" json:"scopeType"` // tenant / organization / project
	ScopeId   int64  `gorm:"column:scope_id" json:"scopeId"`
	RoleId    int64  `gorm:"column:role_id" json:"roleId"`
	GrantedBy int64  `gorm:"column:granted_by" json:"grantedBy"`
	DeletedAt *int64 `gorm:"column:deleted_at" json:"-"`
}

func (UserRoleBinding) TableName() string {
	return "t_db_user_role_binding"
}

// AssignScopedRoleRequest 在某个作用域上授予角色
type AssignScopedRoleRequest struct {
	UserID    int64   `json:"UserId" binding:"required"`
	ScopeType string  `json:"ScopeType" binding:"required"` // tenant / organization / project
	ScopeId   int64   `json:"ScopeId" binding:"required"`
	RoleIds   []int64 `json:"RoleIds" binding:"required"`
}

// ScopeBinding 用户在某个作用域下的角色与权限
type ScopeBinding struct {
	ScopeType       string   `json:"scopeType"`
	ScopeId         int64    `json:"scopeId"`
	ScopeName       string   `json:"scopeName"`
	Roles           []Role   `json:"roles"`
	PermissionCodes []string `json:"permissionCodes"`
}

// OrgMember 某个作用域下的成员
type OrgMember struct {
	UserID      int64  `json:"userId"`
	Username    string `json:"username"`
	DisplayName string `json:"displayName"`
	Roles       []Role `json:"roles"`
}

// RoleBindingRow 授权总览的一行（用户 + 作用域 + 角色）
type RoleBindingRow struct {
	ID        int64      `json:"id"`
	UserID    int64      `json:"userId"`
	Username  string     `json:"username"`
	ScopeType string     `json:"scopeType"`
	ScopeId   int64      `json:"scopeId"`
	ScopeName string     `json:"scopeName"`
	RoleId    int64      `json:"roleId"`
	RoleName  string     `json:"roleName"`
	RoleCode  string     `json:"roleCode"`
	GrantedBy int64      `json:"grantedBy"`
	CreatedAt *time.Time `json:"createdAt"`
}

// ListRoleBindingRequest 授权总览查询
type ListRoleBindingRequest struct {
	Page      int    `form:"Page"`
	PageSize  int    `form:"PageSize"`
	UserID    int64  `form:"UserId"`
	ScopeType string `form:"ScopeType"`
	Keyword   string `form:"Keyword"`
}

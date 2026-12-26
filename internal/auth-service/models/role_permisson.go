package models

import "time"

type RolePermission struct {
	ID           int64     `gorm:"column:id" json:"Id"`
	RoleId       int64     `gorm:"column:role_id" json:"RoleId"`
	PermissionId int64     `gorm:"column:permission_id" json:"PermissionId"`
	CreatedTime  time.Time `gorm:"column:created_time" json:"CreatedTime"`
}

type AssignRolePermissionsRequest struct {
	RoleId        int64   `json:"RoleId" binding:"required"`        // 角色ID
	PermissionIds []int64 `json:"PermissionIds" binding:"required"` // 待授权的权限ID列表
}

type ListRolePermissionsRequest struct {
	RoleId   int64 `json:"RoleId" form:"RoleId" binding:"required"`
	Page     int   `json:"Page" form:"Page"`
	PageSize int   `json:"PageSize" form:"PageSize"`
}

type ListRolesByPermissionRequest struct {
	PermissionId int64 `json:"PermissionId" form:"PermissionId" binding:"required"`
	Page         int   `json:"Page" form:"Page"`
	PageSize     int   `json:"PageSize" form:"PageSize"`
}

type DeletePermissionFromRoleRequest struct {
	RoleId       int64 `json:"RoleId" binding:"required"`       // 角色ID
	PermissionId int64 `json:"PermissionId" binding:"required"` // 权限ID
}

type UpdateRolePermissionRequest struct {
	RoleId        int64   `json:"RoleId" binding:"required"`        // 角色ID
	PermissionIds []int64 `json:"PermissionIds" binding:"required"` // 待授权的权限ID列表
}

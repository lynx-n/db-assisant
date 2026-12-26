package models

import "time"

type RoleMenu struct {
	RoleId      int64     `gorm:"column:role_id"`
	MenuId      int64     `gorm:"column:menu_id"`
	CreatedTime time.Time `gorm:"column:created_time"`
}

type AssignRoleMenuRequest struct {
	RoleId  int64   `json:"RoleId" binding:"required"`
	MenuIds []int64 `json:"MenuIds" binding:"required"`
}

type ListRoleMenuRequest struct {
	RoleId   int64 `json:"RoleId" form:"RoleId" binding:"required"`
	Page     int   `json:"Page" form:"Page" binding:"required"`
	PageSize int   `json:"PageSize" form:"PageSize" binding:"required"`
}

type DeleteMenuFromRoleRequest struct {
	RoleId int64 `json:"RoleId" binding:"required"`
	MenuId int64 `json:"MenuId" binding:"required"`
}

type UpdateRoleMenuRequest struct {
	RoleId  int64   `json:"RoleId" binding:"required"`
	MenuIds []int64 `json:"MenuIds" binding:"required"`
}

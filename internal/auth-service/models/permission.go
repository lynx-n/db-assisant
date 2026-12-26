package models

import "time"

type Permission struct {
	ID          int64     `gorm:"column:id" json:"Id"`
	Code        string    `gorm:"column:code" json:"Code"`
	Name        string    `gorm:"column:name" json:"Name"`
	Description string    `gorm:"column:description" json:"Description,omitempty"`
	Resource    string    `gorm:"column:resource" json:"Resource"`
	Action      string    `gorm:"column:action" json:"Action"`
	Module      string    `gorm:"column:module" json:"Module"`
	IsSystem    int       `gorm:"column:is_system" json:"IsSystem"`
	CreatedTime time.Time `gorm:"column:created_time" json:"CreatedTime"`
	UpdatedTime time.Time `gorm:"column:updated_time" json:"UpdatedTime"`
}

func (p *Permission) TableName() string {
	return "t_db_permission"
}

type CreatePermissionRequest struct {
	Code        string `gorm:"column:code" json:"Code"`
	Name        string `gorm:"column:name" json:"Name"`
	Description string `gorm:"column:description" json:"Description,omitempty"`
	Resource    string `gorm:"column:resource" json:"Resource"`
	Action      string `gorm:"column:action" json:"Action"`
	Module      string `gorm:"column:module" json:"Module"`
	IsSystem    int    `gorm:"column:is_system" json:"IsSystem"`
}

type ListPermissionRequest struct {
	Page     int    `json:"Page" form:"Page"`         // 页码
	PageSize int    `json:"PageSize" form:"PageSize"` // 每页条数
	Code     string `json:"Code" form:"Code"`         // 权限编码
	Name     string `json:"Name" form:"Name"`         // 权限名称
	Resource string `json:"Resource" form:"Resource"` // 资源
	Action   string `gorm:"column:action" json:"Action"`
	Module   string `json:"Module" form:"Module"`     // 模块
	IsSystem int    `json:"IsSystem" form:"IsSystem"` // 是否为系统权限
}

type UpdatePermissionRequest struct {
	ID          int64  `json:"id" binding:"required"`          // 权限ID
	Code        string `json:"Code" form:"Code"`               // 权限编码
	Name        string `json:"Name" form:"Name"`               // 权限名称
	Resource    string `json:"Resource" form:"Resource"`       // 资源
	Action      string `gorm:"column:action" json:"Action"`    // 动作
	Description string `json:"Description" form:"Description"` // 描述
	Module      string `json:"Module" form:"Module"`           // 模块
	IsSystem    int    `json:"IsSystem" form:"IsSystem"`       // 是否为系统权限
}

package models

import "time"

type Role struct {
	ID          int64     `gorm:"column:id" json:"id"`
	Name        string    `gorm:"column:name" json:"name"`
	Code        string    `gorm:"column:code" json:"code"`
	Description string    `gorm:"column:description" json:"description,omitempty"`
	Type        string    `gorm:"column:type" json:"type"`
	Scope       string    `gorm:"column:scope" json:"scope"`
	IsDefault   int       `gorm:"column:is_default" json:"isDefault"`
	IsActive    int       `gorm:"column:is_active" json:"isActive"`
	CreatorId   int64     `gorm:"column:creator_id" json:"creatorId,omitempty"`
	CreatedTime time.Time `gorm:"column:created_time" json:"createdTime"`
	UpdatedTime time.Time `gorm:"column:updated_time" json:"updatedTime"`
	IsDeleted   int       `gorm:"column:is_deleted" json:"isDeleted,omitempty"`
}

func (Role) TableName() string {
	return "t_db_role"
}

// 更新角色请求
type UpdateRoleRequest struct {
	ID          int64  `json:"id" binding:"required"`   // 角色ID
	Name        string `json:"name" binding:"required"` // 角色名称
	Code        string `json:"code" binding:"required"` // 角色编码
	Description string `json:"description"`             // 角色描述
	IsActive    int    `json:"isActive"`                // 状态
	Type        string `json:"type"`                    // 角色类型
	Scope       string `json:"scope"`                   // 角色范围
}

type CreateRoleRequest struct {
	Name        string `json:"name" binding:"required"` // 角色名称
	Code        string `json:"code" binding:"required"` // 角色编码
	Description string `json:"description"`             // 角色描述
	Scope       string `json:"scope"`                   // 角色范围
	Type        string `json:"type"`                    // 角色类型
}

type ListRoleRequest struct {
	Page     int    `json:"page" form:"page"`         // 页码
	PageSize int    `json:"pageSize" form:"pageSize"` // 每页条数
	Name     string `json:"name" form:"name"`         // 角色名称
	Code     string `json:"code" form:"code"`         // 角色编码
	Type     string `json:"type" form:"type"`         // 角色类型
	Scope    string `json:"scope" form:"scope"`       // 角色范围
}

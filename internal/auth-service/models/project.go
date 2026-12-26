package models

import "time"

// Project 独立于组织树的项目实体（t_db_project）
type Project struct {
	ID             int64      `gorm:"column:id" json:"id"`
	TenantId       int64      `gorm:"column:tenant_id" json:"tenantId"`
	OrganizationId int64      `gorm:"column:organization_id" json:"organizationId"`
	Name           string     `gorm:"column:name" json:"name"`
	Code           string     `gorm:"column:code" json:"code"`
	Description    string     `gorm:"column:description" json:"description,omitempty"`
	Status         string     `gorm:"column:status" json:"status"`
	IsPublic       int        `gorm:"column:is_public" json:"isPublic"`
	ManagerId      *int64     `gorm:"column:manager_id" json:"managerId,omitempty"`
	CreatorId      int64      `gorm:"column:creator_id" json:"creatorId"`
	StartDate      *time.Time `gorm:"column:start_date" json:"startDate,omitempty"`
	EndDate        *time.Time `gorm:"column:end_date" json:"endDate,omitempty"`
	CreatedTime    time.Time  `gorm:"column:created_time" json:"createdTime"`
	UpdatedTime    time.Time  `gorm:"column:updated_time" json:"updatedTime"`
	DeletedAt      *time.Time `gorm:"column:deleted_at" json:"-"`
}

func (Project) TableName() string { return "t_db_project" }

// CreateProjectRequest 新建项目
type CreateProjectRequest struct {
	TenantId       int64   `json:"TenantId"`
	OrganizationId int64   `json:"OrganizationId" binding:"required"`
	Name           string  `json:"Name" binding:"required"`
	Code           string  `json:"Code" binding:"required"`
	Description    string  `json:"Description"`
	Status         string  `json:"Status"`
	IsPublic       int     `json:"IsPublic"`
	ManagerId      int64   `json:"ManagerId"`
	CreatorId      int64   `json:"CreatorId"` // 缺省取当前登录用户
	StartDate      *string `json:"StartDate"`
	EndDate        *string `json:"EndDate"`
}

// UpdateProjectRequest 更新项目
type UpdateProjectRequest struct {
	ID             int64   `json:"Id" binding:"required"`
	OrganizationId int64   `json:"OrganizationId"`
	Name           string  `json:"Name"`
	Description    string  `json:"Description"`
	Status         string  `json:"Status"`
	IsPublic       *int    `json:"IsPublic"`
	ManagerId      int64   `json:"ManagerId"`
	StartDate      *string `json:"StartDate"`
	EndDate        *string `json:"EndDate"`
}

// ListProjectRequest 项目列表
type ListProjectRequest struct {
	Page           int    `json:"Page" form:"Page"`
	PageSize       int    `json:"PageSize" form:"PageSize"`
	Name           string `json:"Name" form:"Name"`
	Code           string `json:"Code" form:"Code"`
	Status         string `json:"Status" form:"Status"`
	OrganizationId int64  `json:"OrganizationId" form:"OrganizationId"`
	TenantId       int64  `json:"TenantId" form:"TenantId"`
}

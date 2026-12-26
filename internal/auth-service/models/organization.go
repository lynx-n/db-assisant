package models

import (
	"time"
)

type Organization struct {
	ID                 int64           `gorm:"column:id" json:"Id"`
	Uuid               string          `gorm:"column:uuid" json:"Uuid"`
	Name               string          `gorm:"column:name" json:"Name"`
	Code               string          `gorm:"column:code" json:"Code"`
	Description        string          `gorm:"column:description" json:"Description,omitempty"`
	OrgKind            string          `gorm:"column:org_kind" json:"OrgKind"` // group / company / department / team / business_unit
	ParentId           int64           `gorm:"column:parent_id" json:"ParentId,omitempty"`
	AncestorPath       string          `gorm:"column:ancestor_path" json:"AncestorPath"`
	Depth              int             `gorm:"column:depth" json:"Depth"`
	SortOrder          int             `gorm:"column:sort_order" json:"SortOrder"`
	ManagerId          int64           `gorm:"column:manager_id" json:"ManagerId,omitempty"`
	CreatorId          int64           `gorm:"column:creator_id" json:"CreatorId"`
	IsActive           int             `gorm:"column:is_active" json:"Status"`
	CreatedTime        time.Time       `gorm:"column:created_time" json:"CreatedTime"`
	UpdatedTime        time.Time       `gorm:"column:updated_time" json:"UpdatedTime"`
	IsDeleted          int             `gorm:"column:is_deleted" json:"IsDeleted"`
	ChildOrganizations []*Organization `gorm:"foreignKey:ParentId" json:"ChildOrganizations"`
}

func (Organization) TableName() string {
	return "t_db_organization"
}

type ListOrganizationRequest struct {
	ID       int    `json:"Id" form:"Id"`
	RootOnly bool   `json:"RootOnly" form:"RootOnly"` // 只返回顶级组织（depth = 0）
	OrgIds   []int  `json:"OrgIds" form:"OrgIds"`
	Name     string `json:"Name" form:"Name"`
	Code     string `json:"Code" form:"Code"`
	ParentId int    `json:"ParentId" form:"ParentId"`
	Page     int    `json:"Page" form:"Page"`
	PageSize int    `json:"PageSize" form:"PageSize"`
}

type CreateOrganizationRequest struct {
	Name        string `json:"Name" binding:"required"`      // 组织名称
	Code        string `json:"Code" binding:"required"`      // 组织编码（需唯一）
	OrgKind     string `json:"OrgKind"`                      // group / company / department / team / business_unit
	ParentId    int64  `json:"ParentId"`                     // 父组织ID，可选
	ManagerId   int64  `json:"ManagerId"`                    // 负责人ID，可选
	CreatorId   int64  `json:"CreatorId" binding:"required"` // 创建者ID
	IsActive    int    `json:"Status"`                       // 是否激活，默认true/1
	Description string `json:"Description"`                  // 组织描述
}

type UpdateOrganizationRequest struct {
	ID          int64  `json:"Id" binding:"required"` // 必填：组织ID
	Name        string `json:"Name,omitempty"`        // 可选：组织名称
	Code        string `json:"Code,omitempty"`        // 可选：组织编码（唯一）
	OrgKind     string `json:"OrgKind,omitempty"`     // 可选：group/company/department/team/business_unit
	ParentId    int64  `json:"ParentId,omitempty"`    // 可选：父组织ID
	SortOrder   int    `json:"SortOrder,omitempty"`   // 可选：排序号
	ManagerId   int64  `json:"ManagerId,omitempty"`   // 可选：负责人ID
	IsActive    int    `json:"Status,omitempty"`      // 可选：是否激活
	Description string `json:"Description,omitempty"` // 可选：描述
}

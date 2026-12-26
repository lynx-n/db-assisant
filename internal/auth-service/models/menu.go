package models

import "time"

type Menu struct {
	ID             int64     `gorm:"column:id" json:"Id"`
	Name           string    `gorm:"column:name" json:"Name"`
	Code           string    `gorm:"column:code" json:"Code"`
	Description    string    `gorm:"column:description" json:"Description,omitempty"`
	Type           string    `gorm:"column:type" json:"Type"`
	ParentId       int64     `gorm:"column:parent_id" json:"ParentId,omitempty"`
	AncestorPath   string    `gorm:"column:ancestor_path" json:"AncestorPath"`
	Path           string    `gorm:"column:path" json:"Path,omitempty"`
	Component      string    `gorm:"column:component" json:"Component,omitempty"`
	Icon           string    `gorm:"column:icon" json:"Icon,omitempty"`
	SortOrder      int       `gorm:"column:sort_order" json:"SortOrder"`
	IsVisible      int       `gorm:"column:is_visible" json:"IsVisible"`
	IsCache        int       `gorm:"column:is_cache" json:"IsCache"`
	IsAffix        int       `gorm:"column:is_affix" json:"IsAffix"`
	IsLink         int       `gorm:"column:is_link" json:"IsLink"`
	LinkUrl        string    `gorm:"column:link_url" json:"LinkUrl,omitempty"`
	Redirect       string    `gorm:"column:redirect" json:"Redirect,omitempty"`
	PermissionCode string    `gorm:"column:permission_code" json:"PermissionCode,omitempty"`
	Status         string    `gorm:"column:status" json:"Status"`
	CreatorId      int64     `gorm:"column:creator_id" json:"CreatorId"`
	CreatedTime    time.Time `gorm:"column:created_time" json:"CreatedTime"`
	UpdatedTime    time.Time `gorm:"column:updated_time" json:"UpdatedTime"`
	IsDeleted      int       `gorm:"column:is_deleted" json:"IsDeleted,omitempty"`
	ChildMenus     []*Menu   `gorm:"-" json:"ChildMenus,omitempty"`
}

func (Menu) TableName() string {
	return "t_db_menu"
}

type ListMenuRequest struct {
	ID       int64  `json:"Id"`
	ParentId int64  `json:"ParentId"`
	Name     string `json:"Name"`
	Page     int    `json:"Page"`
	PageSize int    `json:"PageSize"`
}

type CreateMenuRequest struct {
	Name           string    `gorm:"column:name" json:"Name"`
	Code           string    `gorm:"column:code" json:"Code"`
	Description    string    `gorm:"column:description" json:"Description,omitempty"`
	Type           string    `gorm:"column:type" json:"Type"`
	ParentId       int64     `gorm:"column:parent_id" json:"ParentId,omitempty"`
	AncestorPath   string    `gorm:"column:ancestor_path" json:"AncestorPath"`
	Path           string    `gorm:"column:path" json:"Path,omitempty"`
	Component      string    `gorm:"column:component" json:"Component,omitempty"`
	Icon           string    `gorm:"column:icon" json:"Icon,omitempty"`
	SortOrder      int       `gorm:"column:sort_order" json:"SortOrder"`
	IsVisible      int       `gorm:"column:is_visible" json:"IsVisible"`
	IsCache        int       `gorm:"column:is_cache" json:"IsCache"`
	IsAffix        int       `gorm:"column:is_affix" json:"IsAffix"`
	IsLink         int       `gorm:"column:is_link" json:"IsLink"`
	LinkUrl        string    `gorm:"column:link_url" json:"LinkUrl,omitempty"`
	Redirect       string    `gorm:"column:redirect" json:"Redirect,omitempty"`
	PermissionCode string    `gorm:"column:permission_code" json:"PermissionCode,omitempty"`
	Status         string    `gorm:"column:status" json:"Status"`
	CreatorId      int64     `gorm:"column:creator_id" json:"CreatorId"`
	CreatedAt      time.Time `gorm:"column:created_at" json:"CreatedAt"`
	UpdatedAt      time.Time `gorm:"column:updated_at" json:"UpdatedAt"`
	IsDeleted      int       `gorm:"column:is_deleted" json:"IsDeleted,omitempty"`
}

type UpdateMenuRequest struct {
	ID             int64     `gorm:"column:id" json:"Id"`
	Name           string    `gorm:"column:name" json:"Name"`
	Code           string    `gorm:"column:code" json:"Code"`
	Description    string    `gorm:"column:description" json:"Description,omitempty"`
	Type           string    `gorm:"column:type" json:"Type"`
	ParentId       int64     `gorm:"column:parent_id" json:"ParentId,omitempty"`
	AncestorPath   string    `gorm:"column:ancestor_path" json:"AncestorPath"`
	Path           string    `gorm:"column:path" json:"Path,omitempty"`
	Component      string    `gorm:"column:component" json:"Component,omitempty"`
	Icon           string    `gorm:"column:icon" json:"Icon,omitempty"`
	SortOrder      int       `gorm:"column:sort_order" json:"SortOrder"`
	IsVisible      int       `gorm:"column:is_visible" json:"IsVisible"`
	IsCache        int       `gorm:"column:is_cache" json:"IsCache"`
	IsAffix        int       `gorm:"column:is_affix" json:"IsAffix"`
	IsLink         int       `gorm:"column:is_link" json:"IsLink"`
	LinkUrl        string    `gorm:"column:link_url" json:"LinkUrl,omitempty"`
	Redirect       string    `gorm:"column:redirect" json:"Redirect,omitempty"`
	PermissionCode string    `gorm:"column:permission_code" json:"PermissionCode,omitempty"`
	Status         string    `gorm:"column:status" json:"Status"`
	CreatorId      int64     `gorm:"column:creator_id" json:"CreatorId"`
	CreatedAt      time.Time `gorm:"column:created_at" json:"CreatedAt"`
	UpdatedAt      time.Time `gorm:"column:updated_at" json:"UpdatedAt"`
	IsDeleted      int       `gorm:"column:is_deleted" json:"IsDeleted,omitempty"`
}

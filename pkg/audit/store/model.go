package store

import "time"

// AuditRule 是审核规则表的 GORM 映射。
// 规则元数据只以数据库为准，不再在 Go 代码中维护规则清单。
type AuditRule struct {
	RuleID       string    `gorm:"column:rule_id;primaryKey"`
	DBType       string    `gorm:"column:db_type;primaryKey"`
	HandlerKey   string    `gorm:"column:handler_key"`
	Name         string    `gorm:"column:name"`
	Category     string    `gorm:"column:category"`
	Description  string    `gorm:"column:description"`
	Impact       string    `gorm:"column:impact"`
	Message      string    `gorm:"column:message"`
	Level        string    `gorm:"column:level"`
	Params       string    `gorm:"column:params"`
	AllowOffline bool      `gorm:"column:allow_offline"`
	Enabled      bool      `gorm:"column:enabled"`
	Version      uint32    `gorm:"column:version"`
	CreatedAt    time.Time `gorm:"column:created_at"`
	UpdatedAt    time.Time `gorm:"column:updated_at"`
}

package model

import (
	"time"
)

// Account 账户结构体，与之前的表结构对应
type Account struct {
	ID               string    `gorm:"column:id" json:"id"`
	Username         string    `gorm:"column:username" json:"username"`
	Password         string    `gorm:"column:password" json:"-"`
	Host             string    `gorm:"column:host" json:"host"`
	SchemaName       string    `gorm:"column:schema_name" json:"schemaName"`
	AccountType      string    `gorm:"column:account_type" json:"accountType"`
	AccountCategory  string    `gorm:"column:account_category" json:"accountCategory"`
	EncryptionPlugin string    `gorm:"column:encryption_plugin" json:"encryptionPlugin"`
	CreatedAt        time.Time `gorm:"column:created_at" json:"createdAt"`
	UpdatedAt        time.Time `gorm:"column:updated_at" json:"updatedAt"`
	Lifecycle        string    `gorm:"column:lifecycle" json:"lifecycle"`
	InstanceID       string    `gorm:"column:instance_id" json:"instanceId"`

	PasswordUpdatedAt      *time.Time `gorm:"column:password_updated_at" json:"passwordUpdatedAt,omitempty"`
	PasswordRotationMonths int        `gorm:"column:password_rotation_months" json:"passwordRotationMonths"`
	PasswordNextRotationAt *time.Time `gorm:"column:password_next_rotation_at" json:"passwordNextRotationAt,omitempty"`
	RotationLockUntil      *time.Time `gorm:"column:rotation_lock_until" json:"-"`
	RotationError          string     `gorm:"column:rotation_error" json:"rotationError,omitempty"`
}

type AccountPrivilege struct {
	GlobalPrivileges []string `json:"globalPrivileges"`
	SchemaPrivileges []string `json:"schemaPrivileges"`
}

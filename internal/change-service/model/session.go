package model

import (
	"time"
)

// Session 表示数据库会话
type Session struct {
	ID              uint64     `gorm:"column:id;primaryKey" json:"id"`
	InstanceID      string     `gorm:"column:instance_id;type:varchar(100);not null" json:"instanceId"`  // 数据库实例ID
	ProcessId       int64      `gorm:"column:process_id;type:bigint;not null" json:"processId"`          // 进程ID
	User            string     `gorm:"column:user;type:varchar(100)" json:"user"`                        // 用户名
	Host            string     `gorm:"column:host;type:varchar(100)" json:"host"`                        // 主机名
	Database        string     `gorm:"column:database;type:varchar(100)" json:"database"`                // 数据库名
	Command         string     `gorm:"column:command;type:varchar(100)" json:"command"`                  // 命令
	Time            int64      `gorm:"column:time;type:bigint" json:"time"`                              // 运行时间(秒)
	State           string     `gorm:"column:state;type:varchar(100)" json:"state"`                      // 状态
	Info            string     `gorm:"column:info;type:text" json:"info"`                                // 执行的SQL
	KilledBy        string     `gorm:"column:killed_by;type:varchar(100)" json:"killedBy,omitempty"`     // 终止会话的用户
	KilledAt        *time.Time `gorm:"column:killed_at" json:"killedAt,omitempty"`                       // 终止时间
	KillReason      string     `gorm:"column:kill_reason;type:varchar(255)" json:"killReason,omitempty"` // 终止原因
	RecordCreatedAt time.Time  `gorm:"column:record_created_at;autoCreateTime" json:"recordCreatedAt"`   // 记录创建时间
}

// TableName 指定Session模型的表名
func (Session) TableName() string {
	return "db_sessions"
}

// SessionQueryParams 查询数据库会话的参数
type SessionQueryParams struct {
	InstanceID string `json:"instanceId" form:"instanceId" binding:"required"` // 数据库实例ID
	User       string `json:"user" form:"user"`                                // 用户名
	Database   string `json:"database" form:"database"`                        // 数据库名
	MinTime    int64  `json:"minTime" form:"minTime"`                          // 最小运行时间(秒)
	State      string `json:"state" form:"state"`                              // 状态
}

// KillSessionRequest 终止会话请求
type KillSessionRequest struct {
	ProcessId  int64  `json:"processId" binding:"required"`  // 进程ID
	KillReason string `json:"killReason" binding:"required"` // 终止原因
}

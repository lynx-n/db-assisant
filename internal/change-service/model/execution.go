package model

import "time"

// AuditExecutionTask 记录一次 SQL 变更任务的执行过程。
// 一个审核任务可以有多条执行记录，但同一时间只允许一条处于执行中；
// session_id 是数据库真实连接 ID，可用于从服务端终止该执行会话。
type AuditExecutionTask struct {
	ID                  int64           `gorm:"column:id;primaryKey" json:"id,string"`
	AuditTaskId         int64           `gorm:"column:audit_task_id;not null" json:"auditTaskId,string"`
	InstanceID          string          `gorm:"column:instance_id" json:"instanceId"`
	SchemaName          string          `gorm:"column:schema_name" json:"schemaName"`
	DBType              string          `gorm:"column:db_type" json:"dbType"`
	Status              ExecutionStatus `gorm:"column:status" json:"status"`
	SessionId           string          `gorm:"column:session_id" json:"sessionId"`
	CancelRequested     bool            `gorm:"column:cancel_requested" json:"cancelRequested"`
	CancelRequestedBy   string          `gorm:"column:cancel_requested_by" json:"cancelRequestedBy,omitempty"`
	CancelRequestedAt   *time.Time      `gorm:"column:cancel_requested_at" json:"cancelRequestedAt,omitempty"`
	TotalStatements     int             `gorm:"column:total_statements" json:"totalStatements"`
	ExecutedStatements  int             `gorm:"column:executed_statements" json:"executedStatements"`
	SuccessStatements   int             `gorm:"column:success_statements" json:"successStatements"`
	FailedStatements    int             `gorm:"column:failed_statements" json:"failedStatements"`
	CancelledStatements int             `gorm:"column:cancelled_statements" json:"cancelledStatements"`
	ExecutedBy          string          `gorm:"column:executed_by" json:"executedBy"`
	StartedAt           *time.Time      `gorm:"column:started_at" json:"startedAt,omitempty"`
	FinishedAt          *time.Time      `gorm:"column:finished_at" json:"finishedAt,omitempty"`
	ErrorMessage        string          `gorm:"column:error_message;type:text" json:"errorMessage,omitempty"`
	CreatedTime         time.Time       `gorm:"column:created_time;autoCreateTime" json:"createdTime"`
	UpdatedTime         time.Time       `gorm:"column:updated_time;autoUpdateTime" json:"updatedTime"`
}

// AuditExecuteRequest 启动一次 SQL 变更执行。
type AuditExecuteRequest struct {
	AuditTaskId int64 `json:"auditTaskId,string" binding:"required"`
}

// AuditExecutionKillRequest 终止一次正在执行的数据库会话。
type AuditExecutionKillRequest struct {
	ExecutionTaskId int64 `json:"executionTaskId,string" binding:"required"`
}

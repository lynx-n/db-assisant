package model

import "time"

const (
	OperationStatusPending   = "PENDING"
	OperationStatusRunning   = "RUNNING"
	OperationStatusSucceeded = "SUCCEEDED"
	OperationStatusFailed    = "FAILED"
)

type InstanceOperation struct {
	ID             int64                   `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	OperationID    string                  `gorm:"column:operation_id" json:"operationId"`
	InstanceID     string                  `gorm:"column:instance_id" json:"instanceId"`
	ProjectID      int64                   `gorm:"column:project_id" json:"projectId"`
	OperationType  string                  `gorm:"column:operation_type" json:"operationType"`
	Status         string                  `gorm:"column:status" json:"status"`
	ParamsJSON     string                  `gorm:"column:params_json" json:"paramsJson,omitempty"`
	AsyncRequestID string                  `gorm:"column:async_request_id" json:"asyncRequestId,omitempty"`
	BackupID       int64                   `gorm:"column:backup_id" json:"backupId,omitempty"`
	Message        string                  `gorm:"column:message" json:"message,omitempty"`
	Error          string                  `gorm:"column:error" json:"error,omitempty"`
	Operator       string                  `gorm:"column:operator" json:"operator"`
	CreatedAt      time.Time               `gorm:"column:created_at" json:"createdAt"`
	StartedAt      *time.Time              `gorm:"column:started_at" json:"startedAt,omitempty"`
	FinishedAt     *time.Time              `gorm:"column:finished_at" json:"finishedAt,omitempty"`
	Steps          []InstanceOperationStep `gorm:"-" json:"steps,omitempty"`
}

func (InstanceOperation) TableName() string { return "t_db_instance_operation" }

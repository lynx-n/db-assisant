package model

import "time"

// InstanceOperationStep 记录一次运维操作的步骤流水。
// 任务头仍复用 t_db_instance_operation，步骤单独存表。
type InstanceOperationStep struct {
	ID           int64      `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	OperationID  string     `gorm:"column:operation_id" json:"operationId"`
	Seq          int        `gorm:"column:seq" json:"seq"`
	StepName     string     `gorm:"column:step_name" json:"name"`
	Title        string     `gorm:"column:title" json:"title"`
	Status       string     `gorm:"column:status" json:"status"`
	OutputJSON   string     `gorm:"column:output_json" json:"-"`
	ErrorMessage string     `gorm:"column:error_message" json:"error,omitempty"`
	StartedAt    *time.Time `gorm:"column:started_at" json:"startedAt,omitempty"`
	FinishedAt   *time.Time `gorm:"column:finished_at" json:"finishedAt,omitempty"`
}

func (InstanceOperationStep) TableName() string { return "t_db_instance_operation_step" }

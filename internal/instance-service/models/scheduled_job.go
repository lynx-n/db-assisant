package model

import (
	"encoding/json"
	"time"
)

const (
	ScheduledJobStatusPending   = "PENDING"
	ScheduledJobStatusRunning   = "RUNNING"
	ScheduledJobStatusSucceeded = "SUCCEEDED"
	ScheduledJobStatusFailed    = "FAILED"
	ScheduledJobStatusSkipped   = "SKIPPED"

	ScheduledRunTriggerCron   = "cron"
	ScheduledRunTriggerManual = "manual"

	ScheduledConcurrencySkip   = "skip"
	ScheduledConcurrencyQueue  = "queue"
	ScheduledConcurrencyCancel = "cancel"
)

type ScheduledJob struct {
	ID                int64      `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	Name              string     `gorm:"column:name" json:"name"`
	HandlerKey        string     `gorm:"column:handler_key" json:"handlerKey"`
	CronExpr          string     `gorm:"column:cron_expr" json:"cronExpr"`
	Timezone          string     `gorm:"column:timezone" json:"timezone"`
	PayloadJSON       string     `gorm:"column:payload_json" json:"-"`
	Enabled           bool       `gorm:"column:enabled" json:"enabled"`
	TimeoutSeconds    int        `gorm:"column:timeout_seconds" json:"timeoutSeconds"`
	MaxRetries        int        `gorm:"column:max_retries" json:"maxRetries"`
	ConcurrencyPolicy string     `gorm:"column:concurrency_policy" json:"concurrencyPolicy"`
	NextRunAt         *time.Time `gorm:"column:next_run_at" json:"nextRunAt,omitempty"`
	LastRunAt         *time.Time `gorm:"column:last_run_at" json:"lastRunAt,omitempty"`
	LastStatus        string     `gorm:"column:last_status" json:"lastStatus"`
	LastError         string     `gorm:"column:last_error" json:"lastError,omitempty"`
	CreatedBy         string     `gorm:"column:created_by" json:"createdBy"`
	CreatedAt         time.Time  `gorm:"column:created_at" json:"createdAt"`
	UpdatedAt         time.Time  `gorm:"column:updated_at" json:"updatedAt"`
}

func (ScheduledJob) TableName() string { return "t_db_scheduled_job" }

func (j *ScheduledJob) Payload() json.RawMessage {
	if j.PayloadJSON == "" {
		return json.RawMessage(`{}`)
	}
	return json.RawMessage(j.PayloadJSON)
}

type ScheduledJobRun struct {
	ID          int64      `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	JobID       int64      `gorm:"column:job_id" json:"jobId"`
	TriggerType string     `gorm:"column:trigger_type" json:"triggerType"`
	Status      string     `gorm:"column:status" json:"status"`
	StartedAt   time.Time  `gorm:"column:started_at" json:"startedAt"`
	FinishedAt  *time.Time `gorm:"column:finished_at" json:"finishedAt,omitempty"`
	DurationMS  int64      `gorm:"column:duration_ms" json:"durationMs"`
	Output      string     `gorm:"column:output" json:"output,omitempty"`
	Error       string     `gorm:"column:error" json:"error,omitempty"`
	TraceID     string     `gorm:"column:trace_id" json:"traceId,omitempty"`
}

func (ScheduledJobRun) TableName() string { return "t_db_scheduled_job_run" }

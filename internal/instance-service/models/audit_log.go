package model

import "time"

const (
	AuditPlaneTenant = "tenant"
	AuditPlaneAdmin  = "admin"

	AuditResultSuccess = "success"
	AuditResultFailed  = "failed"
)

type AuditLog struct {
	ID           int64     `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	Plane        string    `gorm:"column:plane" json:"plane"`
	TenantID     int64     `gorm:"column:tenant_id" json:"tenantId"`
	ProjectID    int64     `gorm:"column:project_id" json:"projectId"`
	ActorID      int64     `gorm:"column:actor_id" json:"actorId"`
	ActorName    string    `gorm:"column:actor_name" json:"actorName"`
	Action       string    `gorm:"column:action" json:"action"`
	ResourceType string    `gorm:"column:resource_type" json:"resourceType"`
	ResourceID   string    `gorm:"column:resource_id" json:"resourceId"`
	Method       string    `gorm:"column:method" json:"method"`
	Path         string    `gorm:"column:path" json:"path"`
	Result       string    `gorm:"column:result" json:"result"`
	StatusCode   int       `gorm:"column:status_code" json:"statusCode"`
	DurationMS   int64     `gorm:"column:duration_ms" json:"durationMs"`
	IP           string    `gorm:"column:ip" json:"ip"`
	UserAgent    string    `gorm:"column:user_agent" json:"userAgent"`
	RequestID    string    `gorm:"column:request_id" json:"requestId"`
	TraceID      string    `gorm:"column:trace_id" json:"traceId"`
	DetailJSON   string    `gorm:"column:detail_json" json:"detailJson"`
	CreatedAt    time.Time `gorm:"column:created_at" json:"createdAt"`
}

func (AuditLog) TableName() string { return "t_db_audit_log" }

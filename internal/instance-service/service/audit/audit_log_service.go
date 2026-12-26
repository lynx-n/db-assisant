package audit

import (
	"context"
	"time"

	model "DBAssistant/internal/instance-service/models"
	"DBAssistant/internal/instance-service/repository"
)

type AuditScope struct {
	IsPlatformAdmin bool
	ProjectIDs      []int64
}

type AuditLogQuery struct {
	Plane    string
	Actor    string
	Action   string
	Result   string
	Keyword  string
	From     *time.Time
	To       *time.Time
	Page     int
	PageSize int
}

type AuditLogService interface {
	RecordLog(ctx context.Context, log *model.AuditLog) error
	ListLogs(ctx context.Context, query AuditLogQuery, scope AuditScope) ([]model.AuditLog, int, error)
}

type auditLogService struct {
	repository repository.AuditLogRepository
}

func NewAuditLogService() AuditLogService {
	return &auditLogService{repository: repository.NewAuditLogRepository()}
}

func (s *auditLogService) RecordLog(ctx context.Context, log *model.AuditLog) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if log.CreatedAt.IsZero() {
		log.CreatedAt = time.Now()
	}
	log.DetailJSON = truncateText(log.DetailJSON, 4000)
	return s.repository.Create(log)
}

func (s *auditLogService) ListLogs(_ context.Context, query AuditLogQuery, scope AuditScope) ([]model.AuditLog, int, error) {
	filter := repository.AuditLogFilter{
		Plane:    query.Plane,
		Actor:    query.Actor,
		Action:   query.Action,
		Result:   query.Result,
		Keyword:  query.Keyword,
		From:     query.From,
		To:       query.To,
		Page:     query.Page,
		PageSize: query.PageSize,
	}
	if scope.IsPlatformAdmin {
		return s.repository.List(filter)
	}
	// 租户面强制 plane=tenant，并只允许查看自己作用域内的项目。
	filter.Plane = model.AuditPlaneTenant
	filter.ProjectIDs = scope.ProjectIDs
	if len(filter.ProjectIDs) == 0 {
		return []model.AuditLog{}, 0, nil
	}
	return s.repository.List(filter)
}

func truncateText(value string, max int) string {
	if len(value) <= max {
		return value
	}
	return value[:max]
}

package repository

import (
	"time"

	model "DBAssistant/internal/instance-service/models"
	"DBAssistant/pkg/middlerware/db"

	"gorm.io/gorm"
)

type AuditLogFilter struct {
	Plane      string
	ProjectIDs []int64
	Actor      string
	Action     string
	Result     string
	Keyword    string
	From       *time.Time
	To         *time.Time
	Page       int
	PageSize   int
}

type AuditLogRepository interface {
	Create(log *model.AuditLog) error
	List(filter AuditLogFilter) ([]model.AuditLog, int, error)
}

type auditLogRepositoryImpl struct {
	db *gorm.DB
}

func NewAuditLogRepository() AuditLogRepository {
	return &auditLogRepositoryImpl{db: db.DB}
}

func (r *auditLogRepositoryImpl) Create(log *model.AuditLog) error {
	return r.db.Create(log).Error
}

func (r *auditLogRepositoryImpl) List(filter AuditLogFilter) ([]model.AuditLog, int, error) {
	if filter.Page <= 0 {
		filter.Page = 1
	}
	if filter.PageSize <= 0 || filter.PageSize > 200 {
		filter.PageSize = 20
	}
	query := r.db.Model(&model.AuditLog{})
	if filter.Plane != "" {
		query = query.Where("plane = ?", filter.Plane)
	}
	if len(filter.ProjectIDs) > 0 {
		query = query.Where("project_id IN ?", filter.ProjectIDs)
	}
	if filter.Actor != "" {
		query = query.Where("actor_name LIKE ?", "%"+filter.Actor+"%")
	}
	if filter.Action != "" {
		query = query.Where("action LIKE ?", "%"+filter.Action+"%")
	}
	if filter.Result != "" {
		query = query.Where("result = ?", filter.Result)
	}
	if filter.Keyword != "" {
		like := "%" + filter.Keyword + "%"
		query = query.Where("(path LIKE ? OR resource_id LIKE ? OR request_id LIKE ? OR trace_id LIKE ?)", like, like, like, like)
	}
	if filter.From != nil {
		query = query.Where("created_at >= ?", *filter.From)
	}
	if filter.To != nil {
		query = query.Where("created_at <= ?", *filter.To)
	}
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var logs []model.AuditLog
	if err := query.Order("id desc").Offset((filter.Page - 1) * filter.PageSize).Limit(filter.PageSize).Find(&logs).Error; err != nil {
		return nil, 0, err
	}
	return logs, int(total), nil
}

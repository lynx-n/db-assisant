package repository

import (
	"DBAssistant/internal/auth-service/models"
	"DBAssistant/pkg/middlerware/db"
	"fmt"

	"gorm.io/gorm"
)

type ProjectRepository interface {
	Create(p *models.Project) error
	Update(p *models.Project) error
	Delete(id int64) error
	GetById(id int64) (*models.Project, error)
	List(req *models.ListProjectRequest) ([]models.Project, int64, error)
}

type projectRepositoryImpl struct {
	db *gorm.DB
}

func NewProjectRepository() ProjectRepository {
	return &projectRepositoryImpl{db: db.DB}
}

func (r *projectRepositoryImpl) Create(p *models.Project) error {
	if err := r.db.Create(p).Error; err != nil {
		return fmt.Errorf("create project failed: %w", err)
	}
	return nil
}

func (r *projectRepositoryImpl) Update(p *models.Project) error {
	if err := r.db.Model(&models.Project{}).Where("id = ?", p.ID).Updates(p).Error; err != nil {
		return fmt.Errorf("update project failed: %w", err)
	}
	return nil
}

// Delete 软删除，避免破坏已产生的资源归属
func (r *projectRepositoryImpl) Delete(id int64) error {
	if err := r.db.Model(&models.Project{}).Where("id = ?", id).
		Update("deleted_at", gorm.Expr("NOW()")).Error; err != nil {
		return fmt.Errorf("delete project failed: %w", err)
	}
	return nil
}

func (r *projectRepositoryImpl) GetById(id int64) (*models.Project, error) {
	var p models.Project
	res := r.db.Where("id = ? AND deleted_at IS NULL", id).First(&p)
	if res.Error != nil {
		if res.Error == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, fmt.Errorf("get project failed: %w", res.Error)
	}
	return &p, nil
}

func (r *projectRepositoryImpl) List(req *models.ListProjectRequest) ([]models.Project, int64, error) {
	var items []models.Project
	var total int64
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.PageSize <= 0 {
		req.PageSize = 10
	}
	query := r.db.Model(&models.Project{}).Where("deleted_at IS NULL")

	if req.Name != "" {
		query = query.Where("name LIKE ?", "%"+req.Name+"%")
	}
	if req.Code != "" {
		query = query.Where("code = ?", req.Code)
	}
	if req.Status != "" {
		query = query.Where("status = ?", req.Status)
	}
	if req.OrganizationId != 0 {
		query = query.Where("organization_id = ?", req.OrganizationId)
	}
	if req.TenantId != 0 {
		query = query.Where("tenant_id = ?", req.TenantId)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("count project failed: %w", err)
	}

	page := req.Page
	if page <= 0 {
		page = 1
	}
	pageSize := req.PageSize
	if pageSize <= 0 || pageSize > 200 {
		pageSize = 10
	}

	if err := query.Order("created_time DESC").
		Offset((page - 1) * pageSize).Limit(pageSize).
		Find(&items).Error; err != nil {
		return nil, 0, fmt.Errorf("list project failed: %w", err)
	}
	return items, total, nil
}

package service

import (
	"DBAssistant/internal/auth-service/models"
	"DBAssistant/internal/auth-service/repository"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// tenantIDOf 从物化路径 /租户id/... 中取根租户 id
func tenantIdOf(org *models.Organization) int64 {
	segs := strings.Split(strings.Trim(org.AncestorPath, "/"), "/")
	if len(segs) == 0 {
		return 0
	}
	id, err := strconv.ParseInt(segs[0], 10, 64)
	if err != nil {
		return 0
	}
	return id
}

type ProjectService interface {
	Create(req *models.CreateProjectRequest) (*models.Project, error)
	Update(req *models.UpdateProjectRequest) error
	Delete(id int64) error
	List(req *models.ListProjectRequest) ([]models.Project, int64, error)
}

type projectServiceImpl struct {
	projectRepo repository.ProjectRepository
	orgRepo     repository.OrganizationRepository
}

func NewProjectService() ProjectService {
	return &projectServiceImpl{
		projectRepo: repository.NewProjectRepository(),
		orgRepo:     repository.NewOrganizationRepository(),
	}
}

func parseDate(v *string) (*time.Time, error) {
	if v == nil || *v == "" {
		return nil, nil
	}
	t, err := time.Parse("2006-01-02", *v)
	if err != nil {
		return nil, errors.New("日期格式应为 YYYY-MM-DD")
	}
	return &t, nil
}

func (s *projectServiceImpl) Create(req *models.CreateProjectRequest) (*models.Project, error) {
	org, err := s.orgRepo.GetOrganizationById(req.OrganizationId)
	if err != nil {
		return nil, err
	}
	if org == nil {
		return nil, errors.New("归属组织不存在")
	}

	tenantId := req.TenantId
	if tenantId == 0 {
		tenantId = tenantIdOf(org)
	}
	if tenantId == 0 {
		// 兜底：取根租户
		roots, _, err := s.orgRepo.ListOrganization(models.ListOrganizationRequest{
			RootOnly: true, Page: 1, PageSize: 1,
		})
		if err != nil {
			return nil, err
		}
		if len(roots) > 0 {
			tenantId = roots[0].ID
		}
	}

	start, err := parseDate(req.StartDate)
	if err != nil {
		return nil, err
	}
	end, err := parseDate(req.EndDate)
	if err != nil {
		return nil, err
	}

	status := req.Status
	if status == "" {
		status = "active"
	}

	project := &models.Project{
		TenantId:       tenantId,
		OrganizationId: req.OrganizationId,
		Name:           req.Name,
		Code:           req.Code,
		Description:    req.Description,
		Status:         status,
		IsPublic:       req.IsPublic,
		CreatorId:      req.CreatorId,
		StartDate:      start,
		EndDate:        end,
		CreatedTime:    time.Now(),
		UpdatedTime:    time.Now(),
	}
	if req.ManagerId != 0 {
		project.ManagerId = &req.ManagerId
	}

	if err := s.projectRepo.Create(project); err != nil {
		return nil, fmt.Errorf("创建项目失败（编码可能重复）: %w", err)
	}
	return project, nil
}

func (s *projectServiceImpl) Update(req *models.UpdateProjectRequest) error {
	existing, err := s.projectRepo.GetById(req.ID)
	if err != nil {
		return err
	}
	if existing == nil {
		return errors.New("项目不存在")
	}

	start, err := parseDate(req.StartDate)
	if err != nil {
		return err
	}
	end, err := parseDate(req.EndDate)
	if err != nil {
		return err
	}

	patch := &models.Project{ID: req.ID, UpdatedTime: time.Now()}
	if req.Name != "" {
		patch.Name = req.Name
	}
	if req.OrganizationId != 0 {
		patch.OrganizationId = req.OrganizationId
	}
	if req.Description != "" {
		patch.Description = req.Description
	}
	if req.Status != "" {
		patch.Status = req.Status
	}
	if req.IsPublic != nil {
		patch.IsPublic = *req.IsPublic
	}
	if req.ManagerId != 0 {
		patch.ManagerId = &req.ManagerId
	}
	if start != nil {
		patch.StartDate = start
	}
	if end != nil {
		patch.EndDate = end
	}
	return s.projectRepo.Update(patch)
}

func (s *projectServiceImpl) Delete(id int64) error {
	existing, err := s.projectRepo.GetById(id)
	if err != nil {
		return err
	}
	if existing == nil {
		return errors.New("项目不存在")
	}
	return s.projectRepo.Delete(id)
}

func (s *projectServiceImpl) List(req *models.ListProjectRequest) ([]models.Project, int64, error) {
	return s.projectRepo.List(req)
}

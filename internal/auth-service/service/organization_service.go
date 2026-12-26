package service

import (
	"DBAssistant/internal/auth-service/models"
	"DBAssistant/internal/auth-service/repository"
	"DBAssistant/pkg/constant"
	"DBAssistant/pkg/utils"
	"fmt"
	"log"
	"time"
)

type OrganizationService interface {
	CreateOrganization(req *models.CreateOrganizationRequest) (*models.Organization, error)
	UpdatePOrganization(req *models.UpdateOrganizationRequest) error
	DeleteOrganization(id int64) error
	GetOrganizationById(id int64) (*models.Organization, error)
	ListOrganization(req models.ListOrganizationRequest) ([]models.Organization, int64, error)
}

type organizationServiceImpl struct {
	organizationRepo repository.OrganizationRepository
}

func (o organizationServiceImpl) CreateOrganization(req *models.CreateOrganizationRequest) (*models.Organization, error) {
	log.Printf("CreateOrganization: %v\n", req)
	isActive := req.IsActive
	if isActive == 0 {
		isActive = 1
	}
	organization := &models.Organization{
		ID:          utils.MustGetUID(),
		Name:        req.Name,
		Code:        req.Code,
		OrgKind:     req.OrgKind,
		Description: req.Description,
		ParentId:    req.ParentId,
		ManagerId:   req.ManagerId,
		CreatorId:   req.CreatorId,
		CreatedTime: time.Now(),
		UpdatedTime: time.Now(),
		IsActive:    isActive,
		IsDeleted:   1,
	}
	organization.AncestorPath = "/" + fmt.Sprintf("%d", organization.ID)
	// 如果父节点不会空，则需要验证是否存在父节点，并且需要维护路径
	if req.ParentId != 0 {
		parentOrg, err := o.organizationRepo.GetOrganizationById(req.ParentId)
		if err != nil {
			return nil, err
		}
		if parentOrg == nil {
			return nil, constant.AUTH_ERROR_ORG_NOT_FOUND
		}
		organization.AncestorPath = parentOrg.AncestorPath + "/" + fmt.Sprintf("%d", organization.ID)
		organization.Depth = parentOrg.Depth + 1
	}
	if organization.OrgKind == "" {
		organization.OrgKind = "department"
	}
	err := o.organizationRepo.CreateOrganization(organization)
	if err != nil {
		return nil, err
	}
	return organization, nil
}

func (o organizationServiceImpl) UpdatePOrganization(req *models.UpdateOrganizationRequest) error {
	log.Printf("UpdateOrganization: %v\n", req)
	org, err := o.organizationRepo.GetOrganizationById(req.ID)
	if err != nil {
		return err
	}
	if org == nil {
		return constant.AUTH_ERROR_ORG_NOT_FOUND
	}

	// 局部更新：未提交的字段沿用原值；ParentID 为 0 视为"不移动"
	if req.ParentId == 0 {
		req.ParentId = org.ParentId
	}
	if req.Name == "" {
		req.Name = org.Name
	}
	if req.Code == "" {
		req.Code = org.Code
	}
	if req.OrgKind == "" {
		req.OrgKind = org.OrgKind
	}
	if org.ParentId != req.ParentId {
		return constant.AUTH_ERROR_ORG_NOT_SUPPORT_MOVE
	}

	organization := models.Organization{
		ID:          req.ID,
		Name:        req.Name,
		Code:        req.Code,
		OrgKind:     req.OrgKind,
		ParentId:    req.ParentId,
		Description: req.Description,
		UpdatedTime: time.Now(),
	}
	return o.organizationRepo.UpdateOrganization(organization)
}

func (o organizationServiceImpl) DeleteOrganization(id int64) error {
	log.Printf("DeleteOrganization: %d\n", id)
	return o.organizationRepo.DeleteOrganization(id)
}

func (o organizationServiceImpl) GetOrganizationById(id int64) (*models.Organization, error) {
	log.Printf("GetOrganizationById: %d\n", id)
	return o.organizationRepo.GetOrganizationById(id)
}

func (o organizationServiceImpl) ListOrganization(req models.ListOrganizationRequest) ([]models.Organization, int64, error) {
	log.Printf("ListOrganization: %v\n", req)
	return o.organizationRepo.ListOrganization(req)
}

func NewOrganizationService() OrganizationService {
	return &organizationServiceImpl{
		organizationRepo: repository.NewOrganizationRepository(),
	}
}

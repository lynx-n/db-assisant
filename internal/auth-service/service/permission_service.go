package service

import (
	"DBAssistant/internal/auth-service/models"
	"DBAssistant/internal/auth-service/repository"
	"DBAssistant/pkg/constant"
	"DBAssistant/pkg/utils"
	"time"
)

// PermissionService 权限服务接口
type PermissionService interface {
	CreatePermission(req *models.CreatePermissionRequest) (*models.Permission, error)
	UpdatePermission(req *models.UpdatePermissionRequest) error
	DeletePermission(id int64) error
	GetPermissionById(id int64) (*models.Permission, error)
	ListPermission(request models.ListPermissionRequest) ([]models.Permission, int64, error)
}

// PermissionServiceImpl 权限服务实现
type PermissionServiceImpl struct {
	permissionRepo repository.PermissionRepository
}

// NewPermissionService 创建权限服务
func NewPermissionService() PermissionService {
	return &PermissionServiceImpl{
		permissionRepo: repository.NewPermissionRepository(),
	}
}

// CreatePermission 创建权限
func (s *PermissionServiceImpl) CreatePermission(req *models.CreatePermissionRequest) (*models.Permission, error) {
	// 检查权限编码是否已存在
	existingPermission, err := s.permissionRepo.GetPermissionByCode(req.Code)
	if err == nil && existingPermission != nil {
		return nil, constant.AUTH_ERROR_PERMISSION_EXIST
	}

	// 创建权限
	permission := &models.Permission{
		ID:          utils.MustGetUID(),
		Name:        req.Name,
		Code:        req.Code,
		Resource:    req.Resource,
		Module:      req.Module,
		IsSystem:    req.IsSystem,
		Action:      req.Action,
		Description: req.Description,
		CreatedTime: time.Now(),
		UpdatedTime: time.Now(),
	}

	// 保存权限
	err = s.permissionRepo.CreatePermission(permission)
	if err != nil {
		return nil, err
	}

	return permission, nil
}

// UpdatePermission 更新权限
func (s *PermissionServiceImpl) UpdatePermission(req *models.UpdatePermissionRequest) error {
	// 检查权限是否存在
	permission, err := s.permissionRepo.GetPermissionById(req.ID)
	if err != nil {
		return err
	}
	if permission == nil {
		return constant.AUTH_ERROR_PERMISSION_NOT_EXIST
	}

	// 更新权限
	permission.Name = req.Name
	permission.Action = req.Action
	permission.Description = req.Description
	permission.IsSystem = req.IsSystem
	permission.Resource = req.Resource
	permission.Code = req.Code
	permission.UpdatedTime = time.Now()

	// 保存权限
	return s.permissionRepo.UpdatePermission(permission)
}

// DeletePermission 删除权限
func (s *PermissionServiceImpl) DeletePermission(id int64) error {
	// 检查权限是否存在
	permission, err := s.permissionRepo.GetPermissionById(id)
	if err != nil {
		return err
	}
	if permission == nil {
		return constant.AUTH_ERROR_PERMISSION_NOT_EXIST
	}

	// 删除权限
	return s.permissionRepo.DeletePermission(id)
}

// GetPermissionByID 根据ID获取权限
func (s *PermissionServiceImpl) GetPermissionById(id int64) (*models.Permission, error) {
	return s.permissionRepo.GetPermissionById(id)
}

// ListPermission 获取权限列表
func (s *PermissionServiceImpl) ListPermission(request models.ListPermissionRequest) ([]models.Permission, int64, error) {
	return s.permissionRepo.ListPermissions(request)
}

package service

import (
	"DBAssistant/internal/auth-service/models"
	"DBAssistant/internal/auth-service/repository"
	"DBAssistant/pkg/constant"
	"DBAssistant/pkg/utils"
	"errors"
	"time"
)

// RoleService 角色服务接口
type RoleService interface {
	CreateRole(req *models.CreateRoleRequest) (*models.Role, error)
	UpdateRole(req *models.UpdateRoleRequest) error
	DeleteRole(id int64) error
	GetRoleById(id int64) (*models.Role, error)
	ListRole(req models.ListRoleRequest) ([]models.Role, int64, error)
}

// RoleServiceImpl 角色服务实现
type RoleServiceImpl struct {
	roleRepo repository.RoleRepository
}

// NewRoleService 创建角色服务
func NewRoleService() RoleService {
	return &RoleServiceImpl{
		roleRepo: repository.NewRoleRepository(),
	}
}

// CreateRole 创建角色
func (s *RoleServiceImpl) CreateRole(req *models.CreateRoleRequest) (*models.Role, error) {

	code, err := s.roleRepo.GetRoleByCode(req.Code)

	if err != nil {
		return nil, err
	}
	if code != nil {
		return nil, constant.AUTH_ERROR_ROLE_EXIST
	}
	// 创建角色
	role := &models.Role{
		ID:          utils.MustGetUID(),
		Name:        req.Name,
		Description: req.Description,
		Code:        req.Code,
		Scope:       req.Scope,
		Type:        req.Type,
		IsActive:    models.StatusEnabled,
		CreatedTime: time.Now(),
		UpdatedTime: time.Now(),
	}

	// 保存角色
	err = s.roleRepo.CreateRole(role)
	if err != nil {
		return nil, err
	}

	return role, nil
}

// UpdateRole 更新角色
func (s *RoleServiceImpl) UpdateRole(req *models.UpdateRoleRequest) error {
	// 检查角色是否存在
	role, err := s.roleRepo.GetRoleById(req.ID)
	if err != nil {
		return err
	}
	if role == nil {
		return constant.AUTH_ERROR_ROLE_NOT_EXIST
	}

	// 系统角色不允许修改
	if role.Type == constant.ROLE_TYPE_SYSTEM_ADMIN {
		return constant.AUTH_ERROR_SYSTEMROLE_CAN_NOT_UPDATE
	}

	// 更新角色
	role.Name = req.Name
	role.Description = req.Description
	role.IsActive = req.IsActive
	role.Type = req.Type
	role.Scope = req.Scope
	role.Code = req.Code
	role.UpdatedTime = time.Now()

	// 保存角色
	return s.roleRepo.UpdateRole(role)
}

// DeleteRole 删除角色
func (s *RoleServiceImpl) DeleteRole(id int64) error {
	// 检查角色是否存在
	role, err := s.roleRepo.GetRoleById(id)
	if err != nil {
		return err
	}
	if role == nil {
		return errors.New("角色不存在")
	}

	// 系统角色不允许删除
	if role.Type == constant.ROLE_TYPE_SYSTEM_ADMIN {
		return errors.New("系统角色不允许删除")
	}

	// 删除角色
	return s.roleRepo.DeleteRole(id)
}

// GetRoleByID 根据ID获取角色
func (s *RoleServiceImpl) GetRoleById(id int64) (*models.Role, error) {
	return s.roleRepo.GetRoleById(id)
}

// ListRoles 获取角色列表
func (s *RoleServiceImpl) ListRole(req models.ListRoleRequest) ([]models.Role, int64, error) {
	return s.roleRepo.ListRole(req)
}

package service

import (
	"DBAssistant/internal/auth-service/models"
	"DBAssistant/internal/auth-service/repository"
	"time"
)

// RoleService 角色服务接口
type RolePermissionService interface {
	// 增量为角色授权（忽略已存在的绑定）
	AssignPermissionsToRole(roleId int64, permissionIds []int64) error
	// 替换角色权限集合（事务：先清空再插入）
	UpdateRolePermissions(roleId int64, permissionIds []int64) error
	// 从角色移除单个权限
	DeletePermissionFromRole(roleId, permissionId int64) error
	// 查询角色的权限列表（分页）
	ListRolePermissions(roleId int64, page, pageSize int) ([]models.Permission, int64, error)
	// 可选：按权限查询角色列表（分页）
	ListRolesByPermission(permissionId int64, page, pageSize int) ([]models.Role, int64, error)
}

// RoleServiceImpl 角色服务实现
type rolePermissionServiceImpl struct {
	rolePermissionRepo repository.RolePermissionRepository
}

func NewRolePermissionService() RolePermissionService {
	return &rolePermissionServiceImpl{
		rolePermissionRepo: repository.NewRolePermissionRepository()}
}

func (r rolePermissionServiceImpl) AssignPermissionsToRole(roleId int64, permissionIds []int64) error {
	rolePermissions := make([]models.RolePermission, 0)
	for _, permissionId := range permissionIds {
		rolePermissions = append(rolePermissions, models.RolePermission{
			RoleId:       roleId,
			PermissionId: permissionId,
			CreatedTime:  time.Now(),
		})
	}
	return r.rolePermissionRepo.CreateRolePermission(rolePermissions)
}

func (r rolePermissionServiceImpl) UpdateRolePermissions(roleId int64, permissionIds []int64) error {
	rolePermissions := make([]models.RolePermission, 0)
	for _, permissionId := range permissionIds {
		rolePermissions = append(rolePermissions, models.RolePermission{
			RoleId:       roleId,
			PermissionId: permissionId,
			CreatedTime:  time.Now(),
		})
	}
	return r.rolePermissionRepo.UpdateRolePermission(roleId, rolePermissions)
}

func (r rolePermissionServiceImpl) DeletePermissionFromRole(roleId, permissionId int64) error {
	return r.rolePermissionRepo.DeleteRolePermission(roleId, permissionId)
}

func (r rolePermissionServiceImpl) ListRolePermissions(roleId int64, page, pageSize int) ([]models.Permission, int64, error) {
	return r.rolePermissionRepo.ListPermissionByRole(roleId, page, pageSize)
}

func (r rolePermissionServiceImpl) ListRolesByPermission(permissionId int64, page, pageSize int) ([]models.Role, int64, error) {
	return r.rolePermissionRepo.ListRoleByPermission(permissionId, page, pageSize)
}

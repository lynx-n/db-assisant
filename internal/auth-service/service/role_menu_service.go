package service

import (
	"DBAssistant/internal/auth-service/models"
	"DBAssistant/internal/auth-service/repository"
	"time"
)

// RoleService 角色服务接口
type RoleMenuService interface {
	// 增量为角色授权（忽略已存在的绑定）
	AssignMenuToRole(roleId int64, MenuIds []int64) error
	// 替换角色权限集合（事务：先清空再插入）
	UpdateRoleMenu(roleId int64, MenuIds []int64) error
	// 从角色移除单个权限
	DeleteMenuFromRole(roleId, MenuId int64) error
	// 查询角色的权限列表（分页）
	ListRoleMenu(roleId int64, page, pageSize int) ([]models.Menu, int64, error)
	// 可选：按权限查询角色列表（分页）
	ListRolesByMenu(menuId int64, page, pageSize int) ([]models.Role, int64, error)
}

// RoleServiceImpl 角色服务实现
type RoleMenuServiceImpl struct {
	RoleMenuRepo repository.RoleMenuRepository
}

func NewRoleMenuService() RoleMenuService {
	return &RoleMenuServiceImpl{
		RoleMenuRepo: repository.NewRoleMenuRepository()}
}

func (r RoleMenuServiceImpl) AssignMenuToRole(roleId int64, menuIds []int64) error {
	RoleMenus := make([]models.RoleMenu, 0)
	for _, menuId := range menuIds {
		RoleMenus = append(RoleMenus, models.RoleMenu{
			RoleId:      roleId,
			MenuId:      menuId,
			CreatedTime: time.Now(),
		})
	}
	return r.RoleMenuRepo.CreateRoleMenu(RoleMenus)
}

func (r RoleMenuServiceImpl) UpdateRoleMenu(roleId int64, menuIds []int64) error {
	RoleMenus := make([]models.RoleMenu, 0)
	for _, menuId := range menuIds {
		RoleMenus = append(RoleMenus, models.RoleMenu{
			RoleId:      roleId,
			MenuId:      menuId,
			CreatedTime: time.Now(),
		})
	}
	return r.RoleMenuRepo.UpdateRoleMenu(roleId, RoleMenus)
}

func (r RoleMenuServiceImpl) DeleteMenuFromRole(roleId, permissionId int64) error {
	return r.RoleMenuRepo.DeleteRoleMenu(roleId, permissionId)
}

func (r RoleMenuServiceImpl) ListRoleMenu(roleId int64, page, pageSize int) ([]models.Menu, int64, error) {
	return r.RoleMenuRepo.ListMenuByRole(roleId, page, pageSize)
}

func (r RoleMenuServiceImpl) ListRolesByMenu(menuId int64, page, pageSize int) ([]models.Role, int64, error) {
	return r.RoleMenuRepo.ListRoleByMenu(menuId, page, pageSize)
}

package service

import (
	"DBAssistant/internal/auth-service/models"
	"DBAssistant/internal/auth-service/repository"
	"errors"
	"fmt"
)

// ScopedRoleService 把角色绑定到作用域（租户 / 组织 / 项目），并校验 role.scope 与作用域匹配
type ScopedRoleService interface {
	AssignRoles(userId int64, scopeType string, scopeId int64, roleIds []int64, grantedBy int64) error
	RemoveRole(userId int64, scopeType string, scopeId, roleId int64) error
	EffectiveBindings(userId int64) ([]models.ScopeBinding, error)
	Members(scopeType string, scopeId int64) ([]models.OrgMember, error)
	ListBindings(req *models.ListRoleBindingRequest) ([]models.RoleBindingRow, int64, error)
}

type scopedRoleServiceImpl struct {
	bindingRepo  repository.UserRoleBindingRepository
	roleRepo     repository.RoleRepository
	orgRepo      repository.OrganizationRepository
	projectRepo  repository.ProjectRepository
	rolePermRepo repository.RolePermissionRepository
	userRepo     repository.UserRepository
}

func NewScopedRoleService() ScopedRoleService {
	return &scopedRoleServiceImpl{
		bindingRepo:  repository.NewUserRoleBindingRepository(),
		roleRepo:     repository.NewRoleRepository(),
		orgRepo:      repository.NewOrganizationRepository(),
		projectRepo:  repository.NewProjectRepository(),
		rolePermRepo: repository.NewRolePermissionRepository(),
		userRepo:     repository.NewUserRepository(),
	}
}

const (
	ScopeOrganization = "organization"
	ScopeProject      = "project"
)

// scopeAllowed 角色作用域能否落在该 scope 上
func scopeAllowed(roleScope, scopeType string) bool {
	switch scopeType {
	case ScopeOrganization:
		return roleScope == "organization" || roleScope == ""
	case ScopeProject:
		return roleScope == "project"
	default:
		return false
	}
}

// scopeName 解析作用域名称，同时校验目标存在
func (s *scopedRoleServiceImpl) scopeName(scopeType string, scopeId int64) (string, error) {
	switch scopeType {
	case ScopeOrganization:
		org, err := s.orgRepo.GetOrganizationById(scopeId)
		if err != nil {
			return "", err
		}
		if org == nil {
			return "", errors.New("组织不存在")
		}
		return org.Name, nil
	case ScopeProject:
		p, err := s.projectRepo.GetById(scopeId)
		if err != nil {
			return "", err
		}
		if p == nil {
			return "", errors.New("项目不存在")
		}
		return p.Name, nil
	default:
		return "", fmt.Errorf("未知作用域类型: %s", scopeType)
	}
}

func (s *scopedRoleServiceImpl) AssignRoles(userId int64, scopeType string, scopeId int64, roleIds []int64, grantedBy int64) error {
	if len(roleIds) == 0 {
		return errors.New("至少选择一个角色")
	}
	name, err := s.scopeName(scopeType, scopeId)
	if err != nil {
		return err
	}

	items := make([]models.UserRoleBinding, 0, len(roleIds))
	for _, roleId := range roleIds {
		role, err := s.roleRepo.GetRoleById(roleId)
		if err != nil {
			return err
		}
		if role == nil {
			return fmt.Errorf("角色 %d 不存在", roleId)
		}
		if !scopeAllowed(role.Scope, scopeType) {
			return fmt.Errorf("角色「%s」的作用域是 %s，不能授予在 %s「%s」上",
				role.Name, role.Scope, scopeType, name)
		}
		items = append(items, models.UserRoleBinding{
			UserID:    userId,
			ScopeType: scopeType,
			ScopeId:   scopeId,
			RoleId:    roleId,
			GrantedBy: grantedBy,
		})
	}
	return s.bindingRepo.Create(items)
}

func (s *scopedRoleServiceImpl) RemoveRole(userId int64, scopeType string, scopeId, roleId int64) error {
	return s.bindingRepo.Delete(userId, scopeType, scopeId, roleId)
}

// EffectiveBindings 汇总用户在每个作用域下的角色与权限码
func (s *scopedRoleServiceImpl) EffectiveBindings(userId int64) ([]models.ScopeBinding, error) {
	rows, err := s.bindingRepo.ListByUser(userId)
	if err != nil {
		return nil, err
	}

	type key struct {
		Type string
		ID   int64
	}
	type acc struct {
		binding *models.ScopeBinding
		roles   map[int64]bool
		codes   map[string]bool
	}
	byScope := map[key]*acc{}
	order := make([]key, 0)

	for _, row := range rows {
		k := key{row.ScopeType, row.ScopeId}
		entry := byScope[k]
		if entry == nil {
			name, err := s.scopeName(row.ScopeType, row.ScopeId)
			if err != nil {
				continue
			}
			entry = &acc{
				binding: &models.ScopeBinding{
					ScopeType:       row.ScopeType,
					ScopeId:         row.ScopeId,
					ScopeName:       name,
					Roles:           []models.Role{},
					PermissionCodes: []string{},
				},
				roles: map[int64]bool{},
				codes: map[string]bool{},
			}
			byScope[k] = entry
			order = append(order, k)
		}

		if entry.roles[row.RoleId] {
			continue
		}
		entry.roles[row.RoleId] = true

		role, err := s.roleRepo.GetRoleById(row.RoleId)
		if err != nil || role == nil {
			continue
		}
		entry.binding.Roles = append(entry.binding.Roles, *role)

		perms, _, err := s.rolePermRepo.ListPermissionByRole(row.RoleId, 1, 500)
		if err != nil {
			continue
		}
		for _, p := range perms {
			if p.Code != "" && !entry.codes[p.Code] {
				entry.codes[p.Code] = true
				entry.binding.PermissionCodes = append(entry.binding.PermissionCodes, p.Code)
			}
		}
	}

	result := make([]models.ScopeBinding, 0, len(order))
	for _, k := range order {
		result = append(result, *byScope[k].binding)
	}
	return result, nil
}

// Members 某个作用域下的成员及其角色
func (s *scopedRoleServiceImpl) Members(scopeType string, scopeId int64) ([]models.OrgMember, error) {
	rows, err := s.bindingRepo.ListByScope(scopeType, scopeId)
	if err != nil {
		return nil, err
	}

	byUser := map[int64]*models.OrgMember{}
	order := make([]int64, 0)
	seen := map[string]bool{}

	for _, row := range rows {
		member := byUser[row.UserID]
		if member == nil {
			user, err := s.userRepo.GetUserById(row.UserID)
			if err != nil || user == nil {
				continue
			}
			member = &models.OrgMember{
				UserID:      user.ID,
				Username:    user.Username,
				DisplayName: user.DisplayName,
				Roles:       []models.Role{},
			}
			byUser[row.UserID] = member
			order = append(order, row.UserID)
		}

		key := fmt.Sprintf("%d-%d", row.UserID, row.RoleId)
		if seen[key] {
			continue
		}
		seen[key] = true

		role, err := s.roleRepo.GetRoleById(row.RoleId)
		if err != nil || role == nil {
			continue
		}
		member.Roles = append(member.Roles, *role)
	}

	members := make([]models.OrgMember, 0, len(order))
	for _, userId := range order {
		members = append(members, *byUser[userId])
	}
	return members, nil
}

// ListBindings 授权总览
func (s *scopedRoleServiceImpl) ListBindings(req *models.ListRoleBindingRequest) ([]models.RoleBindingRow, int64, error) {
	return s.bindingRepo.ListRows(req)
}

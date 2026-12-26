package service

import (
	"DBAssistant/internal/auth-service/models"
	"DBAssistant/internal/auth-service/repository"
	utils "DBAssistant/internal/auth-service/util"
	"DBAssistant/pkg/constant"
	"errors"
)

// AuthService 认证服务接口
type AuthService interface {
	Login(req *models.LoginRequest) (*models.LoginResponse, error)
	Me(username string) (*models.MeResponse, error)
}

// AuthServiceImpl 认证服务实现
type AuthServiceImpl struct {
	userRepo     repository.UserRepository
	scopedRole   ScopedRoleService
	rolePermRepo repository.RolePermissionRepository
}

// NewAuthService 创建认证服务
func NewAuthService() AuthService {
	return &AuthServiceImpl{
		userRepo:     repository.NewUserRepository(),
		scopedRole:   NewScopedRoleService(),
		rolePermRepo: repository.NewRolePermissionRepository(),
	}
}

// Login 用户登录
func (s *AuthServiceImpl) Login(req *models.LoginRequest) (*models.LoginResponse, error) {
	// 检查用户名和密码
	user, err := s.userRepo.CheckUserPassword(req.Username, req.Password)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, errors.New("用户名或密码错误")
	}

	findUser, err := s.userRepo.SearchUser(&models.SearchUserRequest{
		Username: req.Username,
	})
	if err != nil {
		return nil, err
	}
	if findUser == nil {
		return nil, constant.AUTH_ERROR_USER_NOT_EXIST
	}

	// 生成令牌
	accessToken, refreshToken, err := utils.GenerateToken(uint(findUser.ID), findUser.Username)
	if err != nil {
		return nil, err
	}
	// 返回登录响应
	resp := &models.LoginResponse{
		UserID:       findUser.ID,
		Username:     findUser.Username,
		Token:        accessToken,
		RefreshToken: refreshToken,
	}

	return resp, nil
}

// Me 汇总当前用户的角色与权限码
func (s *AuthServiceImpl) Me(username string) (*models.MeResponse, error) {
	user, err := s.userRepo.SearchUser(&models.SearchUserRequest{Username: username})
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, constant.AUTH_ERROR_USER_NOT_EXIST
	}

	// 唯一真源：t_db_user_role_binding（按作用域绑定）
	bindings, err := s.scopedRole.EffectiveBindings(user.ID)
	if err != nil {
		return nil, err
	}

	roles := make([]models.Role, 0)
	permissions := make([]models.Permission, 0)
	codes := make([]string, 0)
	seenRole := map[int64]bool{}
	seenPerm := map[int64]bool{}
	seenCode := map[string]bool{}

	for _, b := range bindings {
		for _, role := range b.Roles {
			if seenRole[role.ID] {
				continue
			}
			seenRole[role.ID] = true
			roles = append(roles, role)
		}
		for _, code := range b.PermissionCodes {
			if !seenCode[code] {
				seenCode[code] = true
				codes = append(codes, code)
			}
		}
	}

	// 权限详情按角色补齐（保留对象结构给前端/后续使用）
	for _, role := range roles {
		list, _, listErr := s.rolePermRepo.ListPermissionByRole(role.ID, 1, 500)
		if listErr != nil {
			continue
		}
		for _, p := range list {
			if !seenPerm[p.ID] {
				seenPerm[p.ID] = true
				permissions = append(permissions, p)
			}
		}
	}

	user.Roles = roles
	isPlatformAdmin := false
	for _, role := range roles {
		if role.Code == "R_SUPER" {
			isPlatformAdmin = true
			break
		}
	}

	return &models.MeResponse{
		User:            user,
		Roles:           roles,
		Permissions:     permissions,
		PermissionCodes: codes,
		Scopes:          bindings,
		IsPlatformAdmin: isPlatformAdmin,
	}, nil
}

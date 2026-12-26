package service

import (
	"DBAssistant/internal/auth-service/models"
	"DBAssistant/internal/auth-service/repository"
	"DBAssistant/pkg/utils"
	"errors"
	"golang.org/x/crypto/bcrypt"
	"time"
)

// UserService 用户服务接口
type UserService interface {
	CreateUser(req *models.CreateUserRequest) (*models.User, error)
	UpdateUser(req *models.UpdateUserRequest) error
	DeleteUser(id int64) error
	ListUsers(req *models.ListUserRequest) ([]models.User, int64, error)
	SearchUser(req *models.SearchUserRequest) (*models.User, error)
}

// UserServiceImpl 用户服务实现
type UserServiceImpl struct {
	userRepo repository.UserRepository
}

func (s *UserServiceImpl) SearchUser(req *models.SearchUserRequest) (*models.User, error) {
	baseUserInfo, err := s.userRepo.SearchUser(req)
	if err != nil {
		return nil, err
	}
	return baseUserInfo, nil
}

// NewUserService 创建用户服务
func NewUserService() UserService {
	return &UserServiceImpl{
		userRepo: repository.NewUserRepository(),
	}
}

// CreateUser 创建用户
func (s *UserServiceImpl) CreateUser(req *models.CreateUserRequest) (*models.User, error) {

	// 加密密码
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	// 创建用户
	user := &models.User{
		ID:            utils.MustGetUID(),
		Username:      req.Username,
		Password:      string(hashedPassword),
		Email:         req.Email,
		Status:        1,
		IsDeleted:     0,
		Phone:         req.Phone,
		Age:           req.Age,
		Gender:        req.Gender,
		LastLoginTime: time.Now(),
		CreatedTime:   time.Now(),
		UpdatedTime:   time.Now(),
	}

	// 保存用户
	err = s.userRepo.CreateUser(user)
	if err != nil {
		return nil, err
	}

	// 返回用户信息，但不包含密码
	user.Password = ""
	return user, nil
}

// UpdateUser 更新用户
func (s *UserServiceImpl) UpdateUser(req *models.UpdateUserRequest) error {
	// 检查用户是否存在
	user, err := s.userRepo.GetUserById(req.ID)
	if err != nil {
		return err
	}
	if user == nil {
		return errors.New("用户不存在")
	}

	// 只覆盖显式提交的字段，避免"仅切换状态"时把其它资料清空
	if req.Username != "" {
		user.Username = req.Username
	}
	if req.Email != "" {
		user.Email = req.Email
	}
	if req.Phone != "" {
		user.Phone = req.Phone
	}
	if req.Gender != 0 {
		user.Gender = req.Gender
	}
	if req.Age != 0 {
		user.Age = req.Age
	}
	if req.Status != nil {
		user.Status = *req.Status
	}

	// 如果提供了新密码，则加密并更新
	if req.Password != "" {
		hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
		if err != nil {
			return err
		}
		user.Password = string(hashedPassword)
	}

	// 保存用户
	return s.userRepo.UpdateUser(user)
}

// DeleteUser 删除用户
func (s *UserServiceImpl) DeleteUser(id int64) error {
	// 检查用户是否存在
	user, err := s.userRepo.GetUserById(id)
	if err != nil {
		return err
	}
	if user == nil {
		return errors.New("用户不存在")
	}

	// 删除用户
	return s.userRepo.DeleteUser(id)
}

// ListUsers 获取用户列表
func (s *UserServiceImpl) ListUsers(req *models.ListUserRequest) ([]models.User, int64, error) {
	users, total, err := s.userRepo.ListUsers(&models.ListUserRequest{
		Username: req.Username,
		Age:      req.Age,
		Phone:    req.Phone,
		Gender:   req.Gender,
		Email:    req.Email,
		Page:     req.Page,
		PageSize: req.PageSize,
	})
	if err != nil {
		return nil, 0, err
	}

	// 不返回密码
	for i := range users {
		users[i].Password = ""
	}

	return users, total, nil
}

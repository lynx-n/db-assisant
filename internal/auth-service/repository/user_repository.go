package repository

import (
	"DBAssistant/internal/auth-service/models"
	"DBAssistant/pkg/middlerware/db"
	"errors"
	"fmt"
	"strings"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
	"time"
)

// UserRepository 用户仓库接口
type UserRepository interface {
	// 创建用户
	CreateUser(user *models.User) error
	// 更新用户
	UpdateUser(user *models.User) error
	// 删除用户
	DeleteUser(id int64) error
	// 根据ID获取用户
	GetUserById(id int64) (*models.User, error)
	// 根据条件查询用户
	SearchUser(request *models.SearchUserRequest) (*models.User, error)

	// 列出用户
	ListUsers(req *models.ListUserRequest) ([]models.User, int64, error)
	// 校验用户密码
	CheckUserPassword(username, password string) (*models.User, error)
	// 更新用户最后登录时间
	UpdateUserLastLogin(id int64) error
}

// userRepositoryImpl 用户仓库实现
type userRepositoryImpl struct {
	db *gorm.DB
}

// NewUserRepository 创建用户仓库
func NewUserRepository() UserRepository {
	return &userRepositoryImpl{
		db: db.DB,
	}
}

func (r *userRepositoryImpl) SearchUser(request *models.SearchUserRequest) (*models.User, error) {
	var user models.User
	query := r.db.Model(&models.User{})
	if request.Username != "" {
		query = query.Where("username = ?", request.Username)
	}
	query = query.First(&user)
	if query.Error != nil {
		return nil, query.Error
	}
	return &user, nil
}

// CreateUser 创建用户
// normalizeEmpty 把空字符串的 email/phone 置为 NULL，
// 否则唯一索引会把多个空值判成重复（MySQL 允许多个 NULL）。
func (r *userRepositoryImpl) normalizeEmpty(id int64) error {
	return r.db.Exec(
		"UPDATE t_db_user SET phone = NULLIF(phone, ''), email = NULLIF(email, '') WHERE id = ?",
		id,
	).Error
}

func (r *userRepositoryImpl) CreateUser(user *models.User) error {
	q := r.db
	if user.Phone == "" {
		q = q.Omit("phone")
	}
	if user.Email == "" {
		q = q.Omit("email")
	}
	if err := q.Create(user).Error; err != nil {
		return fmt.Errorf("create user failed: %w", err)
	}
	return r.normalizeEmpty(user.ID)
}

// UpdateUser 更新用户
func (r *userRepositoryImpl) UpdateUser(user *models.User) error {
	// 用 Save 写全字段：Updates 会跳过零值，导致 status=0（停用）无法落库
	if err := r.db.Save(user).Error; err != nil {
		return fmt.Errorf("update user failed: %w", err)
	}
	return r.normalizeEmpty(user.ID)
}

// DeleteUser 软删除用户：更新 is_deleted 字段
func (r *userRepositoryImpl) DeleteUser(id int64) error {
	result := r.db.Model(&models.User{}).Where("id = ?", id).Update("is_deleted", 1)
	if result.Error != nil {
		return fmt.Errorf("删除用户失败: %w", result.Error)
	}
	return nil
}

// GetUserByID 根据ID获取用户
func (r *userRepositoryImpl) GetUserById(id int64) (*models.User, error) {
	var user models.User
	result := r.db.First(&user, "id = ?", id)
	if result.Error != nil {
		if result.Error == gorm.ErrRecordNotFound {
			return nil, nil // 未找到用户
		}
		return nil, fmt.Errorf("查询用户失败: %w", result.Error)
	}
	return &user, nil
}

// GetUserByUsername 根据用户名获取用户
func (r *userRepositoryImpl) GetUserByUsername(tenantId int64, username string) (*models.User, error) {
	var user models.User
	result := r.db.First(&user, "tenant_id = ? AND username = ?", tenantId, username)
	if result.Error != nil {
		if result.Error == gorm.ErrRecordNotFound {
			return nil, nil // 未找到用户
		}
		return nil, fmt.Errorf("查询用户失败: %w", result.Error)
	}
	return &user, nil
}

// ListUsers 列出用户
func (r *userRepositoryImpl) ListUsers(req *models.ListUserRequest) ([]models.User, int64, error) {
	var users []models.User
	var total int64

	// 构建查询
	query := r.db.Model(&models.User{}).Where("is_deleted = 0")

	if req.Username != "" {
		query = query.Where("username =?", req.Username)
	}

	if req.Age != 0 {
		query = query.Where("age =?", req.Age)
	}

	if req.Gender != 0 {
		query = query.Where("gender =?", req.Gender)
	}

	if req.Phone != "" {
		query = query.Where("phone =?", req.Phone)
	}

	// 查询总数
	result := query.Count(&total)
	if result.Error != nil {
		return nil, 0, fmt.Errorf("get total failed: %w", result.Error)
	}

	// 分页查询
	offset := (req.Page - 1) * req.PageSize
	result = query.Order("created_time DESC").Offset(offset).Limit(req.PageSize).Find(&users)
	if result.Error != nil {
		return nil, 0, fmt.Errorf("query user list error: %w", result.Error)
	}

	return users, total, nil
}

// CheckUserPassword 校验用户密码
// 新用户密码为 bcrypt 哈希；历史账号可能是明文，校验通过后自动升级为哈希。
func (r *userRepositoryImpl) CheckUserPassword(username, password string) (*models.User, error) {
	var user models.User
	err := r.db.Where("username = ?", username).
		Where("(is_deleted = 0 OR is_deleted IS NULL)").
		Where("(status IS NULL OR status = 1)").
		First(&user).Error
	if err != nil {
		return nil, err
	}

	if strings.HasPrefix(user.Password, "$2") {
		if bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)) != nil {
			return nil, errors.New("invalid credentials")
		}
		return &user, nil
	}

	// 历史明文密码
	if user.Password != password {
		return nil, errors.New("invalid credentials")
	}
	if hashed, hashErr := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost); hashErr == nil {
		_ = r.db.Model(&models.User{}).Where("id = ?", user.ID).
			Update("password", string(hashed)).Error
	}
	return &user, nil
}

// UpdateUserLastLogin 更新用户最后登录时间
func (r *userRepositoryImpl) UpdateUserLastLogin(id int64) error {
	result := r.db.Model(&models.User{}).Where("id = ?", id).Update("last_login_time", time.Now())
	if result.Error != nil {
		return fmt.Errorf("更新用户最后登录时间失败: %w", result.Error)
	}
	return nil
}

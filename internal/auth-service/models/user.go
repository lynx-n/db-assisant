package models

import (
	"time"
)

const StatusEnabled = 1
const StatusDisabled = 0

// 用户信息
type User struct {
	ID            int64     `gorm:"column:id" json:"id"`
	Username      string    `gorm:"column:username" json:"username"`
	Email         string    `gorm:"column:email" json:"email"`
	Phone         string    `gorm:"column:phone" json:"phone,omitempty"`
	Age           int       `gorm:"column:age" json:"age,omitempty"`
	Gender        int       `gorm:"column:gender" json:"gender,omitempty"`
	Password      string    `gorm:"column:password" json:"-"`
	DisplayName   string    `gorm:"column:display_name" json:"displayName,omitempty"`
	AvatarURL     string    `gorm:"column:avatar_url" json:"avatarUrl,omitempty"`
	Status        int       `gorm:"column:status" json:"status"`
	LastLoginTime time.Time `gorm:"column:last_login_time" json:"lastLoginTime,omitempty"`
	CreatedTime   time.Time `gorm:"column:created_time" json:"createdTime"`
	UpdatedTime   time.Time `gorm:"column:updated_time" json:"updatedTime"`
	IsDeleted     int64     `gorm:"column:is_deleted" json:"isDeleted"`
	Roles         []Role    `gorm:"-" json:"roles"`
}

// TableName specifies the table name for the User model
func (User) TableName() string {
	return "t_db_user"
}

type UserRegisterReq struct {
	Username string `json:"username"`
	Password string `json:"password"`
	Email    string `json:"email"`
	Phone    string `json:"phone"`
}

type LoginReq struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type LoginResponse struct {
	UserID       int64  `json:"userId"`
	Username     string `json:"username"`
	Token        string `json:"token"`
	RefreshToken string `json:"refreshToken"`
}

type RefreshTokenRequest struct {
	RefreshToken string `json:"refresh_token" binding:"required"`
}

// 创建用户请求
type CreateUserRequest struct {
	Username string `json:"username" binding:"required"` // 用户名
	Password string `json:"password" binding:"required"` // 密码
	Email    string `json:"email"`                       // 邮箱
	Phone    string `json:"phone"`                       // 电话
	Age      int    `json:"age"`                         // 年龄
	Gender   int    `json:"gender"`                      // 性别
}

type FindUserRequest struct {
	Username string `json:"username" binding:"required"` // 用户名
}

type ListUserRequest struct {
	Username string `json:"username" `                   // 用户名
	Page     int    `json:"page" binding:"required"`     // 页码
	PageSize int    `json:"pageSize" binding:"required"` // 页大小
	Age      int    `json:"age"`                         // 年龄
	Email    string `json:"email"`                       // 邮箱
	Phone    string `json:"phone"`                       // 电话
	Gender   int    `json:"gender"`                      // 性别
}

type UpdateUserRequest struct {
	ID       int64  `json:"id" binding:"required"` // 用户ID
	Username string `json:"username"`              // 用户名
	Password string `json:"password"`              // 密码（为空表示不修改）
	Age      int    `json:"age"`                   // 年龄
	Email    string `json:"email"`                 // 邮箱
	Phone    string `json:"phone"`                 // 电话
	Gender   int    `json:"gender"`                // 性别
	Status   *int   `json:"status"`                // 1 启用 / 0 停用
}

type SearchUserRequest struct {
	Username string `json:"username" form:"username" binding:"required"` // 用户名
}

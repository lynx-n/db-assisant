package repository

import (
	"time"

	model "DBAssistant/internal/instance-service/models"
	"DBAssistant/pkg/constant"
	"DBAssistant/pkg/middlerware/db"
	"gorm.io/gorm"
)

// AccountRepository 定义账户仓库接口
type AccountRepository interface {
	ListAccounts(params *model.AccountQueryRequest) ([]model.Account, int, error)
	GetAccount(params model.AccountQueryRequest) (*[]model.Account, error)
	// GetAccountByID 根据账户ID获取账户信息
	GetAccountByID(id string) (*model.Account, error)
	GetAccountByUserHost(instanceID, username, host string) (*model.Account, error)
	// CreateAccount 创建一个新的账户
	CreateAccount(account *model.Account) error
	// UpdateAccount 更新账户信息
	UpdateAccount(account *model.Account) error
	// DeleteAccount 删除账户
	DeleteAccount(id string) error

	ListDueSystemAccounts(now time.Time, limit int) ([]model.Account, error)
	ClaimAccountRotation(id string, until time.Time) (bool, error)
	FinishAccountRotation(id, password string, rotatedAt, nextAt time.Time) error
	FailAccountRotation(id, reason string, nextRetry time.Time) error
	UpdateAccountRotationPolicy(id string, months int, nextAt time.Time) error
}

// accountRepositoryImpl 账户仓库实现
type accountRepositoryImpl struct {
	db *gorm.DB
}

func (a *accountRepositoryImpl) ListAccounts(params *model.AccountQueryRequest) ([]model.Account, int, error) {
	var accounts []model.Account
	var count int64

	page, pageSize := normalizePage(params.Page, params.PageSize)
	query := a.db.Model(&model.Account{})
	if params.InstanceID != "" {
		query = query.Where("instance_id = ?", params.InstanceID)
	}
	if params.AccountType != "" {
		query = query.Where("account_type = ?", params.AccountType)
	}
	if params.AccountCategory != "" {
		query = query.Where("account_category = ?", params.AccountCategory)
	}

	if err := query.Count(&count).Error; err != nil {
		return nil, 0, err
	}
	if err := query.Order("created_at asc").Offset((page - 1) * pageSize).Limit(pageSize).Find(&accounts).Error; err != nil {
		return nil, 0, err
	}
	return accounts, int(count), nil
}

func (a *accountRepositoryImpl) GetAccount(params model.AccountQueryRequest) (*[]model.Account, error) {
	var accounts []model.Account
	page, pageSize := normalizePage(params.Page, params.PageSize)
	query := a.db.Model(&model.Account{})
	if params.InstanceID != "" {
		query = query.Where("instance_id = ?", params.InstanceID)
	}
	if params.AccountType != "" {
		query = query.Where("account_type = ?", params.AccountType)
	}
	if params.AccountCategory != "" {
		query = query.Where("account_category = ?", params.AccountCategory)
	}
	if err := query.Offset((page - 1) * pageSize).Limit(pageSize).Find(&accounts).Error; err != nil {
		return nil, err
	}
	return &accounts, nil
}

// NewAccountRepository 创建账户仓库
func NewAccountRepository() AccountRepository {
	return &accountRepositoryImpl{
		db: db.DB,
	}
}

// GetAccountByID 根据账户ID获取账户信息
func (a *accountRepositoryImpl) GetAccountByID(id string) (*model.Account, error) {
	var account model.Account
	result := a.db.Where("id = ?", id).First(&account)
	if result.Error != nil {
		if result.Error == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, result.Error
	}
	return &account, nil
}

func (a *accountRepositoryImpl) GetAccountByUserHost(instanceID, username, host string) (*model.Account, error) {
	var account model.Account
	result := a.db.Where("instance_id = ? AND username = ? AND host = ?", instanceID, username, host).First(&account)
	if result.Error != nil {
		if result.Error == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, result.Error
	}
	return &account, nil
}

// CreateAccount 创建一个新的账户
func (a *accountRepositoryImpl) CreateAccount(account *model.Account) error {
	result := a.db.Create(account)
	return result.Error
}

// UpdateAccount 更新账户信息
func (a *accountRepositoryImpl) UpdateAccount(account *model.Account) error {
	result := a.db.Model(account).Updates(account)
	return result.Error
}

// DeleteAccount 删除账户
func (a *accountRepositoryImpl) DeleteAccount(id string) error {
	result := a.db.Where("id = ?", id).Delete(&model.Account{})
	return result.Error
}

func (a *accountRepositoryImpl) ListDueSystemAccounts(now time.Time, limit int) ([]model.Account, error) {
	var accounts []model.Account
	query := a.db.Where(
		"account_category = ? AND password_rotation_months > 0 AND lifecycle = ?",
		constant.ACCOUNT_CATEGORY_SYS, constant.ACCOUNT_LIFECYCLE_ACTIVE,
	).Where(
		"password_next_rotation_at IS NULL OR password_next_rotation_at <= ?", now,
	).Where(
		"rotation_lock_until IS NULL OR rotation_lock_until < ?", now,
	).Order("password_next_rotation_at asc")
	if limit > 0 {
		query = query.Limit(limit)
	}
	if err := query.Find(&accounts).Error; err != nil {
		return nil, err
	}
	return accounts, nil
}

func (a *accountRepositoryImpl) ClaimAccountRotation(id string, until time.Time) (bool, error) {
	result := a.db.Model(&model.Account{}).
		Where("id = ? AND (rotation_lock_until IS NULL OR rotation_lock_until < ?)", id, time.Now()).
		Updates(map[string]any{"rotation_lock_until": until})
	return result.RowsAffected > 0, result.Error
}

func (a *accountRepositoryImpl) FinishAccountRotation(id, password string, rotatedAt, nextAt time.Time) error {
	return a.db.Model(&model.Account{}).Where("id = ?", id).Updates(map[string]any{
		"password":                  password,
		"password_updated_at":       rotatedAt,
		"password_next_rotation_at": nextAt,
		"rotation_lock_until":       nil,
		"rotation_error":            "",
		"updated_at":                rotatedAt,
	}).Error
}

func (a *accountRepositoryImpl) FailAccountRotation(id, reason string, nextRetry time.Time) error {
	return a.db.Model(&model.Account{}).Where("id = ?", id).Updates(map[string]any{
		"rotation_lock_until":       nil,
		"rotation_error":            reason,
		"password_next_rotation_at": nextRetry,
		"updated_at":                time.Now(),
	}).Error
}

func (a *accountRepositoryImpl) UpdateAccountRotationPolicy(id string, months int, nextAt time.Time) error {
	return a.db.Model(&model.Account{}).Where("id = ?", id).Updates(map[string]any{
		"password_rotation_months":  months,
		"password_next_rotation_at": nextAt,
		"rotation_error":            "",
	}).Error
}

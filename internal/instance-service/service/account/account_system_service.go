package account

import (
	"context"
	"errors"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/google/uuid"

	"DBAssistant/internal/instance-service/engine"
	model "DBAssistant/internal/instance-service/models"
	"DBAssistant/pkg/constant"
	"DBAssistant/pkg/utils"
)

// InitSystemAccounts 是公共创建流程的数据库步骤。
// 云厂商 CreateStep 不再感知具体系统账号，新增数据库类型只实现 Engine。
func (a *accountService) InitSystemAccounts(ctx context.Context, instance *model.Instance) error {
	_, dbEngine, err := a.instanceEngineFor(instance.InstanceID)
	if err != nil {
		return err
	}
	if _, err := engine.SystemAccounts(dbEngine); err != nil {
		if errors.Is(err, engine.ErrCapabilityNotSupport) {
			return nil
		}
		return err
	}
	if _, err := engine.AccountPolicyFor(dbEngine); err != nil {
		if errors.Is(err, engine.ErrCapabilityNotSupport) {
			return nil
		}
		return err
	}
	_, access, err := a.engineFor(instance.InstanceID)
	if err != nil {
		return err
	}
	for _, definition := range access.policy.SystemAccountDefinitions() {
		if err := a.EnsureSystemAccount(ctx, instance.InstanceID, definition.AccountType); err != nil {
			return fmt.Errorf("初始化系统账号 %s 失败: %w", definition.AccountType, err)
		}
	}
	return nil
}

// EnsureSystemAccount 用实例管理员创建/修复 Engine 声明的系统账号。
// 这是创建实例流程中的 bootstrap 步骤；完成后平台操作不再使用管理员账号。
func (a *accountService) EnsureSystemAccount(ctx context.Context, instanceID, accountType string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	instance, dbEngine, err := a.engineFor(instanceID)
	if err != nil {
		return err
	}
	host := "%"
	defined := false
	for _, definition := range dbEngine.policy.SystemAccountDefinitions() {
		if definition.AccountType == accountType {
			defined = true
			if definition.Host != "" {
				host = definition.Host
			}
			break
		}
	}
	if !defined {
		return fmt.Errorf("%w: 系统账号类型 %s", ErrAccountTypeInvalid, accountType)
	}
	username := a.systemAccountPrefix + accountType

	existing, err := a.accountRepository.GetAccountByUserHost(instanceID, username, host)
	if err != nil {
		return err
	}
	now := time.Now()

	policy := dbEngine.policy
	privilegeSet, err := policy.DefaultPrivileges(accountType, engine.PrivilegeScopeGlobal)
	if err != nil {
		return err
	}
	globalPrivileges := privilegeSet.Global
	if len(globalPrivileges) == 0 {
		return fmt.Errorf("%w: %s", ErrSystemAccountNoPrivileges, accountType)
	}

	// 已存在时复用原密码，但重新确保数据库用户和授权正确（用于修复历史实例）。
	password := ""
	if existing != nil {
		password = existing.Password
	}
	if password == "" {
		password, err = utils.GenerateBalancedPassword(20)
		if err != nil {
			return err
		}
	}
	if dbEngine.systemAccounts == nil {
		return fmt.Errorf("%w: system accounts", engine.ErrCapabilityNotSupport)
	}
	if err := dbEngine.systemAccounts.Ensure(ctx, instance, username, host, password, globalPrivileges); err != nil {
		return err
	}
	if existing != nil {
		changed := false
		if existing.Password != password {
			existing.Password = password
			changed = true
		}
		if existing.Lifecycle != constant.ACCOUNT_LIFECYCLE_ACTIVE {
			existing.Lifecycle = constant.ACCOUNT_LIFECYCLE_ACTIVE
			changed = true
		}
		if existing.PasswordUpdatedAt == nil {
			existing.PasswordUpdatedAt = &now
			changed = true
		}
		if existing.PasswordRotationMonths <= 0 {
			existing.PasswordRotationMonths = constant.DEFAULT_SYSTEM_ACCOUNT_ROTATION_MONTHS
			changed = true
		}
		next := existing.PasswordUpdatedAt.AddDate(0, existing.PasswordRotationMonths, 0)
		if existing.PasswordNextRotationAt == nil {
			existing.PasswordNextRotationAt = &next
			changed = true
		}
		if changed {
			existing.UpdatedAt = now
			if err := a.accountRepository.UpdateAccount(existing); err != nil {
				return err
			}
		}
		return nil
	}

	rotationMonths := constant.DEFAULT_SYSTEM_ACCOUNT_ROTATION_MONTHS
	nextRotation := now.AddDate(0, rotationMonths, 0)
	account := &model.Account{
		ID:                     uuid.NewString(),
		Username:               username,
		Password:               password,
		Host:                   host,
		SchemaName:             "",
		AccountType:            accountType,
		AccountCategory:        constant.ACCOUNT_CATEGORY_SYS,
		Lifecycle:              constant.ACCOUNT_LIFECYCLE_ACTIVE,
		InstanceID:             instanceID,
		CreatedAt:              now,
		UpdatedAt:              now,
		PasswordUpdatedAt:      &now,
		PasswordRotationMonths: rotationMonths,
		PasswordNextRotationAt: &nextRotation,
	}
	if err := a.accountRepository.CreateAccount(account); err != nil {
		if dropErr := dbEngine.systemAccounts.DropAsAdmin(ctx, instance, username, host); dropErr != nil {
			log.Printf("EnsureSystemAccount compensation drop %s failed: %v", username, dropErr)
		}
		return err
	}
	return nil
}

func (a *accountService) RotateSystemAccount(ctx context.Context, id string) error {
	account, err := a.accountRepository.GetAccountByID(id)
	if err != nil {
		return err
	}
	if account == nil {
		return constant.ErrAccountNotExist
	}
	return a.rotateSystemAccount(ctx, account)
}

func (a *accountService) rotateSystemAccount(ctx context.Context, account *model.Account) error {
	if account == nil || !isSystemAccount(account) {
		return constant.ErrSystemAccountProtected
	}
	if strings.EqualFold(account.Username, "root") || account.AccountType == constant.ACCOUNT_ADMIN_TYPE {
		return constant.ErrAccountRootProtected
	}
	instance, dbEngine, err := a.engineFor(account.InstanceID)
	if err != nil {
		return err
	}
	password, err := utils.GenerateBalancedPassword(20)
	if err != nil {
		return err
	}
	if dbEngine.passwords == nil {
		return fmt.Errorf("%w: password rotation", engine.ErrCapabilityNotSupport)
	}
	if err := dbEngine.passwords.ChangeAsAdmin(ctx, instance, account.Username, account.Host, password); err != nil {
		return err
	}
	now := time.Now()
	months := account.PasswordRotationMonths
	if months <= 0 {
		months = constant.DEFAULT_SYSTEM_ACCOUNT_ROTATION_MONTHS
	}
	next := now.AddDate(0, months, 0)
	return a.accountRepository.FinishAccountRotation(account.ID, password, now, next)
}

func (a *accountService) UpdateSystemAccountRotation(id string, rotationMonths int) error {
	if rotationMonths < 1 || rotationMonths > 60 {
		return constant.ErrRotationPeriodInvalid
	}
	account, err := a.accountRepository.GetAccountByID(id)
	if err != nil {
		return err
	}
	if account == nil {
		return constant.ErrAccountNotExist
	}
	if !isSystemAccount(account) {
		return constant.ErrSystemAccountProtected
	}
	base := time.Now()
	if account.PasswordUpdatedAt != nil {
		base = *account.PasswordUpdatedAt
	}
	next := base.AddDate(0, rotationMonths, 0)
	return a.accountRepository.UpdateAccountRotationPolicy(id, rotationMonths, next)
}

func (a *accountService) RotateDueSystemAccounts(ctx context.Context, limit int) (int, error) {
	now := time.Now()
	accounts, err := a.accountRepository.ListDueSystemAccounts(now, limit)
	if err != nil {
		return 0, err
	}
	rotated := 0
	for i := range accounts {
		claim, err := a.accountRepository.ClaimAccountRotation(accounts[i].ID, now.Add(10*time.Minute))
		if err != nil || !claim {
			continue
		}
		if err := a.rotateSystemAccount(ctx, &accounts[i]); err != nil {
			log.Printf("系统账号 %s@%s 自动改密失败: %v", accounts[i].Username, accounts[i].Host, err)
			reason := err.Error()
			if len(reason) > 500 {
				reason = reason[:500]
			}
			_ = a.accountRepository.FailAccountRotation(accounts[i].ID, reason, now.Add(constant.SYSTEM_ACCOUNT_ROTATION_RETRY))
			continue
		}
		rotated++
	}
	return rotated, nil
}

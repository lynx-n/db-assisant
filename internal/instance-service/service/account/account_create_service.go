package account

import (
	"context"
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

// CreateAccount 负责“业务账号”创建：校验 -> 生成权限 -> 在目标数据库创建用户 -> 落库。
// 系统账号不走这里，由 systemAccountService 的 bootstrap 流程负责。
func (a *accountService) CreateAccount(request *model.AccountCreateRequest) (string, error) {
	if request == nil {
		return "", ErrAccountRequestEmpty
	}
	normalizeAccountCreateRequest(request)
	if request.InstanceID == "" {
		return "", constant.ErrInstanceIdEmpty
	}
	instance, dbEngine, err := a.engineFor(request.InstanceID)
	if err != nil {
		return "", err
	}
	if err := validateAccountCreate(request, dbEngine, instance); err != nil {
		return "", err
	}
	if err := a.ensureAccountNotExists(request, dbEngine, instance); err != nil {
		return "", err
	}
	privileges, err := a.privilegesForNewAccount(request, dbEngine)
	if err != nil {
		return "", err
	}
	password, err := resolveAccountPassword(request.Password)
	if err != nil {
		return "", err
	}
	request.Password = password
	if err := a.createAccountOnEngine(instance, dbEngine, request, privileges); err != nil {
		return "", err
	}
	if err := a.persistCreatedAccount(request, password); err != nil {
		return "", err
	}
	return password, nil
}

func normalizeAccountCreateRequest(request *model.AccountCreateRequest) {
	request.InstanceID = strings.TrimSpace(request.InstanceID)
	request.Username = strings.TrimSpace(request.Username)
	request.Host = strings.TrimSpace(request.Host)
	request.SchemaName = strings.TrimSpace(request.SchemaName)
	request.AccountType = strings.TrimSpace(request.AccountType)
	request.AccountCategory = normalizeAccountCategory(request.AccountCategory, request.AccountType)
}

func validateAccountCreate(request *model.AccountCreateRequest, dbEngine *dataAccess, instance *model.Instance) error {
	if request.InstanceID == "" {
		return constant.ErrInstanceIdEmpty
	}
	if request.AccountCategory == constant.ACCOUNT_CATEGORY_SYS {
		return constant.ErrSystemAccountManaged
	}
	if err := validateAccountType(request.AccountCategory, request.AccountType); err != nil {
		return err
	}
	if err := utils.ValidateAccountUser(request.Username); err != nil {
		return err
	}
	if err := utils.ValidateAccountHost(request.Host); err != nil {
		return err
	}
	if request.SchemaName == "" {
		return nil
	}
	if err := utils.ValidateSchemaName(request.SchemaName); err != nil {
		return err
	}
	if dbEngine.schemas == nil {
		return fmt.Errorf("%w: schemas", engine.ErrCapabilityNotSupport)
	}
	exists, err := dbEngine.schemas.Exists(context.Background(), instance, request.SchemaName)
	if err != nil {
		return err
	}
	if !exists {
		return constant.ErrSchemaNotExists
	}
	return nil
}

func (a *accountService) ensureAccountNotExists(request *model.AccountCreateRequest, dbEngine *dataAccess, instance *model.Instance) error {
	exists, err := dbEngine.accounts.Exists(context.Background(), instance, request.Username, request.Host)
	if err != nil {
		return err
	}
	if exists {
		return constant.ErrAccountAlreadyExists
	}
	row, err := a.accountRepository.GetAccountByUserHost(request.InstanceID, request.Username, request.Host)
	if err != nil {
		return err
	}
	if row != nil {
		return constant.ErrAccountAlreadyExists
	}
	return nil
}

func (a *accountService) privilegesForNewAccount(request *model.AccountCreateRequest, dbEngine *dataAccess) (map[string][]string, error) {
	policy := dbEngine.policy
	scope := engine.PrivilegeScopeSchema
	if request.SchemaName == "" {
		scope = engine.PrivilegeScopeGlobal
	}
	privilegeSet, err := policy.DefaultPrivileges(request.AccountType, scope)
	if err != nil {
		return nil, err
	}
	privilegeSet = policy.NormalizePrivileges(request.AccountType, scope, privilegeSet)
	if err := policy.ValidatePrivileges(request.AccountType, scope, privilegeSet); err != nil {
		return nil, err
	}
	privileges := map[string][]string{}
	if len(privilegeSet.Global) > 0 {
		privileges[constant.GLOBAL_PRIVILEGES] = privilegeSet.Global
	}
	if len(privilegeSet.Schema) > 0 {
		privileges[constant.SCHEMA_PRIVILEGES] = privilegeSet.Schema
	}
	return privileges, nil
}

func resolveAccountPassword(password string) (string, error) {
	if password == "" {
		return utils.GenerateBalancedPassword(16)
	}
	if err := utils.ValidatePassword(password); err != nil {
		return "", err
	}
	return password, nil
}

func (a *accountService) createAccountOnEngine(instance *model.Instance, dbEngine *dataAccess, request *model.AccountCreateRequest, privileges map[string][]string) error {
	if err := dbEngine.accounts.Create(context.Background(), instance, engine.AccountSpec{
		Username:         request.Username,
		Password:         request.Password,
		Host:             request.Host,
		SchemaName:       request.SchemaName,
		EncryptionPlugin: request.EncryptionPlugin,
		GlobalPrivileges: privileges[constant.GLOBAL_PRIVILEGES],
		SchemaPrivileges: privileges[constant.SCHEMA_PRIVILEGES],
	}); err != nil {
		return err
	}
	if err := dbEngine.accounts.SetPrivileges(context.Background(), instance, engine.PrivilegeSpec{
		Username:         request.Username,
		Host:             request.Host,
		SchemaName:       request.SchemaName,
		GlobalPrivileges: privileges[constant.GLOBAL_PRIVILEGES],
		SchemaPrivileges: privileges[constant.SCHEMA_PRIVILEGES],
	}); err != nil {
		a.compensateDropAccount(instance, dbEngine, request.Username, request.Host)
		return err
	}
	return nil
}

func (a *accountService) persistCreatedAccount(request *model.AccountCreateRequest, password string) error {
	now := time.Now()
	account := &model.Account{
		ID:               uuid.NewString(),
		Username:         request.Username,
		Password:         password,
		Host:             request.Host,
		SchemaName:       request.SchemaName,
		AccountType:      request.AccountType,
		AccountCategory:  request.AccountCategory,
		EncryptionPlugin: request.EncryptionPlugin,
		Lifecycle:        constant.ACCOUNT_LIFECYCLE_ACTIVE,
		InstanceID:       request.InstanceID,
		CreatedAt:        now,
		UpdatedAt:        now,
	}
	if err := a.accountRepository.CreateAccount(account); err != nil {
		instance, dbEngine, engineErr := a.engineFor(request.InstanceID)
		if engineErr == nil {
			a.compensateDropAccount(instance, dbEngine, request.Username, request.Host)
		}
		return err
	}
	return nil
}

func (a *accountService) compensateDropAccount(instance *model.Instance, dbEngine *dataAccess, username, host string) {
	if err := dbEngine.accounts.Drop(context.Background(), instance, username, host); err != nil {
		log.Printf("CreateAccount compensation drop %s@%s failed: %v", username, host, err)
	}
}

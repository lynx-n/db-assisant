package account

import (
	"context"
	"fmt"
	"strings"
	"time"

	"DBAssistant/internal/instance-service/engine"
	model "DBAssistant/internal/instance-service/models"
	"DBAssistant/internal/instance-service/repository"
	"DBAssistant/pkg/constant"
	"DBAssistant/pkg/utils"
)

type AccountService interface {
	ListAccounts(params *model.AccountQueryRequest) ([]model.Account, int, error)
	GetAccountByID(id string) (*model.Account, error)
	CreateAccount(account *model.AccountCreateRequest) (string, error)
	UpdateAccount(request *model.AccountUpdateRequest) error
	DeleteAccount(id string) error
	GrantPrivileges(request *model.AccountGrantRequest) error
	InitSystemAccounts(ctx context.Context, instance *model.Instance) error
	EnsureSystemAccount(ctx context.Context, instanceID, accountType string) error
	RotateSystemAccount(ctx context.Context, id string) error
	UpdateSystemAccountRotation(id string, rotationMonths int) error
	RotateDueSystemAccounts(ctx context.Context, limit int) (int, error)
}

type accountService struct {
	accountRepository   repository.AccountRepository
	instanceRepository  repository.InstanceRepository
	engines             *engine.Registry
	systemAccountPrefix string
}

// Options 让测试/特殊部署注入策略，而不是读取进程环境变量。
type Options struct {
	SystemAccountPrefix string
}

// NewAccountService 由组合根注入数据库引擎注册表；领域包不依赖具体数据库。
func NewAccountService(engines *engine.Registry, options Options) AccountService {
	return &accountService{
		accountRepository:   repository.NewAccountRepository(),
		instanceRepository:  repository.NewInstanceRepository(),
		engines:             engines,
		systemAccountPrefix: options.SystemAccountPrefix,
	}
}

// dataAccess 把 Engine 的可选能力收敛成账号领域真正需要的句柄。
type dataAccess struct {
	engine         engine.Engine
	accounts       engine.AccountManager
	schemas        engine.SchemaManager
	policy         engine.AccountPolicy
	systemAccounts engine.SystemAccountManager
	passwords      engine.PasswordManager
}

func (a *accountService) instanceEngineFor(instanceID string) (*model.Instance, engine.Engine, error) {
	instance, err := a.instanceRepository.GetInstanceByInstanceID(instanceID)
	if err != nil {
		return nil, nil, err
	}
	if instance == nil {
		return nil, nil, constant.ErrInstanceNotFound
	}
	dbEngine, err := a.engines.Get(instance.DBType)
	if err != nil {
		return nil, nil, err
	}
	return instance, dbEngine, nil
}

func (a *accountService) engineFor(instanceID string) (*model.Instance, *dataAccess, error) {
	instance, dbEngine, err := a.instanceEngineFor(instanceID)
	if err != nil {
		return nil, nil, err
	}
	accounts, err := engine.Accounts(dbEngine)
	if err != nil {
		return nil, nil, err
	}
	policy, err := engine.AccountPolicyFor(dbEngine)
	if err != nil {
		return nil, nil, err
	}
	access := &dataAccess{engine: dbEngine, accounts: accounts, policy: policy}
	if schemas, schemaErr := engine.Schemas(dbEngine); schemaErr == nil {
		access.schemas = schemas
	}
	if systemAccounts, systemErr := engine.SystemAccounts(dbEngine); systemErr == nil {
		access.systemAccounts = systemAccounts
	}
	if passwords, passwordErr := engine.Passwords(dbEngine); passwordErr == nil {
		access.passwords = passwords
	}
	return instance, access, nil
}

func (a *accountService) ListAccounts(params *model.AccountQueryRequest) ([]model.Account, int, error) {
	if params == nil || params.InstanceID == "" {
		return nil, 0, constant.ErrInstanceIdEmpty
	}
	return a.accountRepository.ListAccounts(params)
}

func (a *accountService) GetAccountByID(id string) (*model.Account, error) {
	account, err := a.accountRepository.GetAccountByID(id)
	if err != nil {
		return nil, err
	}
	if account == nil {
		return nil, constant.ErrAccountNotExist
	}
	return account, nil
}

func (a *accountService) UpdateAccount(request *model.AccountUpdateRequest) error {
	if request == nil || strings.TrimSpace(request.ID) == "" {
		return constant.ErrAccountNotExist
	}
	account, err := a.accountRepository.GetAccountByID(request.ID)
	if err != nil {
		return err
	}
	if account == nil {
		return constant.ErrAccountNotExist
	}
	if strings.EqualFold(account.Username, "root") || account.AccountType == constant.ACCOUNT_ADMIN_TYPE {
		return constant.ErrAccountRootProtected
	}
	if isSystemAccount(account) {
		return constant.ErrSystemAccountProtected
	}

	changed := false
	if request.Password != "" {
		if err := utils.ValidatePassword(request.Password); err != nil {
			return err
		}
		instance, dbEngine, err := a.engineFor(account.InstanceID)
		if err != nil {
			return err
		}
		if err := dbEngine.accounts.ChangePassword(context.Background(), instance, account.Username, account.Host, request.Password); err != nil {
			return err
		}
		account.Password = request.Password
		changed = true
	}
	if request.Lifecycle != "" {
		lifecycle, err := normalizeLifecycle(request.Lifecycle)
		if err != nil {
			return err
		}
		instance, dbEngine, err := a.engineFor(account.InstanceID)
		if err != nil {
			return err
		}
		if err := dbEngine.accounts.SetLifecycle(context.Background(), instance, account.Username, account.Host, lifecycle); err != nil {
			return err
		}
		account.Lifecycle = lifecycle
		changed = true
	}
	if !changed {
		return ErrAccountUpdateNoChanges
	}
	account.UpdatedAt = time.Now()
	return a.accountRepository.UpdateAccount(account)
}

func (a *accountService) DeleteAccount(id string) error {
	account, err := a.accountRepository.GetAccountByID(id)
	if err != nil {
		return err
	}
	if account == nil {
		return constant.ErrAccountNotExist
	}
	if strings.EqualFold(account.Username, "root") || account.AccountType == constant.ACCOUNT_ADMIN_TYPE {
		return constant.ErrAccountRootProtected
	}
	if isSystemAccount(account) {
		return constant.ErrSystemAccountProtected
	}
	instance, dbEngine, err := a.engineFor(account.InstanceID)
	if err != nil {
		return err
	}
	if err := dbEngine.accounts.Drop(context.Background(), instance, account.Username, account.Host); err != nil {
		return err
	}
	return a.accountRepository.DeleteAccount(id)
}

func (a *accountService) GrantPrivileges(request *model.AccountGrantRequest) error {
	if request == nil {
		return ErrAccountGrantRequestEmpty
	}
	if err := utils.ValidateAccountUser(request.Username); err != nil {
		return err
	}
	if err := utils.ValidateAccountHost(request.Host); err != nil {
		return err
	}
	instance, dbEngine, err := a.engineFor(request.InstanceID)
	if err != nil {
		return err
	}
	exists, err := dbEngine.accounts.Exists(context.Background(), instance, request.Username, request.Host)
	if err != nil {
		return err
	}
	if !exists {
		return constant.ErrAccountNotExist
	}
	account, err := a.accountRepository.GetAccountByUserHost(request.InstanceID, request.Username, request.Host)
	if err != nil {
		return err
	}
	if account == nil {
		return constant.ErrAccountNotExist
	}
	if isSystemAccount(account) {
		return constant.ErrSystemAccountProtected
	}
	scope := engine.PrivilegeScopeSchema
	if request.SchemaName == "" {
		scope = engine.PrivilegeScopeGlobal
	}
	if err := dbEngine.policy.ValidatePrivileges(account.AccountType, scope, engine.PrivilegeSet{
		Global: request.GlobalPrivileges,
		Schema: request.SchemaPrivileges,
	}); err != nil {
		return err
	}
	if request.SchemaName != "" {
		if err := utils.ValidateSchemaName(request.SchemaName); err != nil {
			return err
		}
		if dbEngine.schemas == nil {
			return fmt.Errorf("%w: schemas", engine.ErrCapabilityNotSupport)
		}
		schemaExists, err := dbEngine.schemas.Exists(context.Background(), instance, request.SchemaName)
		if err != nil {
			return err
		}
		if !schemaExists {
			return constant.ErrSchemaNotExists
		}
	}
	if err := dbEngine.accounts.SetPrivileges(context.Background(), instance, engine.PrivilegeSpec{
		Username:         request.Username,
		Host:             request.Host,
		SchemaName:       request.SchemaName,
		GlobalPrivileges: request.GlobalPrivileges,
		SchemaPrivileges: request.SchemaPrivileges,
	}); err != nil {
		return err
	}
	return nil
}

package mysql

import (
	"context"

	"DBAssistant/internal/instance-service/engine"
	model "DBAssistant/internal/instance-service/models"
	"DBAssistant/pkg/constant"
)

// Engine 是 MySQL 对 DatabaseEngine 的实现，内部复用现有 MetaStore。
// 新增数据库时，不改 AccountService/SchemaService，只新增一个 Engine。
type Engine struct {
	meta MetaStore
}

var (
	_ engine.Engine              = (*Engine)(nil)
	_ engine.AccountEngine       = (*Engine)(nil)
	_ engine.SchemaEngine        = (*Engine)(nil)
	_ engine.SystemAccountEngine = (*Engine)(nil)
	_ engine.PasswordEngine      = (*Engine)(nil)
	_ engine.MetaEngine          = (*Engine)(nil)
	_ engine.HealthEngine        = (*Engine)(nil)
)

func NewEngine(meta MetaStore) *Engine {
	return &Engine{meta: meta}
}

func (m *Engine) Descriptor() engine.Descriptor {
	return engine.Descriptor{
		Name:                 constant.DB_TYPE_MYSQL,
		DisplayName:          "MySQL",
		DefaultPort:          3306,
		DefaultAdminAccount:  "root",
		DefaultEngineVersion: "8.0",
	}
}

func (m *Engine) Capabilities() engine.Capabilities {
	return engine.Capabilities{
		engine.CapabilityAccounts:         {Enabled: true},
		engine.CapabilitySchemas:          {Enabled: true},
		engine.CapabilityMeta:             {Enabled: true},
		engine.CapabilitySystemAccounts:   {Enabled: true},
		engine.CapabilityPasswordRotation: {Enabled: true},
		engine.CapabilityHealth:           {Enabled: true},
	}
}

func (m *Engine) Name() string                    { return constant.DB_TYPE_MYSQL }
func (m *Engine) DisplayName() string             { return "MySQL" }
func (m *Engine) DefaultPort() int                { return 3306 }
func (m *Engine) Accounts() engine.AccountManager { return &accounts{meta: m.meta} }
func (m *Engine) Schemas() engine.SchemaManager   { return &schemas{meta: m.meta} }
func (m *Engine) SystemAccounts() engine.SystemAccountManager {
	return &systemAccounts{meta: m.meta}
}
func (m *Engine) Passwords() engine.PasswordManager {
	return &passwords{meta: m.meta}
}

func (m *Engine) AccountPolicy() engine.AccountPolicy {
	return newAccountPolicy()
}
func (m *Engine) Meta() engine.MetaReader { return m.meta }

func (m *Engine) Ping(_ context.Context, instance *model.Instance) error {
	exec, err := openQueryExecutor(instance.InstanceID)
	if err != nil {
		return err
	}
	defer closeExecutor(exec)
	_, err = exec.Query("SELECT 1")
	return err
}

type accounts struct{ meta MetaStore }

func (m *accounts) Exists(_ context.Context, instance *model.Instance, username, host string) (bool, error) {
	return m.meta.AccountExists(instance.InstanceID, username, host)
}

func (m *accounts) Create(_ context.Context, instance *model.Instance, account engine.AccountSpec) error {
	return m.meta.CreateAccount(&model.AccountCreateRequest{
		InstanceID:       instance.InstanceID,
		Username:         account.Username,
		Password:         account.Password,
		Host:             account.Host,
		SchemaName:       account.SchemaName,
		EncryptionPlugin: account.EncryptionPlugin,
	})
}

func (m *accounts) Drop(_ context.Context, instance *model.Instance, username, host string) error {
	return m.meta.DropAccount(instance.InstanceID, username, host)
}

func (m *accounts) ChangePassword(_ context.Context, instance *model.Instance, username, host, password string) error {
	return m.meta.AlterAccountPassword(instance.InstanceID, username, host, password)
}

func (m *accounts) SetLifecycle(_ context.Context, instance *model.Instance, username, host, lifecycle string) error {
	return m.meta.SetAccountLifecycle(instance.InstanceID, username, host, lifecycle)
}

func (m *accounts) SetPrivileges(_ context.Context, instance *model.Instance, privileges engine.PrivilegeSpec) error {
	return m.meta.SetAccountPrivileges(&model.AccountGrantRequest{
		InstanceID:       instance.InstanceID,
		Username:         privileges.Username,
		Host:             privileges.Host,
		SchemaName:       privileges.SchemaName,
		GlobalPrivileges: privileges.GlobalPrivileges,
		SchemaPrivileges: privileges.SchemaPrivileges,
	})
}

func (m *accounts) QueryPrivileges(_ context.Context, instance *model.Instance, username, host, schemaName string) (*model.AccountPrivilege, error) {
	return m.meta.QueryAccountPrivilege(model.AccountPrivilegeRequest{
		InstanceID: instance.InstanceID,
		Username:   username,
		Host:       host,
		SchemaName: schemaName,
	})
}

type schemas struct{ meta MetaStore }

func (m *schemas) List(_ context.Context, instance *model.Instance) ([]model.Schema, error) {
	return m.meta.ListSchemas(instance.InstanceID)
}

func (m *schemas) Exists(_ context.Context, instance *model.Instance, schemaName string) (bool, error) {
	return m.meta.SchemaExists(instance.InstanceID, schemaName)
}

func (m *schemas) Create(_ context.Context, instance *model.Instance, schemaName, charset, collation string) error {
	return m.meta.CreateSchema(&model.SchemaCreateRequest{
		InstanceID: instance.InstanceID,
		SchemaName: schemaName,
		Charset:    charset,
		Collation:  collation,
	})
}

func (m *schemas) Alter(_ context.Context, instance *model.Instance, schemaName, charset, collation string) error {
	return m.meta.AlterSchema(instance.InstanceID, schemaName, charset, collation)
}

func (m *schemas) Drop(_ context.Context, instance *model.Instance, schemaName string) error {
	return m.meta.DropSchema(instance.InstanceID, schemaName)
}

type systemAccounts struct{ meta MetaStore }

func (m *systemAccounts) Ensure(_ context.Context, instance *model.Instance, username, host, password string, globalPrivileges []string) error {
	return m.meta.EnsureSystemAccount(instance.InstanceID, username, host, password, globalPrivileges)
}

func (m *systemAccounts) DropAsAdmin(_ context.Context, instance *model.Instance, username, host string) error {
	return m.meta.DropAccountAsAdmin(instance.InstanceID, username, host)
}

type passwords struct{ meta MetaStore }

func (m *passwords) ChangeAsAdmin(_ context.Context, instance *model.Instance, username, host, password string) error {
	return m.meta.AlterAccountPasswordAsAdmin(instance.InstanceID, username, host, password)
}

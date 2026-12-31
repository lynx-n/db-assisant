// Package engine 定义数据库类型的生命周期能力。
// 核心服务只依赖这些接口，通过 Registry 按 instance.db_type 选择实现。
package engine

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"

	"github.com/emirpasic/gods/maps/linkedhashmap"

	model "DBAssistant/internal/instance-service/models"
)

var (
	ErrEngineNotFound       = errors.New("未注册的数据库类型")
	ErrCapabilityNotSupport = errors.New("数据库引擎不支持该能力")
)

type Descriptor struct {
	Name                 string
	DisplayName          string
	DefaultPort          int
	DefaultAdminAccount  string
	DefaultEngineVersion string
}

// Capability 是数据库能力的结构化声明。
// 具体实现仍通过可选接口暴露，Metadata 用于前端/API 展示，不参与核心路由。
type Capability struct {
	Enabled  bool           `json:"enabled"`
	Metadata map[string]any `json:"metadata,omitempty"`
}

type Capabilities map[string]Capability

const (
	CapabilityAccounts         = "accounts"
	CapabilitySchemas          = "schemas"
	CapabilityMeta             = "meta"
	CapabilitySystemAccounts   = "systemAccounts"
	CapabilityPasswordRotation = "passwordRotation"
	CapabilityHealth           = "health"
)

func (c Capabilities) Supports(name string) bool {
	value, ok := c[name]
	return ok && value.Enabled
}

// Engine 是所有数据库实现的最小公共契约。
// 具体能力通过 AccountEngine/SchemaEngine/... 可选接口暴露。
type Engine interface {
	Descriptor() Descriptor
	Capabilities() Capabilities
}

type AccountEngine interface {
	Accounts() AccountManager
}

type SchemaEngine interface {
	Schemas() SchemaManager
}

type SystemAccountEngine interface {
	SystemAccounts() SystemAccountManager
}

type AccountPolicyEngine interface {
	AccountPolicy() AccountPolicy
}

type PasswordEngine interface {
	Passwords() PasswordManager
}

type MetaEngine interface {
	Meta() MetaReader
}

type HealthEngine interface {
	Ping(ctx context.Context, instance *model.Instance) error
}

func Accounts(e Engine) (AccountManager, error) {
	value, ok := e.(AccountEngine)
	if !ok {
		return nil, fmt.Errorf("%w: accounts", ErrCapabilityNotSupport)
	}
	return value.Accounts(), nil
}

func Schemas(e Engine) (SchemaManager, error) {
	value, ok := e.(SchemaEngine)
	if !ok {
		return nil, fmt.Errorf("%w: schemas", ErrCapabilityNotSupport)
	}
	return value.Schemas(), nil
}

func SystemAccounts(e Engine) (SystemAccountManager, error) {
	value, ok := e.(SystemAccountEngine)
	if !ok {
		return nil, fmt.Errorf("%w: system accounts", ErrCapabilityNotSupport)
	}
	return value.SystemAccounts(), nil
}

func AccountPolicyFor(e Engine) (AccountPolicy, error) {
	value, ok := e.(AccountPolicyEngine)
	if !ok {
		return nil, fmt.Errorf("%w: account policy", ErrCapabilityNotSupport)
	}
	return value.AccountPolicy(), nil
}

func Passwords(e Engine) (PasswordManager, error) {
	value, ok := e.(PasswordEngine)
	if !ok {
		return nil, fmt.Errorf("%w: password rotation", ErrCapabilityNotSupport)
	}
	return value.Passwords(), nil
}

func Meta(e Engine) (MetaReader, error) {
	value, ok := e.(MetaEngine)
	if !ok {
		return nil, fmt.Errorf("%w: meta", ErrCapabilityNotSupport)
	}
	return value.Meta(), nil
}

type AccountSpec struct {
	Username         string
	Password         string
	Host             string
	SchemaName       string
	EncryptionPlugin string
	GlobalPrivileges []string
	SchemaPrivileges []string
}

type PrivilegeSpec struct {
	Username         string
	Host             string
	SchemaName       string
	GlobalPrivileges []string
	SchemaPrivileges []string
}

type PrivilegeScope string

const (
	PrivilegeScopeGlobal PrivilegeScope = "global"
	PrivilegeScopeSchema PrivilegeScope = "schema"
)

type PrivilegeSet struct {
	Global []string
	Schema []string
}

type SystemAccountDefinition struct {
	AccountType string
	Host        string
}

// AccountPolicy 把数据库的权限词汇、默认权限、系统账号定义收口到 Engine。
// AccountService 不再硬编码 MySQL 的 SELECT/PROCESS/db_query/db_change。
type AccountPolicy interface {
	DefaultPrivileges(accountType string, scope PrivilegeScope) (PrivilegeSet, error)
	NormalizePrivileges(accountType string, scope PrivilegeScope, privileges PrivilegeSet) PrivilegeSet
	ValidatePrivileges(accountType string, scope PrivilegeScope, privileges PrivilegeSet) error
	SystemAccountDefinitions() []SystemAccountDefinition
}

type AccountManager interface {
	Exists(ctx context.Context, instance *model.Instance, username, host string) (bool, error)
	Create(ctx context.Context, instance *model.Instance, account AccountSpec) error
	Drop(ctx context.Context, instance *model.Instance, username, host string) error
	ChangePassword(ctx context.Context, instance *model.Instance, username, host, password string) error
	SetLifecycle(ctx context.Context, instance *model.Instance, username, host, lifecycle string) error
	SetPrivileges(ctx context.Context, instance *model.Instance, privileges PrivilegeSpec) error
	QueryPrivileges(ctx context.Context, instance *model.Instance, username, host, schemaName string) (*model.AccountPrivilege, error)
}

type SchemaManager interface {
	List(ctx context.Context, instance *model.Instance) ([]model.Schema, error)
	Exists(ctx context.Context, instance *model.Instance, schemaName string) (bool, error)
	Create(ctx context.Context, instance *model.Instance, schemaName, charset, collation string) error
	Alter(ctx context.Context, instance *model.Instance, schemaName, charset, collation string) error
	Drop(ctx context.Context, instance *model.Instance, schemaName string) error
}

type SystemAccountManager interface {
	Ensure(ctx context.Context, instance *model.Instance, username, host, password string, globalPrivileges []string) error
	DropAsAdmin(ctx context.Context, instance *model.Instance, username, host string) error
}

type PasswordManager interface {
	ChangeAsAdmin(ctx context.Context, instance *model.Instance, username, host, password string) error
}

type MetaReader interface {
	QueryTables(request *model.TableMetaRequest) ([]linkedhashmap.Map, error)
	QueryColumns(request *model.ColumnMetaRequest) ([]linkedhashmap.Map, error)
	QueryIndexes(request *model.IndexMetaRequest) ([]linkedhashmap.Map, error)
	QuerySchemas(request *model.SchemaMetaRequest) ([]linkedhashmap.Map, error)
	QueryViews(request *model.ViewMetaRequest) ([]linkedhashmap.Map, error)
	QueryFunctions(request *model.FunctionMetaRequest) ([]linkedhashmap.Map, error)
	QueryTriggers(request *model.TriggerMetaRequest) ([]linkedhashmap.Map, error)
	QueryProcedures(request *model.ProcedureMetaRequest) ([]linkedhashmap.Map, error)
	QueryAccountPrivilege(model.AccountPrivilegeRequest) (*model.AccountPrivilege, error)
	QueryTableStructure(*model.TableStructureMetaRequest) (string, error)
}

// Registry 是数据库类型注册表；新增数据库类型时注册一个 Engine。
type Registry struct {
	mu      sync.RWMutex
	engines map[string]Engine
}

func NewRegistry() *Registry {
	return &Registry{engines: make(map[string]Engine)}
}

func (r *Registry) Register(engine Engine) error {
	if engine == nil {
		return errors.New("数据库引擎不能为空")
	}
	descriptor := engine.Descriptor()
	if strings.TrimSpace(descriptor.Name) == "" {
		return errors.New("数据库引擎名不能为空")
	}
	key := normalize(descriptor.Name)
	if err := validateCapabilityInterfaces(engine); err != nil {
		return err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.engines[key]; exists {
		return fmt.Errorf("数据库引擎重复注册: %s", key)
	}
	r.engines[key] = engine
	return nil
}

func (r *Registry) MustRegister(engine Engine) {
	if err := r.Register(engine); err != nil {
		panic(err)
	}
}

func (r *Registry) Get(dbType string) (Engine, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	engine, ok := r.engines[normalize(dbType)]
	if !ok {
		return nil, fmt.Errorf("%w: %s", ErrEngineNotFound, dbType)
	}
	return engine, nil
}

func (r *Registry) Names() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()
	names := make([]string, 0, len(r.engines))
	for name := range r.engines {
		names = append(names, name)
	}
	return names
}

func validateCapabilityInterfaces(engine Engine) error {
	caps := engine.Capabilities()
	checks := []struct {
		capability string
		ok         bool
	}{
		{CapabilityAccounts, isAccountEngine(engine)},
		{CapabilitySchemas, isSchemaEngine(engine)},
		{CapabilityMeta, isMetaEngine(engine)},
		{CapabilitySystemAccounts, isSystemAccountEngine(engine)},
		{CapabilityPasswordRotation, isPasswordEngine(engine)},
		{CapabilityHealth, isHealthEngine(engine)},
	}
	for _, check := range checks {
		if caps.Supports(check.capability) && !check.ok {
			return fmt.Errorf("数据库引擎 %s 声明能力 %s 但未实现对应接口", engine.Descriptor().Name, check.capability)
		}
	}
	return nil
}

func isAccountEngine(e Engine) bool       { _, ok := e.(AccountEngine); return ok }
func isSchemaEngine(e Engine) bool        { _, ok := e.(SchemaEngine); return ok }
func isMetaEngine(e Engine) bool          { _, ok := e.(MetaEngine); return ok }
func isSystemAccountEngine(e Engine) bool { _, ok := e.(SystemAccountEngine); return ok }
func isPasswordEngine(e Engine) bool      { _, ok := e.(PasswordEngine); return ok }
func isHealthEngine(e Engine) bool        { _, ok := e.(HealthEngine); return ok }

func normalize(value string) string {
	return strings.ToLower(strings.TrimSpace(value))
}

// TopologyEngine 是数据库类型对部署拓扑的校验/归一化能力。
// 云 Provider 只关心售卖形态，副本集/分片节点数量等数据库约束由 Engine 负责。
type TopologyEngine interface {
	NormalizeTopology(topology model.Topology) (model.Topology, error)
}

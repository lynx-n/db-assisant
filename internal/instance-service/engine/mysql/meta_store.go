package mysql

import (
	"fmt"

	"github.com/emirpasic/gods/maps/linkedhashmap"

	model "DBAssistant/internal/instance-service/models"
	"DBAssistant/pkg/constant"
	"DBAssistant/pkg/executor"
)

type MetaStore interface {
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

	ListSchemas(instanceID string) ([]model.Schema, error)
	SchemaExists(instanceID, schemaName string) (bool, error)
	CreateSchema(request *model.SchemaCreateRequest) error
	AlterSchema(instanceID, schemaName, charset, collation string) error
	DropSchema(instanceID, schemaName string) error

	CreateAccount(request *model.AccountCreateRequest) error
	AccountExists(instanceID, username, host string) (bool, error)
	DropAccount(instanceID, username, host string) error
	AlterAccountPassword(instanceID, username, host, password string) error
	SetAccountLifecycle(instanceID, username, host, lifecycle string) error
	SetAccountPrivileges(request *model.AccountGrantRequest) error

	EnsureSystemAccount(instanceID, username, host, password string, globalPrivileges []string) error
	AlterAccountPasswordAsAdmin(instanceID, username, host, password string) error
	DropAccountAsAdmin(instanceID, username, host string) error
}

type metaStore struct{}

func NewMetaStore() MetaStore { return &metaStore{} }

func openAdminExecutor(instanceID string) (executor.Executor, error) {
	return executor.NewExecutor(instanceID, "", constant.ACCOUNT_ADMIN_TYPE)
}

func openQueryExecutor(instanceID string) (executor.Executor, error) {
	return executor.NewExecutor(instanceID, "", constant.ACCOUNT_QUERY_TYPE)
}

func openChangeExecutor(instanceID string) (executor.Executor, error) {
	return executor.NewExecutor(instanceID, "", constant.ACCOUNT_CHANGE_TYPE)
}

func closeExecutor(exec executor.Executor) {
	if exec != nil {
		exec.Close()
	}
}

func rowString(row linkedhashmap.Map, key string) string {
	value, ok := row.Get(key)
	if !ok || value == nil {
		return ""
	}
	return fmt.Sprint(value)
}

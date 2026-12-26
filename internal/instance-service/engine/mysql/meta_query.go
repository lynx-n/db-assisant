package mysql

import (
	"fmt"

	"github.com/emirpasic/gods/maps/linkedhashmap"

	model "DBAssistant/internal/instance-service/models"
	"DBAssistant/pkg/constant"
	"DBAssistant/pkg/executor"
	"DBAssistant/pkg/utils"
)

func (m *metaStore) QuerySchemas(request *model.SchemaMetaRequest) ([]linkedhashmap.Map, error) {
	schemas, err := m.ListSchemas(request.InstanceID)
	if err != nil {
		return nil, err
	}
	result := make([]linkedhashmap.Map, 0, len(schemas))
	for _, schema := range schemas {
		row := linkedhashmap.New()
		row.Put("schemaName", schema.SchemaName)
		row.Put("defaultCharacterSet_name", schema.Charset)
		row.Put("defaultCollationName", schema.Collation)
		row.Put("schemaSize", schema.Size)
		result = append(result, *row)
	}
	return result, nil
}

func (m *metaStore) QueryTables(request *model.TableMetaRequest) ([]linkedhashmap.Map, error) {
	if err := utils.ValidateSchemaName(request.SchemaName); err != nil {
		return nil, err
	}
	return queryMaps(request.InstanceID, fmt.Sprintf(constant.SQL_QUERY_TABLE, utils.QuoteSQLString(request.SchemaName)))
}

func (m *metaStore) QueryColumns(request *model.ColumnMetaRequest) ([]linkedhashmap.Map, error) {
	if err := utils.ValidateSchemaName(request.SchemaName); err != nil {
		return nil, err
	}
	if err := utils.ValidateTableName(request.TableName); err != nil {
		return nil, err
	}
	return queryMaps(request.InstanceID, fmt.Sprintf(constant.SQL_QUERY_COLUMN,
		utils.QuoteSQLString(request.SchemaName), utils.QuoteSQLString(request.TableName)))
}

func (m *metaStore) QueryIndexes(request *model.IndexMetaRequest) ([]linkedhashmap.Map, error) {
	if err := utils.ValidateSchemaName(request.SchemaName); err != nil {
		return nil, err
	}
	if err := utils.ValidateTableName(request.TableName); err != nil {
		return nil, err
	}
	return queryMaps(request.InstanceID, fmt.Sprintf(constant.SQL_QUERY_INDEX,
		utils.QuoteSQLString(request.SchemaName), utils.QuoteSQLString(request.TableName)))
}

func (m *metaStore) QueryViews(request *model.ViewMetaRequest) ([]linkedhashmap.Map, error) {
	if err := utils.ValidateSchemaName(request.SchemaName); err != nil {
		return nil, err
	}
	return queryMaps(request.InstanceID, fmt.Sprintf(constant.SQL_QUERY_VIEW, utils.QuoteSQLString(request.SchemaName)))
}

func (m *metaStore) QueryFunctions(request *model.FunctionMetaRequest) ([]linkedhashmap.Map, error) {
	if err := utils.ValidateSchemaName(request.SchemaName); err != nil {
		return nil, err
	}
	return queryMaps(request.InstanceID, fmt.Sprintf(constant.SQL_QUERY_FUNC, utils.QuoteSQLString(request.SchemaName)))
}

func (m *metaStore) QueryTriggers(request *model.TriggerMetaRequest) ([]linkedhashmap.Map, error) {
	if err := utils.ValidateSchemaName(request.SchemaName); err != nil {
		return nil, err
	}
	return queryMaps(request.InstanceID, fmt.Sprintf(constant.SQL_QUERY_TRIGGER, utils.QuoteSQLString(request.SchemaName)))
}

func (m *metaStore) QueryProcedures(request *model.ProcedureMetaRequest) ([]linkedhashmap.Map, error) {
	if err := utils.ValidateSchemaName(request.SchemaName); err != nil {
		return nil, err
	}
	return queryMaps(request.InstanceID, fmt.Sprintf(constant.SQL_QUERY_PROC, utils.QuoteSQLString(request.SchemaName)))
}

func queryMaps(instanceID, sql string) ([]linkedhashmap.Map, error) {
	exec, err := executor.NewExecutor(instanceID, "", constant.ACCOUNT_QUERY_TYPE)
	if err != nil {
		return nil, err
	}
	defer closeExecutor(exec)
	return exec.Query(sql)
}

func (m *metaStore) QueryTableStructure(request *model.TableStructureMetaRequest) (string, error) {
	if err := utils.ValidateSchemaName(request.SchemaName); err != nil {
		return "", err
	}
	if err := utils.ValidateTableName(request.TableName); err != nil {
		return "", err
	}
	exec, err := openQueryExecutor(request.InstanceID)
	if err != nil {
		return "", err
	}
	defer closeExecutor(exec)

	rows, err := exec.Query(fmt.Sprintf("SHOW CREATE TABLE %s.%s",
		utils.QuoteIdentifier(request.SchemaName), utils.QuoteIdentifier(request.TableName)))
	if err != nil {
		return "", err
	}
	if len(rows) == 0 {
		return "", constant.ErrTableEmpty
	}
	if value, ok := rows[0].Get(request.TableName); ok {
		return fmt.Sprint(value), nil
	}
	if len(rows[0].Values()) > 1 {
		return fmt.Sprint(rows[0].Values()[1]), nil
	}
	return "", constant.ErrTableEmpty
}

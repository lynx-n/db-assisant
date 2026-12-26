package mysql

import (
	"fmt"
	"strconv"

	model "DBAssistant/internal/instance-service/models"
	"DBAssistant/pkg/constant"
	"DBAssistant/pkg/utils"
)

func (m *metaStore) ListSchemas(instanceID string) ([]model.Schema, error) {
	exec, err := openQueryExecutor(instanceID)
	if err != nil {
		return nil, err
	}
	defer closeExecutor(exec)

	rows, err := exec.Query(constant.SQL_QUERY_SCHEMAS_FOR_MANAGE)
	if err != nil {
		return nil, err
	}
	schemas := make([]model.Schema, 0, len(rows))
	for _, row := range rows {
		name := rowString(row, "schemaName")
		if name == "" {
			continue
		}
		tables, _ := strconv.Atoi(rowString(row, "tables"))
		sizeBytes, _ := strconv.ParseInt(rowString(row, "sizeBytes"), 10, 64)
		schemas = append(schemas, model.Schema{
			InstanceID: instanceID,
			SchemaName: name,
			Charset:    rowString(row, "charset"),
			Collation:  rowString(row, "collation"),
			Tables:     tables,
			Size:       strconv.FormatInt(sizeBytes, 10),
		})
	}
	return schemas, nil
}

func (m *metaStore) SchemaExists(instanceID, schemaName string) (bool, error) {
	if err := utils.ValidateSchemaName(schemaName); err != nil {
		return false, err
	}
	exec, err := openQueryExecutor(instanceID)
	if err != nil {
		return false, err
	}
	defer closeExecutor(exec)

	rows, err := exec.Query(fmt.Sprintf(
		"SELECT COUNT(*) AS cnt FROM information_schema.schemata WHERE schema_name = %s",
		utils.QuoteSQLString(schemaName),
	))
	if err != nil {
		return false, err
	}
	if len(rows) == 0 {
		return false, nil
	}
	count, _ := strconv.Atoi(rowString(rows[0], "cnt"))
	return count > 0, nil
}

func (m *metaStore) CreateSchema(request *model.SchemaCreateRequest) error {
	if err := utils.ValidateSchemaName(request.SchemaName); err != nil {
		return err
	}
	charset := request.Charset
	if charset == "" {
		charset = constant.DEFAULT_SCHEMA_CHARSET
	}
	collation := request.Collation
	if collation == "" {
		collation = constant.DEFAULT_SCHEMA_COLLATION
	}
	if err := utils.ValidateCharset(charset); err != nil {
		return err
	}
	if err := utils.ValidateCharset(collation); err != nil {
		return err
	}

	exec, err := openChangeExecutor(request.InstanceID)
	if err != nil {
		return err
	}
	defer closeExecutor(exec)

	sql := fmt.Sprintf("CREATE DATABASE %s DEFAULT CHARACTER SET %s COLLATE %s",
		utils.QuoteIdentifier(request.SchemaName),
		utils.QuoteIdentifier(charset),
		utils.QuoteIdentifier(collation),
	)
	_, err = exec.Exec(sql)
	return err
}

func (m *metaStore) AlterSchema(instanceID, schemaName, charset, collation string) error {
	if err := utils.ValidateSchemaName(schemaName); err != nil {
		return err
	}
	if err := utils.ValidateCharset(charset); err != nil {
		return err
	}
	if err := utils.ValidateCharset(collation); err != nil {
		return err
	}
	exec, err := openChangeExecutor(instanceID)
	if err != nil {
		return err
	}
	defer closeExecutor(exec)

	sql := fmt.Sprintf("ALTER DATABASE %s DEFAULT CHARACTER SET %s COLLATE %s",
		utils.QuoteIdentifier(schemaName),
		utils.QuoteIdentifier(charset),
		utils.QuoteIdentifier(collation),
	)
	_, err = exec.Exec(sql)
	return err
}

func (m *metaStore) DropSchema(instanceID, schemaName string) error {
	if err := utils.ValidateSchemaName(schemaName); err != nil {
		return err
	}
	exec, err := openChangeExecutor(instanceID)
	if err != nil {
		return err
	}
	defer closeExecutor(exec)

	_, err = exec.Exec(fmt.Sprintf("DROP DATABASE %s", utils.QuoteIdentifier(schemaName)))
	return err
}

package service

import (
	"context"
	"fmt"
	"strings"

	"DBAssistant/pkg/constant"
	"DBAssistant/pkg/executor"
	"DBAssistant/pkg/utils"

	"github.com/emirpasic/gods/maps/linkedhashmap"
)

type schemaColumn struct {
	Name     string
	Type     string
	Nullable string
	Comment  string
	Key      string
	Extra    string
}

type schemaTable struct {
	Name    string
	Comment string
	Columns []schemaColumn
}

type schemaLoader interface {
	Load(ctx context.Context, instanceId, schemaName string) ([]schemaTable, error)
}

type executorSchemaLoader struct{}

// Load 一次连接并批量读取当前库的表和字段，避免逐表打开数据库连接。
func (executorSchemaLoader) Load(ctx context.Context, instanceId, schemaName string) ([]schemaTable, error) {
	if err := utils.ValidateSchemaName(schemaName); err != nil {
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	exec, err := executor.NewExecutor(instanceId, schemaName, constant.ACCOUNT_QUERY_TYPE)
	if err != nil {
		return nil, fmt.Errorf("连接实例失败: %w", err)
	}
	defer exec.Close()

	tableSQL := fmt.Sprintf(
		"SELECT table_name AS tableName, table_comment AS tableComment FROM information_schema.tables WHERE table_schema = %s AND table_type = 'BASE TABLE' ORDER BY table_name",
		utils.QuoteSQLString(schemaName),
	)
	tableRows, err := exec.Query(tableSQL)
	if err != nil {
		return nil, fmt.Errorf("读取表列表失败: %w", err)
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	columnSQL := fmt.Sprintf(
		"SELECT table_name AS tableName, column_name AS columnName, column_type AS columnType, is_nullable AS isNullable, column_comment AS columnComment, column_key AS columnKey, extra AS extra FROM information_schema.columns WHERE table_schema = %s ORDER BY table_name, ordinal_position",
		utils.QuoteSQLString(schemaName),
	)
	columnRows, err := exec.Query(columnSQL)
	if err != nil {
		return nil, fmt.Errorf("读取字段信息失败: %w", err)
	}

	tables := make([]schemaTable, 0, len(tableRows))
	tableIndex := make(map[string]int, len(tableRows))
	for _, row := range tableRows {
		name := rowString(row, "tableName")
		if name == "" {
			continue
		}
		tableIndex[name] = len(tables)
		tables = append(tables, schemaTable{
			Name:    name,
			Comment: rowString(row, "tableComment"),
		})
	}
	for _, row := range columnRows {
		tableName := rowString(row, "tableName")
		index, ok := tableIndex[tableName]
		if !ok {
			continue
		}
		columnName := rowString(row, "columnName")
		if columnName == "" {
			continue
		}
		tables[index].Columns = append(tables[index].Columns, schemaColumn{
			Name:     columnName,
			Type:     rowString(row, "columnType"),
			Nullable: rowString(row, "isNullable"),
			Comment:  rowString(row, "columnComment"),
			Key:      rowString(row, "columnKey"),
			Extra:    rowString(row, "extra"),
		})
	}
	return tables, nil
}

func rowString(row linkedhashmap.Map, key string) string {
	value, ok := row.Get(key)
	if !ok || value == nil {
		return ""
	}
	return strings.TrimSpace(fmt.Sprint(value))
}

package metadata

import (
	"fmt"
	"strconv"
	"strings"

	"DBAssistant/pkg/utils"
)

func (r *Reader) ShowCreateTable(schema, tableName string) (string, error) {
	query := fmt.Sprintf("show create table %s", tableName)
	if schema != "" {
		query = fmt.Sprintf("show create table %s.%s", schema, tableName)
	}
	result, err := r.Query(query)
	if err != nil {
		return "", err
	}
	if len(result) != 1 {
		return "", fmt.Errorf("show create table %s returned %d rows", tableName, len(result))
	}
	for key, value := range result[0] {
		switch strings.ToUpper(key) {
		case "CREATE TABLE", "CREATE VIEW":
			return value.String, nil
		}
	}
	return "", fmt.Errorf("show create table %s did not return a DDL column", tableName)
}

func (r *Reader) ShowDatabases(ignoreSystemDatabase bool) ([]string, error) {
	query := "show databases"
	if ignoreSystemDatabase {
		column := "`Database`"
		if r.IsLowerCaseTableNames() {
			column = "lower(`Database`)"
		}
		query = fmt.Sprintf("show databases where %s not in ('information_schema','performance_schema','mysql','sys','query_rewrite')", column)
	}
	result, err := r.Query(query)
	if err != nil {
		return nil, err
	}
	databases := make([]string, 0, len(result))
	for _, row := range result {
		for key, value := range row {
			if strings.EqualFold(key, "database") {
				databases = append(databases, value.String)
				break
			}
		}
	}
	return databases, nil
}

func (r *Reader) ShowSchemaTables(schema string) ([]string, error) {
	condition := "table_schema = ?"
	query := "select TABLE_NAME from information_schema.tables where " + condition + " and TABLE_TYPE in ('BASE TABLE','SYSTEM VIEW')"
	if r.IsLowerCaseTableNames() {
		schema = strings.ToLower(schema)
		query = "select TABLE_NAME from information_schema.tables where lower(table_schema) = ? and TABLE_TYPE in ('BASE TABLE','SYSTEM VIEW')"
	}
	return r.queryTableNames(query, schema)
}

func (r *Reader) ShowSchemaViews(schema string) ([]string, error) {
	query := "select TABLE_NAME from information_schema.tables where table_schema = ? and TABLE_TYPE = 'VIEW'"
	if r.IsLowerCaseTableNames() {
		schema = strings.ToLower(schema)
		query = "select TABLE_NAME from information_schema.tables where lower(table_schema) = ? and TABLE_TYPE = 'VIEW'"
	}
	return r.queryTableNames(query, schema)
}

func (r *Reader) queryTableNames(query string, schema string) ([]string, error) {
	result, err := r.Query(query, schema)
	if err != nil {
		return nil, err
	}
	tables := make([]string, 0, len(result))
	for _, row := range result {
		for key, value := range row {
			if key == "TABLE_NAME" {
				tables = append(tables, value.String)
				break
			}
		}
	}
	return tables, nil
}

func (r *Reader) ShowTableSizeMB(schema, table string) (float64, error) {
	query := "select (DATA_LENGTH + INDEX_LENGTH)/1024/1024 as Size from information_schema.tables where table_schema = ? and table_name = ?"
	if r.IsLowerCaseTableNames() {
		schema = strings.ToLower(schema)
		table = strings.ToLower(table)
		query = "select (DATA_LENGTH + INDEX_LENGTH)/1024/1024 as Size from information_schema.tables where lower(table_schema) = ? and lower(table_name) = ?"
	}
	result, err := r.Query(query, schema, table)
	if err != nil {
		return 0, err
	}
	if len(result) == 0 {
		return 0, nil
	}
	value := result[0]["Size"]
	if value.String == "" {
		return 0, nil
	}
	size, err := strconv.ParseFloat(value.String, 64)
	if err != nil {
		return 0, fmt.Errorf("parse table size %q: %w", value.String, err)
	}
	return size, nil
}

func (r *Reader) ShowDefaultConfiguration(query, column string) (string, error) {
	result, err := r.Query(query)
	if err != nil {
		return "", err
	}
	if len(result) == 0 {
		return "", nil
	}
	value, ok := result[0][column]
	if !ok {
		return "", nil
	}
	return value.String, nil
}

func (r *Reader) ShowCurrentMaxColumnWidth(tableName, columnName string) (int, error) {
	query := fmt.Sprintf(`SELECT MAX(CHAR_LENGTH(%s)) "max_length" FROM %s`, columnName, tableName)
	result, err := r.Query(query)
	if err != nil {
		return 0, err
	}
	if len(result) != 1 {
		return 0, fmt.Errorf("show max column width returned %d rows", len(result))
	}
	value, ok := result[0]["max_length"]
	if !ok {
		return 0, fmt.Errorf("show max column width did not return max_length")
	}
	return strconv.Atoi(value.String)
}

type TableIndexesInfo struct {
	ColumnName  string
	KeyName     string
	NonUnique   string
	SeqInIndex  string
	Cardinality string
	Null        string
	IndexType   string
	Comment     string
	Expression  string
}

func (r *Reader) GetTableIndexesInfo(schema, tableName string) ([]*TableIndexesInfo, error) {
	query := fmt.Sprintf("SHOW INDEX FROM %s.%s",
		utils.SupplementalQuotationMarks(schema),
		utils.SupplementalQuotationMarks(tableName),
	)
	records, err := r.Query(query)
	if err != nil {
		return nil, err
	}
	result := make([]*TableIndexesInfo, 0, len(records))
	for _, record := range records {
		result = append(result, &TableIndexesInfo{
			ColumnName:  record["Column_name"].String,
			KeyName:     record["Key_name"].String,
			NonUnique:   record["Non_unique"].String,
			SeqInIndex:  record["Seq_in_index"].String,
			Cardinality: record["Cardinality"].String,
			Null:        record["Null"].String,
			IndexType:   record["Index_type"].String,
			Comment:     record["Comment"].String,
			Expression:  record["Expression"].String,
		})
	}
	return result, nil
}

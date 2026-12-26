// DML 表结构规则实现。

package rule

import (
	fmt "fmt"
	slices "slices"
	strconv "strconv"
	strings "strings"

	astutil "DBAssistant/pkg/audit/mysql/internal/rule/astutil"
	keyword "DBAssistant/pkg/audit/mysql/internal/rule/keyword"
	logging "DBAssistant/pkg/logging"

	ast "github.com/pingcap/parser/ast"
	mysql "github.com/pingcap/parser/mysql"
	parserdriver "github.com/pingcap/tidb/types/parser_driver"
)

const (
	DMLIndexedFieldNotNullDefault = "dml_indexed_field_not_null_default"
)

func checkDMLIndexedFieldNotNullDefault(input *RuleHandlerInput) error {

	// 定义匿名函数以提取表约束中的索引字段
	extractIndexesFromConstraints := func(constraints []*ast.Constraint) [][]string {
		indexes := [][]string{}

		for _, constraint := range constraints {
			indexCols := []string{}
			for _, key := range constraint.Keys {
				colName := astutil.GetIndexColName(key)
				if colName != "" {
					indexCols = append(indexCols, colName)
				}
			}
			if len(indexCols) > 0 {
				indexes = append(indexes, indexCols)
			}
		}

		return indexes
	}
	// 检查每个索引字段的约束 是否有NOT NULL 约束
	checkCol := func(createStmt *ast.CreateTableStmt, indexes [][]string) bool {
		for _, indexCols := range indexes {
			for _, colName := range indexCols {
				// 获取列定义
				var columnDef *ast.ColumnDef
				for _, col := range createStmt.Cols {
					if strings.EqualFold(astutil.GetColumnName(col), colName) {
						columnDef = col
						break
					}
				}
				if columnDef == nil {
					continue
				}

				// 检查 NOT NULL 约束
				if !astutil.IsColumnHasOption(columnDef, ast.ColumnOptionNotNull) {
					return true
				}

				// 检查合理的 DEFAULT 值
				defaultOption := astutil.GetColumnOption(columnDef, ast.ColumnOptionDefaultValue)
				if defaultOption != nil {
					// 这里假设合理的 DEFAULT 值是非空且具体化的值，可以根据实际需求调整
					if astutil.IsOptionValIsNull(defaultOption) { // DEFAULT NULL 时，不合理
						return true
					}
				} else { // 不设置DEFAULT
					return true
				}
			}
		}
		return false
	}

	switch stmt := input.Node.(type) {
	case *ast.CreateTableStmt:
		// 处理 "CREATE TABLE..." 语句
		indexes := [][]string{}

		// 从列定义中提取索引字段
		for _, col := range stmt.Cols {
			if astutil.IsColumnHasOption(col, ast.ColumnOptionUniqKey) { // 主键默认not null -- 则忽略：astutil.IsColumnPrimaryKey(col)
				indexes = append(indexes, []string{astutil.GetColumnName(col)})
			}
		}
		// 从表约束中提取索引字段
		indexes = append(indexes, extractIndexesFromConstraints(astutil.GetTableConstraints(stmt.Constraints, astutil.GetIndexConstraintTypes()...))...)
		if checkCol(stmt, indexes) {
			AddResult(input.Res, input.Rule, DMLIndexedFieldNotNullDefault)
			return nil
		}
	case *ast.CreateIndexStmt:
		// 处理 "CREATE INDEX..." 语句

		// 定义匿名函数以从 CreateIndexStmt 中提取列名
		extractColumnNamesFromIndexStmt := func(stmt *ast.CreateIndexStmt) []string {
			columns := []string{}
			for _, key := range stmt.IndexPartSpecifications {
				colName := astutil.GetIndexColName(key)
				if colName != "" {
					columns = append(columns, colName)
				}
			}
			return columns
		}

		// 提取新的索引字段
		newIndexCols := extractColumnNamesFromIndexStmt(stmt)
		indexes := [][]string{}
		indexes = append(indexes, newIndexCols)
		if len(indexes) > 0 {
			createTableStmt, err := astutil.GetCreateTableStmt(input.Ctx, stmt.Table)
			if err != nil {
				logging.Errorf("GetCreateTableStmt failed, sql: %v, error: %v", stmt.Text(), err)
				return err
			}
			if checkCol(createTableStmt, indexes) {
				AddResult(input.Res, input.Rule, DMLIndexedFieldNotNullDefault)
				return nil
			}
		}

	case *ast.AlterTableStmt:
		// 处理 "ALTER TABLE...ADD INDEX..." 语句
		var constraints []*ast.Constraint
		for _, spec := range stmt.Specs {
			if spec.Tp != ast.AlterTableAddConstraint {
				continue
			}
			constraints = append(constraints, spec.Constraint)
		}
		indexes := [][]string{}
		indexes = append(indexes, extractIndexesFromConstraints(astutil.GetTableConstraints(constraints, astutil.GetIndexConstraintTypes()...))...)
		if len(indexes) > 0 {
			createTableStmt, err := astutil.GetCreateTableStmt(input.Ctx, stmt.Table)
			if err != nil {
				logging.Errorf("GetCreateTableStmt failed, sql: %v, error: %v", stmt.Text(), err)
				return err
			}
			if checkCol(createTableStmt, indexes) {
				AddResult(input.Res, input.Rule, DMLIndexedFieldNotNullDefault)
				return nil
			}
		}
	default:
		// 其他类型的语句不处理
		return nil
	}

	return nil
}

const (
	DMLAutoIncrementStartZero = "dml_auto_increment_start_zero"
)

func checkDMLAutoIncrementStartZero(input *RuleHandlerInput) error {
	switch stmt := input.Node.(type) {
	case *ast.CreateTableStmt:
		// "create table"
		if option := astutil.GetTableOption(stmt.Options, ast.TableOptionAutoIncrement); nil != option {
			//"create table ... auto_increment=..."
			if option.UintValue != 0 {
				// the table option "auto increment" is other than 0
				AddResult(input.Res, input.Rule, DMLAutoIncrementStartZero)
				return nil
			}
		}
	case *ast.SetStmt:
		for _, variable := range stmt.Variables {
			// 获取设置的变量名
			varName := variable.Name

			// 确认目标对象为'auto_increment_offset'
			if strings.EqualFold(varName, "auto_increment_offset") {
				if v, ok := variable.Value.(*parserdriver.ValueExpr); ok {
					if v.Datum.GetInt64() > 1 {
						AddResult(input.Res, input.Rule, DMLAutoIncrementStartZero)
						return nil
					}
				}
			}
		}
	}
	return nil
}

const (
	DMLCompositeIndexFieldCountLimit = "dml_composite_index_field_count_limit"
)

func checkDMLCompositeIndexFieldCountLimit(input *RuleHandlerInput) error {
	// get expected param value
	param := input.Rule.Params.GetParam(DefaultSingleParamKeyName)
	if param == nil {
		return fmt.Errorf("param %s not found", DefaultSingleParamKeyName)
	}
	maxColumnCount := param.Int()

	switch stmt := input.Node.(type) {
	case *ast.CreateTableStmt:
		// "create table..."
		constraints := astutil.GetTableConstraints(stmt.Constraints, astutil.GetIndexConstraintTypes()...)

		for _, constraint := range constraints {
			// the table is created with composite index
			if len(constraint.Keys) > maxColumnCount {
				AddResult(input.Res, input.Rule, DMLCompositeIndexFieldCountLimit, maxColumnCount)
				return nil
			}
		}
	case *ast.CreateIndexStmt:
		// "create index..."
		if len(stmt.IndexPartSpecifications) > maxColumnCount {
			AddResult(input.Res, input.Rule, DMLCompositeIndexFieldCountLimit, maxColumnCount)
			return nil
		}
	case *ast.AlterTableStmt:
		// "alter table"
		for _, spec := range astutil.GetAlterTableCommandsByTypes(stmt, ast.AlterTableAddConstraint) {
			// "alter table... add index..."
			constraints := astutil.GetTableConstraints([]*ast.Constraint{spec.Constraint}, astutil.GetIndexConstraintTypes()...)

			for _, constraint := range constraints {
				// the table is created with composite index
				if len(constraint.Keys) > maxColumnCount {
					AddResult(input.Res, input.Rule, DMLCompositeIndexFieldCountLimit, maxColumnCount)
					return nil
				}
			}

		}
	}
	return nil
}

const (
	DMLSingleAutoIncrementField = "dml_single_auto_increment_field"
)

func checkDMLSingleAutoIncrementField(input *RuleHandlerInput) error {
	switch stmt := input.Node.(type) {
	case *ast.CreateTableStmt:
		found := 0

		for _, col := range stmt.Cols {
			if astutil.IsColumnAutoIncrement(col) {
				found++
			}
		}

		if found > 1 {
			AddResult(input.Res, input.Rule, DMLSingleAutoIncrementField)
			return nil
		}
	}
	return nil
}

const (
	DMLTableMustHavePrimaryKey = "dml_table_must_have_primary_key"
)

func checkDMLTableMustHavePrimaryKey(input *RuleHandlerInput) error {
	switch stmt := input.Node.(type) {
	case *ast.CreateTableStmt:
		if stmt.ReferTable != nil {
			return nil
		}

		found := false

		// check primary key in column definition
		for _, col := range stmt.Cols {
			if astutil.IsColumnPrimaryKey(col) {
				found = true
				break
			}
		}

		// check primary key in table constraint
		constraint := astutil.GetTableConstraint(stmt.Constraints, ast.ConstraintPrimaryKey)
		if nil != constraint {
			//this is a table primary key definition
			found = true
		}

		if !found {
			AddResult(input.Res, input.Rule, DMLTableMustHavePrimaryKey)
			return nil
		}
	case *ast.AlterTableStmt:
		dropPrimary := len(astutil.GetAlterTableCommandsByTypes(stmt, ast.AlterTableDropPrimaryKey)) > 0
		if dropPrimary {
			hasAddPrimary := false
			for _, spec := range astutil.GetAlterTableCommandsByTypes(stmt, ast.AlterTableAddConstraint) {
				if spec.Constraint.Tp == ast.ConstraintPrimaryKey {
					hasAddPrimary = true
				}
			}
			if !hasAddPrimary {
				AddResult(input.Res, input.Rule, DMLTableMustHavePrimaryKey)
				return nil
			}
		}

	}
	return nil
}

const (
	DMLMergeAlterTableStatements = "dml_merge_alter_table_statements"
)

func checkDMLMergeAlterTableStatements(input *RuleHandlerInput) error {

	switch stmt := input.Node.(type) {
	case *ast.AlterTableStmt:
		// merge alter table
		info, exist := input.Ctx.GetTableInfo(stmt.Table)
		if exist {
			if info.AlterTables != nil && len(info.AlterTables)+1 > 1 {
				AddResult(input.Res, input.Rule, DMLMergeAlterTableStatements)
			}
		}
	}
	return nil
}

const (
	DMLBigintForDecimal = "dml_bigint_for_decimal"
)

func checkDMLBigintForDecimal(input *RuleHandlerInput) error {
	violateColumns := []*ast.ColumnDef{}
	switch stmt := input.Node.(type) {
	case *ast.CreateTableStmt:
		for _, col := range stmt.Cols {
			if astutil.IsColumnTypeEqual(col, mysql.TypeNewDecimal) {
				violateColumns = append(violateColumns, col)
			}
		}
	case *ast.AlterTableStmt:
		for _, spec := range astutil.GetAlterTableCommandsByTypes(stmt, ast.AlterTableAddColumns, ast.AlterTableChangeColumn, ast.AlterTableModifyColumn) {
			for _, col := range spec.NewColumns {
				if astutil.IsColumnTypeEqual(col, mysql.TypeNewDecimal) {
					violateColumns = append(violateColumns, col)
				}
			}
		}
	default:
		return nil
	}

	if len(violateColumns) > 0 {
		AddResult(input.Res, input.Rule, DMLBigintForDecimal, astutil.JoinColumnNames(violateColumns))
	}
	return nil
}

const (
	DMLSingleCollationPerDatabase = "dml_single_collation_per_database"
)

func checkDMLSingleCollationPerDatabase(input *RuleHandlerInput) error {

	getDefaultCollation := func(defaultCollation string, table *ast.TableName) (string, error) {
		if defaultCollation != "" {
			return defaultCollation, nil
		}
		defaultCollation, err := input.Ctx.GetCollationDatabase(table, "")
		if err != nil {
			logging.Errorf("GetCollationDatabase, fail err: %v", err)
			return "", err
		}
		return defaultCollation, nil
	}

	switch stmt := input.Node.(type) {
	case *ast.CreateTableStmt:
		var defaultCollation string
		var err error

		// "create table ..."
		// get collate in column definition
		for _, col := range stmt.Cols {
			if option := astutil.GetColumnOption(col, ast.ColumnOptionCollate); nil != option {
				defaultCollation, err = getDefaultCollation(defaultCollation, stmt.Table)
				if err != nil {
					return err
				}
				if !strings.EqualFold(defaultCollation, option.StrValue) {
					AddResult(input.Res, input.Rule, DMLSingleCollationPerDatabase)
					return nil
				}
			}
		}

		// get collate in table option
		if option := astutil.GetTableOption(stmt.Options, ast.TableOptionCollate); nil != option {
			defaultCollation, err = getDefaultCollation(defaultCollation, stmt.Table)
			if err != nil {
				return err
			}
			if !strings.EqualFold(defaultCollation, option.StrValue) {
				AddResult(input.Res, input.Rule, DMLSingleCollationPerDatabase)
				return nil
			}
		}

	case *ast.AlterTableStmt:
		var defaultCollation string
		var err error
		// "alter table"
		for _, spec := range stmt.Specs {
			// get collate in column definition
			for _, col := range spec.NewColumns {
				if option := astutil.GetColumnOption(col, ast.ColumnOptionCollate); nil != option {
					defaultCollation, err = getDefaultCollation(defaultCollation, stmt.Table)
					if err != nil {
						return err
					}
					if !strings.EqualFold(defaultCollation, option.StrValue) {
						AddResult(input.Res, input.Rule, DMLSingleCollationPerDatabase)
						return nil
					}
				}
			}

			// get collate in table option
			if option := astutil.GetTableOption(spec.Options, ast.TableOptionCollate); nil != option {
				defaultCollation, err = getDefaultCollation(defaultCollation, stmt.Table)
				if err != nil {
					return err
				}
				if !strings.EqualFold(defaultCollation, option.StrValue) {
					AddResult(input.Res, input.Rule, DMLSingleCollationPerDatabase)
					return nil
				}
			}
		}
	default:
		return nil
	}

	return nil
}

const (
	DMLLargeFieldMustBeNull = "dml_large_field_must_be_null"
)

func checkDMLLargeFieldMustBeNull(input *RuleHandlerInput) error {
	violateColumns := []*ast.ColumnDef{}

	switch stmt := input.Node.(type) {
	case *ast.CreateTableStmt:
		// 遍历 CREATE TABLE 语句中的所有列
		for _, col := range stmt.Cols {
			// 检查列类型是否为 BLOB、TEXT、GEOMETRY 或 JSON
			if astutil.IsColumnTypeEqual(col, append(astutil.GetBlobDbTypes(), mysql.TypeJSON, mysql.TypeGeometry)...) {
				// 检查列是否设置了 NOT NULL 约束
				if astutil.IsColumnHasOption(col, ast.ColumnOptionNotNull) {
					violateColumns = append(violateColumns, col)
				}
			}
		}

	case *ast.AlterTableStmt:
		// 获取 ALTER TABLE 语句中涉及的 MODIFY 和 CHANGE 操作
		alterSpecs := astutil.GetAlterTableCommandsByTypes(stmt, ast.AlterTableAddColumns, ast.AlterTableChangeColumn, ast.AlterTableModifyColumn)
		for _, spec := range alterSpecs {
			for _, col := range spec.NewColumns {
				// 检查列类型是否为 BLOB、TEXT、GEOMETRY 或 JSON
				if astutil.IsColumnTypeEqual(col, append(astutil.GetBlobDbTypes(), mysql.TypeJSON, mysql.TypeGeometry)...) {
					// 检查列是否设置了 NOT NULL 约束
					if astutil.IsColumnHasOption(col, ast.ColumnOptionNotNull) {
						violateColumns = append(violateColumns, col)
					}
				}
			}
		}

	default:
		// 其他类型的 SQL 语句不处理
		return nil
	}

	// 如果存在违反规则的列，记录违规结果
	if len(violateColumns) > 0 {
		AddResult(input.Res, input.Rule, DMLLargeFieldMustBeNull)
	}
	return nil
}

const (
	DMLCharLengthUseVarchar = "dml_char_length_use_varchar"
)

func checkDMLCharLengthUseVarchar(input *RuleHandlerInput) error {
	// get expected param value
	param := input.Rule.Params.GetParam(DefaultSingleParamKeyName)
	if param == nil {
		return fmt.Errorf("param %s not found", DefaultSingleParamKeyName)
	}

	threshold := param.Int()
	violateColumns := []*ast.ColumnDef{}
	switch stmt := input.Node.(type) {
	case *ast.CreateTableStmt:
		for _, col := range stmt.Cols {
			if astutil.IsColumnTypeEqual(col, mysql.TypeString) && astutil.GetColumnWidth(col) > threshold {
				violateColumns = append(violateColumns, col)
			}
		}
	case *ast.AlterTableStmt:
		for _, spec := range astutil.GetAlterTableCommandsByTypes(stmt, ast.AlterTableAddColumns, ast.AlterTableChangeColumn, ast.AlterTableModifyColumn) {
			for _, col := range spec.NewColumns {
				if astutil.IsColumnTypeEqual(col, mysql.TypeString) && astutil.GetColumnWidth(col) > threshold {
					violateColumns = append(violateColumns, col)
				}
			}
		}
	}

	if len(violateColumns) > 0 {
		AddResult(input.Res, input.Rule, DMLCharLengthUseVarchar, astutil.JoinColumnNames(violateColumns))
	}
	return nil
}

const (
	DMLAvoidSetEnum = "dml_avoid_set_enum"
)

func checkDMLAvoidSetEnum(input *RuleHandlerInput) error {

	// 确保输入的节点不为空
	if input.Node == nil {
		return nil
	}

	// 遍历所有SQL语句
	switch stmt := input.Node.(type) {
	case *ast.CreateTableStmt:
		// 处理 CREATE TABLE 语句
		for _, column := range stmt.Cols {
			if astutil.IsColumnTypeEqual(column, mysql.TypeEnum, mysql.TypeSet) {
				AddResult(input.Res, input.Rule, DMLAvoidSetEnum)
				return nil
			}
		}
	case *ast.AlterTableStmt:
		// 处理 ALTER TABLE 语句
		for _, spec := range stmt.Specs {
			switch spec.Tp {
			case ast.AlterTableAddColumns, ast.AlterTableModifyColumn, ast.AlterTableChangeColumn:
				for _, column := range spec.NewColumns {
					if astutil.IsColumnTypeEqual(column, mysql.TypeEnum, mysql.TypeSet) {
						AddResult(input.Res, input.Rule, DMLAvoidSetEnum)
						return nil
					}
				}
			}
		}
	}

	return nil
}

const (
	DMLColumnCountLimit = "dml_column_count_limit"
)

func checkDMLColumnCountLimit(input *RuleHandlerInput) error {
	param := input.Rule.Params.GetParam(DefaultSingleParamKeyName)
	if param == nil {
		return fmt.Errorf("param %s not found", DefaultSingleParamKeyName)
	}
	threshold, err := strconv.Atoi(param.Value)
	if err != nil {
		return fmt.Errorf("param should be an integer, got: %v", param.Value)
	}

	switch stmt := input.Node.(type) {
	case *ast.CreateTableStmt:
		if len(stmt.Cols) > threshold {
			AddResult(input.Res, input.Rule, DMLColumnCountLimit)
			return nil
		}
	case *ast.AlterTableStmt:
		num := len(astutil.GetAlterTableCommandsByTypes(stmt, ast.AlterTableAddColumns)) - len(astutil.GetAlterTableCommandsByTypes(stmt, ast.AlterTableDropColumn))
		createTable, err := astutil.GetCreateTableStmt(input.Ctx, stmt.Table)
		if err != nil {
			logging.Errorf("GetCreateTableStmt failed, sql: %v, error: %v", stmt.Text(), err)
			return err
		}
		if len(createTable.Cols)+num > threshold {
			AddResult(input.Res, input.Rule, DMLColumnCountLimit)
			return nil
		}
	}

	return nil
}

const (
	DMLFieldMustBeNotNull = "dml_field_must_be_not_null"
)

func checkDMLFieldMustBeNotNull(input *RuleHandlerInput) error {

	switch stmt := input.Node.(type) {
	case *ast.CreateTableStmt:
		for _, col := range stmt.Cols {
			if !astutil.IsColumnHasOption(col, ast.ColumnOptionNotNull) {
				AddResult(input.Res, input.Rule, DMLFieldMustBeNotNull)
				return nil
			}
		}
	case *ast.AlterTableStmt:
		for _, spec := range astutil.GetAlterTableCommandsByTypes(stmt, ast.AlterTableAddColumns, ast.AlterTableModifyColumn, ast.AlterTableChangeColumn) {
			for _, col := range spec.NewColumns {
				if !astutil.IsColumnHasOption(col, ast.ColumnOptionNotNull) {
					AddResult(input.Res, input.Rule, DMLFieldMustBeNotNull)
					return nil
				}
			}
		}
	}
	return nil
}

const (
	DMLSecondaryIndexCountLimit = "dml_secondary_index_count_limit"
)

func checkDMLSecondaryIndexCountLimit(input *RuleHandlerInput) error {
	// 获取数值类型的规则参数
	param := input.Rule.Params.GetParam(DefaultSingleParamKeyName)
	if param == nil {
		return fmt.Errorf("param %s not found", DefaultSingleParamKeyName)
	}

	maxIndexCount := param.Int()
	if maxIndexCount <= 0 {
		return fmt.Errorf("param value should be greater than 0")
	}

	indexCount := 0
	secondaryIndexes := []ast.ConstraintType{
		ast.ConstraintKey,
		ast.ConstraintIndex,
		ast.ConstraintUniq,
		ast.ConstraintUniqKey,
		ast.ConstraintUniqIndex,
		ast.ConstraintFulltext,
		ast.ConstraintSpatial,
	}
	switch stmt := input.Node.(type) {
	case *ast.CreateTableStmt:
		// 处理 "CREATE TABLE..." 语句
		// 统计 CREATE TABLE 语句中定义的二级索引数量
		constraints := astutil.GetTableConstraints(stmt.Constraints, secondaryIndexes...)
		indexCount = len(constraints)

		// 检查索引计数是否超过最大允许值
		if indexCount > maxIndexCount {
			AddResult(input.Res, input.Rule, DMLSecondaryIndexCountLimit)

		}

	case *ast.AlterTableStmt:
		// 处理 "ALTER TABLE..." 语句
		// 统计 ALTER TABLE ... ADD/MODIFY/CHANGE 语句中新增的二级索引数量
		var alterConstraints []*ast.Constraint
		for _, spec := range astutil.GetAlterTableCommandsByTypes(stmt, ast.AlterTableAddConstraint, ast.AlterTableModifyColumn, ast.AlterTableChangeColumn) {
			if spec.Constraint != nil {
				alterConstraints = append(alterConstraints, spec.Constraint)
			}
		}
		alterSecondaryConstraints := astutil.GetTableConstraints(alterConstraints, secondaryIndexes...)

		// 获取现有的二级索引数
		createTable, err := astutil.GetCreateTableStmt(input.Ctx, stmt.Table)
		if err != nil {
			logging.Errorf("GetCreateTableStmt failed, sql: %v, error: %v", stmt.Text(), err)
			return err
		}
		constraints := astutil.GetTableConstraints(createTable.Constraints, secondaryIndexes...)
		indexCount = len(alterSecondaryConstraints) + len(constraints)
		// 检查索引计数是否超过最大允许值
		if indexCount > maxIndexCount {
			AddResult(input.Res, input.Rule, DMLSecondaryIndexCountLimit)
			return nil
		}

	case *ast.CreateIndexStmt:
		// 处理 "CREATE INDEX..." 语句
		// 每个 CREATE INDEX 语句只创建一个二级索引
		// 获取现有的二级索引数
		createTable, err := astutil.GetCreateTableStmt(input.Ctx, stmt.Table)
		if err != nil {
			logging.Errorf("GetCreateTableStmt failed, sql: %v, error: %v", stmt.Text(), err)
			return err
		}
		constraints := astutil.GetTableConstraints(createTable.Constraints, secondaryIndexes...)
		indexCount = 1 + len(constraints)
		// 检查索引计数是否超过最大允许值
		if indexCount > maxIndexCount {
			AddResult(input.Res, input.Rule, DMLSecondaryIndexCountLimit)
			return nil
		}

	default:
		// 其他类型的语句不处理
		return nil
	}
	return nil
}

const (
	DMLNormalIndexFixedPrefix = "dml_normal_index_fixed_prefix"
)

func checkDMLNormalIndexFixedPrefix(input *RuleHandlerInput) error {
	// 获取规则参数中的固定前缀
	param := input.Rule.Params.GetParam(DefaultSingleParamKeyName)
	if param == nil {
		return fmt.Errorf("param %s not found", DefaultSingleParamKeyName)
	}
	requiredPrefix := param.String()

	switch stmt := input.Node.(type) {
	case *ast.AlterTableStmt:
		renameto_map := make(map[string]string) /*oldIndexName, newIndexName*/

		// 检查ALTER语句中的各个语法节点
		for _, spec := range stmt.Specs {
			// alter table ... ADD index
			if astutil.IsAlterTableCommand(spec, ast.AlterTableAddConstraint) && spec.Constraint.Tp == ast.ConstraintIndex {
				if !strings.HasPrefix(spec.Constraint.Name, requiredPrefix) {
					AddResult(input.Res, input.Rule, DMLNormalIndexFixedPrefix)
					return nil
				}
				// alter table ... RENAME index ....
			} else if astutil.IsAlterTableCommand(spec, ast.AlterTableRenameIndex) {
				renameto_map[spec.FromKey.String()] = spec.ToKey.String()
			}
		}
		if len(renameto_map) > 0 {
			// 获取获取表的信息
			createTableStmt, err := astutil.GetCreateTableStmt(input.Ctx, stmt.Table)
			if err != nil {
				logging.Errorf("GetCreateTableStmt failed, sql: %v, error: %v", stmt.Text(), err)
				return err
			}

			// 检查表中的index
			constraints := astutil.GetTableConstraints(createTableStmt.Constraints, ast.ConstraintIndex)
			if len(constraints) > 0 {
				for _, constraint := range constraints { // origin index name
					if newIndexName, ok := renameto_map[constraint.Name]; ok {
						if !strings.HasPrefix(newIndexName, requiredPrefix) {
							AddResult(input.Res, input.Rule, DMLNormalIndexFixedPrefix)
							return nil
						}
					}
				}
			}
		}
	case *ast.CreateTableStmt:
		// index
		for _, constraint := range stmt.Constraints {
			if constraint.Tp == ast.ConstraintIndex {
				if !strings.HasPrefix(constraint.Name, requiredPrefix) {
					AddResult(input.Res, input.Rule, DMLNormalIndexFixedPrefix)
					return nil
				}
			}
		}
	case *ast.CreateIndexStmt:
		if stmt.KeyType == ast.IndexKeyTypeNone {
			if !strings.HasPrefix(stmt.IndexName, requiredPrefix) {
				AddResult(input.Res, input.Rule, DMLNormalIndexFixedPrefix)
				return nil
			}
		}
	default:
		return nil
	}
	return nil
}

const (
	DMLUniqueIndexFixedPrefix = "dml_unique_index_fixed_prefix"
)

func checkDMLUniqueIndexFixedPrefix(input *RuleHandlerInput) error {
	// 获取规则参数中的固定前缀
	param := input.Rule.Params.GetParam(DefaultSingleParamKeyName)
	if param == nil {
		return fmt.Errorf("param %s not found", DefaultSingleParamKeyName)
	}
	requiredPrefix := param.String()

	switch stmt := input.Node.(type) {
	case *ast.AlterTableStmt:
		renameto_map := make(map[string]string) /*oldIndexName, newIndexName*/

		// 检查ALTER语句中的各个语法节点
		for _, spec := range stmt.Specs {
			// alter table ... ADD UNIQUE index
			if astutil.IsAlterTableCommand(spec, ast.AlterTableAddConstraint) &&
				(spec.Constraint.Tp == ast.ConstraintUniq || spec.Constraint.Tp == ast.ConstraintUniqIndex) {
				if !strings.HasPrefix(spec.Constraint.Name, requiredPrefix) {
					AddResult(input.Res, input.Rule, DMLUniqueIndexFixedPrefix)
					return nil
				}
				// alter table ... RENAME index ....
			} else if astutil.IsAlterTableCommand(spec, ast.AlterTableRenameIndex) {
				renameto_map[spec.FromKey.String()] = spec.ToKey.String()
			}
		}
		if len(renameto_map) > 0 {
			// 获取获取表的信息
			createTableStmt, err := astutil.GetCreateTableStmt(input.Ctx, stmt.Table)
			if err != nil {
				logging.Errorf("GetCreateTableStmt failed, sql: %v, error: %v", stmt.Text(), err)
				return err
			}

			// 检查表中的index
			constraints := astutil.GetTableConstraints(createTableStmt.Constraints, ast.ConstraintUniqIndex, ast.ConstraintUniq)
			if len(constraints) > 0 {
				for _, constraint := range constraints { // origin index name
					if newIndexName, ok := renameto_map[constraint.Name]; ok {
						if !strings.HasPrefix(newIndexName, requiredPrefix) {
							AddResult(input.Res, input.Rule, DMLUniqueIndexFixedPrefix)
							return nil
						}
					}
				}
			}
		}
	case *ast.CreateTableStmt:
		// UNIQUE index
		for _, constraint := range stmt.Constraints {
			if constraint.Tp == ast.ConstraintUniq || constraint.Tp == ast.ConstraintUniqIndex {
				if !strings.HasPrefix(constraint.Name, requiredPrefix) {
					AddResult(input.Res, input.Rule, DMLUniqueIndexFixedPrefix)
					return nil
				}
			}
		}
	case *ast.CreateIndexStmt:
		if stmt.KeyType == ast.IndexKeyTypeNone {
			if !strings.HasPrefix(stmt.IndexName, requiredPrefix) {
				AddResult(input.Res, input.Rule, DMLUniqueIndexFixedPrefix)
				return nil
			}
		}
	default:
		return nil
	}
	return nil
}

const (
	DMLTemporaryTableFixedPrefix = "dml_temporary_table_fixed_prefix"
)

func checkDMLTemporaryTableFixedPrefix(input *RuleHandlerInput) error {
	// get expected param value
	param := input.Rule.Params.GetParam(DefaultSingleParamKeyName)
	if param == nil {
		return fmt.Errorf("param %s not found", DefaultSingleParamKeyName)
	}

	requiredPrefix := param.String()

	switch stmt := input.Node.(type) {
	case *ast.CreateTableStmt:
		// 检查是否为临时表
		if stmt.IsTemporary {
			// 检查表名是否包含固定前缀
			if !strings.HasPrefix(stmt.Table.Name.String(), requiredPrefix) {
				AddResult(input.Res, input.Rule, DMLTemporaryTableFixedPrefix)
			}
		}

	case *ast.AlterTableStmt:
		// 检查是否包含RENAME关键字
		if specs := astutil.GetAlterTableCommandsByTypes(stmt, ast.AlterTableRenameTable); len(specs) > 0 {
			// 检查目标对象是否为临时表
			isTemp, err := astutil.IsTemporaryTable(input.Ctx, stmt.Table)
			if err != nil {
				return fmt.Errorf("failed to check if table is temporary: %s", err)
			}
			if isTemp {
				// 检查新表名是否包含固定前缀
				for _, spec := range specs {
					if !strings.HasPrefix(spec.NewTable.Name.String(), requiredPrefix) {
						AddResult(input.Res, input.Rule, DMLTemporaryTableFixedPrefix)
					}
				}
			}
		}
	}

	return nil
}

const (
	DMLAvoidReservedKeywordName = "dml_avoid_reserved_keyword_name"
)

func checkDMLAvoidReservedKeywordName(input *RuleHandlerInput) error {
	objectNames := []string{}

	switch stmt := input.Node.(type) {
	case *ast.CreateDatabaseStmt:
		// schema
		objectNames = append(objectNames, stmt.Name)
	case *ast.CreateTableStmt:
		// table
		objectNames = append(objectNames, stmt.Table.Name.String())
		// column
		for _, col := range stmt.Cols {
			objectNames = append(objectNames, col.Name.Name.String())
		}
		// index
		for _, constraint := range stmt.Constraints {
			switch constraint.Tp {
			case ast.ConstraintUniqKey, ast.ConstraintKey, ast.ConstraintUniqIndex, ast.ConstraintIndex:
				objectNames = append(objectNames, constraint.Name)
			}
		}
	case *ast.CreateViewStmt:
		objectNames = append(objectNames, stmt.ViewName.Name.String())
	case *ast.CreateIndexStmt:
		objectNames = append(objectNames, stmt.IndexName)
	case *ast.CreateUserStmt:
		for _, spec := range stmt.Specs {
			objectNames = append(objectNames, spec.User.Username)
		}
	case *ast.AlterTableStmt:
		for _, spec := range stmt.Specs {
			switch spec.Tp {
			case ast.AlterTableRenameTable:
				// rename table
				objectNames = append(objectNames, spec.NewTable.Name.String())
			case ast.AlterTableAddColumns:
				// new column
				for _, col := range spec.NewColumns {
					objectNames = append(objectNames, col.Name.Name.String())
				}
			case ast.AlterTableChangeColumn:
				// rename column
				for _, col := range spec.NewColumns {
					objectNames = append(objectNames, col.Name.Name.String())
				}
			case ast.AlterTableAddConstraint:
				objectNames = append(objectNames, spec.Constraint.Name)
			case ast.AlterTableRenameIndex:
				objectNames = append(objectNames, spec.ToKey.String())
			}
		}
	case *ast.RenameTableStmt:
		for _, totable := range stmt.TableToTables {
			objectNames = append(objectNames, totable.NewTable.Name.String())
		}
	case *ast.UnparsedStmt:
		stmtPreifx := strings.ToUpper(input.Node.Text())
		if strings.HasPrefix(stmtPreifx, "CREATE") {
			// create event ...
			match1 := createEventReg.FindStringSubmatch(input.Node.Text())
			if len(match1) > 1 {
				objectNames = append(objectNames, match1[1])
				break
			}
		} else if strings.HasPrefix(stmtPreifx, "ALTER") {
			// alter event ...
			match2 := alterEventReg.FindStringSubmatch(input.Node.Text())
			if len(match2) > 2 {
				objectNames = append(objectNames, match2[2])
				break
			}
		} else if strings.HasPrefix(stmtPreifx, "RENAME") {
			// https://dev.mysql.com/doc/refman/8.4/en/rename-user.html
			// rename user old_user to new_user [,old_user to new_user] ...
			match3 := renameUserReg1.MatchString(input.Node.Text())
			if match3 {
				matches4 := renameUserReg2.FindAllStringSubmatch(input.Node.Text(), -1)
				for _, match := range matches4 {
					if len(match) > 1 {
						objectNames = append(objectNames, match[1])
					}
				}
				break
			}
		}
	}
	// Supplement the missing
	reservedWords2 := []string{"VIEW", "EVENT", "EVENTS", "USER", "FUNCTION"}
	// 数据库对象命名禁止使用保留字
	for _, name := range objectNames {
		if name == "" {
			continue
		}

		//fmt.Printf("....name: '%s'", strings.ToUpper(name))
		if _, contains := keyword.ReservedKeywords[strings.ToUpper(name)]; contains {
			AddResult(input.Res, input.Rule, DMLAvoidReservedKeywordName)
			break
		}

		if astutil.IsStrInSlice(strings.ToUpper(name), reservedWords2) {
			AddResult(input.Res, input.Rule, DMLAvoidReservedKeywordName)
			break
		}
	}
	return nil
}

const (
	DMLPrimaryKeyNoAutoIncrement = "dml_primary_key_no_auto_increment"
)

func checkDMLPrimaryKeyNoAutoIncrement(input *RuleHandlerInput) error {

	checkViolation := func(stmt *ast.AlterTableStmt, currentCol string,
		createTableStmt *ast.CreateTableStmt, isPrimaryKey bool, isAutoIncrement bool) bool {
		var err error
		if isPrimaryKey && isAutoIncrement {
			AddResult(input.Res, input.Rule, DMLPrimaryKeyNoAutoIncrement)
			return true
		} else if isPrimaryKey {
			// 当前设置为主键，在线检查原来是否有isAutoIncrement
			if createTableStmt == nil {
				createTableStmt, err = astutil.GetCreateTableStmt(input.Ctx, stmt.Table)
				if err != nil {
					logging.Errorf("GetCreateTableStmt failed, sql: %v, error: %v", stmt.Text(), err)
					return true
				}
			}

			for _, col := range createTableStmt.Cols {
				if strings.EqualFold(col.Name.Name.String(), currentCol) && astutil.IsColumnAutoIncrement(col) {
					AddResult(input.Res, input.Rule, DMLPrimaryKeyNoAutoIncrement)
					return true
				}
			}
		} else if isAutoIncrement {
			// 当前设置为isAutoIncrement，检查原来是不是主键
			if createTableStmt == nil {
				createTableStmt, err = astutil.GetCreateTableStmt(input.Ctx, stmt.Table)
				if err != nil {
					logging.Errorf("GetCreateTableStmt failed, sql: %v, error: %v", stmt.Text(), err)
					return true
				}
			}
			for _, col := range createTableStmt.Cols {
				if strings.EqualFold(col.Name.Name.String(), currentCol) && astutil.IsColumnPrimaryKey(col) {
					AddResult(input.Res, input.Rule, DMLPrimaryKeyNoAutoIncrement)
					return true
				}
			}
		}
		return false
	}

	switch stmt := input.Node.(type) {
	case *ast.CreateTableStmt:
		for _, col := range stmt.Cols {
			if astutil.IsColumnPrimaryKey(col) && astutil.IsColumnAutoIncrement(col) {
				AddResult(input.Res, input.Rule, DMLPrimaryKeyNoAutoIncrement)
				return nil
			}
		}
		for _, constraint := range stmt.Constraints {
			if constraint.Tp == ast.ConstraintPrimaryKey {
				for _, key := range constraint.Keys {
					colName := astutil.GetIndexColName(key)
					for _, col := range stmt.Cols {
						if strings.EqualFold(astutil.GetColumnName(col), colName) && astutil.IsColumnAutoIncrement(col) {
							AddResult(input.Res, input.Rule, DMLPrimaryKeyNoAutoIncrement)
							return nil
						}
					}
				}
			}
		}
	case *ast.AlterTableStmt:
		var createTableStmt *ast.CreateTableStmt
		for _, spec := range stmt.Specs {

			isPrimaryKey := false
			isAutoIncrement := false

			// ADD col ..
			if astutil.IsAlterTableCommand(spec, ast.AlterTableAddColumns) {
				newCol := spec.NewColumns[0]
				for _, op := range newCol.Options {
					if op.Tp == ast.ColumnOptionAutoIncrement {
						isAutoIncrement = true
					} else if op.Tp == ast.ColumnOptionPrimaryKey {
						isPrimaryKey = true
					}
				}
				if checkViolation(stmt, newCol.Name.Name.String(), createTableStmt, isPrimaryKey, isAutoIncrement) {
					return nil
				}
				// Modify/Change col ..
			} else if astutil.IsAlterTableCommand(spec, ast.AlterTableModifyColumn) || astutil.IsAlterTableCommand(spec, ast.AlterTableChangeColumn) {
				newCol := spec.NewColumns[0]
				for _, op := range newCol.Options {
					if op.Tp == ast.ColumnOptionAutoIncrement {
						isAutoIncrement = true
					} else if op.Tp == ast.ColumnOptionPrimaryKey {
						isPrimaryKey = true
					}
				}
				if checkViolation(stmt, newCol.Name.Name.String(), createTableStmt, isPrimaryKey, isAutoIncrement) {
					return nil
				}
				// ADD PrimaryKey
			} else if astutil.IsAlterTableCommand(spec, ast.AlterTableAddConstraint) {
				if spec.Constraint.Tp == ast.ConstraintPrimaryKey {
					isPrimaryKey = true
					for _, key := range spec.Constraint.Keys {
						if checkViolation(stmt, key.Column.Name.String(), createTableStmt, isPrimaryKey, isAutoIncrement) {
							return nil
						}
					}

				}
			}
		}
	default:
		return nil
	}
	return nil
}

const (
	DMLPrimaryKeyWithAutoIncrement = "dml_primary_key_with_auto_increment"
)

func checkDMLPrimaryKeyWithAutoIncrement(input *RuleHandlerInput) error {
	checkViolation := func(stmt *ast.AlterTableStmt, currentCol string,
		createTableStmt *ast.CreateTableStmt, isPrimaryKey bool, isAutoIncrement bool, isOnline bool) bool {
		var err error
		if isPrimaryKey {
			if isOnline {
				// 在线查询, 原来是否有AutoIncrement
				if createTableStmt == nil {
					createTableStmt, err = astutil.GetCreateTableStmt(input.Ctx, stmt.Table)
					if err != nil {
						logging.Errorf("GetCreateTableStmt failed, sql: %v, error: %v", stmt.Text(), err)
						return true
					}
				}

				for _, col := range createTableStmt.Cols {
					if strings.EqualFold(col.Name.Name.String(), currentCol) && !astutil.IsColumnAutoIncrement(col) {
						AddResult(input.Res, input.Rule, DMLPrimaryKeyWithAutoIncrement)
						return true
					}
				}
			} else if !isAutoIncrement {
				AddResult(input.Res, input.Rule, DMLPrimaryKeyWithAutoIncrement)
				return true
			}
		}
		return false
	}

	switch stmt := input.Node.(type) {
	case *ast.CreateTableStmt:
		for _, col := range stmt.Cols {
			if astutil.IsColumnPrimaryKey(col) && !astutil.IsColumnAutoIncrement(col) {
				AddResult(input.Res, input.Rule, DMLPrimaryKeyWithAutoIncrement)
				return nil
			}
		}
		for _, constraint := range stmt.Constraints {
			if constraint.Tp == ast.ConstraintPrimaryKey {
				for _, key := range constraint.Keys {
					colName := astutil.GetIndexColName(key)
					for _, col := range stmt.Cols {
						if strings.EqualFold(astutil.GetColumnName(col), colName) && !astutil.IsColumnAutoIncrement(col) {
							AddResult(input.Res, input.Rule, DMLPrimaryKeyWithAutoIncrement)
							return nil
						}
					}
				}
			}
		}
	case *ast.AlterTableStmt:
		var createTableStmt *ast.CreateTableStmt
		for _, spec := range stmt.Specs {

			isPrimaryKey := false
			isAutoIncrement := false

			// ADD col ..
			if astutil.IsAlterTableCommand(spec, ast.AlterTableAddColumns) {
				newCol := spec.NewColumns[0]
				for _, op := range newCol.Options {
					if op.Tp == ast.ColumnOptionAutoIncrement {
						isAutoIncrement = true
					} else if op.Tp == ast.ColumnOptionPrimaryKey {
						isPrimaryKey = true
					}
				}
				if checkViolation(stmt, newCol.Name.Name.String(), createTableStmt, isPrimaryKey, isAutoIncrement, false) {
					return nil
				}
				// Modify/Change col ..
			} else if astutil.IsAlterTableCommand(spec, ast.AlterTableModifyColumn) || astutil.IsAlterTableCommand(spec, ast.AlterTableChangeColumn) {
				newCol := spec.NewColumns[0]
				isOnline := true
				for _, op := range newCol.Options {
					if op.Tp == ast.ColumnOptionAutoIncrement {
						isAutoIncrement = true
						isOnline = false
					} else if op.Tp == ast.ColumnOptionPrimaryKey {
						isPrimaryKey = true
					}
				}
				if checkViolation(stmt, newCol.Name.Name.String(), createTableStmt, isPrimaryKey, isAutoIncrement, isOnline) {
					return nil
				}
				// ADD PrimaryKey
			} else if astutil.IsAlterTableCommand(spec, ast.AlterTableAddConstraint) {
				if spec.Constraint.Tp == ast.ConstraintPrimaryKey {
					isPrimaryKey = true
					for _, key := range spec.Constraint.Keys {
						if checkViolation(stmt, key.Column.Name.String(), createTableStmt, isPrimaryKey, isAutoIncrement, true) {
							return nil
						}
					}

				}
			}
		}
	default:
		return nil
	}
	return nil
}

const (
	DMLPrimaryKeyUnsignedBigint = "dml_primary_key_unsigned_bigint"
)

func checkDMLPrimaryKeyUnsignedBigint(input *RuleHandlerInput) error {
	// 初始化违规列的列表
	violateColumns := []*ast.ColumnDef{}

	// 定义BIGINT的数据类型标识，假设mysql.TypeLonglong代表BIGINT
	bigintType := mysql.TypeLonglong

	switch stmt := input.Node.(type) {
	case *ast.CreateTableStmt:
		// 遍历所有列定义
		for _, col := range stmt.Cols {
			// 检查是否为主键字段
			if astutil.IsColumnPrimaryKey(col) {
				// 检查数据类型是否为 BIGINT
				if astutil.IsColumnTypeEqual(col, bigintType) {
					// 检查是否未被定义为 UNSIGNED
					if !mysql.HasUnsignedFlag(col.Tp.Flag) {
						// 如果满足所有条件，记录为违规列
						AddResult(input.Res, input.Rule, DMLPrimaryKeyUnsignedBigint)
						return nil
					}
				}
			}
		}
		constantPrimaryKey := astutil.GetTableConstraints(stmt.Constraints, ast.ConstraintPrimaryKey)
		if len(constantPrimaryKey) > 0 {
			for _, key := range constantPrimaryKey[0].Keys {
				for _, col := range stmt.Cols {
					if key.Column.Name.L == col.Name.Name.L {
						if astutil.IsColumnTypeEqual(col, bigintType) {
							if !mysql.HasUnsignedFlag(col.Tp.Flag) {
								// 如果满足所有条件，记录为违规列
								AddResult(input.Res, input.Rule, DMLPrimaryKeyUnsignedBigint)
								return nil
							}
						}
					}
				}
			}
		}

	case *ast.AlterTableStmt:
		// 获取所有涉及列添加、修改或更改的操作
		alterSpecs := astutil.GetAlterTableCommandsByTypes(
			stmt,
			ast.AlterTableAddColumns,
			ast.AlterTableModifyColumn,
			ast.AlterTableChangeColumn,
		)

		for _, spec := range alterSpecs {
			// 遍历所有新的列定义
			for _, newCol := range spec.NewColumns {
				// 检查是否为主键字段
				if astutil.IsColumnPrimaryKey(newCol) {
					// 检查数据类型是否为 BIGINT
					if astutil.IsColumnTypeEqual(newCol, bigintType) {
						// 检查是否未被定义为 UNSIGNED
						if !mysql.HasUnsignedFlag(newCol.Tp.Flag) {
							// 如果满足所有条件，记录为违规列
							AddResult(input.Res, input.Rule, DMLPrimaryKeyUnsignedBigint)
							return nil
						}
					}
				}
			}
		}

	default:
		// 非 CREATE TABLE 或 ALTER TABLE 语句，不处理
		return nil
	}

	// 如果存在任何违规列，则报告规则违规
	if len(violateColumns) > 0 {
		AddResult(input.Res, input.Rule, DMLPrimaryKeyUnsignedBigint, astutil.JoinColumnNames(violateColumns))
	}

	return nil
}

const (
	DMLUseInnodbEngine = "dml_use_innodb_engine"
)

func checkDMLUseInnodbEngine(input *RuleHandlerInput) error {
	expectEngine := "InnoDB"
	switch stmt := input.Node.(type) {
	case *ast.CreateTableStmt:
		// 检查 CREATE TABLE 语句中是否包含 ENGINE 选项
		engineOption := astutil.GetTableOption(stmt.Options, ast.TableOptionEngine)
		if engineOption == nil {
			// 若未包含 ENGINE 选项，获取 default_storage_engine 参数
			defaultEngine, err := input.Ctx.GetSchemaEngine(stmt.Table, stmt.Table.Schema.L)
			if err != nil {
				logging.Errorf("GetCreateTableStmt failed, sql: %v, error: %v", stmt.Text(), err)
				return err
			}
			// 验证 default_storage_engine 是否为 InnoDB
			if !strings.EqualFold(defaultEngine, expectEngine) {
				// default_storage_engine 不是 InnoDB，记录该 SQL
				AddResult(input.Res, input.Rule, DMLUseInnodbEngine)
				return nil
			}
		} else {
			// ENGINE 选项存在，检查是否为 InnoDB
			if !strings.EqualFold(engineOption.StrValue, expectEngine) {
				// ENGINE 不是 InnoDB 或包含其他引擎节点，记录该 SQL
				AddResult(input.Res, input.Rule, DMLUseInnodbEngine)
				return nil
			}
		}
	case *ast.AlterTableStmt:
		// 检查 ALTER TABLE 语句中是否包含 ENGINE 选项
		tableOptions := []*ast.TableOption{}
		for _, spec := range stmt.Specs {
			if len(spec.Options) > 0 {
				tableOptions = append(tableOptions, spec.Options...)
			}
		}
		engineOption := astutil.GetTableOption(tableOptions, ast.TableOptionEngine)
		if engineOption != nil {
			// ENGINE 选项存在，检查是否为 InnoDB
			if !strings.EqualFold(engineOption.StrValue, expectEngine) {
				// ENGINE 不是 InnoDB 或包含其他引擎节点，记录该 SQL
				AddResult(input.Res, input.Rule, DMLUseInnodbEngine)
			}
		}
	}
	return nil
}

const (
	DMLAvoidPartitionTable = "dml_avoid_partition_table"
)

func checkDMLAvoidPartitionTable(input *RuleHandlerInput) error {
	// 确保 input.Node 是有效的语法树节点
	if input.Node == nil {
		return fmt.Errorf("input.Node is nil")
	}

	switch stmt := input.Node.(type) {
	case *ast.CreateTableStmt:
		// 检查 CREATE TABLE 语句中的分区定义
		if stmt.Partition != nil {
			AddResult(input.Res, input.Rule, DMLAvoidPartitionTable)
		}
	case *ast.AlterTableStmt:
		// 检查 ALTER TABLE 语句中的分区修改
		for _, spec := range stmt.Specs {
			if len(spec.PartitionNames) > 0 || len(spec.PartDefinitions) > 0 || spec.Partition != nil {
				AddResult(input.Res, input.Rule, DMLAvoidPartitionTable)
				break
			}
		}
	default:
		return nil
	}
	return nil
}

const (
	DMLTransactionIsolationReadCommitted = "dml_transaction_isolation_read_committed"
)

func checkDMLTransactionIsolationReadCommitted(input *RuleHandlerInput) error {
	switch stmt := input.Node.(type) {
	case *ast.SetStmt:
		for _, variable := range stmt.Variables {
			if slices.Contains([]string{"tx_isolation", "tx_isolation_one_shot", "transaction_isolation"}, variable.Name) {
				switch node := variable.Value.(type) {
				case *parserdriver.ValueExpr:
					if node.Datum.GetString() != ast.ReadCommitted {
						AddResult(input.Res, input.Rule, DMLTransactionIsolationReadCommitted)
						return nil
					}
				}
			}
		}
	}
	return nil
}

const (
	DMLUniqueIndexNameFormat = "dml_unique_index_name_format"
)

func checkDMLUniqueIndexNameFormat(input *RuleHandlerInput) error {
	// 内部匿名的辅助函数
	isIndexNameViolate := func(indexName string, tableName string, cols []string) bool {
		if !strings.EqualFold(indexName, fmt.Sprintf("IDX_UK_%v_%v", tableName, strings.Join(cols, "_"))) {
			return true
		}
		return false
	}

	switch stmt := input.Node.(type) {
	case *ast.AlterTableStmt:
		tableName := stmt.Table.Name.String()
		var createTable *ast.CreateTableStmt
		var err error
		for _, spec := range stmt.Specs {
			// 检查ADD操作节点
			if spec.Tp == ast.AlterTableAddConstraint {
				if spec.Constraint != nil && spec.Constraint.Tp == ast.ConstraintUniq {
					indexName := spec.Constraint.Name
					var indexedCols []string
					for _, key := range spec.Constraint.Keys {
						indexedCols = append(indexedCols, key.Column.Name.String())
					}
					if isIndexNameViolate(indexName, tableName, indexedCols) {
						AddResult(input.Res, input.Rule, DMLUniqueIndexNameFormat)
						return nil
					}
				}
			} else if spec.Tp == ast.AlterTableRenameIndex { // 检查RENAME操作节点 （在线）
				createTable, err = astutil.GetCreateTableStmt(input.Ctx, stmt.Table)
				if err != nil {
					logging.Errorf("GetCreateTableStmt failed, sql: %v, error: %v", stmt.Text(), err)
					return nil
				}
				constraintUniqs := astutil.GetTableConstraints(createTable.Constraints, ast.ConstraintUniq)
				if len(constraintUniqs) == 0 {
					return nil
				}
				oldIdxname := spec.FromKey.String()
				newIdxname := spec.ToKey.String()
				for _, constraint := range constraintUniqs {
					if strings.EqualFold(oldIdxname, oldIdxname) {
						var indexedCols []string
						for _, key := range constraint.Keys {
							indexedCols = append(indexedCols, key.Column.Name.String())
						}
						if isIndexNameViolate(newIdxname, tableName, indexedCols) {
							AddResult(input.Res, input.Rule, DMLUniqueIndexNameFormat)
							return nil
						}
					}

				}
			}
		}
	case *ast.CreateIndexStmt:
		// 检查CREATE INDEX语句是否为UNIQUE
		if stmt.KeyType == ast.IndexKeyTypeUnique {
			tableName := stmt.Table.Name.String()
			indexName := stmt.IndexName
			var indexedCols []string
			for _, key := range stmt.IndexPartSpecifications {
				indexedCols = append(indexedCols, key.Column.Name.String())
			}
			if isIndexNameViolate(indexName, tableName, indexedCols) {
				AddResult(input.Res, input.Rule, DMLUniqueIndexNameFormat)
				return nil
			}
		}

	case *ast.CreateTableStmt:
		// 检查CREATE TABLE语句中的UNIQUE约束
		tableName := stmt.Table.Name.String()
		constraints := astutil.GetTableConstraints(stmt.Constraints, ast.ConstraintUniq)
		for _, constraint := range constraints {
			indexName := constraint.Name
			var indexedCols []string
			for _, key := range constraint.Keys {
				indexedCols = append(indexedCols, key.Column.Name.String())
			}
			if isIndexNameViolate(indexName, tableName, indexedCols) {
				AddResult(input.Res, input.Rule, DMLUniqueIndexNameFormat)
				return nil
			}
		}
	}
	return nil
}

const (
	DMLProhibitTimestampColumn = "dml_prohibit_timestamp_column"
)

func checkDMLProhibitTimestampColumn(input *RuleHandlerInput) error {
	// 存储所有违反规则的列
	violateColumns := []*ast.ColumnDef{}

	switch stmt := input.Node.(type) {
	// 检查 "CREATE TABLE" 语句
	case *ast.CreateTableStmt:
		// 遍历所有列定义
		for _, col := range stmt.Cols {
			// 使用辅助函数检查列类型是否为 TIMESTAMP
			if astutil.IsColumnTypeEqual(col, mysql.TypeTimestamp) {
				violateColumns = append(violateColumns, col)
			}
		}

	// 检查 "ALTER TABLE" 语句
	case *ast.AlterTableStmt:
		// 获取所有 ADD COLUMN、CHANGE COLUMN 和 MODIFY COLUMN 操作
		alterTypes := []ast.AlterTableType{
			ast.AlterTableAddColumns,
			ast.AlterTableChangeColumn,
			ast.AlterTableModifyColumn,
		}
		for _, spec := range astutil.GetAlterTableCommandsByTypes(stmt, alterTypes...) {
			// 遍历每个新的列定义
			for _, col := range spec.NewColumns {
				// 使用辅助函数检查列类型是否为 TIMESTAMP
				if astutil.IsColumnTypeEqual(col, mysql.TypeTimestamp) {
					violateColumns = append(violateColumns, col)
				}
			}
		}

	default:
		// 非 "CREATE TABLE" 或 "ALTER TABLE" 语句，不处理
		return nil
	}

	// 如果存在任何违反规则的列，则报告违规
	if len(violateColumns) > 0 {
		AddResult(input.Res, input.Rule, DMLProhibitTimestampColumn, astutil.JoinColumnNames(violateColumns))
	}

	return nil
}

const (
	DMLAutoIncrementStepOne = "dml_auto_increment_step_one"
)

func checkDMLAutoIncrementStepOne(input *RuleHandlerInput) error {
	// 确认语句是否为SET类型
	setStmt, ok := input.Node.(*ast.SetStmt)
	if !ok {
		return nil
	}

	// 遍历所有设置的变量
	for _, variable := range setStmt.Variables {
		// 获取设置的变量名
		varName := variable.Name

		// 确认目标对象为'auto_increment_increment'
		if strings.EqualFold(varName, "auto_increment_increment") {
			if v, ok := variable.Value.(*parserdriver.ValueExpr); ok {
				if v.Datum.GetInt64() != 1 {
					AddResult(input.Res, input.Rule, DMLAutoIncrementStepOne)
					return nil
				}
			}
		}
	}

	return nil
}

const (
	DMLAvoidShortenColumnLength = "dml_avoid_shorten_column_length"
)

func checkDMLAvoidShortenColumnLength(input *RuleHandlerInput) error {
	// 确保输入节点为 ALTER TABLE 语句
	alterStmt, ok := input.Node.(*ast.AlterTableStmt)
	if !ok {
		return nil
	}

	// 获取所有 MODIFY 和 CHANGE 类型的 AlterTableSpec
	modifyChangeSpecs := astutil.GetAlterTableCommandsByTypes(alterStmt, ast.AlterTableModifyColumn, ast.AlterTableChangeColumn)
	if len(modifyChangeSpecs) == 0 {
		return nil
	}

	// 遍历每个 MODIFY 或 CHANGE 规范
	for _, spec := range modifyChangeSpecs {
		for _, newCol := range spec.NewColumns {
			// 提取字段名称
			columnName := astutil.GetColumnName(newCol)

			// 提取新字段长度
			newLength := astutil.GetColumnWidth(newCol)

			// 检查是否成功提取新字段长度
			if newLength == 0 {
				logging.Errorf("无法提取字段 %s 的新长度", columnName)
				continue
			}

			// 获取当前字段的最大存储长度
			currentMaxLength, err := astutil.GetCurrentMaxColumnWidth(input.Ctx, alterStmt.Table, columnName)
			if err != nil {
				// 记录日志并继续处理下一个字段
				logging.Errorf("获取字段 %s 当前最大长度失败: %v", columnName, err)
				continue
			}

			// 比较新定义的字段长度与当前最大长度
			if newLength < currentMaxLength {
				// 报告违反规则
				AddResult(input.Res, input.Rule, DMLAvoidShortenColumnLength, columnName, newLength, currentMaxLength)
			}
		}
	}

	return nil
}

const (
	DMLMustHaveCreateTimeColumn = "dml_must_have_create_time_column"
)

func checkDMLMustHaveCreateTimeColumn(input *RuleHandlerInput) error {
	// 获取规则变量值，例如 "create_time"
	param := input.Rule.Params.GetParam(DefaultSingleParamKeyName)
	if param == nil {
		return fmt.Errorf("param %s not found", DefaultSingleParamKeyName)
	}
	targetColumnName := param.String()

	switch stmt := input.Node.(type) {
	case *ast.CreateTableStmt:
		// 标记是否找到目标列
		found := false
		// 标记是否违反规则
		violated := false

		// 遍历所有列定义
		for _, col := range stmt.Cols {
			if strings.EqualFold(astutil.GetColumnName(col), targetColumnName) {
				found = true

				// 检查数据类型是否为 TIMESTAMP
				if !astutil.IsColumnTypeEqual(col, mysql.TypeTimestamp) {
					violated = true
				} else {
					// 获取并检查默认值是否为 CURRENT_TIMESTAMP
					defaultOption := astutil.GetColumnOption(col, ast.ColumnOptionDefaultValue)
					if defaultOption == nil || !astutil.IsOptionFuncCall(defaultOption, "current_timestamp") {
						violated = true
					}
				}

				// 找到目标列后无需继续遍历
				break
			}
		}

		// 如果未找到目标列或违反任一条件，则报告规则违规
		if !found || violated {
			AddResult(input.Res, input.Rule, DMLMustHaveCreateTimeColumn)
		}

	case *ast.AlterTableStmt:
		// 存储所有违反规则的列
		var violatedColumns []*ast.ColumnDef

		// 获取所有 ADD COLUMN 和 MODIFY COLUMN 操作
		addOrModifySpecs := astutil.GetAlterTableCommandsByTypes(
			stmt,
			ast.AlterTableAddColumns,
			ast.AlterTableModifyColumn,
			ast.AlterTableChangeColumn,
		)

		// 遍历每个操作
		for _, spec := range addOrModifySpecs {
			for _, col := range spec.NewColumns {
				if strings.EqualFold(astutil.GetColumnName(col), targetColumnName) {
					// 检查数据类型是否为 TIMESTAMP
					if !astutil.IsColumnTypeEqual(col, mysql.TypeTimestamp) {
						violatedColumns = append(violatedColumns, col)
					} else {
						// 获取并检查默认值是否为 CURRENT_TIMESTAMP
						defaultOption := astutil.GetColumnOption(col, ast.ColumnOptionDefaultValue)
						if defaultOption == nil || !astutil.IsOptionFuncCall(defaultOption, "current_timestamp") {
							violatedColumns = append(violatedColumns, col)
						}
					}

				}
			}
		}

		// 如果存在任何违反规则的列，则报告
		if len(violatedColumns) > 0 {
			AddResult(input.Res, input.Rule, DMLMustHaveCreateTimeColumn)
		}

	default:
		// 非 CREATE TABLE 或 ALTER TABLE 语句，不处理
		return nil
	}

	return nil
}

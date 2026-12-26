// DDL 规则实现。

package rule

import (
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"DBAssistant/pkg/audit/mysql/internal/rule/astutil"
	"DBAssistant/pkg/audit/mysql/internal/rule/util"
	"DBAssistant/pkg/logging"
	"DBAssistant/pkg/utils"

	"github.com/pingcap/parser/ast"
	"github.com/pingcap/parser/model"
	"github.com/pingcap/parser/mysql"
)

func checkFieldNotNUllMustContainDefaultValue(input *RuleHandlerInput) error {
	names := make([]string, 0)

	switch stmt := input.Node.(type) {
	case *ast.CreateTableStmt:
		// 获取主键的列名
		// 联合主键的情况，只需要取第一个字段的列名，因为自增字段必须是联合主键的第一个字段，否则建表会报错
		var primaryKeyColName string
		for _, constraint := range stmt.Constraints {
			if constraint.Tp == ast.ConstraintPrimaryKey {
				primaryKeyColName = constraint.Keys[0].Column.Name.O
				break
			}
		}

		for _, col := range stmt.Cols {
			if col.Options == nil {
				continue
			}

			// 跳过主键自增的列，因为主键自增的列不需要设置默认值
			if (isFieldContainColumnOptionType(col, ast.ColumnOptionPrimaryKey) || primaryKeyColName == col.Name.Name.O) &&
				isFieldContainColumnOptionType(col, ast.ColumnOptionAutoIncrement) {
				continue
			}

			if isFieldContainColumnOptionType(col, ast.ColumnOptionNotNull) && !isFieldContainColumnOptionType(col, ast.ColumnOptionDefaultValue) {
				names = append(names, col.Name.Name.String())
			}
		}
	case *ast.AlterTableStmt:
		for _, spec := range stmt.Specs {
			for _, col := range spec.NewColumns {
				if col.Options == nil {
					continue
				}

				if isFieldContainColumnOptionType(col, ast.ColumnOptionPrimaryKey) && isFieldContainColumnOptionType(col, ast.ColumnOptionAutoIncrement) {
					continue
				}

				if isFieldContainColumnOptionType(col, ast.ColumnOptionNotNull) && !isFieldContainColumnOptionType(col, ast.ColumnOptionDefaultValue) {
					names = append(names, col.Name.Name.String())
				}
			}
		}
	default:
		return nil
	}

	if len(names) > 0 {
		addResult(input.Res, input.Rule, DDLCheckFieldNotNUllMustContainDefaultValue, strings.Join(names, ","))
	}

	return nil
}

func checkFieldCreateTime(input *RuleHandlerInput) error {
	var hasCreateTimeAndDefaultValue bool
	createTimeFieldName := input.Rule.Params.GetParam(DefaultSingleParamKeyName).String()

	switch stmt := input.Node.(type) {
	case *ast.CreateTableStmt:
		if stmt.Cols == nil {
			return nil
		}
		for _, col := range stmt.Cols {
			if strings.EqualFold(col.Name.Name.O, createTimeFieldName) && hasDefaultValueCurrentTimeStamp(col.Options) {
				hasCreateTimeAndDefaultValue = true
			}
		}
	default:
		return nil
	}

	if !hasCreateTimeAndDefaultValue {
		addResult(input.Res, input.Rule, DDLCheckCreateTimeColumn, createTimeFieldName)
	}

	return nil
}

func checkFieldUpdateTime(input *RuleHandlerInput) error {
	var hasUpdateTimeAndDefaultValue bool
	updateTimeFieldName := input.Rule.Params.GetParam(DefaultSingleParamKeyName).String()

	switch stmt := input.Node.(type) {
	case *ast.CreateTableStmt:
		if stmt.Cols == nil {
			return nil
		}
		for _, col := range stmt.Cols {
			if strings.EqualFold(col.Name.Name.O, updateTimeFieldName) && hasDefaultValueUpdateTimeStamp(col.Options) {
				hasUpdateTimeAndDefaultValue = true
			}
		}
	default:
		return nil
	}

	if !hasUpdateTimeAndDefaultValue {
		addResult(input.Res, input.Rule, DDLCheckUpdateTimeColumn, updateTimeFieldName)
	}

	return nil
}

func disableUseTypeTimestampField(input *RuleHandlerInput) error {
	switch stmt := input.Node.(type) {
	case *ast.CreateTableStmt:
		if stmt.Cols == nil {
			return nil
		}
		for _, col := range stmt.Cols {
			if col.Tp.Tp == mysql.TypeTimestamp {
				addResult(input.Res, input.Rule, DDLDisableTypeTimestamp)
				return nil
			}
		}
	case *ast.AlterTableStmt:
		if stmt.Specs == nil {
			return nil
		}
		specs := util.GetAlterTableSpecByTp(stmt.Specs, ast.AlterTableAddColumns, ast.AlterTableModifyColumn,
			ast.AlterTableChangeColumn)
		for _, spec := range specs {
			for _, newColumn := range spec.NewColumns {
				if newColumn.Tp.Tp == mysql.TypeTimestamp {
					addResult(input.Res, input.Rule, DDLDisableTypeTimestamp)
					return nil
				}
			}
		}
	}

	return nil
}

func checkBigintInsteadOfDecimal(input *RuleHandlerInput) error {
	var columnNames []string
	switch stmt := input.Node.(type) {
	case *ast.CreateTableStmt:
		if stmt.Cols == nil {
			return nil
		}
		for _, col := range stmt.Cols {
			if col.Tp == nil {
				continue
			}
			if col.Tp.Tp == mysql.TypeNewDecimal {
				columnNames = append(columnNames, col.Name.Name.O)
			}
		}
	case *ast.AlterTableStmt:
		if stmt.Specs == nil {
			return nil
		}
		specs := util.GetAlterTableSpecByTp(stmt.Specs, ast.AlterTableAddColumns, ast.AlterTableModifyColumn,
			ast.AlterTableChangeColumn)

		for _, spec := range specs {
			if spec.NewColumns == nil {
				continue
			}
			for _, col := range spec.NewColumns {
				if col.Tp == nil {
					continue
				}
				if col.Tp.Tp == mysql.TypeNewDecimal {
					columnNames = append(columnNames, col.Name.Name.O)
				}
			}
		}
	default:
		return nil
	}

	if len(columnNames) > 0 {
		addResult(input.Res, input.Rule, DDLCheckBigintInsteadOfDecimal, strings.Join(columnNames, ","))
	}

	return nil
}

func disableAlterUseFirstAndAfter(input *RuleHandlerInput) error {
	switch stmt := input.Node.(type) {
	case *ast.AlterTableStmt:
		specs := util.GetAlterTableSpecByTp(stmt.Specs, ast.AlterTableAddColumns, ast.AlterTableModifyColumn,
			ast.AlterTableChangeColumn)

		for _, spec := range specs {
			if spec.Position == nil {
				continue
			}
			if spec.Position.Tp == ast.ColumnPositionFirst || spec.Position.Tp == ast.ColumnPositionAfter {
				addResult(input.Res, input.Rule, DDLDisableAlterFieldUseFirstAndAfter)
			}
		}
	}

	return nil
}

func checkEngine(input *RuleHandlerInput) error {
	var tableName *ast.TableName
	var engine string
	var err error
	schemaName := ""
	switch stmt := input.Node.(type) {
	case *ast.CreateTableStmt:
		tableName = stmt.Table
		if stmt.ReferTable != nil {
			return nil
		}
		for _, op := range stmt.Options {
			switch op.Tp {
			case ast.TableOptionEngine:
				engine = op.StrValue
			}
		}
	case *ast.AlterTableStmt:
		tableName = stmt.Table
		for _, ss := range stmt.Specs {
			for _, op := range ss.Options {
				switch op.Tp {
				case ast.TableOptionEngine:
					engine = op.StrValue
				}
			}
		}
	default:
		return nil
	}
	if engine == "" {
		engine, err = input.Ctx.GetSchemaEngine(tableName, schemaName)
		if err != nil {
			return err
		}
	}
	expectEngine := input.Rule.Params.GetParam(DefaultSingleParamKeyName).String()
	if !strings.EqualFold(engine, expectEngine) {
		addResult(input.Res, input.Rule, DDLCheckTableDBEngine, expectEngine)
		return nil
	}
	return nil
}

func checkCharacterSet(input *RuleHandlerInput) error {
	var tableName *ast.TableName
	var characterSet string
	var columnCharacterSets []string

	var err error
	schemaName := ""
	switch stmt := input.Node.(type) {
	case *ast.CreateTableStmt:
		tableName = stmt.Table
		if stmt.ReferTable != nil {
			return nil
		}
		for _, op := range stmt.Options {
			switch op.Tp {
			case ast.TableOptionCharset:
				characterSet = op.StrValue
			}
		}
		// https://github.com/actiontech/sqle/issues/389
		// character set can ben defined in columns, like:
		// create table t1 (
		//    id varchar(255) character set utf8
		// )
		columnCharacterSets = getColumnCSFromColumnsDef(stmt.Cols)

	case *ast.AlterTableStmt:
		tableName = stmt.Table
		for _, ss := range stmt.Specs {
			for _, op := range ss.Options {
				switch op.Tp {
				case ast.TableOptionCharset:
					characterSet = op.StrValue
				}
			}
			// https://github.com/actiontech/sqle/issues/389
			columnCharacterSets = append(columnCharacterSets, getColumnCSFromColumnsDef(ss.NewColumns)...)
		}
	case *ast.CreateDatabaseStmt:
		schemaName = stmt.Name
		for _, ss := range stmt.Options {
			if ss.Tp == ast.DatabaseOptionCharset {
				characterSet = ss.Value
				break
			}
		}
	case *ast.AlterDatabaseStmt:
		schemaName = stmt.Name
		for _, ss := range stmt.Options {
			if ss.Tp == ast.DatabaseOptionCharset {
				characterSet = ss.Value
				break
			}
		}
	default:
		return nil
	}

	if characterSet == "" {
		characterSet, err = input.Ctx.GetSchemaCharacter(tableName, schemaName)
		if err != nil {
			return err
		}
	}
	expectCS := input.Rule.Params.GetParam(DefaultSingleParamKeyName).String()
	if !strings.EqualFold(characterSet, expectCS) {
		addResult(input.Res, input.Rule, DDLCheckTableCharacterSet, expectCS)
		return nil
	}
	for _, cs := range columnCharacterSets {
		if !strings.EqualFold(cs, expectCS) {
			addResult(input.Res, input.Rule, DDLCheckTableCharacterSet, expectCS)
			return nil
		}
	}
	return nil
}

func checkStringType(input *RuleHandlerInput) error {
	switch stmt := input.Node.(type) {
	case *ast.CreateTableStmt:
		// if char length >20 using varchar.
		for _, col := range stmt.Cols {
			if col.Tp != nil && col.Tp.Tp == mysql.TypeString && col.Tp.Flen > 20 {
				addResult(input.Res, input.Rule, DDLCheckColumnCharLength)
			}
		}
	case *ast.AlterTableStmt:
		for _, spec := range stmt.Specs {
			for _, col := range spec.NewColumns {
				if col.Tp != nil && col.Tp.Tp == mysql.TypeString && col.Tp.Flen > 20 {
					addResult(input.Res, input.Rule, DDLCheckColumnCharLength)
				}
			}
		}
	default:
		return nil
	}
	return nil
}

func checkDDLTableSize(input *RuleHandlerInput) error {
	min := input.Rule.Params.GetParam(DefaultSingleParamKeyName).Int()
	tables := []*ast.TableName{}
	switch stmt := input.Node.(type) {
	case *ast.AlterTableStmt:
		tables = append(tables, stmt.Table)
	case *ast.DropTableStmt:
		tables = append(tables, stmt.Tables...)
	default:
		return nil
	}

	beyond := []string{}
	for _, table := range tables {
		size, err := input.Ctx.GetTableSize(table)
		if err != nil {
			return err
		}
		if float64(min) < size {
			beyond = append(beyond, table.Name.String())
		}
	}

	if len(beyond) > 0 {
		addResult(input.Res, input.Rule, input.Rule.Name, strings.Join(beyond, " , "), min)
	}
	return nil
}

func checkTableWithoutComment(input *RuleHandlerInput) error {
	var tableHasComment bool
	switch stmt := input.Node.(type) {
	case *ast.CreateTableStmt:
		// if has refer table, sql is create table ... like ...
		if stmt.ReferTable != nil {
			return nil
		}
		if stmt.Options != nil {
			for _, option := range stmt.Options {
				if option.Tp == ast.TableOptionComment {
					tableHasComment = true
					break
				}
			}
		}
		if !tableHasComment {
			addResult(input.Res, input.Rule, DDLCheckTableWithoutComment)
		}
	}
	return nil
}

func checkColumnWithoutComment(input *RuleHandlerInput) error {
	switch stmt := input.Node.(type) {
	case *ast.CreateTableStmt:
		if stmt.Cols == nil {
			return nil
		}
		for _, col := range stmt.Cols {
			columnHasComment := false
			for _, option := range col.Options {
				if option.Tp == ast.ColumnOptionComment {
					columnHasComment = true
				}
			}
			if !columnHasComment {
				addResult(input.Res, input.Rule, DDLCheckColumnWithoutComment)
				return nil
			}
		}
	case *ast.AlterTableStmt:
		if stmt.Specs == nil {
			return nil
		}
		for _, spec := range util.GetAlterTableSpecByTp(stmt.Specs, ast.AlterTableAddColumns, ast.AlterTableChangeColumn, ast.AlterTableModifyColumn) {
			for _, col := range spec.NewColumns {
				columnHasComment := false
				for _, op := range col.Options {
					if op.Tp == ast.ColumnOptionComment {
						columnHasComment = true
					}
				}
				if !columnHasComment {
					addResult(input.Res, input.Rule, DDLCheckColumnWithoutComment)
					return nil
				}
			}
		}
	}
	return nil
}

func checkColumnWithoutDefault(input *RuleHandlerInput) error {
	switch stmt := input.Node.(type) {
	case *ast.CreateTableStmt:
		if stmt.Cols == nil {
			return nil
		}
		for _, col := range stmt.Cols {
			if col == nil {
				continue
			}
			isAutoIncrementColumn := false
			isBlobColumn := false
			columnHasDefault := false
			if util.HasOneInOptions(col.Options, ast.ColumnOptionAutoIncrement) {
				isAutoIncrementColumn = true
			}
			if util.MysqlDataTypeIsBlob(col.Tp.Tp) {
				isBlobColumn = true
			}
			if util.HasOneInOptions(col.Options, ast.ColumnOptionDefaultValue) {
				columnHasDefault = true
			}
			if isAutoIncrementColumn || isBlobColumn {
				continue
			}
			if !columnHasDefault {
				addResult(input.Res, input.Rule, DDLCheckColumnWithoutDefault)
				return nil
			}
		}
	case *ast.AlterTableStmt:
		if stmt.Specs == nil {
			return nil
		}
		for _, spec := range util.GetAlterTableSpecByTp(stmt.Specs, ast.AlterTableAddColumns, ast.AlterTableChangeColumn,
			ast.AlterTableModifyColumn) {
			for _, col := range spec.NewColumns {
				isAutoIncrementColumn := false
				isBlobColumn := false
				columnHasDefault := false

				if util.HasOneInOptions(col.Options, ast.ColumnOptionAutoIncrement) {
					isAutoIncrementColumn = true
				}
				if util.MysqlDataTypeIsBlob(col.Tp.Tp) {
					isBlobColumn = true
				}
				if util.HasOneInOptions(col.Options, ast.ColumnOptionDefaultValue) {
					columnHasDefault = true
				}

				if isAutoIncrementColumn || isBlobColumn {
					continue
				}
				if !columnHasDefault {
					addResult(input.Res, input.Rule, DDLCheckColumnWithoutDefault)
					return nil
				}
			}
		}
	}
	return nil
}

func checkColumnTimestampWithoutDefault(input *RuleHandlerInput) error {
	switch stmt := input.Node.(type) {
	case *ast.CreateTableStmt:
		if stmt.Cols == nil {
			return nil
		}
		for _, col := range stmt.Cols {
			columnHasDefault := false
			for _, option := range col.Options {
				if option.Tp == ast.ColumnOptionDefaultValue {
					columnHasDefault = true
				}
			}
			if !columnHasDefault && (col.Tp.Tp == mysql.TypeTimestamp || col.Tp.Tp == mysql.TypeDatetime) {
				addResult(input.Res, input.Rule, DDLCheckColumnTimestampWithoutDefault)
				return nil
			}
		}
	case *ast.AlterTableStmt:
		if stmt.Specs == nil {
			return nil
		}
		for _, spec := range util.GetAlterTableSpecByTp(stmt.Specs, ast.AlterTableAddColumns, ast.AlterTableChangeColumn) {
			for _, col := range spec.NewColumns {
				columnHasDefault := false
				for _, op := range col.Options {
					if op.Tp == ast.ColumnOptionDefaultValue {
						columnHasDefault = true
					}
				}
				if !columnHasDefault && (col.Tp.Tp == mysql.TypeTimestamp || col.Tp.Tp == mysql.TypeDatetime) {
					addResult(input.Res, input.Rule, DDLCheckColumnTimestampWithoutDefault)
					return nil
				}
			}
		}
	}
	return nil
}

func checkColumnBlobNotNull(input *RuleHandlerInput) error {
	switch stmt := input.Node.(type) {
	case *ast.CreateTableStmt:
		if stmt.Cols == nil {
			return nil
		}
		for _, col := range stmt.Cols {
			if col.Tp == nil {
				continue
			}
			switch col.Tp.Tp {
			case mysql.TypeBlob, mysql.TypeMediumBlob, mysql.TypeTinyBlob, mysql.TypeLongBlob:
				for _, opt := range col.Options {
					if opt.Tp == ast.ColumnOptionNotNull {
						addResult(input.Res, input.Rule, DDLCheckColumnBlobWithNotNull)
						return nil
					}
				}
			}
		}
	case *ast.AlterTableStmt:
		if stmt.Specs == nil {
			return nil
		}
		for _, spec := range util.GetAlterTableSpecByTp(stmt.Specs, ast.AlterTableAddColumns, ast.AlterTableChangeColumn,
			ast.AlterTableModifyColumn) {
			for _, col := range spec.NewColumns {
				if col.Tp == nil {
					continue
				}
				switch col.Tp.Tp {
				case mysql.TypeBlob, mysql.TypeMediumBlob, mysql.TypeTinyBlob, mysql.TypeLongBlob:
					for _, opt := range col.Options {
						if opt.Tp == ast.ColumnOptionNotNull {
							addResult(input.Res, input.Rule, DDLCheckColumnBlobWithNotNull)
							return nil
						}
					}
				}
			}
		}
	}
	return nil
}

func checkColumnEnumNotice(input *RuleHandlerInput) error {
	return checkColumnShouldNotBeType(input.Rule, input.Res, input.Node, mysql.TypeEnum)
}

func checkColumnSetNotice(input *RuleHandlerInput) error {
	return checkColumnShouldNotBeType(input.Rule, input.Res, input.Node, mysql.TypeSet)
}

func checkColumnBlobNotice(input *RuleHandlerInput) error {
	return checkColumnShouldNotBeType(input.Rule, input.Res, input.Node, mysql.TypeBlob, mysql.TypeTinyBlob, mysql.TypeMediumBlob, mysql.TypeLongBlob)
}

func checkColumnBlobDefaultNull(input *RuleHandlerInput) error {
	switch stmt := input.Node.(type) {
	case *ast.CreateTableStmt:
		if stmt.Cols == nil {
			return nil
		}
		for _, col := range stmt.Cols {
			if col.Tp == nil {
				continue
			}
			switch col.Tp.Tp {
			case mysql.TypeBlob, mysql.TypeMediumBlob, mysql.TypeTinyBlob, mysql.TypeLongBlob:
				for _, opt := range col.Options {
					if opt.Tp == ast.ColumnOptionDefaultValue && opt.Expr.GetType().Tp != mysql.TypeNull {
						addResult(input.Res, input.Rule, DDLCheckColumnBlobDefaultIsNotNull)
						return nil
					}
				}
			}
		}
	case *ast.AlterTableStmt:
		if stmt.Specs == nil {
			return nil
		}
		for _, spec := range util.GetAlterTableSpecByTp(stmt.Specs, ast.AlterTableModifyColumn, ast.AlterTableAlterColumn,
			ast.AlterTableChangeColumn, ast.AlterTableAddColumns) {
			for _, col := range spec.NewColumns {
				if col.Tp == nil {
					continue
				}
				switch col.Tp.Tp {
				case mysql.TypeBlob, mysql.TypeMediumBlob, mysql.TypeTinyBlob, mysql.TypeLongBlob:
					for _, opt := range col.Options {
						if opt.Tp == ast.ColumnOptionDefaultValue && opt.Expr.GetType().Tp != mysql.TypeNull {
							addResult(input.Res, input.Rule, DDLCheckColumnBlobDefaultIsNotNull)
							return nil
						}
					}
				}
			}
		}
	}
	return nil
}

func checkCollationDatabase(input *RuleHandlerInput) error {
	var collationDatabase string
	var columnCollations []string
	var err error

	switch stmt := input.Node.(type) {
	case *ast.CreateTableStmt:
		tableName := stmt.Table
		if stmt.ReferTable != nil {
			return nil
		}
		for _, op := range stmt.Options {
			if op.Tp == ast.TableOptionCollate {
				collationDatabase = op.StrValue
				break
			}
		}
		// if create table not define collation, using default.
		if collationDatabase == "" {
			collationDatabase, err = input.Ctx.GetCollationDatabase(tableName, "")
			if err != nil {
				return err
			}
		}

		// https://github.com/actiontech/sqle/issues/443
		// character set can ben defined in columns, like:
		// create table t1 (
		//    id varchar(255) collate utf8mb4_bin
		// )
		columnCollations = getColumnCollationsFromColumnsDef(stmt.Cols)

	case *ast.AlterTableStmt:
		for _, ss := range stmt.Specs {
			for _, op := range ss.Options {
				if op.Tp == ast.TableOptionCollate {
					collationDatabase = op.StrValue
					break
				}
			}
			// https://github.com/actiontech/sqle/issues/443
			columnCollations = append(columnCollations, getColumnCollationsFromColumnsDef(ss.NewColumns)...)
		}
	case *ast.CreateDatabaseStmt:
		schemaName := stmt.Name
		for _, ss := range stmt.Options {
			if ss.Tp == ast.DatabaseOptionCollate {
				collationDatabase = ss.Value
				break
			}
		}
		// if create schema not define collation, using default.
		if collationDatabase == "" {
			collationDatabase, err = input.Ctx.GetCollationDatabase(nil, schemaName)
			if err != nil {
				return err
			}
		}
	case *ast.AlterDatabaseStmt:
		for _, ss := range stmt.Options {
			if ss.Tp == ast.DatabaseOptionCollate {
				collationDatabase = ss.Value
				break
			}
		}
	default:
		return nil
	}
	expectCollation := input.Rule.Params.GetParam(DefaultSingleParamKeyName).String()

	// if collationDatabase empty, it means that we are not "create object"
	// and collation not change in "update object", so don't to check it.
	if collationDatabase != "" && !strings.EqualFold(collationDatabase, expectCollation) {
		addResult(input.Res, input.Rule, DDLCheckDatabaseCollation, expectCollation)
	}

	for _, cs := range columnCollations {
		if !strings.EqualFold(cs, expectCollation) {
			addResult(input.Res, input.Rule, DDLCheckDatabaseCollation, expectCollation)
			return nil
		}
	}
	return nil
}

func checkDecimalTypeColumn(input *RuleHandlerInput) error {
	switch stmt := input.Node.(type) {
	case *ast.CreateTableStmt:
		for _, col := range stmt.Cols {
			if col.Tp != nil && (col.Tp.Tp == mysql.TypeFloat || col.Tp.Tp == mysql.TypeDouble) {
				addResult(input.Res, input.Rule, DDLCheckDecimalTypeColumn)
				return nil
			}
		}
	case *ast.AlterTableStmt:
		for _, spec := range stmt.Specs {
			for _, col := range spec.NewColumns {
				if col.Tp != nil && (col.Tp.Tp == mysql.TypeFloat || col.Tp.Tp == mysql.TypeDouble) {
					addResult(input.Res, input.Rule, DDLCheckDecimalTypeColumn)
					return nil
				}
			}
		}
	default:
		return nil
	}
	return nil
}

func hintUpdateTableCharsetWillNotUpdateFieldCharset(input *RuleHandlerInput) error {
	switch stmt := input.Node.(type) {
	case *ast.AlterTableStmt:
		for _, spec := range stmt.Specs {
			for _, option := range spec.Options {
				if option.Tp == ast.TableOptionCharset {
					addResult(input.Res, input.Rule, input.Rule.Name)
					break
				}
			}
		}
		return nil
	default:
		return nil
	}
}

func hintDropColumn(input *RuleHandlerInput) error {
	switch stmt := input.Node.(type) {
	case *ast.AlterTableStmt:
		if len(stmt.Specs) > 0 {
			for _, spec := range stmt.Specs {
				if spec.Tp == ast.AlterTableDropColumn {
					addResult(input.Res, input.Rule, input.Rule.Name)
					break
				}
			}
		}
		return nil
	default:
		return nil
	}
}

func hintDropPrimaryKey(input *RuleHandlerInput) error {
	switch stmt := input.Node.(type) {
	case *ast.DropIndexStmt:
		if strings.ToLower(stmt.IndexName) == "primary" {
			addResult(input.Res, input.Rule, input.Rule.Name)
		}
		return nil
	case *ast.AlterTableStmt:
		if len(stmt.Specs) > 0 {
			for _, spec := range stmt.Specs {
				if spec.Tp == ast.AlterTableDropPrimaryKey {
					addResult(input.Res, input.Rule, input.Rule.Name)
					break
				}
			}
		}
		return nil
	default:
		return nil
	}
}

func hintDropForeignKey(input *RuleHandlerInput) error {
	switch stmt := input.Node.(type) {
	case *ast.AlterTableStmt:
		if len(stmt.Specs) > 0 {
			for _, spec := range stmt.Specs {
				if spec.Tp == ast.AlterTableDropForeignKey {
					addResult(input.Res, input.Rule, input.Rule.Name)
					break
				}
			}
		}
		return nil
	default:
		return nil
	}
}

func checkFullWidthQuotationMarks(input *RuleHandlerInput) error {
	switch input.Node.(type) {
	case ast.DDLNode:
		for _, name := range getObjectNames(input.Node) {
			if strings.ContainsAny(name, `“”`) { // “” are the full-width double quotation marks (U+201C and U+201D)
				addResult(input.Res, input.Rule, input.Rule.Name)
				return nil
			}
		}
	}
	return nil
}

func checkColumnQuantity(input *RuleHandlerInput) error {
	switch stmt := input.Node.(type) {
	case *ast.CreateTableStmt:
		if len(stmt.Cols) > input.Rule.Params.GetParam(DefaultSingleParamKeyName).Int() {
			addResult(input.Res, input.Rule, input.Rule.Name)
		}
		return nil
	default:
		return nil
	}
}

/*
recommendTableColumnCharsetSame

	触发条件：
	1 若DDL语句是建表语句：
		1.1 若列声明了字符集或排序规则。列的字符集或排序规则对应的字符集与表字符集不同，触发规则
	2 若DDL语句是修改表语句：
		2.1 若只修改列字符集。字符集与原表不同，触发规则。
		2.2 若修改了表的字符集，并且使用CONVERT，对比CONVERT的目标字符集，以及CONVERT后续修改列的语句
		2.3 !若修改了表的字符集，但没有使用CONVERT，不触发规则，暂不支持这种情形

	注意：若建表语句的字符集缺失，会按照mysql选择使用哪种字符集的逻辑获取字符集

	建表语句或列选择使用哪种字符集以及排序规则的逻辑如下：
	1 若符集以及排序都指定，则根据指定的字符集以及排序规则设定
	2 若未指定字符集，但指定了排序规则，字符集设定为排序规则关联的字符集
	3 若未指定排序规则，但指定了字符集，排序规则设定为字符集关联的排序规则
	4 若表的字符集和排序规则都不指定，二者将被设定为数据库的字符集及排序的默认值
	5 若列的字符集和排序规则都不知道，二者将被设定为数据表的字符集及排序的默认值
	6 若ALTER语句中使用CONVERT TO修改表的字符集，表中所有列的字符集都会被修改为目标字符集

	不支持：
	1 一条ALTER语句中反复修改同一列的字符集
	2 检查修改的列是否在表中
	3 修改表不使用CONVERT

参考文档1：
https://dev.mysql.com/doc/refman/8.0/en/charset-database.html

参考文档2：
https://dev.mysql.com/doc/refman/8.0/en/alter-table.html
*/
func recommendTableColumnCharsetSame(input *RuleHandlerInput) error {
	switch stmt := input.Node.(type) {
	case *ast.CreateTableStmt:
		// 获取建表语句中指定了字符集或排序的列
		columnWithCharset := getColumnWithCharset(stmt, input)
		if len(columnWithCharset) == 0 {
			return nil
		}
		// 获取建表语句中的字符集
		charset := getCharsetFromCreateTableStmt(input.Ctx, stmt)
		if charset.StrValue == "" {
			logging.Warnf("skip rule:%s. reason: for sql %s, rule failed to obtain character set for comparison", input.Rule.Name, input.Node.Text())
			// 未能获取字符集 无法比较 返回
			return nil
		}
		for _, column := range columnWithCharset {
			if column.Tp.Charset != charset.StrValue {
				addResult(input.Res, input.Rule, input.Rule.Name)
				break
			}
		}
	case *ast.AlterTableStmt:
		var columnWithCharset []*ast.ColumnDef
		var newCharset *ast.TableOption
		var useConvert bool
		for _, spec := range stmt.Specs {
			// 修改的列
			for _, col := range spec.NewColumns {
				if col.Tp == nil {
					continue
				}
				// blob/json 等二进制类型的 Charset 由解析器自动设置为 "binary"，
				// 与表字符集比较没有意义，跳过
				if col.Tp.Charset != "" && col.Tp.Charset != "binary" {
					columnWithCharset = append(columnWithCharset, col)
				}
			}
			// 获取更改后的字符集以及更改的列
			charset, _ := getCharsetAndCollation(spec.Options)
			if charset.StrValue != "" {
				if charset.UintValue == ast.TableOptionCharsetWithConvertTo {
					// 使用CONVERT TO 则表的字符集会统一为该字符集 清空指定charset的列
					columnWithCharset = make([]*ast.ColumnDef, 0)
					useConvert = true
				}
				newCharset = charset
			}
		}

		if newCharset != nil {
			if useConvert {
				for _, column := range columnWithCharset {
					if column.Tp.Charset != newCharset.StrValue {
						addResult(input.Res, input.Rule, input.Rule.Name)
						break
					}
				}
				return nil
			}
			/*
				暂不支持修改表字符集但不使用CONVERT的情况
				若不使用CONVERT，仅修改表的字符集，不修改表中列的字符集
				需要判断最终的表字符集和列字符集是否一致，
				1. 获取原表各列字符集:
					SELECT column_name, character_set_name
					FROM information_schema.columns
					WHERE table_name = 'your_table_name';
				2. 根据SQL语句修改列的字符集到目标字符集
				3. 判断最终表字符集和最终列字符集是否一致
			*/
			logging.Warnf("skip rule:%s. reason: for sql %s,alter the table character but not using CONVERT TO is currently not supported.", input.Rule.Name, input.Node.Text())
			return nil
		}
		if newCharset == nil {
			if len(columnWithCharset) == 0 {
				// 没有指定字符集的列时，列的字符集被设定为表字符集
				return nil
			}
			// 若未更改表的字符集，则获取原表字符集作为表字符集
			originTable, exist, err := input.Ctx.GetCreateTableStmt(stmt.Table)
			if err != nil {
				logging.Errorf("skip rule:%s. reason: for sql %s, an error occur when rule try to obtain the corresponding table,err:%v", input.Rule.Name, input.Node.Text(), err)
				return nil
			}
			if !exist {
				logging.Warnf("skip rule:%s. reason: for sql %s,the corresponding table is not exist", input.Rule.Name, input.Node.Text())
				return nil
			}
			// 若没有修改表字符集
			charset := getCharsetFromCreateTableStmt(input.Ctx, originTable)
			if charset.StrValue == "" {
				// 未能获取字符集 无法比较 返回
				logging.Warnf("skip rule:%s. reason: for sql %s, rule failed to obtain character set for comparison", input.Rule.Name, input.Node.Text())
				return nil
			}
			for _, column := range columnWithCharset {
				if column.Tp.Charset != charset.StrValue {
					addResult(input.Res, input.Rule, input.Rule.Name)
					break
				}
			}
		}

	default:
		return nil
	}
	return nil
}

func checkColumnTypeInteger(input *RuleHandlerInput) error {
	switch stmt := input.Node.(type) {
	case *ast.CreateTableStmt:
		for _, col := range stmt.Cols {
			if (col.Tp.Tp == mysql.TypeLong && col.Tp.Flen != 10) || (col.Tp.Tp == mysql.TypeLonglong && col.Tp.Flen != 20) {
				addResult(input.Res, input.Rule, input.Rule.Name)
				break
			}
		}
		return nil
	default:
		return nil
	}
}

func checkVarcharSize(input *RuleHandlerInput) error {
	maxVarcharLen := input.Rule.Params.GetParam(DefaultSingleParamKeyName).Int()

	switch stmt := input.Node.(type) {
	case *ast.CreateTableStmt:
		for _, col := range stmt.Cols {
			if col.Tp == nil {
				continue
			}
			if col.Tp.Tp == mysql.TypeVarchar && col.Tp.Flen > maxVarcharLen {
				addResult(input.Res, input.Rule, input.Rule.Name, maxVarcharLen)
				break
			}
		}
	case *ast.AlterTableStmt:
		for _, spec := range stmt.Specs {
			for _, column := range spec.NewColumns {
				if column.Tp == nil {
					continue
				}
				if column.Tp.Tp == mysql.TypeVarchar && column.Tp.Flen > maxVarcharLen {
					addResult(input.Res, input.Rule, input.Rule.Name, maxVarcharLen)
					break
				}
			}
		}
	default:
		return nil
	}
	return nil
}

func checkColumnQuantityInPK(input *RuleHandlerInput) error {
	switch stmt := input.Node.(type) {
	case *ast.CreateTableStmt:
		for _, constraint := range stmt.Constraints {
			if constraint.Tp == ast.ConstraintPrimaryKey && len(constraint.Keys) > input.Rule.Params.GetParam(DefaultSingleParamKeyName).Int() {
				addResult(input.Res, input.Rule, input.Rule.Name)
				break
			}
		}
		return nil
	default:
		return nil
	}
}

func checkAutoIncrement(input *RuleHandlerInput) error {
	switch stmt := input.Node.(type) {
	default:
		return nil
	case *ast.CreateTableStmt:
		for _, option := range stmt.Options {
			if option.Tp == ast.TableOptionAutoIncrement && option.UintValue != 0 {
				addResult(input.Res, input.Rule, input.Rule.Name)
			}
		}
		return nil
	}
}

func ddlNotAllowRenaming(input *RuleHandlerInput) error {
	switch stmt := input.Node.(type) {
	case *ast.RenameTableStmt:
		addResult(input.Res, input.Rule, input.Rule.Name)
		return nil
	case *ast.AlterTableStmt:
		for _, spec := range stmt.Specs {
			if spec.Tp == ast.AlterTableChangeColumn ||
				spec.Tp == ast.AlterTableRenameTable ||
				spec.Tp == ast.AlterTableRenameColumn {
				addResult(input.Res, input.Rule, input.Rule.Name)
				return nil
			}
		}
	}
	return nil
}

func checkAutoIncrementFieldNum(input *RuleHandlerInput) error {
	autoIncrementFieldNums := 0
	switch stmt := input.Node.(type) {
	case *ast.CreateTableStmt:
		for _, col := range stmt.Cols {
			for _, option := range col.Options {
				if option.Tp == ast.ColumnOptionAutoIncrement {
					autoIncrementFieldNums += 1
					break
				}
			}
		}
	default:
		return nil
	}

	if autoIncrementFieldNums > 1 {
		addResult(input.Res, input.Rule, input.Rule.Name)
	}

	return nil
}

func checkAllIndexNotNullConstraint(input *RuleHandlerInput) error {
	indexCols, colsWithNotNullConstraint, err := getIndexAndNotNullCols(input)
	if err != nil {
		return err
	}

	idxColsWithoutNotNull := []string{}
	indexCols = utils.RemoveDuplicate(indexCols)
	for _, k := range indexCols {
		if _, ok := colsWithNotNullConstraint[k]; !ok {
			idxColsWithoutNotNull = append(idxColsWithoutNotNull, k)
		}
	}
	if len(idxColsWithoutNotNull) == len(indexCols) && len(indexCols) > 0 {
		addResult(input.Res, input.Rule, input.Rule.Name)
	}
	return nil
}

func checkColumnNotNull(input *RuleHandlerInput) error {
	notNullColumns := []string{}
	switch stmt := input.Node.(type) {
	case *ast.AlterTableStmt:
		for _, spec := range stmt.Specs {
			for _, newColumn := range spec.NewColumns {
				ok := util.IsAllInOptions(newColumn.Options, ast.ColumnOptionNotNull)
				if !ok && !isBlob(newColumn) {
					notNullColumns = append(notNullColumns, newColumn.Name.OrigColName())
				}
			}
		}
	case *ast.CreateTableStmt:
		for _, col := range stmt.Cols {
			ok := util.IsAllInOptions(col.Options, ast.ColumnOptionNotNull)
			if !ok && !isBlob(col) {
				notNullColumns = append(notNullColumns, col.Name.OrigColName())
			}
		}
	}
	if len(notNullColumns) > 0 {
		notNullColString := strings.Join(notNullColumns, ",")
		addResult(input.Res, input.Rule, input.Rule.Name, notNullColString)
	}
	return nil
}

func checkCompositeIndexSelectivity(input *RuleHandlerInput) error {
	indexSlices := [][]string{}
	table := &ast.TableName{}
	switch stmt := input.Node.(type) {
	case *ast.CreateIndexStmt:
		singleIndexSlice := []string{}
		if len(stmt.IndexPartSpecifications) == 1 {
			return nil
		}
		for _, indexPart := range stmt.IndexPartSpecifications {
			singleIndexSlice = append(singleIndexSlice, indexPart.Column.Name.O)
		}
		indexSlices = append(indexSlices, singleIndexSlice)
		table = stmt.Table
	case *ast.AlterTableStmt:
		for _, spec := range stmt.Specs {
			if spec.Constraint == nil {
				continue
			}
			if spec.Constraint.Tp != ast.ConstraintIndex && spec.Constraint.Tp != ast.ConstraintUniq {
				continue
			}
			singleIndexSlice := []string{}
			if len(spec.Constraint.Keys) == 1 {
				continue
			}
			for _, key := range spec.Constraint.Keys {
				singleIndexSlice = append(singleIndexSlice, key.Column.Name.O)
			}
			indexSlices = append(indexSlices, singleIndexSlice)
		}
		table = stmt.Table
	case *ast.CreateTableStmt:
		if stmt.Constraints == nil {
			return nil
		}
		for _, con := range stmt.Constraints {
			if con.Tp != ast.ConstraintIndex && con.Tp != ast.ConstraintUniq {
				continue
			}
			singleIndexSlice := []string{}
			if len(con.Keys) == 1 {
				continue
			}
			for _, key := range con.Keys {
				singleIndexSlice = append(singleIndexSlice, key.Column.Name.O)
			}
			indexSlices = append(indexSlices, singleIndexSlice)
		}
		table = stmt.Table
	}
	exist, err := input.Ctx.IsTableExist(table)
	if err != nil {
		return err
	}
	if !exist {
		return nil
	}

	noticeInfos := []string{}
	for _, singleIndexSlice := range indexSlices {
		var indexSelectValueSlice []struct {
			Index string
			Value float64
		}
		sortIndexes := make([]string, len(singleIndexSlice))
		colSelectivityMap, err := input.Ctx.GetSelectivityOfColumns(table, singleIndexSlice)
		if err != nil {
			logging.Errorf("get columns selectivity error: %v", err)
			return nil
		}
		for _, indexColumn := range singleIndexSlice {
			selectivityValue, ok := colSelectivityMap[indexColumn]
			if !ok {
				logging.Errorf("do not get column selectivity, column: %v", indexColumn)
				return nil
			}
			indexSelectValueSlice = append(indexSelectValueSlice, struct {
				Index string
				Value float64
			}{indexColumn, selectivityValue})
		}
		sort.Slice(indexSelectValueSlice, func(i, j int) bool {
			return indexSelectValueSlice[i].Value > indexSelectValueSlice[j].Value
		})
		for i, kv := range indexSelectValueSlice {
			sortIndexes[i] = kv.Index
		}
		for ind, indexColumn := range singleIndexSlice {
			if indexColumn != indexSelectValueSlice[ind].Index {
				noticeInfos = append(noticeInfos, fmt.Sprintf("(%s)可调整为(%s)", strings.Join(singleIndexSlice, "，"), strings.Join(sortIndexes, "，")))
				break
			}
		}
	}
	if len(noticeInfos) > 0 {
		addResult(input.Res, input.Rule, input.Rule.Name, strings.Join(noticeInfos, "，"))
	}
	return nil
}

func checkText(input *RuleHandlerInput) error {
	textColumns := []string{}
	switch stmt := input.Node.(type) {
	case *ast.CreateTableStmt:
		var hasPk bool
		columnsWithoutPkAndText := make(map[string]struct{})
		for _, col := range stmt.Cols {
			isText := judgeTextField(col)
			if isText {
				textColumns = append(textColumns, col.Name.Name.O)
				continue
			}
			if util.IsAllInOptions(col.Options, ast.ColumnOptionPrimaryKey) {
				hasPk = true
				continue
			}
			columnsWithoutPkAndText[col.Name.Name.O] = struct{}{}
		}
		for _, constraint := range stmt.Constraints {
			if constraint.Tp != ast.ConstraintPrimaryKey {
				continue
			}
			hasPk = true
			// 移除columnsWithoutPkAndText中主键的字段
			for _, key := range constraint.Keys {
				columnName := key.Column.Name.O
				delete(columnsWithoutPkAndText, columnName)
			}
		}
		if hasPk && len(textColumns) > 0 && len(columnsWithoutPkAndText) > 0 {
			addResult(input.Res, input.Rule, input.Rule.Name, strings.Join(textColumns, "，"))
		}
	case *ast.AlterTableStmt:
		for _, col := range stmt.Specs {
			if col.Tp != ast.AlterTableAddColumns {
				continue
			}
			for _, newColumn := range col.NewColumns {
				isText := judgeTextField(newColumn)
				if isText {
					textColumns = append(textColumns, newColumn.Name.Name.O)
				}
			}
		}
		if len(textColumns) == 0 {
			return nil
		}
		originTable, exist, err := input.Ctx.GetCreateTableStmt(stmt.Table)
		if err != nil {
			return err
		}
		if !exist {
			return nil
		}
		originPK, hasPk := util.GetPrimaryKey(originTable)
		if !hasPk {
			return nil
		}
		originTableAllColumns := []string{}
		for _, col := range originTable.Cols {
			originTableAllColumns = append(originTableAllColumns, col.Name.Name.L)
		}
		// 判断原表是否只存在主键
		if len(originPK) != len(originTableAllColumns) {
			addResult(input.Res, input.Rule, input.Rule.Name, strings.Join(textColumns, "，"))
		}
	}
	return nil
}

func checkSQLExplainLowestLevel(input *RuleHandlerInput) error {
	switch input.Node.(type) {
	case *ast.SelectStmt, *ast.DeleteStmt, *ast.UpdateStmt:
	default:
		return nil
	}

	levelStr := input.Rule.Params.GetParam(DefaultSingleParamKeyName).String()
	splitStr := strings.Split(levelStr, ",")
	levelMap := make(map[string]struct{})
	for _, s := range splitStr {
		s = strings.ToLower(strings.TrimSpace(s))
		levelMap[s] = struct{}{}
	}

	epRecords, err := input.Ctx.GetExecutionPlan(input.Node.Text())
	if err != nil {
		logging.Errorf("get execution plan failed, sql: %v, error: %v", input.Node.Text(), err)
		return nil
	}
	for _, record := range epRecords {
		explainType := strings.ToLower(record.Type)
		if _, ok := levelMap[explainType]; !ok {
			addResult(input.Res, input.Rule, DMLSQLExplainLowestLevel, levelStr)
			return nil
		}
	}
	return nil
}

const (
	DDLProhibitDropPrimaryKey = "ddl_prohibit_drop_primary_key"
)

func checkDDLProhibitDropPrimaryKey(input *RuleHandlerInput) error {
	switch stmt := input.Node.(type) {
	case *ast.AlterTableStmt:
		// "alter table"
		for range astutil.GetAlterTableCommandsByTypes(stmt, ast.AlterTableDropPrimaryKey) {
			// "alter table drop primary key"
			AddResult(input.Res, input.Rule, DDLProhibitDropPrimaryKey)
			return nil
		}
	case *ast.DropIndexStmt:
		// "drop index"
		if strings.EqualFold(stmt.IndexName, "primary") {
			AddResult(input.Res, input.Rule, DDLProhibitDropPrimaryKey)
		}
	}
	return nil
}

const (
	DDLUseDecimalForPreciseNumber = "ddl_use_decimal_for_precise_number"
)

func checkDDLUseDecimalForPreciseNumber(input *RuleHandlerInput) error {
	violateColumns := []*ast.ColumnDef{}
	switch stmt := input.Node.(type) {
	case *ast.CreateTableStmt:
		for _, col := range stmt.Cols {
			if astutil.IsColumnTypeEqual(col, mysql.TypeFloat, mysql.TypeDouble) {
				violateColumns = append(violateColumns, col)
			}
		}
	case *ast.AlterTableStmt:
		for _, spec := range astutil.GetAlterTableCommandsByTypes(stmt, ast.AlterTableAddColumns, ast.AlterTableChangeColumn, ast.AlterTableModifyColumn) {
			for _, col := range spec.NewColumns {
				if astutil.IsColumnTypeEqual(col, mysql.TypeFloat, mysql.TypeDouble) {
					violateColumns = append(violateColumns, col)
				}
			}
		}
	}

	if len(violateColumns) > 0 {
		AddResult(input.Res, input.Rule, DDLUseDecimalForPreciseNumber, astutil.JoinColumnNames(violateColumns))
	}
	return nil
}

const (
	DDLAvoidBlobText = "ddl_avoid_blob_text"
)

func checkDDLAvoidBlobText(input *RuleHandlerInput) error {
	violateColumns := []*ast.ColumnDef{}
	switch stmt := input.Node.(type) {
	case *ast.CreateTableStmt:
		for _, col := range stmt.Cols {
			if astutil.IsColumnTypeEqual(col, astutil.GetBlobDbTypes()...) {
				violateColumns = append(violateColumns, col)
			}
		}
	case *ast.AlterTableStmt:
		for _, spec := range astutil.GetAlterTableCommandsByTypes(stmt, ast.AlterTableAddColumns, ast.AlterTableChangeColumn, ast.AlterTableModifyColumn) {
			for _, col := range spec.NewColumns {
				if astutil.IsColumnTypeEqual(col, astutil.GetBlobDbTypes()...) {
					violateColumns = append(violateColumns, col)
				}
			}
		}
	}

	if len(violateColumns) > 0 {
		AddResult(input.Res, input.Rule, DDLAvoidBlobText, astutil.JoinColumnNames(violateColumns))
	}
	return nil
}

const (
	DDLAvoidHighSkewIndexColumn = "ddl_avoid_high_skew_index_column"
)

func checkDDLAvoidHighSkewIndexColumn(input *RuleHandlerInput) error {
	// get expected param value
	param := input.Rule.Params.GetParam(DefaultSingleParamKeyName)
	if param == nil {
		return fmt.Errorf("param %s not found", DefaultSingleParamKeyName)
	}
	threshold := param.Float64()
	if threshold > 1 || threshold <= 0 {
		return fmt.Errorf("param %s should be in range (0, 1]", DefaultSingleParamKeyName)
	}

	var tableName *ast.TableName
	indexColumns := make([]string, 0)
	switch stmt := input.Node.(type) {
	case *ast.CreateIndexStmt:
		// "create index..."

		tableName = stmt.Table
		for _, col := range stmt.IndexPartSpecifications {
			//"create index... column..."
			indexColumns = append(indexColumns, astutil.GetIndexColName(col))
		}

		if len(indexColumns) == 0 {
			// the table has no index
			return nil
		}

		skewness, err := astutil.CalculateIndexSkewness(input.Ctx, tableName, indexColumns)
		if err != nil {
			logging.Errorf("get index skewness failed, sql: %v, error: %v", input.Node.Text(), err)
			return nil
		}

		// the table has index, check the skewness
		for col, d := range skewness {
			if d > threshold {
				AddResult(input.Res, input.Rule, DDLAvoidHighSkewIndexColumn, col, threshold)
			}
		}
	case *ast.AlterTableStmt:
		// "alter table"
		tableName = stmt.Table

		for _, spec := range astutil.GetAlterTableCommandsByTypes(stmt, ast.AlterTableAddConstraint) {
			// "alter table... add index..."
			constraints := astutil.GetTableConstraints([]*ast.Constraint{spec.Constraint}, astutil.GetIndexConstraintTypes()...)

			for _, constraint := range constraints {
				for _, col := range constraint.Keys {
					indexColumns = append(indexColumns, astutil.GetIndexColName(col))
				}
			}

		}
		if len(indexColumns) == 0 {
			// the table has no index
			return nil
		}

		skewness, err := astutil.CalculateIndexSkewness(input.Ctx, tableName, indexColumns)
		if err != nil {
			logging.Errorf("get index skewness failed, sql: %v, error: %v", input.Node.Text(), err)
			return nil
		}

		// the table has index, check the skewness
		for col, d := range skewness {
			if d > threshold {
				AddResult(input.Res, input.Rule, DDLAvoidHighSkewIndexColumn, col, threshold)
			}
		}
	case *ast.SelectStmt, *ast.UpdateStmt, *ast.DeleteStmt, *ast.InsertStmt:
		// "select..."

		var defaultTable string
		var alias []*astutil.TableAliasInfo
		getTableName := func(col *ast.ColumnNameExpr) string {
			if col.Name.Table.L != "" {
				for _, a := range alias {
					if a.TableAliasName == col.Name.Table.String() {
						return a.TableName
					}
				}
				return col.Name.Table.L
			}
			return defaultTable
		}

		for _, selectStmt := range astutil.GetSelectStmt(stmt) {

			// get default table name
			if t := astutil.GetDefaultTable(selectStmt); t != nil {
				defaultTable = t.Name.O
			}

			// get table alias info
			if selectStmt.From != nil && selectStmt.From.TableRefs != nil {
				alias = astutil.GetTableAliasInfoFromJoin(selectStmt.From.TableRefs)
			}

			var (
				table2colNames = map[string] /*table name*/ []*ast.ColumnName /*col names*/ {}
			)

			// get column names in where condition
			for _, col := range astutil.GetColumnNameInExpr(selectStmt.Where) {
				table2colNames[getTableName(col)] = append(table2colNames[getTableName(col)], col.Name)
			}

			for table, colNames := range table2colNames {
				// get index of the table
				indexesInfo, err := astutil.GetTableIndexes(input.Ctx, table, colNames[0].Schema.L)
				if err != nil {
					logging.Errorf("get table indexes failed, sql: %v, error: %v", input.Node.Text(), err)
					return nil
				}

				// get index columns
				indexColumns := make([]string, 0)
				for _, colName := range colNames {

					for _, cols := range indexesInfo {
						// check if the column is index
						for _, col := range cols {
							if colName.Name.String() == col {
								indexColumns = append(indexColumns, colName.Name.String())
							}
						}
					}
				}

				if len(indexColumns) == 0 {
					// no index
					return nil
				}

				tableName = &ast.TableName{
					Schema: colNames[0].Schema,
					Name:   model.NewCIStr(table),
				}
				skewness, err := astutil.CalculateIndexSkewness(input.Ctx, tableName, indexColumns)
				if err != nil {
					logging.Errorf("get index skewness failed, sql: %v, error: %v", input.Node.Text(), err)
					return nil
				}

				// has index, check the skewness
				for col, d := range skewness {
					if d > threshold {
						AddResult(input.Res, input.Rule, DDLAvoidHighSkewIndexColumn, col, threshold)
					}
				}

			}
		}

	}

	return nil
}

const (
	DDLPrimaryKeyColumnCountLimit = "ddl_primary_key_column_count_limit"
)

func checkDDLPrimaryKeyColumnCountLimit(input *RuleHandlerInput) error {
	// get expected param value
	param := input.Rule.Params.GetParam(DefaultSingleParamKeyName)
	if param == nil {
		return fmt.Errorf("param %s not found", DefaultSingleParamKeyName)
	}
	maxColumnCount := param.Int()

	switch stmt := input.Node.(type) {
	case *ast.CreateTableStmt:
		// "create table ..."
		constraint := astutil.GetTableConstraint(stmt.Constraints, ast.ConstraintPrimaryKey)
		if nil != constraint {
			//this is a table primary key definition
			if len(constraint.Keys) > maxColumnCount {
				AddResult(input.Res, input.Rule, DDLPrimaryKeyColumnCountLimit, maxColumnCount)
			}
		}
	case *ast.AlterTableStmt:
		// "alter table"
		for _, spec := range astutil.GetAlterTableCommandsByTypes(stmt, ast.AlterTableAddConstraint) {
			// "alter table ... add constraint..."
			constraint := spec.Constraint
			if nil != spec.Constraint && spec.Constraint.Tp == ast.ConstraintPrimaryKey {
				//"alter table ... add primary key ..."
				if len(constraint.Keys) > maxColumnCount {
					AddResult(input.Res, input.Rule, DDLPrimaryKeyColumnCountLimit, maxColumnCount)
				}
			}
		}
	}
	return nil
}

const (
	DDLTimeColumnDefaultValue = "ddl_time_column_default_value"
)

func checkDDLTimeColumnDefaultValue(input *RuleHandlerInput) error {
	violateColumns := []*ast.ColumnDef{}
	switch stmt := input.Node.(type) {
	case *ast.CreateTableStmt:
		for _, col := range stmt.Cols {
			if astutil.IsColumnTypeEqual(col, mysql.TypeTimestamp, mysql.TypeDatetime) {
				//the column type is timestamp or datetime
				if astutil.IsColumnHasOption(col, ast.ColumnOptionDefaultValue) {
					//the column has "DEFAULT" constraint
					continue
				}
				violateColumns = append(violateColumns, col)
			}
		}
	case *ast.AlterTableStmt:
		for _, spec := range astutil.GetAlterTableCommandsByTypes(stmt, ast.AlterTableAddColumns, ast.AlterTableChangeColumn, ast.AlterTableModifyColumn) {
			for _, col := range spec.NewColumns {
				if astutil.IsColumnTypeEqual(col, mysql.TypeTimestamp, mysql.TypeDatetime) {
					//the column type is timestamp or datetime
					if astutil.IsColumnHasOption(col, ast.ColumnOptionDefaultValue) {
						//the column has "DEFAULT" constraint
						continue
					}
					violateColumns = append(violateColumns, col)
				}
			}
		}
	}

	if len(violateColumns) > 0 {
		AddResult(input.Res, input.Rule, DDLTimeColumnDefaultValue, astutil.JoinColumnNames(violateColumns))
	}
	return nil
}

const (
	DDLIntegerDisplayWidth = "ddl_integer_display_width"
)

func checkDDLIntegerDisplayWidth(input *RuleHandlerInput) error {
	violateColumns := []*ast.ColumnDef{}
	intTypes := []byte{mysql.TypeInt24, mysql.TypeLong, mysql.TypeLonglong, mysql.TypeShort, mysql.TypeTiny}
	switch stmt := input.Node.(type) {
	case *ast.CreateTableStmt:
		for _, col := range stmt.Cols {
			if astutil.IsColumnTypeEqual(col, intTypes...) {
				if astutil.GetColumnWidth(col) > 0 {
					if !mysql.HasZerofillFlag(col.Tp.Flag) {
						violateColumns = append(violateColumns, col)
					}
				}
			}
		}
	case *ast.AlterTableStmt:
		for _, spec := range astutil.GetAlterTableCommandsByTypes(stmt, ast.AlterTableAddColumns, ast.AlterTableModifyColumn, ast.AlterTableChangeColumn) {
			for _, col := range spec.NewColumns {
				if astutil.IsColumnTypeEqual(col, intTypes...) {
					if astutil.GetColumnWidth(col) > 0 {
						if !mysql.HasZerofillFlag(col.Tp.Flag) {
							violateColumns = append(violateColumns, col)
						}
					}
				}
			}
		}
	}

	if len(violateColumns) > 0 {
		AddResult(input.Res, input.Rule, DDLIntegerDisplayWidth)
	}
	return nil
}

const (
	DDLColumnMustHaveComment = "ddl_column_must_have_comment"
)

func checkDDLColumnMustHaveComment(input *RuleHandlerInput) error {
	violateColumns := []*ast.ColumnDef{}
	switch stmt := input.Node.(type) {
	case *ast.CreateTableStmt:
		for _, col := range stmt.Cols {
			//if the column has "COMMENT" option and its comment is not only spaces or empty strings, ignore it
			if c := astutil.GetColumnOption(col, ast.ColumnOptionComment); nil != c && len(strings.TrimSpace(astutil.GetValueExprStr(c.Expr))) > 0 {
				continue
			}

			violateColumns = append(violateColumns, col)
		}
	case *ast.AlterTableStmt:
		for _, spec := range astutil.GetAlterTableCommandsByTypes(stmt, ast.AlterTableAddColumns, ast.AlterTableChangeColumn, ast.AlterTableModifyColumn) {
			for _, col := range spec.NewColumns {
				//if the column has "COMMENT" option and its comment is not only spaces or empty strings, ignore it
				if c := astutil.GetColumnOption(col, ast.ColumnOptionComment); nil != c && len(strings.TrimSpace(astutil.GetValueExprStr(c.Expr))) > 0 {
					continue
				}

				violateColumns = append(violateColumns, col)
			}
		}
	}

	if len(violateColumns) > 0 {
		AddResult(input.Res, input.Rule, DDLColumnMustHaveComment, astutil.JoinColumnNames(violateColumns))
	}
	return nil
}

const (
	DDLMustHaveUpdateTimeColumn = "ddl_must_have_update_time_column"
)

func checkDDLMustHaveUpdateTimeColumn(input *RuleHandlerInput) error {
	// get expected update_time column name in config
	updateTimeColumnName := input.Rule.Params.GetParam(DefaultSingleParamKeyName).String()
	found := false

	switch stmt := input.Node.(type) {
	case *ast.CreateTableStmt:
		// "create table"
		for _, col := range stmt.Cols {
			if strings.EqualFold(astutil.GetColumnName(col), updateTimeColumnName) {
				// the column is update_time column
				if astutil.IsColumnTypeEqual(col, mysql.TypeTimestamp) || astutil.IsColumnTypeEqual(col, mysql.TypeDatetime) {
					// the column is Timestamp-type or DateTime-type
					if c := astutil.GetColumnOption(col, ast.ColumnOptionDefaultValue); nil != c && astutil.IsOptionFuncCall(c, "current_timestamp") {
						// the column has "DEFAULT" constraint, the "DEFAULT" value is current_timestamp
						if c := astutil.GetColumnOption(col, ast.ColumnOptionOnUpdate); nil != c && astutil.IsOptionFuncCall(c, "current_timestamp") {
							// the column has "ON UPDATE" constraint, the "DEFAULT" value is current_timestamp
							found = true
						}
					}
				}
			}
		}

		if !found {
			//the column is not created by "create table..."
			AddResult(input.Res, input.Rule, DDLMustHaveUpdateTimeColumn, updateTimeColumnName)
		}
	case *ast.AlterTableStmt:
		// "alter table"
		for _, spec := range astutil.GetAlterTableCommandsByTypes(stmt, ast.AlterTableAddColumns, ast.AlterTableChangeColumn, ast.AlterTableModifyColumn) {
			// "alter table add column" or "alter table change column" or "alter table add column"
			for _, col := range spec.NewColumns {
				if strings.EqualFold(astutil.GetColumnName(col), updateTimeColumnName) {
					violated := true
					// the column is update_time column
					if astutil.IsColumnTypeEqual(col, mysql.TypeTimestamp, mysql.TypeDatetime) {
						// the column type is timestamp or datetime
						if astutil.IsColumnHasOption(col, ast.ColumnOptionDefaultValue) {
							// the column has "DEFAULT" option
							option := astutil.GetColumnOption(col, ast.ColumnOptionDefaultValue)
							if astutil.IsOptionFuncCall(option, "current_timestamp") {
								// the "DEFAULT" value is current_timestamp
								if astutil.IsColumnHasOption(col, ast.ColumnOptionOnUpdate) {
									// the column has "ON UPDATE" option
									option := astutil.GetColumnOption(col, ast.ColumnOptionOnUpdate)
									if astutil.IsOptionFuncCall(option, "current_timestamp") {
										// the "ON UPDATE" value is current_timestamp
										violated = false
									}
								}
							}
						}
					}
					if violated {
						// the column is not created by "alter table ..."
						AddResult(input.Res, input.Rule, DDLMustHaveUpdateTimeColumn, updateTimeColumnName)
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
	DDLNotNullRequiresDefault = "ddl_not_null_requires_default"
)

func checkDDLNotNullRequiresDefault(input *RuleHandlerInput) error {
	violateColumns := []*ast.ColumnDef{}
	switch stmt := input.Node.(type) {
	case *ast.CreateTableStmt:
		for _, col := range stmt.Cols {
			// if the column has "NOT NULL" constraint but no "DEFAULT" constraint
			if astutil.IsColumnHasOption(col, ast.ColumnOptionNotNull) && !astutil.IsColumnHasOption(col, ast.ColumnOptionDefaultValue) {
				violateColumns = append(violateColumns, col)
			}
		}
	case *ast.AlterTableStmt:
		for _, spec := range astutil.GetAlterTableCommandsByTypes(stmt, ast.AlterTableAddColumns, ast.AlterTableModifyColumn, ast.AlterTableChangeColumn) {
			for _, col := range spec.NewColumns {
				// if the column has "NOT NULL" constraint but no "DEFAULT" constraint
				if astutil.IsColumnHasOption(col, ast.ColumnOptionNotNull) && !astutil.IsColumnHasOption(col, ast.ColumnOptionDefaultValue) {
					violateColumns = append(violateColumns, col)
				}
			}
		}
	}

	if len(violateColumns) > 0 {
		AddResult(input.Res, input.Rule, DDLNotNullRequiresDefault)
		return nil
	}

	return nil
}

const (
	DDLAvoidFullWidthQuotes = "ddl_avoid_full_width_quotes"
)

func checkDDLAvoidFullWidthQuotes(input *RuleHandlerInput) error {
	switch input.Node.(type) {
	case ast.DDLNode:
		if strings.Contains(input.Node.Text(), "“") {
			AddResult(input.Res, input.Rule, input.Rule.Name)
		}
	}
	return nil
}

const (
	DDLTableCharacterSetRequired = "ddl_table_character_set_required"
)

func checkDDLTableCharacterSetRequired(input *RuleHandlerInput) error {
	// get expected param value
	param := input.Rule.Params.GetParam(DefaultSingleParamKeyName)
	if param == nil {
		return fmt.Errorf("param %s not found", DefaultSingleParamKeyName)
	}
	// 获取规则指定的标准字符集
	expectedCharset := param.String()

	switch stmt := input.Node.(type) {
	case *ast.CreateTableStmt:
		// 检查 CREATE TABLE 语句中的字符集
		if option := astutil.GetTableOption(stmt.Options, ast.TableOptionCharset); option != nil {
			if !strings.EqualFold(option.StrValue, expectedCharset) {
				AddResult(input.Res, input.Rule, input.Rule.Name, expectedCharset)
			}
		}
	case *ast.AlterTableStmt:
		// 检查 ALTER TABLE 语句中的字符集
		for _, spec := range astutil.GetAlterTableCommandsByTypes(stmt, ast.AlterTableOption) {
			for _, option := range spec.Options {
				if option.Tp == ast.TableOptionCharset {
					if !strings.EqualFold(option.StrValue, expectedCharset) {
						AddResult(input.Res, input.Rule, input.Rule.Name, expectedCharset)
						break
					}
				}
			}
		}
	case *ast.CreateDatabaseStmt:
		// 检查 CREATE DATABASE 语句中的字符集
		if option := astutil.GetDatabaseOption(stmt.Options, ast.DatabaseOptionCharset); option != nil {
			if !strings.EqualFold(option.Value, expectedCharset) {
				AddResult(input.Res, input.Rule, input.Rule.Name, expectedCharset)
			}
		}
	case *ast.AlterDatabaseStmt:
		// 检查 ALTER DATABASE 语句中的字符集
		if option := astutil.GetDatabaseOption(stmt.Options, ast.DatabaseOptionCharset); option != nil {
			if !strings.EqualFold(option.Value, expectedCharset) {
				AddResult(input.Res, input.Rule, input.Rule.Name, expectedCharset)
			}
		}
	default:
		return nil
	}

	return nil
}

const (
	DDLProhibitLargeTableColumnTypeChange = "ddl_prohibit_large_table_column_type_change"
)

func checkDDLProhibitLargeTableColumnTypeChange(input *RuleHandlerInput) error {
	// get expected param value
	param := input.Rule.Params.GetParam(DefaultSingleParamKeyName)
	if param == nil {
		return fmt.Errorf("param %s not found", DefaultSingleParamKeyName)
	}
	maxSize, err := strconv.Atoi(param.Value)
	if err != nil {
		return fmt.Errorf("param %s must be an integer", param.Value)
	}

	switch stmt := input.Node.(type) {
	case *ast.AlterTableStmt:
		// "alter table"

		if len(astutil.GetAlterTableCommandsByTypes(stmt, ast.AlterTableChangeColumn, ast.AlterTableModifyColumn)) > 0 {
			// "alter table... change/alter table... modify"

			// get the size of table
			size, err := astutil.GetTableSizeMB(input.Ctx, stmt.Table.Name.String())
			if err != nil {
				logging.Errorf("get table size failed, sql: %v, error: %v", input.Node.Text(), err)
				return nil
			}

			if size > int64(maxSize*1024) {
				// report rule violation
				AddResult(input.Res, input.Rule, DDLProhibitLargeTableColumnTypeChange, maxSize)
			}
		}
	}
	return nil
}

const (
	DDLTableMustHaveComment = "ddl_table_must_have_comment"
)

func checkDDLTableMustHaveComment(input *RuleHandlerInput) error {
	switch stmt := input.Node.(type) {
	case *ast.CreateTableStmt:
		// Check if the table has a comment at the end
		hasComment := false
		for _, opt := range stmt.Options {
			if opt.Tp == ast.TableOptionComment {
				hasComment = true
				break
			}
		}

		// If no comment is found, add the SQL to the result
		if !hasComment {
			AddResult(input.Res, input.Rule, DDLTableMustHaveComment)
		}
	}

	return nil
}

const (
	DDLVarcharIndexLengthLimit = "ddl_varchar_index_length_limit"
)

func checkDDLVarcharIndexLengthLimit(input *RuleHandlerInput) error {
	// get expected length of varchar
	expectedLength := input.Rule.Params.GetParam(DefaultSingleParamKeyName).Int()

	var indexColName []string
	switch stmt := input.Node.(type) {
	case *ast.CreateTableStmt:
		// "create table..."

		// count index column in column definition
		for _, col := range stmt.Cols {
			if astutil.IsColumnHasOption(col, ast.ColumnOptionUniqKey) || astutil.IsColumnPrimaryKey(col) {
				indexColName = append(indexColName, astutil.GetColumnName(col))
			}
		}

		constraints := astutil.GetTableConstraints(stmt.Constraints, astutil.GetIndexConstraintTypes()...)
		// count index column in table constraint
		for _, constraint := range constraints {
			for _, key := range constraint.Keys {
				indexColName = append(indexColName, astutil.GetIndexColName(key))
			}
		}

		// check if the column type is varchar and the length of varchar is greater than expectedLength
		for _, col := range stmt.Cols {
			if astutil.IsStrInSlice(astutil.GetColumnName(col), indexColName) {
				// the column is index column
				if astutil.IsColumnTypeEqual(col, mysql.TypeVarchar) {
					// the column type is varchar
					if astutil.GetColumnWidth(col) >= expectedLength {
						// the column width exceeds the expected length
						AddResult(input.Res, input.Rule, DDLVarcharIndexLengthLimit, astutil.GetColumnName(col))
						return nil
					}
				}
			}
		}

	case *ast.CreateIndexStmt:
		// "create index..."

		var indexColName []string
		// get index column in "create index ..."
		for _, col := range stmt.IndexPartSpecifications {
			indexColName = append(indexColName, astutil.GetIndexColName(col))
		}

		// get create table stmt in context
		createTableStmt, err := astutil.GetCreateTableStmt(input.Ctx, stmt.Table)
		if nil != err {
			return err
		}

		// check if the column type is varchar and the length of varchar is greater than expectedLength
		for _, col := range createTableStmt.Cols {
			if astutil.IsStrInSlice(astutil.GetColumnName(col), indexColName) {
				// the column is index column
				if astutil.IsColumnTypeEqual(col, mysql.TypeVarchar) {
					// the column type is varchar
					if astutil.GetColumnWidth(col) >= expectedLength {
						// the column width exceeds the expected length
						AddResult(input.Res, input.Rule, DDLVarcharIndexLengthLimit, astutil.GetColumnName(col))
						return nil
					}
				}
			}
		}

	case *ast.AlterTableStmt:
		// "alter table"

		var indexColName []string
		for _, spec := range astutil.GetAlterTableCommandsByTypes(stmt, ast.AlterTableAddConstraint) {
			// get index column in alter table command
			for _, constraint := range astutil.GetTableConstraints([]*ast.Constraint{spec.Constraint}, astutil.GetIndexConstraintTypes()...) {
				for _, key := range constraint.Keys {
					indexColName = append(indexColName, astutil.GetIndexColName(key))
				}
			}
		}

		// get create table stmt in context
		createTableStmt, err := astutil.GetCreateTableStmt(input.Ctx, stmt.Table)
		if nil != err {
			return err
		}

		// check if the column type is varchar and the length of varchar is greater than expectedLength
		for _, col := range createTableStmt.Cols {
			if astutil.IsStrInSlice(astutil.GetColumnName(col), indexColName) {
				// the column is index column
				if astutil.IsColumnTypeEqual(col, mysql.TypeVarchar) {
					// the column type is varchar
					if astutil.GetColumnWidth(col) >= expectedLength {
						// the column width exceeds the expected length
						AddResult(input.Res, input.Rule, DDLVarcharIndexLengthLimit, astutil.GetColumnName(col))
						return nil
					}
				}
			}
		}
	}
	return nil
}

const (
	DDLDoNotChangeColumnOrder = "ddl_do_not_change_column_order"
)

func checkDDLDoNotChangeColumnOrder(input *RuleHandlerInput) error {
	switch stmt := input.Node.(type) {
	case *ast.AlterTableStmt:
		specs := util.GetAlterTableSpecByTp(stmt.Specs, ast.AlterTableAddColumns, ast.AlterTableModifyColumn,
			ast.AlterTableChangeColumn)

		for _, spec := range specs {
			if spec.Position == nil {
				continue
			}
			if spec.Position.Tp == ast.ColumnPositionFirst || spec.Position.Tp == ast.ColumnPositionAfter {
				AddResult(input.Res, input.Rule, DDLDoNotChangeColumnOrder)
			}
		}
	}
	return nil
}

const (
	DDLAvoidDropExceptIndex = "ddl_avoid_drop_except_index"
)

func checkDDLAvoidDropExceptIndex(input *RuleHandlerInput) error {
	switch stmt := input.Node.(type) {
	case *ast.AlterTableStmt:
		// 检查 ALTER TABLE 语句中的 DROP 操作
		for _, spec := range stmt.Specs {
			// 如果 DROP 的对象不是索引，则报告违规
			switch spec.Tp {
			case ast.AlterTableDropColumn:
				AddResult(input.Res, input.Rule, DDLAvoidDropExceptIndex)
				break
			case ast.AlterTableDropPrimaryKey:
				AddResult(input.Res, input.Rule, DDLAvoidDropExceptIndex)
				break
			case ast.AlterTableModifyColumn:
				AddResult(input.Res, input.Rule, DDLAvoidDropExceptIndex)
				break
			case ast.AlterTableDropForeignKey:
				AddResult(input.Res, input.Rule, DDLAvoidDropExceptIndex)
				break
			case ast.AlterTableDropCheck:
				AddResult(input.Res, input.Rule, DDLAvoidDropExceptIndex)
				break
			case ast.AlterTableDropPartition:
				AddResult(input.Res, input.Rule, DDLAvoidDropExceptIndex)
				break
			case ast.AlterTableAlterColumn:
				// ref code: github.com/pingcap/parser/ast/ddl.go
				// In: func (n *AlterTableSpec) Restore(ctx *format.RestoreCtx) error {
				// case AlterTableAlterColumn: 中的处理方式
				if spec.NewColumns != nil {
					if len(spec.NewColumns[0].Options) == 0 {
						AddResult(input.Res, input.Rule, DDLAvoidDropExceptIndex)
					}
				}
			}
		}
	case *ast.DropDatabaseStmt:
		AddResult(input.Res, input.Rule, DDLAvoidDropExceptIndex)
	case *ast.DropTableStmt: // 包含了 view
		AddResult(input.Res, input.Rule, DDLAvoidDropExceptIndex)
	case *ast.DropSequenceStmt:
		AddResult(input.Res, input.Rule, DDLAvoidDropExceptIndex)
	case *ast.UnparsedStmt:
		// alter table t1 drop constraint ...
		match1 := alter_table1.MatchString(input.Node.Text())
		if match1 {
			matches2 := drop_constraint2.MatchString(input.Node.Text())
			if matches2 {
				AddResult(input.Res, input.Rule, DDLAvoidDropExceptIndex)
			}
		} else {
			// drop EVENT/PROCEDURE/FUNCTION/TRIGGER/VIEW xxx.....
			if dropReg1.MatchString(input.Node.Text()) {
				AddResult(input.Res, input.Rule, DDLAvoidDropExceptIndex)
			}
		}

	}
	return nil
}

var dropReg1 = regexp.MustCompile(`(?i)\bDROP\s+(EVENT|PROCEDURE|FUNCTION|TRIGGER|VIEW)\s+`)

var alter_table1 = regexp.MustCompile(`(?i)\balter\s+table\s+`)
var drop_constraint2 = regexp.MustCompile(`(?i)drop\s+constraint\s+`)

const (
	DDLAvoidForeignKey = "ddl_avoid_foreign_key"
)

func checkDDLAvoidForeignKey(input *RuleHandlerInput) error {
	switch stmt := input.Node.(type) {
	case *ast.CreateTableStmt:
		// 检查 CREATE TABLE 语句中的外键约束
		if constraint := astutil.GetTableConstraint(stmt.Constraints, ast.ConstraintForeignKey); constraint != nil {
			// 存在外键约束，报告违规
			AddResult(input.Res, input.Rule, DDLAvoidForeignKey)
			return nil
		}
	case *ast.AlterTableStmt:
		// 检查 ALTER TABLE 语句中的外键约束
		for _, spec := range astutil.GetAlterTableCommandsByTypes(stmt, ast.AlterTableAddConstraint) {
			if constraint := astutil.GetTableConstraint([]*ast.Constraint{spec.Constraint}, ast.ConstraintForeignKey); constraint != nil {
				// 存在外键约束，报告违规
				AddResult(input.Res, input.Rule, DDLAvoidForeignKey)
				return nil
			}
		}
	}
	return nil
}

const (
	DDLProhibitDropColumn = "ddl_prohibit_drop_column"
)

func checkDDLProhibitDropColumn(input *RuleHandlerInput) error {
	switch stmt := input.Node.(type) {
	case *ast.AlterTableStmt:
		// "alter table ..."
		for _, spec := range stmt.Specs {
			if astutil.IsAlterTableCommand(spec, ast.AlterTableDropColumn) {
				// "alter table ... drop column ..."
				AddResult(input.Res, input.Rule, DDLProhibitDropColumn)
				return nil
			}
		}
	default:
		return nil
	}
	return nil
}

const (
	DDLProhibitDropForeignKey = "ddl_prohibit_drop_foreign_key"
)

func checkDDLProhibitDropForeignKey(input *RuleHandlerInput) error {
	switch stmt := input.Node.(type) {
	case *ast.AlterTableStmt:
		for range astutil.GetAlterTableCommandsByTypes(stmt, ast.AlterTableDropForeignKey) {
			AddResult(input.Res, input.Rule, DDLProhibitDropForeignKey)
		}
	default:
		return nil
	}
	return nil
}

const (
	DDLAvoidChangeTableCharset = "ddl_avoid_change_table_charset"
)

func checkDDLAvoidChangeTableCharset(input *RuleHandlerInput) error {
	switch stmt := input.Node.(type) {
	case *ast.AlterTableStmt:
		// "alter table"
		for _, spec := range astutil.GetAlterTableCommandsByTypes(stmt, ast.AlterTableOption) {
			// "alter table option"
			if astutil.IsAlterTableCommandAlterOption(spec, ast.TableOptionCharset) {
				// "ALTER TABLE ... CONVERT TO CHARACTER SET ..." or "ALTER TABLE ... CHARACTER SET ..."
				AddResult(input.Res, input.Rule, input.Rule.Name)
			}

			if astutil.IsAlterTableCommandAlterOption(spec, ast.TableOptionCollate) {
				// "ALTER TABLE ... COLLATE ..."
				AddResult(input.Res, input.Rule, input.Rule.Name)
			}
		}
	}
	return nil
}

const (
	DDLProhibitRenameTableOrColumn = "ddl_prohibit_rename_table_or_column"
)

func checkDDLProhibitRenameTableOrColumn(input *RuleHandlerInput) error {
	switch stmt := input.Node.(type) {
	case *ast.AlterTableStmt:
		for range astutil.GetAlterTableCommandsByTypes(stmt, ast.AlterTableRenameTable, ast.AlterTableRenameColumn) {
			//"alter table ... rename table ..." or "alter table ... rename column ..."
			AddResult(input.Res, input.Rule, DDLProhibitRenameTableOrColumn)
			return nil
		}
		for _, cmd := range astutil.GetAlterTableCommandsByTypes(stmt, ast.AlterTableChangeColumn) {
			//"alter table ... change column ..."
			if cmd.OldColumnName != cmd.NewColumns[0].Name {
				//the column name is changed
				AddResult(input.Res, input.Rule, DDLProhibitRenameTableOrColumn)
				return nil
			}
		}
	case *ast.RenameTableStmt:
		//"rename table ..."
		AddResult(input.Res, input.Rule, DDLProhibitRenameTableOrColumn)
	}
	return nil
}

const (
	DDLColumnTableCharsetConsistent = "ddl_column_table_charset_consistent"
)

func checkDDLColumnTableCharsetConsistent(input *RuleHandlerInput) error {
	violateColumns := []*ast.ColumnDef{}
	var tableCharset string
	var err error

	switch stmt := input.Node.(type) {
	case *ast.CreateTableStmt:
		// Get table charset from CREATE TABLE statement
		if charsetOption := astutil.GetTableOption(stmt.Options, ast.TableOptionCharset); charsetOption != nil {
			tableCharset = charsetOption.StrValue
		} else {
			// If no table charset specified, get from schema default
			tableCharset, err = input.Ctx.GetSchemaCharacter(stmt.Table, "")
			if err != nil {
				return err
			}
		}

		// Check each column's charset against table charset
		for _, col := range stmt.Cols {
			if astutil.IsColumnHasSpecifiedCharset(col) {
				columnCharset := col.Tp.Charset
				if !strings.EqualFold(columnCharset, tableCharset) {
					violateColumns = append(violateColumns, col)
				}
			}
		}

	case *ast.AlterTableStmt:
		// Get table charset from ALTER TABLE statement
		tableCharset, err = input.Ctx.GetSchemaCharacter(stmt.Table, "")
		if err != nil {
			return err
		}

		// Check if table charset is being changed in this ALTER statement
		for _, spec := range stmt.Specs {
			// Use the last defined table character set
			if spec.Tp == ast.AlterTableOption {
				for _, option := range spec.Options {
					if option.Tp == ast.TableOptionCharset {
						tableCharset = option.StrValue
						break
					}
				}
			}
		}

		// Check columns in ALTER TABLE commands
		for _, spec := range astutil.GetAlterTableCommandsByTypes(stmt, ast.AlterTableAddColumns, ast.AlterTableChangeColumn, ast.AlterTableModifyColumn) {
			for _, col := range spec.NewColumns {
				if astutil.IsColumnHasSpecifiedCharset(col) {
					columnCharset := col.Tp.Charset
					if !strings.EqualFold(columnCharset, tableCharset) {
						violateColumns = append(violateColumns, col)
					}
				}
			}
		}
	}

	if len(violateColumns) > 0 {
		AddResult(input.Res, input.Rule, DDLColumnTableCharsetConsistent, astutil.JoinColumnNames(violateColumns))
	}
	return nil
}

const (
	DDLAvoidProhibitedTablespace = "ddl_avoid_prohibited_tablespace"
)

func checkDDLAvoidProhibitedTablespace(input *RuleHandlerInput) error {
	switch stmt := input.Node.(type) {
	case *ast.CreateTableStmt:
		// "create table..."
		for _, option := range stmt.Options {
			// "create table..."
			if option.Tp == ast.TableOptionTablespace && strings.EqualFold(option.StrValue, "innodb_system") {
				//"create table... tablespace innodb_system..."
				AddResult(input.Res, input.Rule, DDLAvoidProhibitedTablespace)
				return nil
			}
		}
	case *ast.AlterTableStmt:
		for _, spec := range astutil.GetAlterTableCommandsByTypes(stmt, ast.AlterTableOption) {
			// "alter table... tablespace ..."
			if len(spec.Options) > 0 && strings.EqualFold(spec.Options[0].StrValue, "innodb_system") {
				//"alter table... tablespace innodb_system..."
				AddResult(input.Res, input.Rule, DDLAvoidProhibitedTablespace)
				return nil
			}
		}
	}
	return nil
}

const (
	DDLCreateTableWithIndex = "ddl_create_table_with_index"
)

func checkDDLCreateTableWithIndex(input *RuleHandlerInput) error {
	switch stmt := input.Node.(type) {
	case *ast.CreateTableStmt:
		// "create table..."
		found := false

		// check if secondary index is defined
		constraints := astutil.GetTableConstraints(stmt.Constraints,
			ast.ConstraintIndex,
			ast.ConstraintUniqIndex,
			ast.ConstraintKey,
			ast.ConstraintUniq,
			ast.ConstraintUniqKey,
		)
		if len(constraints) > 0 {
			found = true
		}

		// check if index is defined in column definition
		for _, col := range stmt.Cols {
			if astutil.IsColumnHasOption(col, ast.ColumnOptionUniqKey) {
				found = true
			}
		}

		if !found {
			AddResult(input.Res, input.Rule, DDLCreateTableWithIndex)
		}
	}
	return nil
}

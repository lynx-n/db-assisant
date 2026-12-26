// 使用建议类规则实现。

package rule

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"DBAssistant/pkg/audit/mysql/internal/rule/util"

	"github.com/pingcap/parser/ast"
	parserdriver "github.com/pingcap/tidb/types/parser_driver"
)

func checkMergeAlterTable(input *RuleHandlerInput) error {
	switch stmt := input.Node.(type) {
	case *ast.AlterTableStmt:
		// merge alter table
		info, exist := input.Ctx.GetTableInfo(stmt.Table)
		if exist {
			if info.AlterTables != nil && len(info.AlterTables) > 0 {
				addResult(input.Res, input.Rule, DDLCheckAlterTableNeedMerge)
			}
		}
	}
	return nil
}

func checkIfNotExist(input *RuleHandlerInput) error {
	switch stmt := input.Node.(type) {
	case *ast.CreateTableStmt:
		// check `if not exists`
		if !stmt.IfNotExists {
			addResult(input.Res, input.Rule, DDLCheckPKWithoutIfNotExists)
		}
	}
	return nil
}

func disableDropStmt(input *RuleHandlerInput) error {
	// specific check
	switch input.Node.(type) {
	case *ast.DropDatabaseStmt:
		addResult(input.Res, input.Rule, DDLDisableDropStatement)
	case *ast.DropTableStmt:
		addResult(input.Res, input.Rule, DDLDisableDropStatement)
	}
	return nil
}

func checkTransactionIsolationLevel(input *RuleHandlerInput) error {
	switch stmt := input.Node.(type) {
	case *ast.SetStmt:
		for _, variable := range stmt.Variables {
			if stringListContains([]string{"tx_isolation", "tx_isolation_one_shot"}, variable.Name) {
				switch node := variable.Value.(type) {
				case *parserdriver.ValueExpr:
					if node.Datum.GetString() != ast.ReadCommitted {
						addResult(input.Res, input.Rule, DDLCheckTransactionIsolationLevel)
						return nil
					}
				}
			}
		}
	default:
		return nil
	}
	return nil
}

func checkTablePartition(input *RuleHandlerInput) error {
	switch stmt := input.Node.(type) {
	case *ast.AlterTableStmt:
		for _, spec := range stmt.Specs {
			if spec.PartitionNames != nil || spec.PartDefinitions != nil || spec.Partition != nil {
				addResult(input.Res, input.Rule, DDLCheckTablePartition)
				return nil
			}
		}
	case *ast.CreateTableStmt:
		if stmt.Partition != nil {
			addResult(input.Res, input.Rule, DDLCheckTablePartition)
			return nil
		}
	default:
		return nil
	}
	return nil
}

func checkCreateView(input *RuleHandlerInput) error {
	switch input.Node.(type) {
	case *ast.CreateViewStmt:
		addResult(input.Res, input.Rule, input.Rule.Name)
	}
	return nil
}

// CREATE
//
//	[DEFINER = user]
//	TRIGGER trigger_name
//	trigger_time trigger_event
//	ON tbl_name FOR EACH ROW
//	[trigger_order]
//	trigger_body
//
// ref:https://dev.mysql.com/doc/refman/8.0/en/create-trigger.html
//
// For now, we do character matching for CREATE TRIGGER Statement. Maybe we need
// more accurate match by adding such syntax support to parser.
func checkCreateTrigger(input *RuleHandlerInput) error {
	switch input.Node.(type) {
	case *ast.UnparsedStmt:
		if createTriggerReg1.MatchString(input.Node.Text()) ||
			createTriggerReg2.MatchString(input.Node.Text()) {
			addResult(input.Res, input.Rule, input.Rule.Name)
		}
	}
	return nil
}

// CREATE
//
//	[DEFINER = user]
//	FUNCTION sp_name ([func_parameter[,...]])
//	RETURNS type
//	[characteristic ...] routine_body
//
// ref: https://dev.mysql.com/doc/refman/5.7/en/create-procedure.html
// For now, we do character matching for CREATE FUNCTION Statement. Maybe we need
// more accurate match by adding such syntax support to parser.
func checkCreateFunction(input *RuleHandlerInput) error {
	switch input.Node.(type) {
	case *ast.UnparsedStmt:
		if createFunctionReg1.MatchString(input.Node.Text()) ||
			createFunctionReg2.MatchString(input.Node.Text()) {
			addResult(input.Res, input.Rule, input.Rule.Name)
		}
	}
	return nil
}

// CREATE
//
//	[DEFINER = user]
//	PROCEDURE sp_name ([proc_parameter[,...]])
//	[characteristic ...] routine_body
//
// ref: https://dev.mysql.com/doc/refman/8.0/en/create-procedure.html
// For now, we do character matching for CREATE PROCEDURE Statement. Maybe we need
// more accurate match by adding such syntax support to parser.
func checkCreateProcedure(input *RuleHandlerInput) error {
	switch input.Node.(type) {
	case *ast.UnparsedStmt:
		if createProcedureReg1.MatchString(input.Node.Text()) ||
			createProcedureReg2.MatchString(input.Node.Text()) {
			addResult(input.Res, input.Rule, input.Rule.Name)
		}
	}
	return nil
}

func checkSortColumnLength(input *RuleHandlerInput) error {
	maxLength := input.Rule.Params.GetParam(DefaultSingleParamKeyName).Int()

	type col struct {
		Table   *ast.TableName
		ColName string
	}
	checkColumns := []col{}

	buildCheckColumns := func(colName *ast.ColumnNameExpr, singleTableSource *ast.TableName) {
		var table *ast.TableName
		if singleTableSource == nil { // 这种情况是查询多表
			if colName.Name.Table.O == "" { // 查询多表的情况下order by的字段没有指定表名，简单处理，暂不对这个字段做校验。  todo 需要校验这种情况
				return
			}
			table = &ast.TableName{
				Schema: colName.Name.Schema,
				Name:   colName.Name.Table,
			}
		} else {
			table = &ast.TableName{
				Schema: singleTableSource.Schema,
				Name:   singleTableSource.Name,
			}
		}
		checkColumns = append(checkColumns, col{
			Table:   table,
			ColName: colName.Name.Name.L,
		})
	}

	gatherColFromOrderByClause := func(orderBy *ast.OrderByClause, singleTableSource *ast.TableName) {
		if orderBy != nil {
			for _, item := range orderBy.Items {
				if item == nil {
					continue
				}
				colName, ok := item.Expr.(*ast.ColumnNameExpr)
				if !ok {
					continue
				}
				buildCheckColumns(colName, singleTableSource)
			}
		}
	}

	gatherColFromSelectStmt := func(stmt *ast.SelectStmt, singleTableSource *ast.TableName) {
		gatherColFromOrderByClause(stmt.OrderBy, singleTableSource)
		if stmt.GroupBy != nil {
			for _, item := range stmt.GroupBy.Items {
				if item == nil {
					continue
				}
				colName, ok := item.Expr.(*ast.ColumnNameExpr)
				if !ok {
					continue
				}
				buildCheckColumns(colName, singleTableSource)
			}
		}
		if stmt.Distinct {
			if stmt.Fields != nil {
				for _, field := range stmt.Fields.Fields {
					if field == nil {
						continue
					}
					colName, ok := field.Expr.(*ast.ColumnNameExpr)
					if !ok {
						continue
					}
					buildCheckColumns(colName, singleTableSource)
				}
			}
		}
	}

	invalidCols := []string{}
	checkColLen := func(column col) error {
		table, exist, err := input.Ctx.GetCreateTableStmt(column.Table)
		if err != nil {
			return err
		}
		if !exist {
			return nil
		}
		for _, def := range table.Cols {
			if def.Name.Name.L != column.ColName || def.Tp.Flen <= maxLength {
				continue
			}
			invalidCols = append(invalidCols, fmt.Sprintf("%v.%v", column.Table.Name.L, column.ColName))
		}
		return nil
	}

	var singleTable *ast.TableName
	// 简单处理表名：
	// 只在单表查询时通过from获取表名；
	// 多表查询时如果order by某个列没有指定表名，则不会检查这个列（这种情况应该不常见，暂时这样处理）
	// e.g. SELECT tb1.a,tb6.b FROM tb1,tb6 ORDER BY tb1.a,b  ->  字段b将不会被校验   todo 需要校验这种情况
	switch stmt := input.Node.(type) {
	case *ast.SelectStmt:
		if stmt.From == nil || stmt.From.TableRefs == nil {
			return nil
		}
		// join子查询里的order by不做处理
		t, ok := stmt.From.TableRefs.Left.(*ast.TableSource)
		if ok && t != nil && stmt.From.TableRefs.Right == nil {
			temp, ok := t.Source.(*ast.TableName)
			if ok {
				singleTable = temp
			}
		}
		gatherColFromSelectStmt(stmt, singleTable)
	case *ast.UnionStmt:
		// join子查询里的order by不做处理
		// 因为union会对字段进行隐式排序，而order by的字段一定是union的字段，所以不需要额外对union语句的order by等函数的字段进行检查
		if stmt.SelectList == nil {
			return nil
		}
		for _, s := range stmt.SelectList.Selects {
			if s.From == nil || s.From.TableRefs == nil {
				continue
			}
			t, ok := s.From.TableRefs.Left.(*ast.TableSource)
			if ok && t != nil && s.From.TableRefs.Right == nil {
				temp, ok := t.Source.(*ast.TableName)
				if ok {
					singleTable = temp

					// 收集select的普通目标列
					if s.Fields != nil {
						for _, field := range s.Fields.Fields {
							if c, ok := field.Expr.(*ast.ColumnNameExpr); ok && c.Name != nil {
								checkColumns = append(checkColumns, col{
									Table:   temp,
									ColName: c.Name.Name.L,
								})
							}
						}
					}
				}
			}
			gatherColFromSelectStmt(s, singleTable) // 收集group by、distinct里的列
			gatherColFromOrderByClause(s.OrderBy, singleTable)
		}
	case *ast.DeleteStmt:
		if stmt.TableRefs == nil || stmt.TableRefs.TableRefs == nil {
			return nil
		}
		t, ok := stmt.TableRefs.TableRefs.Left.(*ast.TableSource)
		if ok && t != nil && stmt.TableRefs.TableRefs.Right == nil {
			temp, ok := t.Source.(*ast.TableName)
			if ok {
				singleTable = temp
			}
		}
		gatherColFromOrderByClause(stmt.Order, singleTable)
	case *ast.UpdateStmt:
		if stmt.TableRefs == nil || stmt.TableRefs.TableRefs == nil {
			return nil
		}
		t, ok := stmt.TableRefs.TableRefs.Left.(*ast.TableSource)
		if ok && t != nil && stmt.TableRefs.TableRefs.Right == nil {
			temp, ok := t.Source.(*ast.TableName)
			if ok {
				singleTable = temp
			}
		}
		gatherColFromOrderByClause(stmt.Order, singleTable)
	default:
		return nil
	}

	for _, column := range checkColumns {
		if err := checkColLen(column); err != nil {
			return err
		}
	}

	if len(invalidCols) > 0 {
		addResult(input.Res, input.Rule, input.Rule.Name, strings.Join(invalidCols, ","))
	}

	return nil
}

// NOTE: ParamMarkerExpr is actually "?".
// ref: https://docs.pingcap.com/zh/tidb/dev/expression-syntax#%E8%A1%A8%E8%BE%BE%E5%BC%8F%E8%AF%AD%E6%B3%95-expression-syntax
// ref: https://github.com/pingcap/tidb/blob/master/types/parser_driver/value_expr.go#L247
func checkPrepareStatementPlaceholders(input *RuleHandlerInput) error {

	placeholdersCount := 0
	placeholdersLimit := input.Rule.Params.GetParam(DefaultSingleParamKeyName).Int()

	switch stmt := input.Node.(type) {
	case *ast.SelectStmt:

		if whereStmt, ok := stmt.Where.(*ast.PatternInExpr); ok && stmt.Where != nil {
			for i := range whereStmt.List {
				item := whereStmt.List[i]
				if _, ok := item.(*parserdriver.ParamMarkerExpr); ok {
					placeholdersCount++
				}
			}
		}

		if stmt.Fields != nil {
			for i := range stmt.Fields.Fields {
				item := stmt.Fields.Fields[i]
				if _, ok := item.Expr.(*parserdriver.ParamMarkerExpr); ok && item.Expr != nil {
					placeholdersCount++
				}
			}
		}

		if stmt.GroupBy != nil {
			for i := range stmt.GroupBy.Items {
				item := stmt.GroupBy.Items[i]
				if _, ok := item.Expr.(*parserdriver.ParamMarkerExpr); ok && item.Expr != nil {
					placeholdersCount++
				}
			}
		}

		if stmt.Having != nil && stmt.Having.Expr != nil {
			item := stmt.Having.Expr
			if _, ok := item.(*parserdriver.ParamMarkerExpr); ok {
				placeholdersCount++
			}
		}

		if stmt.OrderBy != nil {
			for i := range stmt.OrderBy.Items {
				item := stmt.OrderBy.Items[i]
				if _, ok := item.Expr.(*parserdriver.ParamMarkerExpr); ok && item.Expr != nil {
					placeholdersCount++
				}
			}
		}

	case *ast.InsertStmt:
		for i := range stmt.Lists {
			for j := range stmt.Lists[i] {
				item := stmt.Lists[i][j]
				if _, ok := item.(*parserdriver.ParamMarkerExpr); ok {
					placeholdersCount++
				}
			}
		}
		for i := range stmt.Setlist {
			if _, ok := stmt.Setlist[i].Expr.(*parserdriver.ParamMarkerExpr); ok && stmt.Setlist[i].Expr != nil {
				placeholdersCount++
			}
		}
		for i := range stmt.OnDuplicate {
			if _, ok := stmt.OnDuplicate[i].Expr.(*parserdriver.ParamMarkerExpr); ok && stmt.OnDuplicate[i].Expr != nil {
				placeholdersCount++
			}
		}

	case *ast.UpdateStmt:
		for i := range stmt.List {
			item := stmt.List[i]
			if _, ok := item.Expr.(*parserdriver.ParamMarkerExpr); ok && item.Expr != nil {
				placeholdersCount++
			}
		}
		if whereStmt, ok := stmt.Where.(*ast.PatternInExpr); ok && stmt.Where != nil {
			for i := range whereStmt.List {
				item := whereStmt.List[i]
				if _, ok := item.(*parserdriver.ParamMarkerExpr); ok {
					placeholdersCount++
				}
			}
		}
		if stmt.Order != nil {
			for i := range stmt.Order.Items {
				item := stmt.Order.Items[i]
				if _, ok := item.Expr.(*parserdriver.ParamMarkerExpr); ok && item.Expr != nil {
					placeholdersCount++
				}
			}
		}

	}

	if placeholdersCount > placeholdersLimit {
		addResult(input.Res, input.Rule, input.Rule.Name, placeholdersCount, placeholdersLimit)
	}
	return nil
}

func checkTransactionNotCommittedBeforeDDL(input *RuleHandlerInput) error {
	switch input.Node.(type) {
	case ast.DDLNode:
	default:
		return nil
	}

	tables := extractDDLSchemaAndTable(input.Node)
	if len(tables) == 0 {
		return nil
	}

	const transactionExecSecs = 600

	version, err := input.Ctx.GetMySQLMajorVersion()
	if err != nil {
		return err
	}

	for _, table := range tables {
		if table.Schema == "" {
			table.Schema = input.Ctx.CurrentSchema()
		}
		if table.Schema == "" {
			continue
		}

		if input.Ctx.IsLowerCaseTableName() {
			table.Schema, table.Table = strings.ToLower(table.Schema), strings.ToLower(table.Table)
		}

		if version >= 8 {
			count, err := input.Ctx.CheckTableRelatedTransactionNotCommittedMySQL8(table.Schema, table.Table)
			if err != nil {
				return err
			}
			if count > 0 {
				addResult(input.Res, input.Rule, input.Rule.Name,
					fmt.Sprintf("performance_schema.data_locks存在%d条%s的相关记录", count, table))
				return nil
			}
		} else {
			count, ExecTimeoutCount, err := input.Ctx.CheckTransactionNotCommittedMySQL5(transactionExecSecs)
			if err != nil {
				return err
			}
			if count > 0 || ExecTimeoutCount > 0 {
				addResult(input.Res, input.Rule, input.Rule.Name,
					fmt.Sprintf("information_schema.innodb_trx存在%d条记录, %d条执行时长超过%d秒", count, ExecTimeoutCount, transactionExecSecs))
				return nil
			}
		}
	}

	return nil
}

func checkTableRows(input *RuleHandlerInput) error {
	limitRowsString := input.Rule.Params.GetParam(DefaultSingleParamKeyName).String()
	limitRowsInt, err := strconv.Atoi(limitRowsString)
	if err != nil {
		return err
	}

	stmt, ok := input.Node.(*ast.CreateTableStmt)
	if !ok {
		return nil
	}

	exist, err := input.Ctx.IsTableExist(stmt.Table)
	if err != nil {
		return err
	}
	if !exist {
		return nil
	}

	rowsCount, err := input.Ctx.GetTableRowCount(stmt.Table)
	if err != nil {
		return err
	}

	if rowsCount > limitRowsInt*TenThousand {
		addResult(input.Res, input.Rule, input.Rule.Name)
	}
	return nil
}

func avoidFullText(input *RuleHandlerInput) error {
	switch stmt := input.Node.(type) {
	case *ast.CreateTableStmt:
		for _, constraint := range stmt.Constraints {
			switch constraint.Tp {
			case ast.ConstraintFulltext:
				addResult(input.Res, input.Rule, input.Rule.Name)
				return nil
			}
		}
	case *ast.AlterTableStmt:
		for _, spec := range util.GetAlterTableSpecByTp(stmt.Specs, ast.AlterTableAddConstraint) {
			switch spec.Constraint.Tp {
			case ast.ConstraintFulltext:
				addResult(input.Res, input.Rule, input.Rule.Name)
				return nil
			}
		}
	case *ast.CreateIndexStmt:
		switch stmt.KeyType {
		case ast.IndexKeyTypeFullText:
			addResult(input.Res, input.Rule, input.Rule.Name)
			return nil
		}
	}
	return nil
}

func avoidGeometry(input *RuleHandlerInput) error {
	switch stmt := input.Node.(type) {
	case *ast.CreateTableStmt:
		for _, col := range stmt.Cols {
			if util.IsGeometryColumn(col) {
				addResult(input.Res, input.Rule, input.Rule.Name)
				return nil
			}
		}
	case *ast.AlterTableStmt:
		for _, spec := range util.GetAlterTableSpecByTp(stmt.Specs, ast.AlterTableAddConstraint, ast.AlterTableAddColumns) {
			if spec.Constraint == nil {
				for _, newColumn := range spec.NewColumns {
					if util.IsGeometryColumn(newColumn) {
						addResult(input.Res, input.Rule, input.Rule.Name)
						return nil
					}
				}
			} else {
				switch spec.Constraint.Tp {
				case ast.ConstraintSpatial:
					addResult(input.Res, input.Rule, input.Rule.Name)
					return nil
				}
			}
		}
	case *ast.CreateIndexStmt:
		switch stmt.KeyType {
		case ast.IndexKeyTypeSpatial:
			addResult(input.Res, input.Rule, input.Rule.Name)
			return nil
		}
	}
	return nil
}

func avoidEvent(input *RuleHandlerInput) error {
	if util.IsEventSQL(input.Node.Text()) {
		addResult(input.Res, input.Rule, input.Rule.Name)
	}
	return nil
}

func checkCharLength(input *RuleHandlerInput) error {
	max := input.Rule.Params.GetParam(DefaultSingleParamKeyName).Int()
	charLength := 0
	switch stmt := input.Node.(type) {
	case *ast.CreateTableStmt:
		for _, col := range stmt.Cols {
			charLength += getCharLengthFromColumn(col)
		}
	case *ast.AlterTableStmt:
		if originTable, exist, err := input.Ctx.GetCreateTableStmt(stmt.Table); err == nil && exist {
			modifyColMap := make(map[string]struct{})
			for _, col := range stmt.Specs {
				if col.Tp == ast.AlterTableAddColumns {
					for _, newColumn := range col.NewColumns {
						charLength += getCharLengthFromColumn(newColumn)
					}
				} else if col.Tp == ast.AlterTableModifyColumn {
					for _, modifyCol := range col.NewColumns {
						modifyColMap[modifyCol.Name.Name.O] = struct{}{}
						charLength += getCharLengthFromColumn(modifyCol)
					}
				}
			}
			if charLength > 0 {
				for _, col := range originTable.Cols {
					// 获取建表语句char总和时，排除modify字段
					if _, ok := modifyColMap[col.Name.Name.O]; ok {
						continue
					}
					charLength += getCharLengthFromColumn(col)
				}
			}
		}
	}
	if charLength > max {
		addResult(input.Res, input.Rule, input.Rule.Name, max)
	}
	return nil
}

const (
	USAGEProhibitStoredProcedure = "usage_prohibit_stored_procedure"
)

func checkUsageProhibitStoredProcedure(input *RuleHandlerInput) error {
	// 检查是否为 CREATE PROCEDURE 或 ALTER PROCEDURE 语句

	switch input.Node.(type) {
	case *ast.UnparsedStmt:
		if createProcedureReg1.MatchString(input.Node.Text()) ||
			createProcedureReg2.MatchString(input.Node.Text()) {
			AddResult(input.Res, input.Rule, USAGEProhibitStoredProcedure)
		} else if alterProcedureReg1.MatchString(input.Node.Text()) {
			AddResult(input.Res, input.Rule, USAGEProhibitStoredProcedure)
		}
	}
	return nil
}

var alterProcedureReg1 = regexp.MustCompile(`(?i)alter[\s]+procedure[\s]+[\S\s]+`)

const (
	USAGEProhibitTrigger = "usage_prohibit_trigger"
)

func checkUsageProhibitTrigger(input *RuleHandlerInput) error {
	// 解析 SQL 语句
	switch input.Node.(type) {
	case *ast.UnparsedStmt:
		if createTriggerReg1.MatchString(input.Node.Text()) ||
			createTriggerReg2.MatchString(input.Node.Text()) {
			AddResult(input.Res, input.Rule, USAGEProhibitTrigger)
		}
	}
	return nil
}

const (
	USAGEProhibitView = "usage_prohibit_view"
)

func checkUsageProhibitView(input *RuleHandlerInput) error {
	// 解析 SQL 语句
	switch input.Node.(type) {
	// 检查是否为 CREATE VIEW 语句
	case *ast.CreateViewStmt:
		// 对于“CREATE VIEW ...” 语句，直接报告违反规则
		AddResult(input.Res, input.Rule, USAGEProhibitView)
		return nil
	}
	return nil
}

const (
	USAGECreateTableWithIfNotExists = "usage_create_table_with_if_not_exists"
)

func checkUsageCreateTableWithIfNotExists(input *RuleHandlerInput) error {
	switch stmt := input.Node.(type) {
	case *ast.CreateTableStmt:
		// 检查 "CREATE TABLE ..." 语句中是否存在 "IF NOT EXISTS"
		if !stmt.IfNotExists {
			// 如果不存在 "IF NOT EXISTS"，则报告违反规则
			AddResult(input.Res, input.Rule, USAGECreateTableWithIfNotExists)
			return nil
		}
	}
	return nil
}

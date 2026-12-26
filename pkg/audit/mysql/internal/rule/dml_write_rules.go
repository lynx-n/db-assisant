// DML 写入规则实现。

package rule

import (
	context "context"
	fmt "fmt"
	strconv "strconv"

	astutil "DBAssistant/pkg/audit/mysql/internal/rule/astutil"
	util "DBAssistant/pkg/audit/mysql/internal/rule/util"
	logging "DBAssistant/pkg/logging"

	ast "github.com/pingcap/parser/ast"
	mysql "github.com/pingcap/parser/mysql"
)

func checkDMLWithLimit(input *RuleHandlerInput) error {
	switch stmt := input.Node.(type) {
	case *ast.UpdateStmt:
		if stmt.Limit != nil {
			addResult(input.Res, input.Rule, DMLCheckWithLimit)
		}
	case *ast.DeleteStmt:
		if stmt.Limit != nil {
			addResult(input.Res, input.Rule, DMLCheckWithLimit)
		}
	}
	return nil
}

func checkDMLLimitExist(input *RuleHandlerInput) error {
	switch stmt := input.Node.(type) {
	case *ast.UpdateStmt:
		if stmt.Limit == nil {
			addResult(input.Res, input.Rule, DMLCheckLimitMustExist)
		}
	case *ast.DeleteStmt:
		if stmt.Limit == nil {
			addResult(input.Res, input.Rule, DMLCheckLimitMustExist)
		}
	}
	return nil
}

func checkDMLWithOrderBy(input *RuleHandlerInput) error {
	switch stmt := input.Node.(type) {
	case *ast.UpdateStmt:
		if stmt.Order != nil {
			addResult(input.Res, input.Rule, DMLCheckWithOrderBy)
		}
	case *ast.DeleteStmt:
		if stmt.Order != nil {
			addResult(input.Res, input.Rule, DMLCheckWithOrderBy)
		}
	}
	return nil
}

func checkDMLWithInsertColumnExist(input *RuleHandlerInput) error {
	switch stmt := input.Node.(type) {
	case *ast.InsertStmt:
		if len(stmt.Columns) == 0 {
			addResult(input.Res, input.Rule, DMLCheckInsertColumnsExist)
		}
	}
	return nil
}

func checkDMLWithBatchInsertMaxLimits(input *RuleHandlerInput) error {
	max := input.Rule.Params.GetParam(DefaultSingleParamKeyName).Int()
	//value, err := strconv.Atoi(input.Rule.Value)
	//if err != nil {
	//	return fmt.Errorf("parsing input.Rule[%v] value error: %v", input.Rule.Name, err)
	//}
	switch stmt := input.Node.(type) {
	case *ast.InsertStmt:
		if len(stmt.Lists) > max {
			addResult(input.Res, input.Rule, DMLCheckBatchInsertListsMax, max)
		}
	}
	return nil
}

func hintUseTruncateInsteadOfDelete(input *RuleHandlerInput) error {
	switch stmt := input.Node.(type) {
	case *ast.DeleteStmt:
		if stmt.Where == nil {
			addResult(input.Res, input.Rule, input.Rule.Name)
		}
		return nil
	default:
		return nil
	}
}

func notRecommendUpdatePK(input *RuleHandlerInput) error {
	switch stmt := input.Node.(type) {
	case *ast.UpdateStmt:
		source, ok := stmt.TableRefs.TableRefs.Left.(*ast.TableSource)
		if !ok {
			return nil
		}
		t, ok := source.Source.(*ast.TableName)
		if !ok {
			return nil
		}
		createTable, exist, err := input.Ctx.GetCreateTableStmt(t)
		if err != nil {
			return err
		}
		if !exist {
			return nil
		}
		primary := map[string]struct{}{}
		for _, col := range createTable.Constraints {
			if col.Tp == ast.ConstraintPrimaryKey {
				for _, key := range col.Keys {
					primary[key.Column.Name.L] = struct{}{}
				}
				break
			}
		}
		for _, assignment := range stmt.List {
			if _, ok := primary[assignment.Column.Name.L]; ok {
				addResult(input.Res, input.Rule, input.Rule.Name)
				break
			}
		}
		return nil
	default:
		return nil
	}
}

func hintTruncateTips(input *RuleHandlerInput) error {
	switch input.Node.(type) {
	case *ast.TruncateTableStmt:
		addResult(input.Res, input.Rule, input.Rule.Name)
		return nil
	default:
		return nil
	}
}

func hintDeleteTips(input *RuleHandlerInput) error {
	switch input.Node.(type) {
	case *ast.TruncateTableStmt, *ast.DeleteStmt, *ast.DropTableStmt:
		addResult(input.Res, input.Rule, input.Rule.Name)
		return nil
	default:
		return nil
	}
}

func checkUpdateOrDeleteHasWhere(input *RuleHandlerInput) error {
	switch stmt := input.Node.(type) {
	case *ast.UpdateStmt:
		if stmt.Where == nil {
			addResult(input.Res, input.Rule, DMLCheckUpdateOrDeleteHasWhere)
		}
	case *ast.DeleteStmt:
		if stmt.Where == nil {
			addResult(input.Res, input.Rule, DMLCheckUpdateOrDeleteHasWhere)
		}
	default:
		return nil
	}
	return nil
}

func checkAffectedRows(input *RuleHandlerInput) error {

	switch input.Node.(type) {
	case *ast.UpdateStmt, *ast.DeleteStmt:
	default:
		return nil
	}

	affectCount, err := util.GetAffectedRowNum(
		context.TODO(), input.Node.Text(), input.Ctx.GetExecutor(), input.Ctx.GetExecutionPlan)
	if err != nil {
		logging.Errorf("rule: %v; SQL: %v; get affected row number failed: %v", input.Rule.Name, input.Node.Text(), err)
		return nil
	}

	affectCountLimit := input.Rule.Params.GetParam(DefaultSingleParamKeyName).Int()
	if affectCount > int64(affectCountLimit) {
		addResult(input.Res, input.Rule, input.Rule.Name, affectCount, affectCountLimit)
	}

	return nil
}

func checkInsertSelect(input *RuleHandlerInput) error {
	if stmt, ok := input.Node.(*ast.InsertStmt); ok {
		if stmt.Select != nil {
			addResult(input.Res, input.Rule, input.Rule.Name)
			return nil
		}
	}
	return nil
}

func notAllowInsertAutoincrement(input *RuleHandlerInput) error {
	// 获取插值字段和表名
	colNames := make(map[string]struct{})
	var tableRef ast.ResultSetNode
	isInsert := false
	switch stmt := input.Node.(type) {
	// 获取两种语句的指定了值的字段以及表名
	case *ast.InsertStmt:
		isInsert = true
		// INSERT tb(v1,v2) VALUES (1,2)
		for _, col := range stmt.Columns {
			colNames[col.Name.L] = struct{}{}
		}
		// INSERT tb SET v1=?,v2=?
		if len(colNames) == 0 {
			for _, assign := range stmt.Setlist {
				colNames[assign.Column.Name.L] = struct{}{}
			}
		}
		tableRef = stmt.Table.TableRefs.Left
	case *ast.UpdateStmt:
		for _, assignment := range stmt.List {
			colNames[assignment.Column.Name.L] = struct{}{}
		}
		tableRef = stmt.TableRefs.TableRefs.Left
	default:
		// 其他类型语句直接退出
		return nil
	}
	source, ok := tableRef.(*ast.TableSource)
	if !ok || source == nil {
		return nil
	}
	table, ok := source.Source.(*ast.TableName)
	if !ok || table == nil {
		return nil
	}
	// 在线获取表的信息
	tableInfo, tableExist, err := input.Ctx.GetCreateTableStmt(table)
	if !tableExist || err != nil {
		return err
	}
	if len(colNames) == 0 && isInsert {
		// 如果INSERT没有指定字段，则默认向所有字段插值
		// INSERT tb VALUES(1,2)
		for _, c := range tableInfo.Cols {
			colNames[c.Name.Name.L] = struct{}{}
		}
	}
	// MySQL中每张表最多一个自增字段
	incrName := ""
	// 获取自增字段
	for _, c := range tableInfo.Cols {
		if util.HasOneInOptions(c.Options, ast.ColumnOptionAutoIncrement) {
			incrName = c.Name.Name.L
			break
		}
	}
	// 查看是否包含自增字段
	if _, exist := colNames[incrName]; exist {
		addResult(input.Res, input.Rule, input.Rule.Name)
	}
	return nil
}

const (
	DMLAffectedRowsLimit = "dml_affected_rows_limit"
)

func checkDMLAffectedRowsLimit(input *RuleHandlerInput) error {
	// 获取规则参数中的预设阈值
	param := input.Rule.Params.GetParam(DefaultSingleParamKeyName)
	if param == nil {
		return fmt.Errorf("param %s not found", DefaultSingleParamKeyName)
	}
	threshold, err := strconv.Atoi(param.Value)
	if err != nil {
		return fmt.Errorf("param should be an integer, got: %v", param.Value)
	}

	// 确认输入的 SQL 语句类型为 UPDATE 或 DELETE
	switch stmt := input.Node.(type) {
	case *ast.UpdateStmt, *ast.DeleteStmt:
		// 获取 SQL 语句文本
		sqlText := stmt.Text()

		// 连接到数据库并获取执行计划
		explain, err := astutil.GetExecutionPlan(input.Ctx, sqlText)
		if err != nil {
			logging.Errorf("get execution plan failed, sql: %v, error: %v", stmt.Text(), err)
			return err
		}
		for _, record := range explain.Plan {
			if record.Rows > int64(threshold) {
				AddResult(input.Res, input.Rule, DMLAffectedRowsLimit)
				return nil
			}
		}
	}

	// 如果所有检查均通过，返回 nil
	return nil
}

const (
	DMLWriteRowsLimit = "dml_write_rows_limit"
)

func checkDMLWriteRowsLimit(input *RuleHandlerInput) error {
	// 获取阈值参数
	param := input.Rule.Params.GetParam(DefaultSingleParamKeyName)
	if param == nil {
		return fmt.Errorf("param %s not found", DefaultSingleParamKeyName)
	}
	threshold, err := strconv.Atoi(param.Value)
	if err != nil {
		return fmt.Errorf("param %s should be an integer", param.Value)
	}

	// 内部辅助函数
	getSelectRowCount := func(stmt *ast.InsertStmt) (int64, error) {
		switch stmt.Select.(type) {
		case *ast.SelectStmt, *ast.UnionStmt:
			explain, err := astutil.GetExecutionPlan(input.Ctx, stmt.Text())
			if err != nil {
				return 0, fmt.Errorf("failed to get execution plan: %v", err)
			}

			// 假设 GetExecutionPlan 返回的执行计划中有一个估算的行数
			for _, record := range explain.Plan {
				if record.Rows > int64(threshold) {
					AddResult(input.Res, input.Rule, DMLWriteRowsLimit)
					return record.Rows, nil
				}
			}
		}
		return 0, nil
	}

	switch stmt := input.Node.(type) {
	case *ast.InsertStmt:
		// 处理 INSERT,REPLACE 语句
		if stmt.Select != nil {
			// INSERT ... SELECT ...
			_, err := getSelectRowCount(stmt)
			if err != nil {
				logging.Errorf("get execution plan failed, sql: %v, error: %v", stmt.Text(), err)
				return err
			}
		} else if len(stmt.Lists) > 0 {
			// INSERT ... VALUES ...
			rowCount := len(stmt.Lists)
			if rowCount > threshold {
				AddResult(input.Res, input.Rule, DMLWriteRowsLimit)
			}
		}
	default:
		// 其他类型的语句不处理
		return nil
	}

	return nil
}

const (
	DMLInsertMustSpecifyColumns = "dml_insert_must_specify_columns"
)

func checkDMLInsertMustSpecifyColumns(input *RuleHandlerInput) error {
	// 记录违反规则的表名
	violateTables := []string{}

	// 检查语法树节点类型
	switch stmt := input.Node.(type) {
	case *ast.InsertStmt:
		// 检查是否显式指定了列名
		if len(stmt.Columns) == 0 {
			// 获取插入的表名
			tableNames := astutil.GetTableNames(stmt)
			for _, tableName := range tableNames {
				violateTables = append(violateTables, tableName.Name.String())
			}
		}
	}

	// 如果存在违反规则的表，则将表名连接起来，并添加到检查结果中
	if len(violateTables) > 0 {
		AddResult(input.Res, input.Rule, DMLInsertMustSpecifyColumns)
	}

	return nil
}

const (
	DMLProhibitInsertSelect = "dml_prohibit_insert_select"
)

func checkDMLProhibitInsertSelect(input *RuleHandlerInput) error {
	switch stmt := input.Node.(type) {
	case *ast.InsertStmt:
		if stmt.Select != nil {
			AddResult(input.Res, input.Rule, DMLProhibitInsertSelect)
		}
	}
	// TODO INSERT ... WITH
	return nil
}

const (
	DMLUpdateDeleteMustUseLimit = "dml_update_delete_must_use_limit"
)

func checkDMLUpdateDeleteMustUseLimit(input *RuleHandlerInput) error {
	switch stmt := input.Node.(type) {
	case *ast.DeleteStmt:
		// 检查 DELETE 语句
		if stmt.Limit == nil {
			// 如果没有 LIMIT 节点，报告违反规则
			AddResult(input.Res, input.Rule, DMLUpdateDeleteMustUseLimit)
			return nil
		}
	case *ast.UpdateStmt:
		// 检查 UPDATE 语句
		if stmt.Limit == nil {
			// 如果没有 LIMIT 节点，报告违反规则
			AddResult(input.Res, input.Rule, DMLUpdateDeleteMustUseLimit)
			return nil
		}
	}
	return nil
}

const (
	DMLProhibitOrderByInUpdateDelete = "dml_prohibit_order_by_in_update_delete"
)

func checkDMLProhibitOrderByInUpdateDelete(input *RuleHandlerInput) error {
	// 内部匿名的辅助函数
	getOrderByNode := func(node ast.Node) *ast.OrderByClause {
		switch stmt := node.(type) {
		case *ast.UpdateStmt:
			return stmt.Order
		case *ast.DeleteStmt:
			return stmt.Order
		case *ast.UnionStmt:
			return stmt.OrderBy
		case *ast.SelectStmt:
			return stmt.OrderBy
		default:
			return nil
		}
	}

	switch stmt := input.Node.(type) {
	case *ast.UpdateStmt, *ast.DeleteStmt:
		// 获取语句中的 ORDER BY 节点
		orderBy := getOrderByNode(stmt)
		if orderBy != nil && len(orderBy.Items) > 0 {
			// 如果存在 ORDER BY 节点，报告违反规则
			AddResult(input.Res, input.Rule, DMLProhibitOrderByInUpdateDelete)
			return nil
		}
		// 子查询中
		subs := astutil.GetSubquery(stmt)
		for _, sub := range subs {
			orderBy := getOrderByNode(sub.Query)
			if orderBy != nil && len(orderBy.Items) > 0 {
				// 如果存在 ORDER BY 节点，报告违反规则
				AddResult(input.Res, input.Rule, DMLProhibitOrderByInUpdateDelete)
				return nil
			}
		}
	}
	// 如果不符合条件，不报告任何违规
	return nil
}

const (
	DMLBackupBeforeDropTruncate = "dml_backup_before_drop_truncate"
)

func checkDMLBackupBeforeDropTruncate(input *RuleHandlerInput) error {

	switch input.Node.(type) {
	case *ast.DropTableStmt, *ast.TruncateTableStmt:
		AddResult(input.Res, input.Rule, DMLBackupBeforeDropTruncate)
	}

	return nil
}

const (
	DMLUseTruncateForFullTableDelete = "dml_use_truncate_for_full_table_delete"
)

func checkDMLUseTruncateForFullTableDelete(input *RuleHandlerInput) error {
	switch stmt := input.Node.(type) {
	case *ast.DeleteStmt:
		// "delete"
		aliasInfos := astutil.GetTableAliasInfoFromJoin(stmt.TableRefs.TableRefs)
		if stmt.Where == nil || astutil.IsExprConstTrue(input.Ctx, stmt.Where, aliasInfos) {
			// "delete...where..."
			AddResult(input.Res, input.Rule, DMLUseTruncateForFullTableDelete)
			return nil
		}
	}
	return nil

}

const (
	DMLAvoidUpdatePrimaryKey = "dml_avoid_update_primary_key"
)

func checkDMLAvoidUpdatePrimaryKey(input *RuleHandlerInput) error {
	// 检查输入的 AST 节点是否为 UPDATE 语句
	updateStmt, ok := input.Node.(*ast.UpdateStmt)
	if !ok {
		// 不是 UPDATE 语句，跳过检查
		return nil
	}

	// 获取要更新的表名
	tableNames := astutil.GetTableNames(updateStmt.TableRefs.TableRefs)
	if len(tableNames) == 0 {
		// 没有表名，无法进行检查
		return nil
	}

	// 使用辅助函数获取表的 CREATE TABLE 语句
	createTableStmt, err := astutil.GetCreateTableStmt(input.Ctx, tableNames[0])
	if err != nil {
		return err
	}

	// 内部辅助函数提取主键字段
	extractPrimaryKeys := func(createTableStmt *ast.CreateTableStmt) []string {
		var primaryKeys []string
		// 检查列定义中的主键
		for _, col := range createTableStmt.Cols {
			if astutil.IsColumnPrimaryKey(col) {
				primaryKeys = append(primaryKeys, astutil.GetColumnName(col))
			}
		}
		// 检查表级约束中的主键
		constraint := astutil.GetTableConstraint(createTableStmt.Constraints, ast.ConstraintPrimaryKey)
		if constraint != nil {
			for _, key := range constraint.Keys {
				primaryKeys = append(primaryKeys, astutil.GetIndexColName(key))
			}
		}
		return primaryKeys
	}

	// 提取主键字段
	primaryKeys := extractPrimaryKeys(createTableStmt)

	// 如果没有主键定义，则不进行进一步检查
	if len(primaryKeys) == 0 {
		return nil
	}

	// 内部辅助函数提取 SET 子句中的所有列名
	extractSetColumns := func(updateStmt *ast.UpdateStmt) []string {
		var setColumns []string
		for _, item := range updateStmt.List {
			// 提取被赋值的列名
			columnName := item.Column.Name.String()
			if columnName != "" {
				setColumns = append(setColumns, columnName)
			}
		}
		return setColumns
	}

	// 提取 SET 子句中的所有列名
	setColumns := extractSetColumns(updateStmt)

	// 比较 SET 列与主键列，找出重复的列
	var violatingColumns []string
	for _, pk := range primaryKeys {
		if astutil.IsStrInSlice(pk, setColumns) {
			violatingColumns = append(violatingColumns, pk)
		}
	}

	// 如果存在违反规则的列，报告违规
	if len(violatingColumns) > 0 {
		AddResult(input.Res, input.Rule, DMLAvoidUpdatePrimaryKey)
	}

	return nil
}

const (
	DMLAvoidExcessiveGrant = "dml_avoid_excessive_grant"
)

func checkDMLAvoidExcessiveGrant(input *RuleHandlerInput) error {
	// 检查输入的SQL语句是否为GRANT语句
	grantStmt, ok := input.Node.(*ast.GrantStmt)
	if !ok {
		// 不是GRANT语句，忽略
		return nil
	}

	if grantStmt.WithGrant { // WITH GRANT OPTION
		AddResult(input.Res, input.Rule, DMLAvoidExcessiveGrant)
		return nil
	}
	// 提取GRANT语句中的权限
	for _, priv := range grantStmt.Privs {
		if priv.Priv == mysql.AllPriv || priv.Priv == mysql.SuperPriv { // ALL、SUPER
			AddResult(input.Res, input.Rule, DMLAvoidExcessiveGrant)
		}
	}
	return nil
}

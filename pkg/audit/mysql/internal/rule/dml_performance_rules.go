// DML 性能规则实现。

package rule

import (
	context "context"
	fmt "fmt"
	strconv "strconv"
	strings "strings"

	metadata "DBAssistant/pkg/audit/mysql/internal/metadata"
	astutil "DBAssistant/pkg/audit/mysql/internal/rule/astutil"
	util "DBAssistant/pkg/audit/mysql/internal/rule/util"
	logging "DBAssistant/pkg/logging"

	ast "github.com/pingcap/parser/ast"
	format "github.com/pingcap/parser/format"
	model "github.com/pingcap/parser/model"
	mysql "github.com/pingcap/parser/mysql"
)

func checkDMLTableSize(input *RuleHandlerInput) error {
	min := input.Rule.Params.GetParam(DefaultSingleParamKeyName).Int()
	tables := []*ast.TableName{}
	switch stmt := input.Node.(type) {
	case *ast.SelectStmt:
		if stmt.From == nil {
			return nil
		}
		tables = append(tables, util.GetTables(stmt.From.TableRefs)...)
	case *ast.InsertStmt:
		tables = append(tables, util.GetTables(stmt.Table.TableRefs)...)
	case *ast.UpdateStmt:
		tables = append(tables, util.GetTables(stmt.TableRefs.TableRefs)...)
	case *ast.DeleteStmt:
		tables = append(tables, util.GetTables(stmt.TableRefs.TableRefs)...)
		if stmt.Tables != nil {
			tables = append(tables, stmt.Tables.Tables...)
		}
	case *ast.LockTablesStmt:
		for _, lock := range stmt.TableLocks {
			tables = append(tables, lock.Table)
		}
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

func checkExplain(input *RuleHandlerInput) error {
	// sql from MyBatis XML file is not the executable sql, so explain cannot run for it.
	// TODO: ignore explain when auditing a MyBatis file.
	switch input.Node.(type) {
	case *ast.SelectStmt, *ast.DeleteStmt, *ast.InsertStmt, *ast.UpdateStmt:
	default:
		return nil
	}

	epRecords, err := input.Ctx.GetExecutionPlan(input.Node.Text())
	if err != nil {
		// TODO: check dml related table or database is created, if not exist, explain will executed failure.
		logging.Errorf("get execution plan failed, sql: %v, error: %v", input.Node.Text(), err)

		// xml解析出来的sql获取执行计划会失败
		// 需要根据查询条件中的字段判断是否使用了索引
		if input.Rule.Name != DMLCheckExplainUsingIndex {
			return nil
		}
		// 验证where条件是否使用了索引字段
		wv := &util.WhereWithTableVisitor{}
		input.Node.Accept(wv)
		if !checkWhereConditionUseIndex(input.Ctx, wv) {
			addResult(input.Res, input.Rule, input.Rule.Name)
			return nil
		}
		// 验证连表查询中连接字段是否使用索引
		isUsingIndex, err := judgeJoinFieldUseIndex(input)
		if err == nil && !isUsingIndex {
			addResult(input.Res, input.Rule, input.Rule.Name)
		}

		return nil
	}
	for _, record := range epRecords {
		if strings.Contains(record.Extra, metadata.ExplainRecordExtraUsingFilesort) {
			addResult(input.Res, input.Rule, DMLCheckExplainExtraUsingFilesort)
		}
		if strings.Contains(record.Extra, metadata.ExplainRecordExtraUsingTemporary) {
			addResult(input.Res, input.Rule, DMLCheckExplainExtraUsingTemporary)
		}

		//defaultRule := RuleHandlerMap[DMLCheckExplainAccessTypeAll].Rule
		max := input.Rule.Params.GetParam(DefaultSingleParamKeyName).Int()
		if record.Type == metadata.ExplainRecordAccessTypeAll && record.Rows > int64(max) {
			addResult(input.Res, input.Rule, DMLCheckExplainAccessTypeAll, record.Rows)
		}

		if input.Rule.Name == DMLCheckExplainFullIndexScan &&
			record.Type == metadata.ExplainRecordAccessTypeIndex {
			addResult(input.Res, input.Rule, input.Rule.Name)
		}

		if input.Rule.Name == DMLCheckExplainExtraUsingIndexForSkipScan &&
			strings.Contains(record.Extra, metadata.ExplainRecordExtraUsingIndexForSkipScan) {
			addResult(input.Res, input.Rule, input.Rule.Name)
		}
		if input.Rule.Name == DMLCheckExplainUsingIndex && record.Key == "" {
			if strings.Contains(record.Extra, metadata.ExplainRecordExtraUsingWhere) {
				addResult(input.Res, input.Rule, input.Rule.Name)
			}
		}

	}
	return nil
}

func checkIndexSelectivity(input *RuleHandlerInput) error {
	if _, ok := input.Node.(*ast.SelectStmt); !ok {
		return nil
	}
	selectVisitor := &util.SelectVisitor{}
	input.Node.Accept(selectVisitor)
	explainRecords, err := input.Ctx.GetExecutionPlan(input.Node.Text())
	if err != nil {
		logging.Errorf("get execution plan failed, sql: %v, error: %v", input.Node.Text(), err)
		return nil
	}
	for _, record := range explainRecords {
		indexes := strings.Split(record.Key, ",")
		recordTable := record.Table
		if len(indexes) == 0 || recordTable == "" {
			// 若执行计划没有使用索引 则跳过
			continue
		}
		for _, selectNode := range selectVisitor.SelectList {
			if selectNode.From == nil || selectNode.From.TableRefs == nil {
				continue
			}
			tables := util.GetTables(selectNode.From.TableRefs)
			for _, tableName := range tables {
				if tableName.Name.L != recordTable {
					// 只检查 使用索引对应的表
					continue
				}
				indexSelectivityMap, err := input.Ctx.GetSelectivityOfIndex(tableName, indexes)
				if err != nil {
					logging.Errorf("get selectivity of index failed, sql: %v, error: %v", input.Node.Text(), err)
					continue
				}
				max := input.Rule.Params.GetParam(DefaultSingleParamKeyName).Int()
				for indexName, selectivity := range indexSelectivityMap {
					if selectivity > 0 && selectivity < float64(max) {
						addResult(input.Res, input.Rule, input.Rule.Name, indexName, max)
						return nil
					}
				}
			}
		}
	}
	return nil
}

func checkSelectRows(input *RuleHandlerInput) error {
	if _, ok := input.Node.(*ast.SelectStmt); !ok {
		return nil
	}
	epRecords, err := input.Ctx.GetExecutionPlan(input.Node.Text())
	if err != nil {
		logging.Errorf("get execution plan failed, sql: %v, error: %v", input.Node.Text(), err)
		return nil
	}

	var notUseIndex bool
	for _, record := range epRecords {
		if record.Type == metadata.ExplainRecordAccessTypeIndex || record.Type == metadata.ExplainRecordAccessTypeAll {
			notUseIndex = true
			break
		}
	}

	if !notUseIndex {
		return nil
	}
	affectCount, err := util.GetAffectedRowNum(context.TODO(), input.Node.Text(), input.Ctx.GetExecutor(), input.Ctx.GetExecutionPlan)
	if err != nil {
		return err
	}
	max := input.Rule.Params.GetParam(DefaultSingleParamKeyName).Int()
	if affectCount > int64(max)*int64(TenThousand) {
		addResult(input.Res, input.Rule, input.Rule.Name)
	}

	return nil
}

func checkScanRows(input *RuleHandlerInput) error {
	switch input.Node.(type) {
	case *ast.SelectStmt, *ast.DeleteStmt, *ast.InsertStmt, *ast.UpdateStmt:
	default:
		return nil
	}

	max := input.Rule.Params.GetParam(DefaultSingleParamKeyName).Int()
	epRecords, err := input.Ctx.GetExecutionPlan(input.Node.Text())
	if err != nil {
		logging.Errorf("get execution plan failed, sql: %v, error: %v", input.Node.Text(), err)
		return nil
	}
	for _, record := range epRecords {
		if record.Rows > int64(max)*int64(TenThousand) {
			addResult(input.Res, input.Rule, input.Rule.Name)
			break
		}
	}
	return nil
}

const (
	DMLProhibitFileSort = "dml_prohibit_file_sort"
)

func checkDMLProhibitFileSort(input *RuleHandlerInput) error {
	if _, ok := input.Node.(ast.DMLNode); !ok {
		return nil
	}

	explain, err := astutil.GetExecutionPlan(input.Ctx, input.Node.Text())
	if err != nil {
		logging.Errorf("get execution plan failed, sql: %v, error: %v", input.Node.Text(), err)
		return err
	}
	for _, record := range explain.Plan {
		if strings.Contains(record.Extra, metadata.ExplainRecordExtraUsingFilesort) {
			AddResult(input.Res, input.Rule, DMLProhibitFileSort)
			return nil
		}
	}
	return nil
}

const (
	DMLAvoidIndexSkipScan = "dml_avoid_index_skip_scan"
)

func checkDMLAvoidIndexSkipScan(input *RuleHandlerInput) error {

	if _, ok := input.Node.(ast.DMLNode); !ok {
		return nil
	}
	if len(astutil.GetSelectStmt(input.Node)) > 0 {
		explain, err := astutil.GetExecutionPlan(input.Ctx, input.Node.Text())
		if err != nil {
			logging.Errorf("get execution plan failed, sql: %v, error: %v", input.Node.Text(), err)
			return err
		}
		for _, record := range explain.Plan {
			if strings.Contains(record.Extra, metadata.ExplainRecordExtraUsingIndexForSkipScan) {
				AddResult(input.Res, input.Rule, DMLAvoidIndexSkipScan)
				return nil
			}
		}
	}
	return nil
}

const (
	DMLAvoidTemporaryTable = "dml_avoid_temporary_table"
)

func checkDMLAvoidTemporaryTable(input *RuleHandlerInput) error {
	switch stmt := input.Node.(type) {
	case *ast.CreateTableStmt:
		// 检查 CREATE 语句是否包含 TEMPORARY 关键词
		if stmt.IsTemporary {
			AddResult(input.Res, input.Rule, DMLAvoidTemporaryTable)
			return nil
		}
	default:
		if _, ok := input.Node.(ast.DMLNode); !ok {
			return nil
		}

		explain, err := astutil.GetExecutionPlan(input.Ctx, input.Node.Text())
		if err != nil {
			logging.Errorf("get execution plan failed, sql: %v, error: %v", input.Node.Text(), err)
			return err
		}
		for _, record := range explain.Plan {
			if strings.Contains(record.Extra, metadata.ExplainRecordExtraUsingTemporary) {
				AddResult(input.Res, input.Rule, DMLAvoidTemporaryTable)
				return nil
			}
		}
		return nil
	}
	return nil
}

const (
	DMLAvoidFullIndexScan = "dml_avoid_full_index_scan"
)

func checkDMLAvoidFullIndexScan(input *RuleHandlerInput) error {
	switch stmt := input.Node.(type) {
	case *ast.SelectStmt, *ast.UnionStmt:
		// "select..."
		executionPlan, err := astutil.GetExecutionPlan(input.Ctx, stmt.Text())
		if err != nil {
			logging.Errorf("get execution plan failed, sql: %v, error: %v", stmt.Text(), err)
			return nil
		}

		for _, record := range executionPlan.Plan {
			if record.Type == metadata.ExplainRecordAccessTypeIndex {
				// full index scan
				AddResult(input.Res, input.Rule, DMLAvoidFullIndexScan)
				return nil
			}
		}
	}
	return nil
}

const (
	DMLProhibitLongFieldSort = "dml_prohibit_long_field_sort"
)

func checkDMLProhibitLongFieldSort(input *RuleHandlerInput) error {
	// 获取数值类型的阈值参数
	param := input.Rule.Params.GetParam(DefaultSingleParamKeyName)
	if param == nil {
		return fmt.Errorf("param %s not found", DefaultSingleParamKeyName)
	}

	threshold := param.Int()
	if threshold <= 0 {
		return fmt.Errorf("param value should be greater than 0")
	}

	createMap := make(map[*ast.TableName]*ast.CreateTableStmt) // 缓存CreateTableStmt

	getCreateTableStmt := func(table *ast.TableName) (*ast.CreateTableStmt, error) {
		createTableStmt, ok := createMap[table]
		if !ok {
			createTableStmt, err := astutil.GetCreateTableStmt(input.Ctx, table)
			if err != nil {
				return nil, err
			}
			createMap[table] = createTableStmt
			return createTableStmt, nil
		}
		return createTableStmt, nil
	}

	// 定义内部辅助函数获取列定义
	getColumnDef := func(createTableStmt *ast.CreateTableStmt, columnName string) *ast.ColumnDef {
		for _, col := range createTableStmt.Cols {
			if col.Name.Name.L == columnName {
				return col
			}
		}
		return nil
	}

	checkViolate := func(table *ast.TableName, col string) (bool, error) {
		createTableStmt, err := getCreateTableStmt(table)
		if err != nil {
			return false, fmt.Errorf("Failed to get CREATE TABLE statement for table %s: %v", table.Name.String(), err)
		}
		columnDef := getColumnDef(createTableStmt, col)
		if columnDef == nil {
			return false, nil
		}

		// 获取列类型
		colType := columnDef.Tp.Tp

		// 检查是否为 TEXT 或 BLOB 类型
		if colType == mysql.TypeLongBlob || colType == mysql.TypeBlob ||
			colType == mysql.TypeTinyBlob || colType == mysql.TypeMediumBlob {
			return true, nil
		}

		// 检查是否为 VARCHAR 类型
		if colType == mysql.TypeVarchar {
			width := astutil.GetColumnWidth(columnDef)
			if width > threshold {
				return true, nil
			}
		}
		return false, nil
	}

	extractFieldsFromExpr := func(expr ast.ExprNode, aliasMap []*astutil.TableAliasInfo) bool {
		if expr == nil {
			return false
		}
		fields := astutil.GetColumnNameInExpr(expr)
		for _, field := range fields {
			tableName := field.Name.Table.String()
			schemaName := field.Name.Schema.String()
			if tableName != "" {
				// 如果字段有表前缀，通过别名映射获取真实表名
				for _, alias := range aliasMap {
					if alias.TableAliasName == tableName {
						tableName = alias.TableName
						schemaName = alias.SchemaName
						break
					}
				}
			} else {
				// 如果字段没有表前缀，尝试将其映射到第一个表
				for _, alias := range aliasMap {
					tableName = alias.TableName
					schemaName = alias.SchemaName
					break
				}
			}

			table := &ast.TableName{Name: model.NewCIStr(tableName), Schema: model.NewCIStr(schemaName)}
			col := field.Name.Name.String()
			isViolate, err := checkViolate(table, col)
			if err != nil {
				logging.Errorf("checkViolate err: %s", err)
				continue
			}
			if isViolate {
				return true
			}
		}
		return false
	}

	gatherColFromOrderByClause := func(orderBy *ast.OrderByClause, aliasInfo []*astutil.TableAliasInfo) bool {
		if orderBy != nil {
			for _, item := range orderBy.Items {
				if extractFieldsFromExpr(item.Expr, aliasInfo) {
					return true
				}
			}
		}
		return false
	}

	gatherColFromSelectStmt := func(stmt *ast.SelectStmt, aliasInfo []*astutil.TableAliasInfo) bool {
		if gatherColFromOrderByClause(stmt.OrderBy, aliasInfo) {
			return true
		}
		if stmt.GroupBy != nil {
			for _, item := range stmt.GroupBy.Items {
				if extractFieldsFromExpr(item.Expr, aliasInfo) {
					return true
				}
			}
		}
		if stmt.Distinct {
			if stmt.Fields != nil {
				for _, field := range stmt.Fields.Fields {
					if extractFieldsFromExpr(field.Expr, aliasInfo) {
						return true
					}
				}
			}
		}
		return false
	}

	// 定义一个函数来处理单个 SELECT 语句
	processSelectStmt := func(selectStmt *ast.SelectStmt) bool {

		if selectStmt.From == nil || selectStmt.From.TableRefs == nil {
			// 跳过
			return false
		}
		// 获取表的别名信息
		aliasInfo := astutil.GetTableAliasInfoFromJoin(selectStmt.From.TableRefs)
		if gatherColFromSelectStmt(selectStmt, aliasInfo) {
			return true
		}
		return false
	}

	// 提取所有的 SELECT 语句，包括子查询和 UNION
	selectStmts := astutil.GetSelectStmt(input.Node)
	for _, sq := range selectStmts {
		if processSelectStmt(sq) {
			AddResult(input.Res, input.Rule, DMLProhibitLongFieldSort)
			return nil
		}
	}

	// DML
	switch stmt := input.Node.(type) {
	case *ast.SelectStmt, *ast.UnionStmt, *ast.InsertStmt:
		// 上面 astutil.GetSelectStmt 已经实现了
	case *ast.UpdateStmt:
		aliasInfos := astutil.GetTableAliasInfoFromJoin(stmt.TableRefs.TableRefs)
		if gatherColFromOrderByClause(stmt.Order, aliasInfos) {
			AddResult(input.Res, input.Rule, DMLProhibitLongFieldSort)
			return nil
		}
	case *ast.DeleteStmt:
		aliasInfos := astutil.GetTableAliasInfoFromJoin(stmt.TableRefs.TableRefs)
		if gatherColFromOrderByClause(stmt.Order, aliasInfos) {
			AddResult(input.Res, input.Rule, DMLProhibitLongFieldSort)
			return nil
		}
	}

	return nil
}

const (
	DMLSelectRowCountLimit = "dml_select_row_count_limit"
)

func checkDMLSelectRowCountLimit(input *RuleHandlerInput) error {
	// 获取数值类型的规则参数
	param := input.Rule.Params.GetParam(DefaultSingleParamKeyName)
	if param == nil {
		return fmt.Errorf("param %s not found", DefaultSingleParamKeyName)
	}

	threshold := param.Int()
	if threshold <= 0 {
		return fmt.Errorf("param value should be greater than 0")
	}

	checkLimit := func(limit *ast.Limit) (bool, error) {
		if limit != nil {
			if xx, ok := limit.Count.(ast.ValueExpr); ok {
				count, err := strconv.Atoi(fmt.Sprintf("%v", xx.GetValue()))
				if err != nil {
					return false, err
				}
				if count > threshold {
					return true, nil
				}
			}
		}
		return false, nil
	}

	checkExplain := func(node ast.Node) (bool, error) {
		switch stmt := node.(type) {
		case *ast.SelectStmt, *ast.UnionStmt:
			// 当sql是insert ... select语句中的SelectStmt/UnionStmt的Text() 为'', 因此这里改用Restore方式获取sqlText
			sqlBuilder := new(strings.Builder)
			err := node.Restore(format.NewRestoreCtx((format.RestoreStringSingleQuotes), sqlBuilder))
			if err != nil {
				return false, err
			}
			sqlText := sqlBuilder.String()
			executionPlan, err := astutil.GetExecutionPlan(input.Ctx, sqlText)
			if err != nil {
				return false, fmt.Errorf("get execution plan failed, sql: %v, error: %v", stmt.Text(), err)

			}
			for _, record := range executionPlan.Plan {
				if record.Rows > int64(threshold) {
					return true, nil
				}
			}
		}
		return false, nil
	}

	var processDML func(node ast.Node) (bool, error)
	processDML = func(node ast.Node) (bool, error) {
		switch stmt := node.(type) {
		case *ast.UpdateStmt, *ast.DeleteStmt:
			subs := astutil.GetSubquery(stmt)
			for _, sub := range subs {
				return processDML(sub.Query)
			}
		case *ast.InsertStmt:
			if stmt.Select != nil {
				return processDML(stmt.Select)
			}
		case *ast.SelectStmt:
			isViolate, err := checkLimit(stmt.Limit)
			if err != nil {
				return false, err
			}
			if !isViolate {
				// check explain
				isViolate2, err := checkExplain(stmt)
				if err != nil {
					return false, err
				}
				return isViolate2, nil
			}
			return isViolate, nil
		case *ast.UnionStmt:
			isViolate, err := checkLimit(stmt.Limit)
			if err != nil {
				return false, err
			}
			if !isViolate {
				// check explain
				isViolate2, err := checkExplain(stmt)
				if err != nil {
					return false, err
				}
				return isViolate2, nil
			}
			return isViolate, nil
		}
		return false, nil
	}

	isViolate, err := processDML(input.Node)
	if err != nil {
		logging.Errorf("%s", err)
	}
	if isViolate {
		AddResult(input.Res, input.Rule, DMLSelectRowCountLimit)
	}
	return nil
}

const (
	DMLAvoidOrderByOnLargeTable = "dml_avoid_order_by_on_large_table"
)

func checkDMLAvoidOrderByOnLargeTable(input *RuleHandlerInput) error {
	switch stmt := input.Node.(type) {
	case *ast.SelectStmt, *ast.UnionStmt, *ast.InsertStmt:
		for _, selectStmt := range astutil.GetSelectStmt(stmt) {
			// "select..." or "union..."
			if selectStmt.OrderBy != nil {
				// "select..." with "ORDER BY"
				AddResult(input.Res, input.Rule, DMLAvoidOrderByOnLargeTable)
				return nil
			}
		}

	}
	return nil
}

const (
	DMLQueryConditionNeedsIndex = "dml_query_condition_needs_index"
)

func checkDMLQueryConditionNeedsIndex(input *RuleHandlerInput) error {
	// 初始化一个映射，用于存储每个表需要检查的字段
	fieldsToCheck := make(map[*ast.TableName]map[string]struct{})

	// 从表达式中提取字段并更新到 fieldsToCheck
	extractFieldsFromExpr := func(expr ast.ExprNode, aliasMap []*astutil.TableAliasInfo, fieldsToCheck map[*ast.TableName]map[string]struct{}) {
		if expr == nil {
			return
		}
		fields := astutil.GetColumnNameInExpr(expr)
	NEXT_FIELD:
		for _, field := range fields {
			tableName := field.Name.Table.String()
			schemaName := field.Name.Schema.String()
			if tableName != "" {
				// 如果字段有表前缀，通过别名映射获取真实表名
				for _, alias := range aliasMap {
					if alias.TableAliasName == tableName {
						tableName = alias.TableName
						schemaName = alias.SchemaName
						break
					}
				}
			} else {
				// 如果字段没有表前缀，尝试将其映射到第一个表
				for _, alias := range aliasMap {
					tableName = alias.TableName
					schemaName = alias.SchemaName
					break
				}
			}

			for table := range fieldsToCheck {
				if table.Name.String() == tableName && table.Schema.String() == schemaName {
					if _, exists := fieldsToCheck[table][field.Name.Name.String()]; !exists {
						fieldsToCheck[table][field.Name.Name.String()] = struct{}{}
						continue NEXT_FIELD
					}
				}
			}
			fieldsToCheck[&ast.TableName{Name: model.NewCIStr(tableName), Schema: model.NewCIStr(schemaName)}] = map[string]struct{}{field.Name.Name.String(): {}}
		}
		return
	}

	// 提取所有的 SELECT 语句，包括子查询和 UNION
	selectStmts := astutil.GetSelectStmt(input.Node)
	subqueries := astutil.GetSubquery(input.Node)
	for _, sq := range subqueries {
		selectStmts = append(selectStmts, astutil.GetSelectStmt(sq.Query)...)
	}

	for _, selectStmt := range selectStmts {
		// 如果 FROM 子句为空，跳过该 SELECT 语句
		if selectStmt.From == nil || selectStmt.From.TableRefs == nil {
			continue
		}

		// 获取表的别名信息
		aliasInfo := astutil.GetTableAliasInfoFromJoin(selectStmt.From.TableRefs)

		// 从 WHERE 子句中提取字段
		extractFieldsFromExpr(selectStmt.Where, aliasInfo, fieldsToCheck)

		// 从 GROUP BY 子句中提取字段
		if selectStmt.GroupBy != nil {
			for _, item := range selectStmt.GroupBy.Items {
				extractFieldsFromExpr(item.Expr, aliasInfo, fieldsToCheck)
			}
		}

		// 从 ORDER BY 子句中提取字段
		if selectStmt.OrderBy != nil {
			for _, item := range selectStmt.OrderBy.Items {
				extractFieldsFromExpr(item.Expr, aliasInfo, fieldsToCheck)
			}
		}
	}

	// 处理 UPDATE 语句及其子查询
	if updateStmt, ok := input.Node.(*ast.UpdateStmt); ok {
		if updateStmt.TableRefs != nil {
			aliasInfos := astutil.GetTableAliasInfoFromJoin(updateStmt.TableRefs.TableRefs)

			// 从 WHERE 子句中提取字段
			extractFieldsFromExpr(updateStmt.Where, aliasInfos, fieldsToCheck)
		}
	}

	// 处理 DELETE 语句及其子查询
	if deleteStmt, ok := input.Node.(*ast.DeleteStmt); ok {
		if deleteStmt.TableRefs != nil {
			aliasInfos := astutil.GetTableAliasInfoFromJoin(deleteStmt.TableRefs.TableRefs)

			// 从 WHERE 子句中提取字段
			extractFieldsFromExpr(deleteStmt.Where, aliasInfos, fieldsToCheck)
		}
	}

	// 遍历收集到的每个表和对应的字段
	for table, fields := range fieldsToCheck {

		// 使用辅助函数获取表的索引信息
		indexes, err := astutil.GetTableIndexes(input.Ctx, table.Name.String(), table.Schema.String())
		if err != nil {
			// 记录错误日志并继续检查下一个表
			logging.Errorf("获取表 %s 的索引失败: %v", table.Name.String(), err)
			continue
		}

		// 创建一个映射，用于存储所有索引列的名称（忽略大小写）
		indexColumns := make(map[string]struct{})
		for _, index := range indexes {
			for _, col := range index {
				indexColumns[strings.ToLower(col)] = struct{}{}
			}
		}

		// 收集未被索引的字段
		var missingFields []string
		for field := range fields {
			if _, exists := indexColumns[strings.ToLower(field)]; !exists {
				missingFields = append(missingFields, field)
			}
		}

		// 如果存在未被索引的字段，报告规则违规
		if len(missingFields) > 0 {
			// 使用 strings.Join 将字段名称合并为一个字符串，使用逗号分隔
			violateFields := strings.Join(missingFields, ", ")
			AddResult(input.Res, input.Rule, DMLQueryConditionNeedsIndex, violateFields)
		}
	}

	return nil
}

const (
	DMLAvoidFullTableScan = "dml_avoid_full_table_scan"
)

func checkDMLAvoidFullTableScan(input *RuleHandlerInput) error {
	// get expected param value
	param := input.Rule.Params.GetParam(DefaultSingleParamKeyName)
	if param == nil {
		return fmt.Errorf("param %s not found", DefaultSingleParamKeyName)
	}
	maxSize, err := strconv.Atoi(param.Value)
	if err != nil {
		return fmt.Errorf("param %s should be a number", param.Value)
	}

	var tableNames []string
	switch stmt := input.Node.(type) {
	case *ast.SelectStmt, *ast.UnionStmt, *ast.InsertStmt, *ast.UpdateStmt, *ast.DeleteStmt:
		// "select..." "union..." "insert..." "update..." "delete..."
		explain, err := astutil.GetExecutionPlan(input.Ctx, stmt.Text())
		if err != nil {
			logging.Errorf("get execution plan failed, sql: %v, error: %v", stmt.Text(), err)
			return nil
		}
		for _, record := range explain.Plan {
			if record.Type == metadata.ExplainRecordAccessTypeAll {
				// full table scan
				tableNames = append(tableNames, record.Table)
			}
		}

	}

	for _, table := range tableNames {
		// get the size of table
		size, err := astutil.GetTableSizeMB(input.Ctx, table)
		if err != nil {
			logging.Errorf("get table size failed, sql: %v, error: %v", input.Node.Text(), err)
			return nil
		}
		if size >= int64(maxSize*1024) {
			// report rule violation
			AddResult(input.Res, input.Rule, DMLAvoidFullTableScan, maxSize)
		}
	}

	return nil
}

const (
	DMLAvoidDeepNestedLoop = "dml_avoid_deep_nested_loop"
)

func checkDMLAvoidDeepNestedLoop(input *RuleHandlerInput) error {
	// 获取表连接的阈值参数
	param := input.Rule.Params.GetParam(DefaultSingleParamKeyName)
	if param == nil {
		return fmt.Errorf("param %s not found", DefaultSingleParamKeyName)
	}
	maxTableCount, err := strconv.Atoi(param.Value)
	if err != nil {
		return fmt.Errorf("param %s should be an integer", param.Value)
	}

	// 检查 SQL 语句中是否存在 FROM 子句，并统计表的连接个数
	if stmt, ok := input.Node.(ast.DMLNode); ok {
		for _, selectStmt := range astutil.GetSelectStmt(stmt) {
			// 如果存在 FROM 子句
			if selectStmt.From != nil {
				// 获取 FROM 子句中所有表名
				tableNames := astutil.GetTableNames(selectStmt.From)
				tableCount := map[string]int{}
				for _, tableName := range tableNames {
					// 构建完整的表名：schema.table
					key := fmt.Sprintf("%s.%s", astutil.GetSchemaName(input.Ctx, tableName.Schema.L), tableName.Name.L)
					tableCount[key]++
				}
				// 检查表连接个数是否超过阈值
				if len(tableCount) > maxTableCount {
					// 报告规则违规
					AddResult(input.Res, input.Rule, DMLAvoidDeepNestedLoop)
				}
			}
		}
	}

	// 如果当前 SQL 语句是 UPDATE 语句，则进一步检查 JOIN 操作中的表连接个数
	if stmtUpdate, ok := input.Node.(*ast.UpdateStmt); ok {
		if stmtUpdate.TableRefs != nil {
			// 获取 UPDATE 语句中所有参与 JOIN 的表名
			joinTableNames := astutil.GetTableNames(stmtUpdate.TableRefs.TableRefs)
			joinTableCount := map[string]int{}
			for _, tableName := range joinTableNames {
				// 构建完整的表名：schema.table
				key := fmt.Sprintf("%s.%s", astutil.GetSchemaName(input.Ctx, tableName.Schema.L), tableName.Name.L)
				joinTableCount[key]++
			}
			// 检查 JOIN 表连接个数是否超过阈值
			if len(joinTableCount) > maxTableCount {
				// 报告规则违规
				AddResult(input.Res, input.Rule, DMLAvoidDeepNestedLoop)
			}
		}
	}

	// 检查 DELETE 语句中的 JOIN 操作的表连接个数
	if stmtDelete, ok := input.Node.(*ast.DeleteStmt); ok {
		if stmtDelete.TableRefs != nil {
			deleteJoinTableNames := astutil.GetTableNames(stmtDelete.TableRefs.TableRefs)
			deleteJoinTableCount := map[string]int{}
			for _, tableName := range deleteJoinTableNames {
				key := fmt.Sprintf("%s.%s", astutil.GetSchemaName(input.Ctx, tableName.Schema.L), tableName.Name.L)
				deleteJoinTableCount[key]++
			}
			if len(deleteJoinTableCount) > maxTableCount {
				AddResult(input.Res, input.Rule, DMLAvoidDeepNestedLoop)
			}
		}
	}

	return nil
}

const (
	DMLAvoidIndexMergeScan = "dml_avoid_index_merge_scan"
)

func checkDMLAvoidIndexMergeScan(input *RuleHandlerInput) error {
	switch stmt := input.Node.(type) {
	case *ast.SelectStmt, *ast.InsertStmt, *ast.UnionStmt:
		// "select..." "insert..." "union..."
		executionPlan, err := astutil.GetExecutionPlan(input.Ctx, stmt.Text())
		if err != nil {
			logging.Errorf("get execution plan failed, sql: %v, error: %v", stmt.Text(), err)
			return nil
		}

		for _, record := range executionPlan.Plan {
			if record.Type == metadata.ExplainRecordAccessTypeIndexMerge {
				// index merge
				AddResult(input.Res, input.Rule, DMLAvoidIndexMergeScan)
				return nil
			}
		}
	}
	return nil
}

const (
	DMLAvoidFullTableSort = "dml_avoid_full_table_sort"
)

func checkDMLAvoidFullTableSort(input *RuleHandlerInput) error {
	isSelectStmtViolation := func(stmt *ast.SelectStmt) bool {
		if stmt == nil || stmt.From == nil {
			return false
		}
		aliasInfo := astutil.GetTableAliasInfoFromJoin(stmt.From.TableRefs)
		if stmt.Where == nil || astutil.IsExprConstTrue(input.Ctx, stmt.Where, aliasInfo) {
			// where is nil or where is always true
			if stmt.OrderBy != nil || stmt.GroupBy != nil || stmt.Distinct {
				// with order by or group by or distinct
				return true
			}
		}
		return false
	}
	switch stmt := input.Node.(type) {
	case *ast.SelectStmt:
		// "select"
		if isSelectStmtViolation(stmt) {
			AddResult(input.Res, input.Rule, DMLAvoidFullTableSort)
			return nil

		}
	case *ast.UnionStmt:
		// "union"
		for _, selectStmt := range astutil.GetSelectStmt(stmt) {

			if isSelectStmtViolation(selectStmt) {
				AddResult(input.Res, input.Rule, DMLAvoidFullTableSort)
				return nil
			}
		}
	case *ast.InsertStmt:
		// "insert"
		// check if the INSERT statement inserts data from a SELECT query that matches the SELECT statement firing rules
		for _, selectStmt := range astutil.GetSelectStmt(stmt) {

			if isSelectStmtViolation(selectStmt) {
				AddResult(input.Res, input.Rule, DMLAvoidFullTableSort)
				return nil
			}
		}
	case *ast.DeleteStmt:
		// "delete"
		aliasInfos := astutil.GetTableAliasInfoFromJoin(stmt.TableRefs.TableRefs)
		if stmt.Where == nil || astutil.IsExprConstTrue(input.Ctx, stmt.Where, aliasInfos) {
			// where is nil or where is always true
			if stmt.Order != nil {
				// with order
				AddResult(input.Res, input.Rule, DMLAvoidFullTableSort)
				return nil
			}
		}
	case *ast.UpdateStmt:
		// "update"
		aliasInfos := astutil.GetTableAliasInfoFromJoin(stmt.TableRefs.TableRefs)
		if stmt.Where == nil || astutil.IsExprConstTrue(input.Ctx, stmt.Where, aliasInfos) {
			// where is nil or where is always true
			if stmt.Order != nil {
				// with order
				AddResult(input.Res, input.Rule, DMLAvoidFullTableSort)
				return nil
			}
		}
	}
	return nil
}

const (
	DMLAvoidExcessiveFilterStep = "dml_avoid_excessive_filter_step"
)

func checkDMLAvoidExcessiveFilterStep(input *RuleHandlerInput) error {
	// 获取规则参数
	param := input.Rule.Params.GetParam(DefaultSingleParamKeyName)
	if param == nil {
		return fmt.Errorf("param %s not found", DefaultSingleParamKeyName)
	}

	threshold := param.Int()
	if threshold == 0 {
		return fmt.Errorf("param value should be greater than 0")
	}

	checkFilterViolation := func(plan string) bool {
		filterCount := strings.Count(plan, "Filter")

		return filterCount > threshold
	}

	if _, ok := input.Node.(ast.DMLNode); !ok {
		return nil
	}

	plan, err := astutil.GetExecutionTreePlan(input.Ctx, input.Node.Text())
	if err != nil {
		return err
	}

	if violation := checkFilterViolation(plan); violation {
		AddResult(input.Res, input.Rule, DMLAvoidExcessiveFilterStep)
		return nil
	}

	return nil
}

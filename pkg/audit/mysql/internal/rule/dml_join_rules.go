// DML 连接规则实现。

package rule

import (
	fmt "fmt"
	strconv "strconv"
	strings "strings"

	astutil "DBAssistant/pkg/audit/mysql/internal/rule/astutil"
	session "DBAssistant/pkg/audit/mysql/internal/rule/session"
	util "DBAssistant/pkg/audit/mysql/internal/rule/util"
	utils "DBAssistant/pkg/utils"

	ast "github.com/pingcap/parser/ast"
	opcode "github.com/pingcap/parser/opcode"
)

func checkJoinFieldType(input *RuleHandlerInput) error {
	tableNameCreateTableStmtMap, onConditions := getCreateTableAndOnConditionForJoinType(input)
	if tableNameCreateTableStmtMap == nil && onConditions == nil {
		return nil
	}

	for _, onCondition := range onConditions {
		leftType, rightType := getOnConditionLeftAndRightType(onCondition, tableNameCreateTableStmtMap)
		// 没有类型的情况下不检查
		if leftType == 0 || rightType == 0 {
			continue
		}
		if leftType != rightType {
			addResult(input.Res, input.Rule, DMLCheckJoinFieldType)
		}
	}

	return nil
}

func checkHasJoinCondition(input *RuleHandlerInput) error {
	joinNode := getJoinNodeFromNode(input.Node)
	whereStmt := getWhereExpr(input.Node)
	if joinNode == nil {
		return nil
	}
	joinTables, hasCondition := checkJoinConditionInJoinNode(input.Ctx, whereStmt, joinNode)
	if joinTables && !hasCondition {
		addResult(input.Res, input.Rule, input.Rule.Name)
	}
	return nil
}

func checkNumberOfJoinTables(input *RuleHandlerInput) error {
	nums := input.Rule.Params.GetParam(DefaultSingleParamKeyName).Int()
	//nums, err := strconv.Atoi(input.Rule.Value)
	//if err != nil {
	//	return fmt.Errorf("parsing input.Rule[%v] value error: %v", input.Rule.Name, err)
	//}
	switch stmt := input.Node.(type) {
	case *ast.SelectStmt:
		if stmt.From == nil { //If from is null skip check. EX: select 1;select version
			return nil
		}
		if nums < util.GetNumberOfJoinTables(stmt.From.TableRefs) {
			addResult(input.Res, input.Rule, DMLCheckNumberOfJoinTables, nums)
		}
	default:
		return nil
	}
	return nil
}

func checkSameTableJoinedMultipleTimes(input *RuleHandlerInput) error {
	var repeatTables []string

	if _, ok := input.Node.(ast.DMLNode); ok {
		selectVisitor := &util.SelectVisitor{}
		input.Node.Accept(selectVisitor)

		for _, selectNode := range selectVisitor.SelectList {
			tableJoinedNums := make(map[string]int)

			if selectNode.From != nil {
				tableSources := util.GetTableSources(selectNode.From.TableRefs)
				for _, tableSource := range tableSources {
					switch source := tableSource.Source.(type) {
					case *ast.TableName:
						tableName := getTableNameWithSchema(source, input.Ctx)
						tableJoinedNums[tableName] += 1
					}
				}

				for tableName, joinedNums := range tableJoinedNums {
					if joinedNums > 1 {
						repeatTables = append(repeatTables, tableName)
					}
				}
			}
		}
	}

	repeatTables = utils.RemoveDuplicate(repeatTables)
	if len(repeatTables) > 0 {
		tablesString := strings.Join(repeatTables, ",")
		addResult(input.Res, input.Rule, input.Rule.Name, tablesString)
	}

	return nil
}

const (
	DMLJoinMustHaveCondition = "dml_join_must_have_condition"
)

func checkDMLJoinMustHaveCondition(input *RuleHandlerInput) error {
	// 内部函数: 检查dml语句的JOIN
	checkJoin := func(stmt ast.Node) bool {
		getWhereExpr := func(node ast.Node) (where ast.ExprNode) {
			switch stmt := node.(type) {
			case *ast.SelectStmt:
				if stmt.From == nil { //If from is null skip check. EX: select 1;select version
					return nil
				}
				where = stmt.Where
			case *ast.UpdateStmt:
				where = stmt.Where
			case *ast.DeleteStmt:
				where = stmt.Where

			}
			return
		}

		doesNotJoinTables := func(tableRefs *ast.Join) bool {
			return tableRefs == nil || tableRefs.Left == nil || tableRefs.Right == nil
		}

		checkJoinConditionByOn := func(expr ast.ExprNode) (hasCondition bool) {
			astutil.ScanWhereStmt(func(node ast.ExprNode) bool {
				binExpr, ok := node.(*ast.BinaryOperationExpr)
				if !ok {
					return false
				}

				// 检查操作符是否为连接条件相关的运算符
				if binExpr.Op != opcode.EQ && binExpr.Op != opcode.GT &&
					binExpr.Op != opcode.LT && binExpr.Op != opcode.NE &&
					binExpr.Op != opcode.GE && binExpr.Op != opcode.LE {
					return false
				}

				// 获取左右操作数的列名
				leftCols := astutil.GetColumnNameInExpr(binExpr.L)
				rightCols := astutil.GetColumnNameInExpr(binExpr.R)

				if len(leftCols) == 0 || len(rightCols) == 0 {
					return false
				}

				leftTable := leftCols[0].Name.Table.L
				rightTable := rightCols[0].Name.Table.L

				// 确保比较的列来自不同的表
				if leftTable != "" && rightTable != "" && leftTable != rightTable {
					hasCondition = true
					return true // 找到一个连接条件，停止扫描
				}
				return false
			}, expr)
			return hasCondition
		}

		var checkJoinConditionInJoinNode func(ctx *session.Context, whereStmt ast.ExprNode, joinNode *ast.Join) (joinTables, hasCondition bool)
		checkJoinConditionInJoinNode = func(ctx *session.Context, whereStmt ast.ExprNode, joinNode *ast.Join) (joinTables, hasCondition bool) {
			if joinNode == nil {
				return false, false
			}
			if doesNotJoinTables(joinNode) {
				// 非JOIN两表的JOIN节点 一般是叶子节点 不检查
				return false, false
			}

			// 深度遍历左子树类型为ast.Join的节点 一旦有节点是JOIN两表的节点，并且没有连接条件，则返回
			if l, ok := joinNode.Left.(*ast.Join); ok {
				joinTables, hasCondition = checkJoinConditionInJoinNode(ctx, whereStmt, l) // 递归检测
				if joinTables && !hasCondition {
					return joinTables, hasCondition
				}
			}

			// 判断
			if joinNode.Using != nil {
				return true, true
			} else if joinNode.On == nil || !checkJoinConditionByOn(joinNode.On.Expr) {
				if (whereStmt == nil) || !checkJoinConditionByOn(whereStmt) {
					return true, false
				} else {
					return true, true
				}
			} else {
				return true, true
			}
		}

		joinNode := astutil.GetFirstJoinNodeFromStmt(stmt)
		whereStmt := getWhereExpr(stmt)
		// 没有 JOIN 节点表示不存在“表连接缺少连接条件”的问题。
		if joinNode == nil {
			return false
		}
		joinTables, hasCondition := checkJoinConditionInJoinNode(input.Ctx, whereStmt, joinNode)
		if joinTables && !hasCondition {
			return true
		}
		return false
	}

	if _, ok := input.Node.(ast.DMLNode); !ok {
		return nil
	}

	// dml中所有的select语句
	selectStmts := astutil.GetSelectStmt(input.Node)
	for _, selectStmt := range selectStmts {
		if checkJoin(selectStmt) {
			AddResult(input.Res, input.Rule, DMLJoinMustHaveCondition)
			return nil
		}
	}

	// 特殊处理：update join, delete join
	switch stmt := input.Node.(type) {
	case *ast.UpdateStmt, *ast.DeleteStmt:
		if checkJoin(stmt) {
			AddResult(input.Res, input.Rule, DMLJoinMustHaveCondition)
			return nil
		}

	// TODO 针对WITH语句（CTE），解析器暂时不支持

	default:
		return nil
	}

	return nil
}

const (
	DMLJoinTableCountLimit = "dml_join_table_count_limit"
)

func checkDMLJoinTableCountLimit(input *RuleHandlerInput) error {
	param := input.Rule.Params.GetParam(DefaultSingleParamKeyName)
	if param == nil {
		return fmt.Errorf("param %s not found", DefaultSingleParamKeyName)
	}

	threshold := param.Int()
	if threshold == 0 {
		return fmt.Errorf("param value should be greater than 0")
	}

	var tableNames []string

	// 内部匿名的辅助函数
	getTableNamesFromSQL := func(ctx *session.Context, node ast.Node) []string {
		var tableNames []string

		getTableNameStr := func(t *ast.TableSource) string {
			if table, ok := t.Source.(*ast.TableName); ok && table != nil {
				schemaName := astutil.GetSchemaName(ctx, table.Schema.L)
				return fmt.Sprintf("%s.%s", schemaName, table.Name.L)
			}
			return ""
		}

		// 获取所有的 join节点
		joins := astutil.GetAllJoinsFromNode(node)
		for _, join := range joins {
			if t, ok := join.Left.(*ast.TableSource); ok && t != nil {
				tName := getTableNameStr(t)
				if tName != "" {
					tableNames = append(tableNames, tName)
				}
			}
			if t, ok := join.Right.(*ast.TableSource); ok && t != nil {
				tName := getTableNameStr(t)
				if tName != "" {
					tableNames = append(tableNames, tName)
				}
			}
		}
		return tableNames
	}
	// 是否有表连接个数超过3个的
	checkViolate := func(tables []string) bool {
		tableMap := make(map[string]struct{})
		for _, name := range tables {
			tableMap[name] = struct{}{}
		}
		if len(tableMap) > threshold {
			return true
		}
		return false
	}

	// 先看子查询中
	switch node := input.Node.(type) {
	case ast.DMLNode:
		subs := astutil.GetSubquery(node)
		for _, sub := range subs {
			tableNames = getTableNamesFromSQL(input.Ctx, sub)
			if checkViolate(tableNames) {
				AddResult(input.Res, input.Rule, DMLJoinTableCountLimit)
				return nil
			}
		}
	}

	// 再看sql本身语句中
	switch node := input.Node.(type) {
	case *ast.InsertStmt:
		tableNames = getTableNamesFromSQL(input.Ctx, node)
		tableNames = tableNames[:len(tableNames)-1] // 移除最左边的table，因为最左边的table 是insert 而不是 join
	case ast.DMLNode:
		tableNames = getTableNamesFromSQL(input.Ctx, node)
	// 注释掉未定义的 ast.WithStmt case
	// case *ast.WithStmt:
	// 	tableNames = getTableNamesFromSQL(input.Ctx, node)
	default:
		return nil
	}

	if checkViolate(tableNames) {
		AddResult(input.Res, input.Rule, DMLJoinTableCountLimit)
	}
	return nil
}

const (
	DMLAvoidRepeatedTableJoin = "dml_avoid_repeated_table_join"
)

func checkDMLAvoidRepeatedTableJoin(input *RuleHandlerInput) error {

	// get expected param value
	param := input.Rule.Params.GetParam(DefaultSingleParamKeyName)
	if param == nil {
		return fmt.Errorf("param %s not found", DefaultSingleParamKeyName)
	}
	maxTableCount, err := strconv.Atoi(param.Value)
	if err != nil {
		return fmt.Errorf("param %s should be an integer", param.Value)
	}

	// get the table count
	if stmt, ok := input.Node.(ast.DMLNode); ok {
		// dml statement
		for _, selectStmt := range astutil.GetSelectStmt(stmt) {
			// select ...

			// define a map to record the table count in the select statement
			tableCount := map[string] /*table name*/ int{}
			for _, tableName := range astutil.GetTableNames(selectStmt) {
				// get table name
				key := fmt.Sprintf("%s.%s", astutil.GetSchemaName(input.Ctx, tableName.Schema.L), tableName.Name.L)
				tableCount[key]++
			}

			// check if the table count is greater than the threshold
			for tableName, count := range tableCount {
				if count >= maxTableCount {
					AddResult(input.Res, input.Rule, DMLAvoidRepeatedTableJoin, tableName)
				}
			}
		}
	}

	return nil
}

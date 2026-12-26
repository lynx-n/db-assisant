// 规则实现共用的解析与校验辅助函数。

package rule

import (
	"bytes"
	"fmt"
	"sort"
	"strings"

	"DBAssistant/pkg/audit"
	"DBAssistant/pkg/audit/mysql/internal/rule/session"
	"DBAssistant/pkg/audit/mysql/internal/rule/util"
	"DBAssistant/pkg/logging"
	"DBAssistant/pkg/utils"

	"github.com/pingcap/parser/ast"
	"github.com/pingcap/parser/mysql"
	"github.com/pingcap/parser/opcode"
	"github.com/pingcap/parser/types"
	tidbTypes "github.com/pingcap/tidb/types"
	parserdriver "github.com/pingcap/tidb/types/parser_driver"
)

func addResult(result *AuditResults, currentRule *audit.Rule, ruleName string, args ...interface{}) {
	AddResult(result, currentRule, ruleName, args...)
}

func AddResult(result *AuditResults, currentRule *audit.Rule, ruleName string, args ...interface{}) {
	if ruleName != currentRule.Name {
		return
	}
	if result != nil && result.AddRuleResult != nil {
		result.AddRuleResult(args...)
	}
}

func ExistMathComputationOrFuncOnIndex(input *RuleHandlerInput, node ast.Node, whereClause ast.ExprNode) bool {
	if whereClause == nil {
		return false
	}

	tableNameExtractor := util.TableNameExtractor{TableNames: map[string]*ast.TableName{}}
	node.Accept(&tableNameExtractor)

	indexNameMap := make(map[string]struct{})
	for _, tableName := range tableNameExtractor.TableNames {
		schemaName := input.Ctx.GetSchemaName(tableName)
		indexesInfo, err := input.Ctx.GetTableIndexesInfo(schemaName, tableName.Name.String())
		if err != nil {
			continue
		}

		for _, indexInfo := range indexesInfo {
			indexNameMap[indexInfo.ColumnName] = struct{}{}
		}
	}

	computationOrFuncExtractor := mathComputationOrFuncExtractor{columnList: make([]*ast.ColumnName, 0)}
	whereClause.Accept(&computationOrFuncExtractor)

	for _, column := range computationOrFuncExtractor.columnList {
		if _, ok := indexNameMap[column.Name.O]; ok {
			return true
		}
	}

	return false
}

func IsMathComputation(stmt *ast.BinaryOperationExpr) bool {
	return stmt.Op == opcode.Plus || stmt.Op == opcode.Minus || stmt.Op == opcode.Mul || stmt.Op == opcode.Div || stmt.Op == opcode.IntDiv || stmt.Op == opcode.Mod
}

func isFieldContainColumnOptionType(field *ast.ColumnDef, optionType ast.ColumnOptionType) bool {
	for _, option := range field.Options {
		if option.Tp == optionType {
			return true
		}
	}
	return false
}

func getCreateTableAndOnCondition(input *RuleHandlerInput) (map[string]*ast.CreateTableStmt, []*ast.OnCondition) {
	//nolint:staticcheck
	tableNameCreateTableStmtMap := make(map[string]*ast.CreateTableStmt)
	//nolint:staticcheck
	onConditions := make([]*ast.OnCondition, 0)

	switch stmt := input.Node.(type) {
	case *ast.SelectStmt:
		if stmt.From == nil {
			return nil, nil
		}
		tableNameCreateTableStmtMap = input.Ctx.GetTableNameCreateTableStmtMap(stmt.From.TableRefs)
		onConditions = util.GetTableFromOnCondition(stmt.From.TableRefs)
	case *ast.UpdateStmt:
		if stmt.TableRefs == nil {
			return nil, nil
		}
		tableNameCreateTableStmtMap = input.Ctx.GetTableNameCreateTableStmtMap(stmt.TableRefs.TableRefs)
		onConditions = util.GetTableFromOnCondition(stmt.TableRefs.TableRefs)
	case *ast.DeleteStmt:
		if stmt.TableRefs == nil {
			return nil, nil
		}
		tableNameCreateTableStmtMap = input.Ctx.GetTableNameCreateTableStmtMap(stmt.TableRefs.TableRefs)
		onConditions = util.GetTableFromOnCondition(stmt.TableRefs.TableRefs)
	default:
		return nil, nil
	}
	return tableNameCreateTableStmtMap, onConditions
}

func getCreateTableAndOnConditionForJoinType(input *RuleHandlerInput) (map[string]*ast.CreateTableStmt, []*ast.OnCondition) {
	var ctx *session.Context = input.Ctx
	var joinStmt *ast.Join
	switch stmt := input.Node.(type) {
	case *ast.SelectStmt:
		if stmt.From == nil {
			return nil, nil
		}
		joinStmt = stmt.From.TableRefs
	case *ast.UpdateStmt:
		if stmt.TableRefs == nil {
			return nil, nil
		}
		joinStmt = stmt.TableRefs.TableRefs
	case *ast.DeleteStmt:
		if stmt.TableRefs == nil {
			return nil, nil
		}
		joinStmt = stmt.TableRefs.TableRefs
	default:
		return nil, nil
	}
	tableNameCreateTableStmtMap := getTableNameCreateTableStmtMapForJoinType(ctx, joinStmt)
	onConditions := util.GetTableFromOnCondition(joinStmt)
	return tableNameCreateTableStmtMap, onConditions
}

func doesNotJoinTables(tableRefs *ast.Join) bool {
	return tableRefs == nil || tableRefs.Left == nil || tableRefs.Right == nil
}

func checkJoinConditionInJoinNode(ctx *session.Context, whereStmt ast.ExprNode, joinNode *ast.Join) (joinTables, hasCondition bool) {
	if joinNode == nil {
		return false, false
	}
	if doesNotJoinTables(joinNode) {
		// 非JOIN两表的JOIN节点 一般是叶子节点 不检查
		return false, false
	}

	// 深度遍历左子树类型为ast.Join的节点 一旦有节点是JOIN两表的节点，并且没有连接条件，则返回
	if l, ok := joinNode.Left.(*ast.Join); ok {
		joinTables, hasCondition = checkJoinConditionInJoinNode(ctx, whereStmt, l)
		if joinTables && !hasCondition {
			return joinTables, hasCondition
		}
	}

	// 判断该节点是否有显式声明连接条件
	if isJoinConditionInOnClause(joinNode) {
		return true, true
	}
	if isJoinConditionInUsingClause(joinNode) {
		return true, true
	}
	if isJoinConditionInWhereStmt(ctx, whereStmt, joinNode) {
		return true, true
	}
	return true, false
}

func isJoinConditionInOnClause(joinNode *ast.Join) bool {
	return joinNode.On != nil
}

func isJoinConditionInUsingClause(joinNode *ast.Join) bool {
	return len(joinNode.Using) > 0
}

func isJoinConditionInWhereStmt(ctx *session.Context, stmt ast.ExprNode, node *ast.Join) bool {
	if stmt == nil {
		return false
	}

	equalConditionVisitor := util.EqualConditionVisitor{}
	stmt.Accept(&equalConditionVisitor)

	for _, column := range equalConditionVisitor.ConditionList {
		/*
			当一个Join节点没有ON或者Using的连接条件时，需要检查Where语句中是否包含连接条件
			Where语句中包含连接条件的判断依据是：
			Where语句中等值条件两侧的不同表的两列，其中一列属于Join右子节点对应的表，另一列属于Join左子树中任意一张表
		*/
		if columnInTable(ctx, node.Right, column.Left) && columnInNode(ctx, node.Left, column.Right) {
			return true
		}
		if columnInTable(ctx, node.Right, column.Right) && columnInNode(ctx, node.Left, column.Left) {
			return true
		}
	}
	return false
}

func columnInTable(ctx *session.Context, node ast.ResultSetNode, columnName *ast.ColumnName) bool {
	if node == nil {
		return false
	}
	switch t := node.(type) {
	case *ast.TableSource:
		return getTableSourceByColumnName(ctx, []*ast.TableSource{t}, columnName) != nil
	}
	return false
}

// 迭代检查表名称是否与JOIN节点中的tableSource的表名或表别名匹配
func columnInNode(ctx *session.Context, node ast.ResultSetNode, columnName *ast.ColumnName) bool {
	if node == nil {
		return false
	}
	switch t := node.(type) {
	case *ast.TableSource:
		return getTableSourceByColumnName(ctx, []*ast.TableSource{t}, columnName) != nil
	case *ast.Join:
		if columnInNode(ctx, t.Right, columnName) {
			return true
		}
		if columnInNode(ctx, t.Left, columnName) {
			return true
		}
	}
	return false
}

func getTableNameCreateTableStmtMapForJoinType(sessionContext *session.Context, joinStmt *ast.Join) map[string]*ast.CreateTableStmt {
	tableNameCreateTableStmtMap := make(map[string]*ast.CreateTableStmt)
	tableSources := util.GetTableSources(joinStmt)
	for _, tableSource := range tableSources {
		tableNameExtractor := util.TableNameExtractor{TableNames: map[string]*ast.TableName{}}
		tableSource.Source.Accept(&tableNameExtractor)
		if len(tableNameExtractor.TableNames) > 1 {
			logging.Warn("规则:建议JOIN字段类型保持一致,不支持JOIN的表由多表构成")
			continue
		}
		for tableName, tableNameStmt := range tableNameExtractor.TableNames {
			createTableStmt, exist, err := sessionContext.GetCreateTableStmt(tableNameStmt)
			if err != nil || !exist {
				continue
			}
			tableNameCreateTableStmtMap[tableName] = createTableStmt
			// !临时方案：只支持别名对应的临时表只含有一个表，不支持JOIN的表由多表构成
			// TODO AS语句中的别名作为表的别名时，表别名所对应的表可能是数据库的库表，也有可能是语句中构建的临时表。其中，临时表的可能性有很多种，例如：子查询的结果作为表，JOIN得到的表，其中还可能存在层层嵌套的关系。如果要获取到ON语句块中列的实际表名称，需要递归地构建别名:列名:表名(这个表名可能还是别名)的映射关系
			if tableSource.AsName.String() != "" {
				tableNameCreateTableStmtMap[tableSource.AsName.String()] = createTableStmt
			}
			// TODO: 跨库的 JOIN 无法区分
		}
	}
	return tableNameCreateTableStmtMap
}

func getOnConditionLeftAndRightType(onCondition *ast.OnCondition, createTableStmtMap map[string]*ast.CreateTableStmt) (byte, byte) {
	var leftType, rightType byte
	// onCondition在中的ColumnNameExpr.Refer为nil无法索引到原表名和表别名
	if binaryOperation, ok := onCondition.Expr.(*ast.BinaryOperationExpr); ok {
		switch node := binaryOperation.L.(type) {
		// 当使用类型转换时 列的类型被显式转化为对应类型 支持CAST和CONVERT函数
		case *ast.FuncCastExpr:
			leftType = node.Tp.Tp
		default:
			// 默认获取子树的所有列 对应等号一侧 一般连接键只会有一个 不支持多个列的组合
			lVisitor := util.ColumnNameVisitor{}
			binaryOperation.L.Accept(&lVisitor)
			if len(lVisitor.ColumnNameList) > 1 {
				logging.Warn("规则:建议JOIN字段类型保持一致,连接键不支持多个列的组合")
			}
			if len(lVisitor.ColumnNameList) == 1 {
				leftType = getColumnType(lVisitor.ColumnNameList[0], createTableStmtMap)
			}
		}

		switch node := binaryOperation.R.(type) {
		case *ast.FuncCastExpr:
			rightType = node.Tp.Tp
		default:
			rVisitor := util.ColumnNameVisitor{}
			binaryOperation.R.Accept(&rVisitor)
			if len(rVisitor.ColumnNameList) > 1 {
				logging.Warn("规则:建议JOIN字段类型保持一致,连接键不支持多个列的组合")
			}
			if len(rVisitor.ColumnNameList) > 0 {
				rightType = getColumnType(rVisitor.ColumnNameList[0], createTableStmtMap)
			}
		}

	}

	return leftType, rightType
}

func getColumnType(columnName *ast.ColumnNameExpr, createTableStmtMap map[string]*ast.CreateTableStmt) byte {
	var columnType byte
	if createTableStmt, ok := createTableStmtMap[columnName.Name.Table.L]; ok {
		for _, col := range createTableStmt.Cols {
			if col.Tp == nil {
				continue
			}

			if col.Name.Name.L == columnName.Name.Name.L {
				columnType = col.Tp.Tp
			}
		}
	}

	return columnType
}

func hasDefaultValueCurrentTimeStamp(options []*ast.ColumnOption) bool {
	for _, option := range options {
		if option.Tp == ast.ColumnOptionDefaultValue {
			funcCallExpr, ok := option.Expr.(*ast.FuncCallExpr)
			if !ok {
				return false
			}
			if funcCallExpr.FnName.L == "current_timestamp" {
				return true
			}
		}
	}

	return false
}

func hasDefaultValueUpdateTimeStamp(options []*ast.ColumnOption) bool {
	var hasDefaultCurrentStamp, hasUpdateCurrentTimestamp bool
	for _, option := range options {
		if hasDefaultValueCurrentTimestamp(option) {
			hasDefaultCurrentStamp = true
		}
		if hasUpdateValueCurrentTimestamp(option) {
			hasUpdateCurrentTimestamp = true
		}
	}

	if hasDefaultCurrentStamp && hasUpdateCurrentTimestamp {
		return true
	}

	return false
}

func hasUpdateValueCurrentTimestamp(option *ast.ColumnOption) bool {
	if option.Tp == ast.ColumnOptionOnUpdate {
		funcCallExpr, ok := option.Expr.(*ast.FuncCallExpr)
		if !ok {
			return false
		}

		if funcCallExpr.FnName.L == "current_timestamp" {
			return true
		}
	}

	return false
}

func hasDefaultValueCurrentTimestamp(option *ast.ColumnOption) bool {
	if option.Tp == ast.ColumnOptionDefaultValue {
		funcCallExpr, ok := option.Expr.(*ast.FuncCallExpr)
		if !ok {
			return false
		}

		if funcCallExpr.FnName.L == "current_timestamp" {
			return true
		}
	}

	return false
}

func isSelectCount(selectStmt *ast.SelectStmt) bool {
	if len(selectStmt.Fields.Fields) == 1 {
		if fu, ok := selectStmt.Fields.Fields[0].Expr.(*ast.AggregateFuncExpr); ok && strings.ToLower(fu.F) == "count" {
			return true
		}
	}
	return false
}

func checkWhere(rule *audit.Rule, res *AuditResults, whereList []ast.ExprNode) {
	switch rule.Name {
	case DMLCheckWhereIsInvalid:
		if len(whereList) == 0 {
			addResult(res, rule, DMLCheckWhereIsInvalid)
		}
		for _, where := range whereList {
			if where == nil {
				addResult(res, rule, DMLCheckWhereIsInvalid)
				break
			}
			if !util.WhereStmtNotAlwaysTrue(where) {
				addResult(res, rule, DMLCheckWhereIsInvalid)
				break
			}
		}
	case DMLCheckWhereExistNot:
		for _, where := range whereList {
			if util.WhereStmtExistNot(where) {
				addResult(res, rule, DMLCheckWhereExistNot)
				break
			}
		}
	case DMLCheckWhereExistScalarSubquery:
		for _, where := range whereList {
			if util.WhereStmtExistScalarSubQueries(where) {
				addResult(res, rule, DMLCheckWhereExistScalarSubquery)
				break
			}
		}
	case DMLCheckFuzzySearch:
		for _, where := range whereList {
			if util.CheckWhereFuzzySearch(where) {
				addResult(res, rule, DMLCheckFuzzySearch)
				break
			}
		}
	}
}

func getWhereExpr(node ast.Node) (where ast.ExprNode) {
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

func getSingleColumnCSFromColumnsDef(column *ast.ColumnDef) (string, bool) {
	// Just string data type and not binary can be set "character set".
	if column.Tp == nil || column.Tp.EvalType() != types.ETString || mysql.HasBinaryFlag(column.Tp.Flag) {
		return "", false
	}
	if column.Tp.Charset == "" {
		return "", true
	}
	return column.Tp.Charset, true
}

func getColumnCSFromColumnsDef(columns []*ast.ColumnDef) []string {
	columnCharacterSets := []string{}
	for _, column := range columns {
		charset, hasCharSet := getSingleColumnCSFromColumnsDef(column)
		if !hasCharSet {
			continue
		}
		if charset == "" {
			continue
		}
		columnCharacterSets = append(columnCharacterSets, charset)
	}
	return columnCharacterSets
}

func getObjectNames(node ast.Node) []string {
	names := []string{}
	switch stmt := node.(type) {
	case *ast.CreateDatabaseStmt:
		// schema
		names = append(names, stmt.Name)
	case *ast.CreateTableStmt:

		// table
		names = append(names, stmt.Table.Name.String())

		// column
		for _, col := range stmt.Cols {
			names = append(names, col.Name.Name.String())
		}
		// index
		for _, constraint := range stmt.Constraints {
			switch constraint.Tp {
			case ast.ConstraintUniqKey, ast.ConstraintKey, ast.ConstraintUniqIndex, ast.ConstraintIndex:
				names = append(names, constraint.Name)
			}
		}
	case *ast.AlterTableStmt:
		for _, spec := range stmt.Specs {
			switch spec.Tp {
			case ast.AlterTableRenameTable:
				// rename table
				names = append(names, spec.NewTable.Name.String())
			case ast.AlterTableAddColumns:
				// new column
				for _, col := range spec.NewColumns {
					names = append(names, col.Name.Name.String())
				}
			case ast.AlterTableChangeColumn:
				// rename column
				for _, col := range spec.NewColumns {
					names = append(names, col.Name.Name.String())
				}
			case ast.AlterTableAddConstraint:
				// if spec.Constraint.Name not index name, it will be null
				names = append(names, spec.Constraint.Name)
			case ast.AlterTableRenameIndex:
				names = append(names, spec.ToKey.String())
			}
		}
	case *ast.CreateIndexStmt:
		names = append(names, stmt.IndexName)
	default:
		return nil
	}

	return names
}

func getIndexAndNotNullCols(input *RuleHandlerInput) ([]string, map[string]struct{}, error) {
	indexCols := []string{}
	colsWithNotNullConstraint := make(map[string] /*column name*/ struct{})

	checkNewColumns := func(newColumns []*ast.ColumnDef) {
		for _, column := range newColumns {
			hasNotNull, hasIndex := false, false
			for _, option := range column.Options {
				switch option.Tp {
				case ast.ColumnOptionUniqKey, ast.ColumnOptionPrimaryKey:
					hasIndex = true
				case ast.ColumnOptionNotNull:
					hasNotNull = true
				}
			}
			if hasIndex && !hasNotNull {
				indexCols = append(indexCols, column.Name.Name.L)
			}
		}
	}

	switch stmt := input.Node.(type) {
	case *ast.CreateTableStmt:
		for _, col := range stmt.Cols {
			for _, option := range col.Options {
				switch option.Tp {
				case ast.ColumnOptionNotNull:
					colsWithNotNullConstraint[col.Name.Name.L] = struct{}{}
				case ast.ColumnOptionPrimaryKey, ast.ColumnOptionUniqKey:
					indexCols = append(indexCols, col.Name.Name.L)
				}
			}
		}

		// check index
		for _, constraint := range stmt.Constraints {
			switch constraint.Tp {
			case ast.ConstraintIndex, ast.ConstraintUniqIndex, ast.ConstraintUniq, ast.ConstraintKey, ast.ConstraintUniqKey, ast.ConstraintPrimaryKey:
				for _, k := range constraint.Keys {
					indexCols = append(indexCols, k.Column.Name.L)
				}
			}
		}
	case *ast.AlterTableStmt:
		for _, spec := range stmt.Specs {
			if spec.Constraint != nil {
				switch spec.Constraint.Tp {
				case ast.ConstraintIndex, ast.ConstraintUniqIndex, ast.ConstraintKey, ast.ConstraintUniqKey:
					for _, key := range spec.Constraint.Keys {
						indexCols = append(indexCols, key.Column.Name.L)
					}
				}
			}

			switch spec.Tp {
			case ast.AlterTableAddConstraint:
				if spec.Constraint == nil {
					continue
				}
				for _, key := range spec.Constraint.Keys {
					indexCols = append(indexCols, key.Column.Name.L)
				}
			case ast.AlterTableAddColumns, ast.AlterTableModifyColumn:
				checkNewColumns(spec.NewColumns)
			}
		}
		createTableStmt, exist, err := input.Ctx.GetCreateTableStmt(stmt.Table)
		if err != nil {
			return indexCols, colsWithNotNullConstraint, err
		}
		if exist {
			for _, col := range createTableStmt.Cols {
				for _, option := range col.Options {
					switch option.Tp {
					case ast.ColumnOptionNotNull:
						colsWithNotNullConstraint[col.Name.Name.L] = struct{}{}
					}
				}
			}
		}
	case *ast.CreateIndexStmt:
		createTableStmt, exist, err := input.Ctx.GetCreateTableStmt(stmt.Table)
		if err != nil {
			return indexCols, colsWithNotNullConstraint, err
		}
		if exist {
			for _, col := range createTableStmt.Cols {
				for _, option := range col.Options {
					switch option.Tp {
					case ast.ColumnOptionNotNull:
						colsWithNotNullConstraint[col.Name.Name.L] = struct{}{}
					}
				}
			}
		}
		for _, specification := range stmt.IndexPartSpecifications {
			indexCols = append(indexCols, specification.Column.Name.L)
		}
	default:
		return indexCols, colsWithNotNullConstraint, nil
	}
	return indexCols, colsWithNotNullConstraint, nil
}

func checkRedundantIndex(indexs []index) (repeat []string /*column name*/, redundancy map[string] /* redundancy index's column name or index name*/ string /*source column name or index name*/) {
	redundancy = map[string]string{}
	repeat = []string{}
	if len(indexs) == 0 {
		return
	}
	sort.SliceStable(indexs, func(i, j int) bool {
		return indexs[i].ColumnString() < indexs[j].ColumnString()
	})
	lastIndex, lastNormalIndex := indexs[len(indexs)-1], indexs[len(indexs)-1]

	for i := len(indexs) - 2; i >= 0; i-- {
		ind := indexs[i]
		if ind.ColumnString() == lastIndex.ColumnString() &&
			(len(repeat) == 0 || repeat[len(repeat)-1] != ind.String()) {
			repeat = append(repeat, ind.String())
		} else if isExistRedundancyIndex(lastIndex, ind) {
			redundancy[ind.String()] = lastNormalIndex.String()
		} else {
			lastNormalIndex = ind
		}
		lastIndex = ind
	}

	return
}

func isExistRedundancyIndex(lastIndex index, ind index) bool {
	return utils.IsPrefixSubStrArray(lastIndex.Column, ind.Column)
}

func checkAlterTableRedundantIndex(newIndexs, tableIndexs []index) (repeat []string /*column name*/, redundancy map[string] /* redundancy index's column name or index name*/ string /*source column name or index name*/) {
	repeat, redundancy = checkRedundantIndex(append(newIndexs, tableIndexs...))

	for i := len(repeat) - 1; i >= 0; i-- {
		hasIndex := false
		for _, newIndex := range newIndexs {
			if newIndex.String() == repeat[i] {
				hasIndex = true
				break
			}
		}
		if !hasIndex {
			repeat = append(repeat[:i], repeat[i+1:]...)
		}
	}

	for r, s := range redundancy {
		hasIndex := false
		for _, newIndex := range newIndexs {
			if r == newIndex.String() || s == newIndex.String() {
				hasIndex = true
				break
			}
		}
		if !hasIndex {
			delete(redundancy, r)
		}
	}

	return
}

func getTableUniqIndex(node ast.Node) (string, map[string][]string) {
	var tableName string
	var indexes = make(map[string] /*unique index name*/ []string /*indexed columns*/)

	switch stmt := node.(type) {
	case *ast.CreateTableStmt:
		tableName = stmt.Table.Name.String()
		for _, constraint := range stmt.Constraints {
			switch constraint.Tp {
			case ast.ConstraintUniq:
				for _, key := range constraint.Keys {
					indexes[constraint.Name] = append(indexes[constraint.Name], key.Column.Name.String())
				}
			}
		}
	case *ast.AlterTableStmt:
		tableName = stmt.Table.Name.String()
		for _, spec := range util.GetAlterTableSpecByTp(stmt.Specs, ast.AlterTableAddConstraint) {
			switch spec.Constraint.Tp {
			case ast.ConstraintUniq:
				for _, key := range spec.Constraint.Keys {
					indexes[spec.Constraint.Name] = append(indexes[spec.Constraint.Name], key.Column.Name.String())
				}
			}
		}
	case *ast.CreateIndexStmt:
		tableName = stmt.Table.Name.String()
		if stmt.KeyType == ast.IndexKeyTypeUnique {
			for _, indexCol := range stmt.IndexPartSpecifications {
				indexes[stmt.IndexName] = append(indexes[stmt.IndexName], indexCol.Column.Name.String())
			}
		}
	default:
	}
	return tableName, indexes
}

func checkColumnShouldNotBeType(rule *audit.Rule, res *AuditResults, node ast.Node, colTypes ...byte) error {
	switch stmt := node.(type) {
	case *ast.CreateTableStmt:
		for _, col := range stmt.Cols {
			if col == nil {
				continue
			}
			if bytes.Contains(colTypes, []byte{col.Tp.Tp}) {
				addResult(res, rule, rule.Name)
				return nil
			}
		}
	case *ast.AlterTableStmt:
		if stmt.Specs == nil {
			return nil
		}
		for _, spec := range util.GetAlterTableSpecByTp(
			stmt.Specs,
			ast.AlterTableAddColumns,
			ast.AlterTableModifyColumn,
			ast.AlterTableChangeColumn) {

			for _, newCol := range spec.NewColumns {
				if newCol.Tp == nil {
					continue
				}

				if bytes.Contains(colTypes, []byte{newCol.Tp.Tp}) {
					addResult(res, rule, rule.Name)
					return nil
				}
			}
		}
	}

	return nil
}

func checkExistFunc(ctx *session.Context, rule *audit.Rule, res *AuditResults, tables []*ast.TableName, where ast.ExprNode) bool {
	if where == nil {
		return false
	}
	var cols []*ast.ColumnDef
	for _, tableName := range tables {
		createTableStmt, exist, err := ctx.GetCreateTableStmt(tableName)
		if exist && err == nil {
			cols = append(cols, createTableStmt.Cols...)
		}
	}
	colMap := make(map[string]struct{})
	for _, col := range cols {
		colMap[col.Name.String()] = struct{}{}
	}
	if util.IsFuncUsedOnColumnInWhereStmt(colMap, where) {
		addResult(res, rule, DMLCheckWhereExistFunc)
		return true
	}
	return false
}

func checkWhereColumnImplicitConversionFunc(ctx *session.Context, rule *audit.Rule, res *AuditResults, tableSources []*ast.TableSource, where ast.ExprNode) bool {
	var hasImplicitConversionColumn bool
	if where == nil {
		return hasImplicitConversionColumn
	}

	util.ScanColumnValueFromExpr(where, func(cn *ast.ColumnName, values []*parserdriver.ValueExpr) bool {
		ts := getTableSourceByColumnName(ctx, tableSources, cn)
		if ts == nil {
			return false
		}
		// 暂时不处理子查询的情况
		switch source := ts.Source.(type) {
		case *ast.TableName:
			createTableStmt, exist, err := ctx.GetCreateTableStmt(source)
			if err != nil {
				return false
			}
			if !exist {
				return false
			}

			for _, col := range createTableStmt.Cols {
				if col.Name.Name.L != cn.Name.L {
					continue
				}

				// datetime, date, timestamp, time, year 类型的列不做检查
				// 因为这些类型的列不会发生隐式转换,mysql可以自动识别各种日期格式
				switch col.Tp.Tp {
				case mysql.TypeDatetime, mysql.TypeDate, mysql.TypeTimestamp, mysql.TypeDuration, mysql.TypeYear:
					continue
				}

				for _, v := range values {
					if !checkColumnTypeIsMatch(v, col.Tp.Tp) {
						addResult(res, rule, DMLCheckWhereExistImplicitConversion)
						hasImplicitConversionColumn = true
						return true
					}
				}
			}
		}
		return false
	})
	return hasImplicitConversionColumn
}

func getTableSourceByColumnName(ctx *session.Context, tableSources []*ast.TableSource, columnName *ast.ColumnName) *ast.TableSource {
	for _, ts := range tableSources {
		switch source := ts.Source.(type) {
		case *ast.TableName:
			if ts.AsName.L == columnName.Table.L {
				return ts
			}
			columnTableName := &ast.TableName{
				Schema: columnName.Schema,
				Name:   columnName.Table,
			}
			if ctx.GetSchemaName(source) == ctx.GetSchemaName(columnTableName) && source.Name.L == columnTableName.Name.L {
				return ts
			}
		}
	}
	return nil
}

func checkColumnTypeIsMatch(value *parserdriver.ValueExpr, ColumnType byte) bool {
	var columnTypeStr string
	switch ColumnType {
	case mysql.TypeVarchar, mysql.TypeString:
		columnTypeStr = "string"
	case mysql.TypeTiny, mysql.TypeShort, mysql.TypeInt24, mysql.TypeLong, mysql.TypeLonglong, mysql.TypeDouble, mysql.TypeFloat, mysql.TypeNewDecimal:
		columnTypeStr = "int"
	default:
		columnTypeStr = "unknown"
	}

	var valueTypeStr string
	switch value.Datum.GetValue().(type) {
	case string:
		valueTypeStr = "string"
	case int, int8, int16, int32, int64, *tidbTypes.MyDecimal:
		valueTypeStr = "int"
	default:
		valueTypeStr = "unknown"
	}
	return valueTypeStr == columnTypeStr
}

func getColumnCollationsFromColumnsDef(columns []*ast.ColumnDef) []string {
	columnCollations := []string{}
	for _, column := range columns {
		for _, op := range column.Options {
			if op.Tp == ast.ColumnOptionCollate {
				columnCollations = append(columnCollations, op.StrValue)
				break
			}
		}
	}
	return columnCollations
}

func isColumnUsingIndex(column string, constraints []*ast.Constraint) bool {
	for _, constraint := range constraints {
		for _, key := range constraint.Keys {
			if key.Column.Name.L == column {
				return true
			}
		}
	}
	return false
}

func checkWhereConditionUseIndex(ctx *session.Context, whereVisitor *util.WhereWithTableVisitor) bool {
	for _, whereExpr := range whereVisitor.WhereStmts {
		if whereExpr.WhereStmt == nil {
			return false
		}

		isUsingIndex := false

		if whereExpr.TableRef == nil {
			continue
		}

		tableNameCreateTableStmtMap := ctx.GetTableNameCreateTableStmtMap(whereExpr.TableRef)
		util.ScanWhereStmt(func(expr ast.ExprNode) (skip bool) {
			switch x := expr.(type) {
			case *ast.ColumnNameExpr:
				tableName := x.Name.Table.L
				columnName := x.Name.Name.L
				// 代表单表查询并且没有使用表别名
				if tableName == "" {
					for _, createTableStmt := range tableNameCreateTableStmtMap {
						if isColumnUsingIndex(columnName, createTableStmt.Constraints) {
							isUsingIndex = true
						}
					}
				} else {
					createStmt, ok := tableNameCreateTableStmtMap[tableName]
					if ok && isColumnUsingIndex(columnName, createStmt.Constraints) {
						isUsingIndex = true
					}
				}
			}
			return false
		}, *whereExpr.WhereStmt)
		if !isUsingIndex {
			return false
		}
	}
	return true
}

func getColumnWithCharset(stmt *ast.CreateTableStmt, input *RuleHandlerInput) []*ast.ColumnDef {
	var columnWithCharset []*ast.ColumnDef
	for _, col := range stmt.Cols {
		// 如果 col.Tp 不为 nil，先处理 Charset 和 Collate
		if col.Tp != nil {
			// 如果 col.Tp.Charset 非空，直接加入
			if col.Tp.Charset != "" && col.Tp.Charset != "binary" {
				columnWithCharset = append(columnWithCharset, col)
			} else if col.Tp.Collate != "" && col.Tp.Charset != "binary" {
				// 如果 col.Tp.Collate 非空，设置 Charset
				col.Tp.Charset, _ = input.Ctx.GetSchemaCharacterByCollation(col.Tp.Collate)
				columnWithCharset = append(columnWithCharset, col)
			}
		}

		// 如果 col.Tp 为 nil，或者 col.Tp 的 Charset 和 Collate 都为空，检查 Options
		if col.Tp == nil || (col.Tp.Charset == "" && col.Tp.Collate == "") {
			if len(col.Options) > 0 {
				for _, option := range col.Options {
					if option.Tp == ast.ColumnOptionCollate {
						if col.Tp == nil {
							col.Tp = &types.FieldType{}
						}
						col.Tp.Charset, _ = input.Ctx.GetSchemaCharacterByCollation(option.StrValue)
						columnWithCharset = append(columnWithCharset, col)
						break // 一旦找到对应的 Collate 选项，就跳出循环
					}
				}
			}
		}

	}
	return columnWithCharset
}

func getCharsetAndCollation(options []*ast.TableOption) (*ast.TableOption, *ast.TableOption) {
	charset := &ast.TableOption{}
	collation := &ast.TableOption{}
	for _, option := range options {
		if option.Tp == ast.TableOptionCharset {
			charset = option
		}
		if option.Tp == ast.TableOptionCollate {
			collation = option
		}
	}
	return charset, collation
}

// 获取建表语句中的字符集
func getCharsetFromCreateTableStmt(ctx *session.Context, stmt *ast.CreateTableStmt) *ast.TableOption {
	charset, collation := getCharsetAndCollation(stmt.Options)
	if charset.StrValue == "" && collation.StrValue == "" {
		// 没有指定表字符集以及排序时，表的字符集和排序被设定为数据库默认字符集以及排序
		charset.StrValue, _ = ctx.GetSchemaCharacter(stmt.Table, "")
	}
	if charset.StrValue == "" && collation.StrValue != "" {
		// 指定了表排序但未指定表字符集时，表字符集被设定为排序对应的字符集
		charset.StrValue, _ = ctx.GetSchemaCharacterByCollation(collation.StrValue)
	}
	return charset
}

func containsOp(ops []opcode.Op, op opcode.Op) bool {
	for i := range ops {
		if op == ops[i] {
			return true
		}
	}
	return false
}

func inSlice(ss []string, s string) bool {
	for _, s2 := range ss {
		if s2 == s {
			return true
		}
	}
	return false
}

func getTableNameWithSchema(stmt *ast.TableName, c *session.Context) string {
	var tableWithSchema string

	if stmt.Schema.String() == "" {
		currentSchema := c.CurrentSchema()
		if currentSchema != "" {
			tableWithSchema = fmt.Sprintf("`%s`.`%s`", currentSchema, stmt.Name)
		} else {
			tableWithSchema = fmt.Sprintf("`%s`", stmt.Name)
		}
	} else {
		tableWithSchema = fmt.Sprintf("`%s`.`%s`", stmt.Schema, stmt.Name)
	}

	if c.IsLowerCaseTableName() {
		tableWithSchema = strings.ToLower(tableWithSchema)
	}

	return tableWithSchema
}

// extractDDLSchemaAndTable 从DDL语句中提取schema和table name
func extractDDLSchemaAndTable(node ast.Node) []checkTransactionNotCommittedBeforeDDLTableInfo {
	var tables []checkTransactionNotCommittedBeforeDDLTableInfo

	switch stmt := node.(type) {
	case *ast.CreateTableStmt, *ast.CreateIndexStmt, *ast.CreateViewStmt, *ast.CreateSequenceStmt, *ast.CreateDatabaseStmt:
		return nil
	case *ast.AlterTableStmt:
		tables = append(tables, checkTransactionNotCommittedBeforeDDLTableInfo{
			Schema: stmt.Table.Schema.O,
			Table:  stmt.Table.Name.O,
		})
	case *ast.DropTableStmt:
		for _, table := range stmt.Tables {
			tables = append(tables, checkTransactionNotCommittedBeforeDDLTableInfo{
				Schema: table.Schema.O,
				Table:  table.Name.O,
			})
		}
	case *ast.DropIndexStmt:
		tables = append(tables, checkTransactionNotCommittedBeforeDDLTableInfo{
			Schema: stmt.Table.Schema.O,
			Table:  stmt.Table.Name.O,
		})
	case *ast.DropSequenceStmt:
		for _, sequence := range stmt.Sequences {
			tables = append(tables, checkTransactionNotCommittedBeforeDDLTableInfo{
				Schema: sequence.Schema.O,
				Table:  sequence.Name.O,
			})
		}
	case *ast.RenameTableStmt:
		tables = append(tables, checkTransactionNotCommittedBeforeDDLTableInfo{
			Schema: stmt.OldTable.Schema.O,
			Table:  stmt.OldTable.Name.O,
		})
	case *ast.TruncateTableStmt:
		tables = append(tables, checkTransactionNotCommittedBeforeDDLTableInfo{
			Schema: stmt.Table.Schema.O,
			Table:  stmt.Table.Name.O,
		})
	case *ast.RepairTableStmt:
		tables = append(tables, checkTransactionNotCommittedBeforeDDLTableInfo{
			Schema: stmt.Table.Schema.O,
			Table:  stmt.Table.Name.O,
		})
	case *ast.DropDatabaseStmt:
		tables = append(tables, checkTransactionNotCommittedBeforeDDLTableInfo{
			Schema: stmt.Name,
		})
	}

	return tables
}

func isBlob(columnDef *ast.ColumnDef) bool {
	if columnDef.Tp == nil {
		return false
	}
	switch columnDef.Tp.Tp {
	case mysql.TypeBlob, mysql.TypeMediumBlob, mysql.TypeTinyBlob, mysql.TypeLongBlob:
		return true
	}
	return false
}

func judgeTextField(col *ast.ColumnDef) bool {
	if col.Tp.Tp == mysql.TypeBlob || col.Tp.Tp == mysql.TypeTinyBlob || col.Tp.Tp == mysql.TypeMediumBlob || col.Tp.Tp == mysql.TypeLongBlob {
		// mysql blob字段为二进制对象
		// https://dev.mysql.com/doc/refman/8.0/en/blob.html
		if col.Tp.Flag != mysql.BinaryFlag {
			return true
		}
	}
	return false
}

func isColumnMatchedALeftMostPrefix(allCols []string, colsWithEQ, colsWithOr []string, constraints []*ast.Constraint) bool {
	multiConstraints := make([]*ast.Constraint, 0)
	for _, constraint := range constraints {
		if len(constraint.Keys) == 1 {
			continue
		}
		multiConstraints = append(multiConstraints, constraint)
	}
	walkConstraint := func(constraint *ast.Constraint) bool {
		for i, key := range constraint.Keys {
			for _, col := range allCols {
				if col != key.Column.Name.L {
					// 不是这个索引字段，跳过
					continue
				}
				if i == 0 && (!utils.StringsContains(colsWithEQ, col) || utils.StringsContains(colsWithOr, col)) {
					// 1.是最左字段 2.该字段没有使用等值查询或使用了or
					return false
				}
			}
		}
		return true
	}

	for _, constraint := range multiConstraints {
		if !walkConstraint(constraint) {
			return false
		}
	}
	return true
}

func checkSingleIndex(allCols []string, constraint *ast.Constraint) bool {
	singleIndexColumn := constraint.Keys[0].Column.Name.L
	for _, col := range allCols {
		if col == singleIndexColumn {
			return true
		}
	}
	return false
}

func isPassLeftmostPrefixCheck(allCols []string, constraints []*ast.Constraint) bool {
	if len(allCols) == 0 || len(constraints) == 0 {
		return true
	}

	for _, constraint := range constraints {
		if len(constraint.Keys) == 1 && checkSingleIndex(allCols, constraint) {
			return true
		}

		if len(constraint.Keys) > 1 && constraint.Keys[0].Column.Name.L == allCols[0] {
			return true
		}
	}

	// where条件中的字段不在索引中,规则默认通过审核
	columnMap := make(map[string]struct{})
	for _, constraint := range constraints {
		for _, key := range constraint.Keys {
			columnMap[key.Column.Name.L] = struct{}{}
		}
	}

	for _, col := range allCols {
		if _, ok := columnMap[col]; ok {
			return false
		}
	}

	return true
}

/*
judgeJoinFieldUseIndex 判断Join语句中被驱动表中作为连接条件的列是否属于索引

	触发条件：
		A. CrossJoin，RightJoin和LeftJoin
			1. 分别判断ON USING WHERE中的连接条件是否有索引
	连接条件：等值条件两侧为不同表的列
	支持情况：
		支持：
			1. 多表JOIN
			2. 判断单列索引和复合索引
		不支持：
			1. 子查询中JOIN多表的判断
*/
func judgeJoinFieldUseIndex(input *RuleHandlerInput) (bool, error) {
	joinNode := getJoinNodeFromNode(input.Node)
	if doesNotJoinTables(joinNode) {
		// 如果SQL没有JOIN多表，则不需要审核
		return true, fmt.Errorf("sql have not join node")
	}
	tableNameCreateTableStmtMap := input.Ctx.GetTableNameCreateTableStmtMap(joinNode)
	tableIndexes := make(map[string][]*ast.Constraint, len(tableNameCreateTableStmtMap))
	for tableName, createTableStmt := range tableNameCreateTableStmtMap {
		tableIndexes[tableName] = createTableStmt.Constraints
	}

	if joinNodes, hasIndex := joinConditionInJoinNodeHasIndex(input.Ctx, joinNode, tableIndexes); joinNodes && !hasIndex {
		return false, nil
	}

	whereStmt := getWhereStmtFromNode(input.Node)
	if joinNodes, hasIndex := joinConditionInWhereStmtHasIndex(input.Ctx, joinNode, whereStmt, tableIndexes); joinNodes && !hasIndex {
		return false, nil
	}
	return true, nil
}

func joinConditionInWhereStmtHasIndex(ctx *session.Context, joinNode *ast.Join, whereStmt ast.ExprNode, tableIndex map[string][]*ast.Constraint) (joinTables, hasIndex bool) {
	if doesNotJoinTables(joinNode) {
		return false, false
	}
	if whereStmt == nil {
		return false, false
	}

	visitor := util.EqualConditionVisitor{}
	whereStmt.Accept(&visitor)
	tableColumnMap := make(tableColumnMap)
	for _, condition := range visitor.ConditionList {
		tableColumnMap.add(condition.Left.Table.L, condition.Left.Name.L)
		tableColumnMap.add(condition.Right.Table.L, condition.Right.Name.L)
	}
	for tableName, columnMap := range tableColumnMap {
		if constraints, ok := tableIndex[tableName]; ok {
			if !util.IsIndex(columnMap, constraints) {
				return true, false
			}
		}
	}

	return true, true
}

func joinConditionInJoinNodeHasIndex(ctx *session.Context, joinNode *ast.Join, tableIndex map[string] /*table name or alias name*/ []*ast.Constraint) (joinTables, hasIndex bool) {
	if doesNotJoinTables(joinNode) {
		return false, false
	}
	// 深度遍历左子树类型为ast.Join的节点
	if l, ok := joinNode.Left.(*ast.Join); ok {
		joinTables, hasIndex = joinConditionInJoinNodeHasIndex(ctx, l, tableIndex)
		if joinTables && !hasIndex {
			return joinTables, hasIndex
		}
	}

	tableColumnMap := make(tableColumnMap)

	if isJoinConditionInOnClause(joinNode) {
		visitor := util.EqualConditionVisitor{}
		joinNode.On.Accept(&visitor)
		for _, condition := range visitor.ConditionList {
			tableColumnMap.add(condition.Left.Table.L, condition.Left.Name.L)
			tableColumnMap.add(condition.Right.Table.L, condition.Right.Name.L)
		}
	}

	if isJoinConditionInUsingClause(joinNode) {
		leftTableSource, rightTableSource := getTableSourcesBesideJoin(joinNode)
		if leftTableSource != nil {
			tableName := getTableName(leftTableSource)
			for _, columnName := range joinNode.Using {
				tableColumnMap.add(tableName, columnName.Name.L)
			}
		}
		if rightTableSource != nil {
			tableName := getTableName(rightTableSource)
			for _, columnName := range joinNode.Using {
				tableColumnMap.add(tableName, columnName.Name.L)
			}
		}
	}

	for tableName, columnMap := range tableColumnMap {
		if constraints, ok := tableIndex[tableName]; ok {
			if !util.IsIndex(columnMap, constraints) {
				return true, false
			}
		}
	}
	return true, true
}

/*
示例SQL:

	select * from a join b join c join d;
						   ↑
	如果*ast.Join节点是↑所指的join，拿到的是b和c两张表的tableSource

	select * from a join b join c join d;
								  ↑
	如果*ast.Join节点是↑所指的join，拿到的是c和d两张表的tableSource

	SQL: select * from a join(1) b join(2) c join(3) d;中join的抽象语法树如下:

		 join(3)
		 /     \
	   join(2)  d
	   /     \
	 join(1)  c
	 /    \
	a      b
*/
func getTableSourcesBesideJoin(joinNode *ast.Join) (left *ast.TableSource, right *ast.TableSource) {
	if tableSource, ok := joinNode.Right.(*ast.TableSource); ok {
		right = tableSource
	}
	if tableSource, ok := joinNode.Left.(*ast.TableSource); ok {
		left = tableSource
	}
	if join, ok := joinNode.Left.(*ast.Join); ok {
		if tableSource, ok := join.Right.(*ast.TableSource); ok {
			left = tableSource
		}
	}
	return
}

func getTableName(tableSource *ast.TableSource) string {
	if tableNameStmt, ok := tableSource.Source.(*ast.TableName); ok {
		if tableSource.AsName.L != "" {
			// 如果使用了别名，就应该用别名来引用列
			return tableSource.AsName.L
		}
		return tableNameStmt.Name.L
	}
	return ""
}

func getJoinNodeFromNode(node ast.Node) *ast.Join {
	switch stmt := node.(type) {
	case *ast.SelectStmt:
		if stmt.From == nil {
			return nil
		}
		return stmt.From.TableRefs
	case *ast.UpdateStmt:
		if stmt.TableRefs == nil {
			return nil
		}
		return stmt.TableRefs.TableRefs
	case *ast.DeleteStmt:
		if stmt.TableRefs == nil {
			return nil
		}
		return stmt.TableRefs.TableRefs
	default:
		return nil
	}
}

func getWhereStmtFromNode(node ast.Node) ast.ExprNode {
	switch stmt := node.(type) {
	case *ast.SelectStmt:
		if stmt.Where != nil {
			return stmt.Where
		}
	case *ast.UpdateStmt:
		if stmt.Where != nil {
			return stmt.Where
		}
	case *ast.DeleteStmt:
		if stmt.Where != nil {
			return stmt.Where
		}
	default:
		// 不检查JOIN不会存在的语句
		return nil
	}
	return nil
}

func getTableDefaultCharset(createTableStmt *ast.CreateTableStmt) string {
	characterSet := ""
	for _, op := range createTableStmt.Options {
		switch op.Tp {
		case ast.TableOptionCharset:
			characterSet = op.StrValue
		}
	}
	return characterSet
}

func getTableDefaultCollation(createTableStmt *ast.CreateTableStmt) string {
	collation := ""
	for _, op := range createTableStmt.Options {
		switch op.Tp {
		case ast.TableOptionCollate:
			collation = op.StrValue
		}
	}
	return collation
}

func getColumnCSCollation(columnName *ast.ColumnNameExpr, tableColumnCSCT map[string]map[string]columnCSCollation) columnCSCollation {
	var cSCollation columnCSCollation
	if columnCSCT, ok := tableColumnCSCT[columnName.Name.Table.L]; ok {
		cSCollation = columnCSCT[columnName.Name.Name.L]
	}

	return cSCollation
}

func getOnConditionLeftAndRightCSCollation(onCondition *ast.OnCondition, tableColumnCSCT map[string]map[string]columnCSCollation) (columnCSCollation, columnCSCollation) {
	var leftCSCollation, rightCSCollation columnCSCollation

	if binaryOperation, ok := onCondition.Expr.(*ast.BinaryOperationExpr); ok {
		if columnName, ok := binaryOperation.L.(*ast.ColumnNameExpr); ok {
			leftCSCollation = getColumnCSCollation(columnName, tableColumnCSCT)
		}

		if columnName, ok := binaryOperation.R.(*ast.ColumnNameExpr); ok {
			rightCSCollation = getColumnCSCollation(columnName, tableColumnCSCT)
		}
	}

	return leftCSCollation, rightCSCollation
}

func getCharLengthFromColumn(col *ast.ColumnDef) int {
	charLength := 0
	switch col.Tp.Tp {
	case mysql.TypeString:
		// charset为binary，字段类型为binary
		if col.Tp.Charset != "binary" {
			charLength = col.Tp.Flen
		}
	case mysql.TypeVarchar:
		// charset为binary，字段类型为varbinary
		if col.Tp.Charset != "binary" {
			charLength = col.Tp.Flen
		}
	}
	return charLength
}

func stringListContains(list []string, target string) bool {
	for _, item := range list {
		if item == target {
			return true
		}
	}
	return false
}

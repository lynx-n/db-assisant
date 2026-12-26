// DML 函数使用规则实现。

package rule

import (
	fmt "fmt"
	strings "strings"

	astutil "DBAssistant/pkg/audit/mysql/internal/rule/astutil"
	util "DBAssistant/pkg/audit/mysql/internal/rule/util"

	ast "github.com/pingcap/parser/ast"
)

func checkNeedlessFunc(input *RuleHandlerInput) error {
	funcArrStr := input.Rule.Params.GetParam(DefaultSingleParamKeyName).String()
	needlessFuncArr := strings.Split(funcArrStr, ",")
	funcExtractor := &functionVisitor{}
	input.Node.Accept(funcExtractor)
	functions := funcExtractor.functions
	for _, needlessFunc := range needlessFuncArr {
		for _, sqlFunc := range functions {
			needlessFunc = strings.ToLower(strings.TrimRight(needlessFunc, "()"))
			sqlFunc = strings.ToLower(sqlFunc)
			if needlessFunc == sqlFunc {
				addResult(input.Res, input.Rule, DMLCheckNeedlessFunc, funcArrStr)
				return nil
			}
		}
	}
	return nil
}

func notRecommendSysdate(input *RuleHandlerInput) error {
	switch stmt := input.Node.(type) {
	case *ast.SelectStmt:
		for _, f := range stmt.Fields.Fields {
			if fu, ok := f.Expr.(*ast.FuncCallExpr); ok && fu.FnName.L == "sysdate" {
				addResult(input.Res, input.Rule, input.Rule.Name)
				return nil
			}
		}
	}
	if where := getWhereExpr(input.Node); where != nil {
		trigger := false
		util.ScanWhereStmt(func(expr ast.ExprNode) (skip bool) {
			switch pattern := expr.(type) {
			case *ast.FuncCallExpr:
				if pattern.FnName.L == "sysdate" {
					trigger = true
					return true
				}
			}
			return false
		}, where)
		if trigger {
			addResult(input.Res, input.Rule, input.Rule.Name)
		}
	}
	return nil
}

func hintSumFuncTips(input *RuleHandlerInput) error {
	switch stmt := input.Node.(type) {
	case *ast.SelectStmt:
		for _, f := range stmt.Fields.Fields {
			if fu, ok := f.Expr.(*ast.AggregateFuncExpr); ok && strings.ToLower(fu.F) == "sum" {
				addResult(input.Res, input.Rule, input.Rule.Name)
				return nil
			}
		}
	}
	if where := getWhereExpr(input.Node); where != nil {
		trigger := false
		util.ScanWhereStmt(func(expr ast.ExprNode) (skip bool) {
			switch pattern := expr.(type) {
			case *ast.AggregateFuncExpr:
				if strings.ToLower(pattern.F) == "sum" {
					trigger = true
					return true
				}
			}
			return false
		}, where)
		if trigger {
			addResult(input.Res, input.Rule, input.Rule.Name)
		}
	}
	return nil
}

func hintCountFuncWithCol(input *RuleHandlerInput) error {
	extractor := util.SelectStmtExtractor{}
	input.Node.Accept(&extractor)
	for _, stmt := range extractor.SelectStmts {
		for _, f := range stmt.Fields.Fields {
			if fu, ok := f.Expr.(*ast.AggregateFuncExpr); ok && strings.ToLower(fu.F) == "count" {
				if fu.Distinct {
					continue
				}
				for _, arg := range fu.Args {
					if _, ok := arg.(*ast.ColumnNameExpr); ok {
						addResult(input.Res, input.Rule, input.Rule.Name)
						return nil
					}
				}
			}
		}
	}
	return nil
}

func checkAggregateFunc(input *RuleHandlerInput) error {
	if _, ok := input.Node.(ast.DMLNode); !ok {
		return nil
	}
	selectVisitor := &util.SelectVisitor{}
	input.Node.Accept(selectVisitor)
	for _, selectNode := range selectVisitor.SelectList {
		if selectNode.Having != nil {
			isHavingUseFunc := false
			util.ScanWhereStmt(func(expr ast.ExprNode) bool {
				switch expr.(type) {
				case *ast.AggregateFuncExpr:
					isHavingUseFunc = true
					return true
				}
				return false
			}, selectNode.Having.Expr)

			if isHavingUseFunc {
				addResult(input.Res, input.Rule, input.Rule.Name)
				return nil
			}
		}
		for _, field := range selectNode.Fields.Fields {
			if _, ok := field.Expr.(*ast.AggregateFuncExpr); ok {
				addResult(input.Res, input.Rule, input.Rule.Name)
				return nil
			}
		}
	}
	return nil
}

const (
	DMLAvoidCustomFunction = "dml_avoid_custom_function"
)

func checkDMLAvoidCustomFunction(input *RuleHandlerInput) error {
	switch input.Node.(type) {
	case *ast.UnparsedStmt:
		if createFunctionReg1.MatchString(input.Node.Text()) ||
			createFunctionReg2.MatchString(input.Node.Text()) {
			AddResult(input.Res, input.Rule, DMLAvoidCustomFunction)
		}
	}
	return nil
}

const (
	DMLProhibitAggregateFunction = "dml_prohibit_aggregate_function"
)

func checkDMLProhibitAggregateFunction(input *RuleHandlerInput) error {
	if _, ok := input.Node.(ast.DMLNode); !ok {
		return nil
	}
	selectVisitor := &util.SelectVisitor{}
	input.Node.Accept(selectVisitor)
	for _, selectNode := range selectVisitor.SelectList {
		if selectNode.Having != nil {
			isHavingUseFunc := false
			util.ScanWhereStmt(func(expr ast.ExprNode) bool {
				switch expr.(type) {
				case *ast.AggregateFuncExpr:
					isHavingUseFunc = true
					return true
				}
				return false
			}, selectNode.Having.Expr)

			if isHavingUseFunc {
				AddResult(input.Res, input.Rule, DMLProhibitAggregateFunction)
				return nil
			}
		}
		for _, field := range selectNode.Fields.Fields {
			if _, ok := field.Expr.(*ast.AggregateFuncExpr); ok {
				AddResult(input.Res, input.Rule, DMLProhibitAggregateFunction)
				return nil
			}
		}
	}
	return nil
}

const (
	DMLAvoidUnnecessaryBuiltinFunction = "dml_avoid_unnecessary_builtin_function"
)

func checkDMLAvoidUnnecessaryBuiltinFunction(input *RuleHandlerInput) error {

	param := input.Rule.Params.GetParam(DefaultSingleParamKeyName)
	if param == nil {
		return fmt.Errorf("param %s not found", DefaultSingleParamKeyName)
	}
	// 获取规则指定的函数名列表，通过英文逗号拆分成一个函数集合
	violationsFuncs := strings.Split(param.String(), ",")
	if len(violationsFuncs) < 1 {
		return fmt.Errorf("param %s not found", DefaultSingleParamKeyName)
	}

	// 判断是否有违规函数的方法
	checkViolationFunc := func(checkExpr ast.ExprNode, funcs []string) bool {
		isExist := false
		astutil.ScanWhereStmt(func(expr ast.ExprNode) bool {
			switch pattern := expr.(type) {
			case *ast.FuncCallExpr:
				for _, name := range funcs {
					if strings.EqualFold(pattern.FnName.O, name) {
						isExist = true
					}
				}
			case *ast.AggregateFuncExpr:
				for _, name := range funcs {
					if strings.EqualFold(pattern.F, name) {
						isExist = true
					}
				}
			}
			return false
		}, checkExpr)

		return isExist
	}

	// select中： 查询列、where、having、group by、order by中可能涉及到的违规函数
	// select xx(col1) from table where xx(col1)=? having xx(col1)=? order by xx(col1)
	checkViolationFuncBySelect := func(selectNode *ast.SelectStmt, funcs []string) bool {
		// select col1、col2...
		for _, field := range selectNode.Fields.Fields {
			if checkViolationFunc(field.Expr, funcs) {
				return true
			}
		}
		// where
		if selectNode.Where != nil {
			if checkViolationFunc(selectNode.Where, funcs) {
				return true
			}
		}

		// group by
		if selectNode.GroupBy != nil {
			for _, groupby := range selectNode.GroupBy.Items {
				if checkViolationFunc(groupby.Expr, funcs) {
					return true
				}
			}
		}
		// having
		if selectNode.Having != nil {
			if checkViolationFunc(selectNode.Having.Expr, funcs) {
				return true
			}
		}

		// order by
		if selectNode.OrderBy != nil {
			for _, orderby := range selectNode.OrderBy.Items {
				if checkViolationFunc(orderby.Expr, funcs) {
					return true
				}
			}
		}
		return false
	}

	if _, ok := input.Node.(ast.DMLNode); !ok {
		return nil
	}

	selectList := astutil.GetSelectStmt(input.Node)

	// 提取dml中所有的select语句（包括子查询
	for _, selectNode := range selectList {
		if checkViolationFuncBySelect(selectNode, violationsFuncs) {
			AddResult(input.Res, input.Rule, DMLAvoidUnnecessaryBuiltinFunction, param)
			return nil
		}
	}

	switch stmt := input.Node.(type) {
	case *ast.SelectStmt:
		// 上面已处理
	case *ast.DeleteStmt:
		if whereList := astutil.GetWhereExprFromDMLStmt(stmt); whereList != nil {
			for _, where := range whereList {
				if checkViolationFunc(where, violationsFuncs) {
					AddResult(input.Res, input.Rule, DMLAvoidUnnecessaryBuiltinFunction, param)
					return nil
				}
			}
		}
	case *ast.UpdateStmt:
		// set ...
		for _, setItem := range stmt.List {
			if checkViolationFunc(setItem.Expr, violationsFuncs) {
				AddResult(input.Res, input.Rule, DMLAvoidUnnecessaryBuiltinFunction, param)
				return nil
			}
		}
		// where ...
		if whereList := astutil.GetWhereExprFromDMLStmt(stmt); whereList != nil {
			for _, where := range whereList {
				if checkViolationFunc(where, violationsFuncs) {
					AddResult(input.Res, input.Rule, DMLAvoidUnnecessaryBuiltinFunction, param)
					return nil
				}
			}
		}
	case *ast.InsertStmt:
		if stmt.Lists != nil {
			for i := range stmt.Lists {
				for j := range stmt.Lists[i] {
					item := stmt.Lists[i][j]
					if checkViolationFunc(item, violationsFuncs) {
						AddResult(input.Res, input.Rule, DMLAvoidUnnecessaryBuiltinFunction, param)
						return nil
					}
				}
			}
		}

	}
	return nil
}

const (
	DMLAvoidAggregateOnAllNullColumn = "dml_avoid_aggregate_on_all_null_column"
)

func checkDMLAvoidAggregateOnAllNullColumn(input *RuleHandlerInput) error {
	var alias []*astutil.TableAliasInfo
	var defaultTable string
	getTableName := func(col *ast.ColumnName) string {
		if col.Table.L != "" {
			for _, a := range alias {
				if a.TableAliasName == col.Table.String() {
					return a.TableName
				}
			}
			return col.Table.L
		}
		return defaultTable
	}

	// 检查DML语句类型
	switch stmt := input.Node.(type) {
	case *ast.SelectStmt, *ast.UpdateStmt, *ast.DeleteStmt, *ast.InsertStmt, *ast.UnionStmt:
		for _, selectStmt := range astutil.GetSelectStmt(stmt) {

			// get default table name
			if t := astutil.GetDefaultTable(selectStmt); t != nil {
				defaultTable = t.Name.O
			}

			// get table alias info
			if selectStmt.From != nil && selectStmt.From.TableRefs != nil {
				alias = astutil.GetTableAliasInfoFromJoin(selectStmt.From.TableRefs)
			}

			// 获取所有SUM或COUNT表达式中的列名和表名
			var table2colNames = map[string] /*table name*/ map[string]bool /*col names*/ {}
			funcInfos := astutil.GetAllFunc(selectStmt)
			for _, funcInfo := range funcInfos {
				if strings.ToUpper(funcInfo.FuncName) == "SUM" || strings.ToUpper(funcInfo.FuncName) == "COUNT" {
					for _, column := range funcInfo.Columns {
						tableName := getTableName(column)
						if tableName == "" {
							continue
						}
						// 对列去重
						if table2colNames[tableName] == nil {
							table2colNames[tableName] = make(map[string]bool)
						}
						table2colNames[tableName][column.Name.L] = true
					}
				}
			}

			// 使用辅助函数检查该列的值是否全为NULL
			for tableName, colMap := range table2colNames {
				for colName := range colMap {
					// 列已去重
					isAllNull, err := astutil.IsColumnAllNull(input.Ctx, tableName, colName)
					if err != nil {
						return fmt.Errorf("error checking if column '%s' in table '%s' is all NULL: %v", colName, tableName, err)
					}
					// 如果该列的值全为NULL，报告规则违规
					if isAllNull {
						AddResult(input.Res, input.Rule, DMLAvoidAggregateOnAllNullColumn, colName)
						return nil
					}
				}
			}

		}

	default:
		// 如果节点不是DML语句，则不执行任何检查
		return nil
	}

	return nil
}

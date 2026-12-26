// DML 查询规则实现。

package rule

import (
	fmt "fmt"
	strconv "strconv"
	strings "strings"

	metadata "DBAssistant/pkg/audit/mysql/internal/metadata"
	astutil "DBAssistant/pkg/audit/mysql/internal/rule/astutil"
	util "DBAssistant/pkg/audit/mysql/internal/rule/util"
	logging "DBAssistant/pkg/logging"

	ast "github.com/pingcap/parser/ast"
	model "github.com/pingcap/parser/model"
	mysql "github.com/pingcap/parser/mysql"
	opcode "github.com/pingcap/parser/opcode"
	tidbTypes "github.com/pingcap/tidb/types"
	parserdriver "github.com/pingcap/tidb/types/parser_driver"
)

func checkSubQueryNestNum(in *RuleHandlerInput) error {
	if _, ok := in.Node.(ast.DMLNode); ok {
		var maxNestNum int
		subQueryNestNumExtract := util.SubQueryMaxNestNumExtractor{MaxNestNum: &maxNestNum, CurrentNestNum: 1}
		in.Node.Accept(&subQueryNestNumExtract)
		expectNestNum := in.Rule.Params.GetParam(DefaultSingleParamKeyName).Int()
		if *subQueryNestNumExtract.MaxNestNum > expectNestNum {
			addResult(in.Res, in.Rule, DMLCheckSubQueryNestNum, expectNestNum)
		}
	}
	return nil
}

func checkSelectWithOrderBy(input *RuleHandlerInput) error {
	var hasOrderBy bool
	switch stmt := input.Node.(type) {
	case *ast.SelectStmt:
		if stmt.OrderBy != nil {
			hasOrderBy = true
			break
		}

		selectStmtExtractor := util.SelectStmtExtractor{}
		stmt.Accept(&selectStmtExtractor)

		for _, selectStmt := range selectStmtExtractor.SelectStmts {
			if selectStmt.OrderBy != nil {
				hasOrderBy = true
			}
		}
	}

	if hasOrderBy {
		addResult(input.Res, input.Rule, DMLCheckSelectWithOrderBy)
	}

	return nil
}

func checkInQueryLimit(input *RuleHandlerInput) error {
	dmlNode, ok := input.Node.(ast.DMLNode)
	if !ok {
		return nil
	}

	whereVisitor := &util.WhereVisitor{}
	dmlNode.Accept(whereVisitor)
	paramThresholdNumber := input.Rule.Params.GetParam(DefaultSingleParamKeyName).Int()

	for _, whereExpr := range whereVisitor.WhereList {
		util.ScanWhereStmt(func(expr ast.ExprNode) bool {
			switch stmt := expr.(type) {
			case *ast.PatternInExpr:
				inQueryParamActualNumber := len(stmt.List)
				if inQueryParamActualNumber > paramThresholdNumber {
					addResult(input.Res, input.Rule, DMLCheckInQueryNumber, inQueryParamActualNumber, paramThresholdNumber)
				}
				return true
			}

			return false
		}, whereExpr)
	}

	return nil
}

func checkSelectAll(input *RuleHandlerInput) error {
	switch stmt := input.Node.(type) {
	case *ast.SelectStmt:
		// check select all column
		if stmt.Fields != nil && stmt.Fields.Fields != nil {
			for _, field := range stmt.Fields.Fields {
				if field.WildCard != nil {
					addResult(input.Res, input.Rule, DMLDisableSelectAllColumn)
				}
			}
		}
	}
	return nil
}

func checkSelectWhere(input *RuleHandlerInput) error {

	visitor := util.WhereVisitor{}
	if input.Rule.Name == DMLCheckWhereIsInvalid {
		visitor.WhetherContainNil = true
	}
	switch stmt := input.Node.(type) {
	case *ast.SelectStmt:
		if stmt.From == nil {
			//If from is null skip check. EX: select 1;select version
			return nil
		}
		if input.Rule.Name == DMLCheckWhereIsInvalid && isSelectCount(stmt) {
			// 只做count()计数，不要求一定有有效的where条件
			return nil
		}
		stmt.Accept(&visitor)
	case *ast.UpdateStmt, *ast.DeleteStmt, *ast.UnionStmt:
		stmt.Accept(&visitor)
	default:
		return nil
	}
	checkWhere(input.Rule, input.Res, visitor.WhereList)

	return nil
}

func checkWhereExistNull(input *RuleHandlerInput) error {
	if where := getWhereExpr(input.Node); where != nil {
		var existNull bool
		util.ScanWhereStmt(func(expr ast.ExprNode) (skip bool) {
			if _, ok := expr.(*ast.IsNullExpr); ok {
				existNull = true
				return true
			}
			return false
		}, where)
		if existNull {
			addResult(input.Res, input.Rule, input.Rule.Name)
		}
	}
	return nil
}

func checkSelectLimit(input *RuleHandlerInput) error {
	switch stmt := input.Node.(type) {
	case *ast.SelectStmt:

		// 类似 select 1 和 select sleep(1) 这种不是真正查询的SQL, 没有检查limit的必要
		// select count() 没有limit的必要
		if stmt.From == nil || isSelectCount(stmt) {
			return nil
		}

		max := input.Rule.Params.GetParam(DefaultSingleParamKeyName).Int()

		if stmt.Limit == nil {
			addResult(input.Res, input.Rule, DMLCheckSelectLimit, max)
			return nil
		}

		value, ok := stmt.Limit.Count.(ast.ValueExpr)
		if !ok {
			return nil
		}
		limit, err := strconv.Atoi(fmt.Sprintf("%v", value.GetValue()))
		if err != nil {
			// 当limit的值为 ? 时此处会报错, 此时应当跳过检查
			//nolint:nilerr
			return nil
		}
		if limit > max {
			addResult(input.Res, input.Rule, DMLCheckSelectLimit, max)
			return nil
		}
		return nil
	default:
		return nil
	}
}

func checkWhereExistFunc(input *RuleHandlerInput) error {
	tables := []*ast.TableName{}
	hasExistFunc := func(stmt *ast.SelectStmt) bool {
		selectExtractor := util.SelectStmtExtractor{}
		stmt.Accept(&selectExtractor)
		for _, selectStmt := range selectExtractor.SelectStmts {
			if selectStmt.Where == nil || selectStmt.From == nil {
				continue
			}

			tableSources := util.GetTableSources(selectStmt.From.TableRefs)
			// not select from table statement
			if len(tableSources) < 1 {
				continue
			}

			for _, tableSource := range tableSources {
				switch source := tableSource.Source.(type) {
				case *ast.TableName:
					tables = append(tables, source)
				}
			}

			if checkExistFunc(input.Ctx, input.Rule, input.Res, tables, selectStmt.Where) {
				return true
			}
		}

		return false
	}

	switch stmt := input.Node.(type) {
	case *ast.SelectStmt:
		if hasExistFunc(stmt) {
			break
		}
	case *ast.UpdateStmt:
		if stmt.Where != nil {
			tableSources := util.GetTableSources(stmt.TableRefs.TableRefs)
			for _, tableSource := range tableSources {
				switch source := tableSource.Source.(type) {
				case *ast.TableName:
					tables = append(tables, source)
				}
			}
			checkExistFunc(input.Ctx, input.Rule, input.Res, tables, stmt.Where)
		}
	case *ast.DeleteStmt:
		if stmt.Where != nil {
			checkExistFunc(input.Ctx, input.Rule, input.Res, util.GetTables(stmt.TableRefs.TableRefs), stmt.Where)
		}
	case *ast.UnionStmt:
		for _, selectStmt := range stmt.SelectList.Selects {
			if hasExistFunc(selectStmt) {
				break
			}
		}
	default:
		return nil
	}
	return nil
}

func checkWhereColumnImplicitConversion(input *RuleHandlerInput) error {
	hasWhereColumnImplicitConversionFunc := func(stmt *ast.SelectStmt) bool {
		selectExtractor := util.SelectStmtExtractor{}
		stmt.Accept(&selectExtractor)
		for _, selectStmt := range selectExtractor.SelectStmts {
			if selectStmt.From == nil || selectStmt.Where == nil {
				continue
			}

			tableSources := util.GetTableSources(selectStmt.From.TableRefs)
			if len(tableSources) < 1 {
				continue
			}

			if checkWhereColumnImplicitConversionFunc(input.Ctx, input.Rule, input.Res, tableSources, selectStmt.Where) {
				return true
			}
		}

		return false
	}

	switch stmt := input.Node.(type) {
	case *ast.SelectStmt:
		if hasWhereColumnImplicitConversionFunc(stmt) {
			break
		}
	case *ast.UpdateStmt:
		if stmt.Where != nil {
			tableSources := util.GetTableSources(stmt.TableRefs.TableRefs)
			checkWhereColumnImplicitConversionFunc(input.Ctx, input.Rule, input.Res, tableSources, stmt.Where)
		}
	case *ast.DeleteStmt:
		if stmt.Where != nil {
			tableSources := util.GetTableSources(stmt.TableRefs.TableRefs)
			checkWhereColumnImplicitConversionFunc(input.Ctx, input.Rule, input.Res, tableSources, stmt.Where)
		}
	case *ast.UnionStmt:
		for _, selectStmt := range stmt.SelectList.Selects {
			if hasWhereColumnImplicitConversionFunc(selectStmt) {
				break
			}
		}
	default:
		return nil
	}
	return nil
}

func checkDMLSelectForUpdate(input *RuleHandlerInput) error {
	switch stmt := input.Node.(type) {
	case *ast.SelectStmt:
		if stmt.LockTp == ast.SelectLockForUpdate {
			addResult(input.Res, input.Rule, DMLCheckSelectForUpdate)
		}
	}
	return nil
}

func checkIsAfterUnionDistinct(input *RuleHandlerInput) error {
	switch stmt := input.Node.(type) {
	case *ast.UnionStmt:
		for _, ss := range stmt.SelectList.Selects {
			if ss.IsAfterUnionDistinct {
				addResult(input.Res, input.Rule, DMLCheckIfAfterUnionDistinct)
				return nil
			}
		}
	default:
		return nil
	}

	return nil
}

func checkIsExistLimitOffset(input *RuleHandlerInput) error {
	switch stmt := input.Node.(type) {
	case *ast.SelectStmt:
		if stmt.Limit != nil && stmt.Limit.Offset != nil {
			addResult(input.Res, input.Rule, DDLCheckIsExistLimitOffset)
		}
	default:
		return nil
	}
	return nil
}

func checkAlias(input *RuleHandlerInput) error {
	switch stmt := input.Node.(type) {
	case *ast.SelectStmt:
		repeats := []string{}
		fields := map[string]struct{}{}
		if stmt.From != nil {
			if source, ok := stmt.From.TableRefs.Left.(*ast.TableSource); ok {
				if tableName, ok := source.Source.(*ast.TableName); ok {
					fields[tableName.Name.L] = struct{}{}
				}

			}
		}
		for _, field := range stmt.Fields.Fields {
			if selectColumn, ok := field.Expr.(*ast.ColumnNameExpr); ok && selectColumn.Name.Name.L != "" {
				fields[selectColumn.Name.Name.L] = struct{}{}
			}
		}
		for _, field := range stmt.Fields.Fields {
			if _, ok := fields[field.AsName.L]; ok {
				repeats = append(repeats, field.AsName.String())
			}
		}
		if len(repeats) > 0 {
			addResult(input.Res, input.Rule, input.Rule.Name, strings.Join(repeats, ","))
		}
		return nil
	default:
		return nil
	}
}

func notRecommendNotWildcardLike(input *RuleHandlerInput) error {
	if where := getWhereExpr(input.Node); where != nil {
		trigger := false
		util.ScanWhereStmt(func(expr ast.ExprNode) (skip bool) {
			switch x := expr.(type) {
			case *ast.PatternLikeExpr:
				switch pattern := x.Pattern.(type) {
				case *parserdriver.ValueExpr:
					datum := pattern.Datum.GetString()
					if !strings.HasPrefix(datum, "%") && !strings.HasSuffix(datum, "%") {
						trigger = true
						return true
					}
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

func hintInNullOnlyFalse(input *RuleHandlerInput) error {
	if where := getWhereExpr(input.Node); where != nil {
		trigger := false
		util.ScanWhereStmt(func(expr ast.ExprNode) (skip bool) {
			switch x := expr.(type) {
			case *ast.PatternInExpr:
				for _, exprNode := range x.List {
					switch pattern := exprNode.(type) {
					case *parserdriver.ValueExpr:
						if pattern.Datum.Kind() == tidbTypes.KindNull {
							trigger = true
							return true
						}
					}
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

func notRecommendIn(input *RuleHandlerInput) error {
	if where := getWhereExpr(input.Node); where != nil {
		trigger := false
		util.ScanWhereStmt(func(expr ast.ExprNode) (skip bool) {
			switch expr.(type) {
			case *ast.PatternInExpr:
				trigger = true
				return true
			}
			return false
		}, where)
		if trigger {
			addResult(input.Res, input.Rule, input.Rule.Name)
		}
	}
	return nil
}

func checkSpacesAroundTheString(input *RuleHandlerInput) error {
	visitor := &checkSpacesAroundTheStringVisitor{}
	input.Node.Accept(visitor)
	if visitor.HasPrefixOrSuffixSpace {
		addResult(input.Res, input.Rule, input.Rule.Name)
	}
	return nil
}

func notRecommendOrderByRand(input *RuleHandlerInput) error {
	switch stmt := input.Node.(type) {
	case *ast.SelectStmt:
		orderBy := stmt.OrderBy
		if orderBy != nil {
			if expr, ok := orderBy.Items[0].Expr.(*ast.FuncCallExpr); ok && expr.FnName.L == "rand" {
				addResult(input.Res, input.Rule, input.Rule.Name)
			}
		}
		return nil
	default:
		return nil
	}
}

func notRecommendGroupByConstant(input *RuleHandlerInput) error {
	switch stmt := input.Node.(type) {
	case *ast.SelectStmt:
		groupBy := stmt.GroupBy
		if groupBy != nil {
			if _, ok := groupBy.Items[0].Expr.(*ast.PositionExpr); ok {
				addResult(input.Res, input.Rule, input.Rule.Name)
			}
		}
		return nil
	default:
		return nil
	}
}

func checkSortDirection(input *RuleHandlerInput) error {
	switch stmt := input.Node.(type) {
	case *ast.SelectStmt:
		orderBy := stmt.OrderBy
		if orderBy != nil {
			isDesc := false
			for i, item := range orderBy.Items {
				if i == 0 {
					isDesc = item.Desc
				}
				if item.Desc != isDesc {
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

func hintGroupByRequiresConditions(input *RuleHandlerInput) error {
	switch stmt := input.Node.(type) {
	case *ast.SelectStmt:
		if stmt.GroupBy != nil && stmt.OrderBy == nil {
			addResult(input.Res, input.Rule, input.Rule.Name)
		}
		return nil
	default:
		return nil
	}
}

func notRecommendGroupByExpression(input *RuleHandlerInput) error {
	switch stmt := input.Node.(type) {
	case *ast.SelectStmt:
		orderBy := stmt.OrderBy
		if orderBy != nil {
			for _, item := range orderBy.Items {
				if _, ok := item.Expr.(*ast.BinaryOperationExpr); ok {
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

func checkSQLLength(input *RuleHandlerInput) error {
	if len(input.Node.Text()) > input.Rule.Params.GetParam(DefaultSingleParamKeyName).Int() {
		addResult(input.Res, input.Rule, input.Rule.Name)
	}
	return nil
}

func notRecommendHaving(input *RuleHandlerInput) error {
	switch stmt := input.Node.(type) {
	case *ast.SelectStmt:
		if stmt.Having != nil {
			addResult(input.Res, input.Rule, input.Rule.Name)
		}
		return nil
	default:
		return nil
	}
}

/*
应避免在 WHERE子句中使用函数或其他运算符

	触发条件：
	1 在WHERE子句中使用了函数，并且函数作用在至少一列上
	2 在WHERE二元操作符中使用运算符，包括：位运算符和算数运算符
	3 如果WHERE子句中使用了像sysdate()、now()这样的函数，不作用在任何列上，则不触发规则
*/
func notRecommendFuncInWhere(input *RuleHandlerInput) error {
	if where := getWhereExpr(input.Node); where != nil {
		trigger := false
		util.ScanWhereStmt(func(expr ast.ExprNode) (skip bool) {
			switch stmt := expr.(type) {
			case *ast.FuncCallExpr:
				visitor := util.ColumnNameVisitor{}
				stmt.Accept(&visitor)
				if len(visitor.ColumnNameList) > 0 {
					trigger = true
					return true
				}
			case *ast.BinaryOperationExpr:
				ops := []opcode.Op{
					opcode.LeftShift, opcode.RightShift, opcode.And, opcode.Or, opcode.BitNeg, opcode.Xor, // 位运算符
					opcode.Plus, opcode.Minus, opcode.Mul, opcode.Div, opcode.Mod, // 算术运算符
				}
				if containsOp(ops, stmt.Op) {
					trigger = true
					return true
				}
				return false
			}
			return false
		}, where)
		if trigger {
			addResult(input.Res, input.Rule, input.Rule.Name)
		}
	}
	return nil
}

func hintLimitMustBeCombinedWithOrderBy(input *RuleHandlerInput) error {
	switch stmt := input.Node.(type) {
	case *ast.SelectStmt:
		if stmt.Limit != nil && stmt.OrderBy == nil {
			addResult(input.Res, input.Rule, input.Rule.Name)
		}
		return nil
	default:
		return nil
	}
}

func checkSQLInjectionFunc(input *RuleHandlerInput) error {
	funcs := []string{"sleep", "benchmark", "get_lock", "release_lock"}
	switch stmt := input.Node.(type) {
	case *ast.SelectStmt:
		for _, f := range stmt.Fields.Fields {
			if fu, ok := f.Expr.(*ast.FuncCallExpr); ok && inSlice(funcs, fu.FnName.L) {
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
				if inSlice(funcs, pattern.FnName.L) {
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

func notRecommendSubquery(input *RuleHandlerInput) error {
	if where := getWhereExpr(input.Node); where != nil {
		trigger := false
		util.ScanWhereStmt(func(expr ast.ExprNode) (skip bool) {
			switch expr.(type) {
			case *ast.SubqueryExpr:
				trigger = true
				return true
			}
			return false
		}, where)
		if trigger {
			addResult(input.Res, input.Rule, input.Rule.Name)
		}
	}
	return nil
}

func checkNotEqualSymbol(input *RuleHandlerInput) error {
	if strings.Contains(input.Node.Text(), "!=") {
		addResult(input.Res, input.Rule, input.Rule.Name)
	}
	return nil
}

func checkSubqueryLimit(input *RuleHandlerInput) error {
	if where := getWhereExpr(input.Node); where != nil {
		trigger := false
		util.ScanWhereStmt(func(expr ast.ExprNode) (skip bool) {
			switch pattern := expr.(type) {
			case *ast.SubqueryExpr:
				if stmt, ok := pattern.Query.(*ast.SelectStmt); ok && stmt.Limit != nil && pattern.Query != nil {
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

func checkLimitOffsetNum(input *RuleHandlerInput) error {
	maxOffset := input.Rule.Params.GetParam(DefaultSingleParamKeyName).Int()
	switch stmt := input.Node.(type) {
	case *ast.SelectStmt:
		if stmt.Limit != nil && stmt.Limit.Offset != nil {
			offsetVal, ok := stmt.Limit.Offset.(*parserdriver.ValueExpr)
			if !ok {
				return nil
			}
			offset := offsetVal.Datum.GetInt64()
			if offset > int64(maxOffset) {
				addResult(input.Res, input.Rule, DMLCheckLimitOffsetNum, offset, maxOffset)
			}
		}
	default:
		return nil
	}
	return nil
}

func avoidWhereEqualNull(input *RuleHandlerInput) error {
	dmlNode, ok := input.Node.(ast.DMLNode)
	if !ok {
		return nil
	}

	whereVisitor := &util.WhereVisitor{}
	dmlNode.Accept(whereVisitor)
	for _, whereExpr := range whereVisitor.WhereList {
		util.ScanWhereStmt(func(expr ast.ExprNode) bool {
			switch stmt := expr.(type) {
			case *ast.BinaryOperationExpr:
				for _, binExpr := range []ast.ExprNode{stmt.L, stmt.R} {
					value, ok := binExpr.(*parserdriver.ValueExpr)
					if ok {
						if value.Type.Tp == mysql.TypeNull {
							switch stmt.Op {
							case opcode.GE, opcode.LE, opcode.EQ, opcode.NE, opcode.LT, opcode.GT:
								addResult(input.Res, input.Rule, input.Rule.Name)
								return true
							}
						}
					}
				}
			}
			return false
		}, whereExpr)
	}
	return nil
}

const (
	DMLWhereConditionInvalid = "dml_where_condition_invalid"
)

func checkDMLWhereConditionInvalid(input *RuleHandlerInput) error {

	// 检索出所有的select语句中的 where
	switch stmt := input.Node.(type) {
	case *ast.SelectStmt, *ast.UnionStmt, *ast.InsertStmt, *ast.DeleteStmt, *ast.UpdateStmt:
		selectList := astutil.GetSelectStmt(stmt)
		for _, sel := range selectList {
			if sel.From != nil {
				aliasInfo := astutil.GetTableAliasInfoFromJoin(sel.From.TableRefs)
				if sel.Where != nil {
					isConst := astutil.IsExprConstTrue(input.Ctx, sel.Where, aliasInfo)
					if isConst {
						AddResult(input.Res, input.Rule, DMLWhereConditionInvalid)
						return nil
					}
				} else {
					AddResult(input.Res, input.Rule, DMLWhereConditionInvalid)
					return nil
				}
			}
		}
	}

	// 单独处理 delete、update的 where
	switch stmt2 := input.Node.(type) {
	case *ast.DeleteStmt:
		if stmt2.Where == nil {
			AddResult(input.Res, input.Rule, DMLWhereConditionInvalid)
			return nil
		} else {
			aliasInfos := astutil.GetTableAliasInfoFromJoin(stmt2.TableRefs.TableRefs)
			isConst := astutil.IsExprConstTrue(input.Ctx, stmt2.Where, aliasInfos)
			if isConst {
				AddResult(input.Res, input.Rule, DMLWhereConditionInvalid)
				return nil
			}
		}
	case *ast.UpdateStmt:
		if stmt2.Where == nil {
			AddResult(input.Res, input.Rule, DMLWhereConditionInvalid)
			return nil
		} else {
			aliasInfos := astutil.GetTableAliasInfoFromJoin(stmt2.TableRefs.TableRefs)
			isConst := astutil.IsExprConstTrue(input.Ctx, stmt2.Where, aliasInfos)
			if isConst {
				AddResult(input.Res, input.Rule, DMLWhereConditionInvalid)
				return nil
			}
		}
	}
	return nil
}

const (
	DMLBindVariableCountLimit = "dml_bind_variable_count_limit"
)

func checkDMLBindVariableCountLimit(input *RuleHandlerInput) error {
	placeholdersCount := 0
	placeholdersLimit := input.Rule.Params.GetParam(DefaultSingleParamKeyName).Int()

	var calculateSelectStmt func(node ast.Node) int
	calculateSelectStmt = func(node ast.Node) int {
		count := 0
		switch stmt := node.(type) {
		case *ast.SelectStmt:
			if whereStmt, ok := stmt.Where.(*ast.PatternInExpr); ok && stmt.Where != nil {
				for i := range whereStmt.List {
					item := whereStmt.List[i]
					if _, ok := item.(*parserdriver.ParamMarkerExpr); ok {
						count++
					}
				}
			}

			if stmt.Fields != nil {
				for i := range stmt.Fields.Fields {
					item := stmt.Fields.Fields[i]
					if _, ok := item.Expr.(*parserdriver.ParamMarkerExpr); ok && item.Expr != nil {
						count++
					}
				}
			}

			if stmt.GroupBy != nil {
				for i := range stmt.GroupBy.Items {
					item := stmt.GroupBy.Items[i]
					if _, ok := item.Expr.(*parserdriver.ParamMarkerExpr); ok && item.Expr != nil {
						count++
					}
				}
			}

			if stmt.Having != nil && stmt.Having.Expr != nil {
				item := stmt.Having.Expr
				if _, ok := item.(*parserdriver.ParamMarkerExpr); ok {
					count++
				}
			}

			if stmt.OrderBy != nil {
				for i := range stmt.OrderBy.Items {
					item := stmt.OrderBy.Items[i]
					if _, ok := item.Expr.(*parserdriver.ParamMarkerExpr); ok && item.Expr != nil {
						count++
					}
				}
			}
			if stmt.Limit != nil {
				if _, ok := stmt.Limit.Count.(*parserdriver.ParamMarkerExpr); ok && stmt.Limit.Count != nil {
					count++
				}
				if _, ok := stmt.Limit.Offset.(*parserdriver.ParamMarkerExpr); ok && stmt.Limit.Offset != nil {
					count++
				}
			}

		case *ast.UnionStmt:
			if stmt.OrderBy != nil {
				for i := range stmt.OrderBy.Items {
					item := stmt.OrderBy.Items[i]
					if _, ok := item.Expr.(*parserdriver.ParamMarkerExpr); ok && item.Expr != nil {
						count++
					}
				}
			}
			for _, sel := range stmt.SelectList.Selects {
				count += calculateSelectStmt(sel)
			}
		}
		return count
	}

	switch stmt := input.Node.(type) {
	case *ast.SelectStmt, *ast.UnionStmt:
		placeholdersCount = calculateSelectStmt(stmt)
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
		if stmt.Select != nil {
			placeholdersCount += calculateSelectStmt(stmt.Select)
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

	case *ast.DeleteStmt:
		if whereStmt, ok := stmt.Where.(*ast.PatternInExpr); ok && stmt.Where != nil {
			for i := range whereStmt.List {
				item := whereStmt.List[i]
				if _, ok := item.(*parserdriver.ParamMarkerExpr); ok {
					placeholdersCount++
				}
			}
		}
	}

	if placeholdersCount > placeholdersLimit {
		AddResult(input.Res, input.Rule, DMLBindVariableCountLimit)
	}

	return nil
}

const (
	DMLAvoidFunctionOnWhereField = "dml_avoid_function_on_where_field"
)

func checkDMLAvoidFunctionOnWhereField(input *RuleHandlerInput) error {

	checkWhere := func(stmt ast.Node, whereClause ast.ExprNode) bool {
		if whereClause == nil {
			return false
		}

		// Check for function calls in the WHERE clause.
		funcExpr := astutil.GetFuncExpr(whereClause)
		// If there are no function expressions, then there's no issue.
		if len(funcExpr) == 0 {
			return false
		}

		// Retrieve the names of all tables involved in the statement.
		tables := astutil.GetTableNames(stmt)
		// Fetch the expressions for all indexes associated with these tables.
		indexExprs, err := astutil.GetIndexExpressionsForTables(input.Ctx, tables)
		if err != nil {
			// Log an error if fetching index expressions fails.
			logging.Errorf("get table index failed, sql: %v, error: %v", input.Node.Text(), err)
			return false
		}

		violate := false
		// Check if each function expression has a corresponding index.
		for _, e := range funcExpr {
			if !astutil.IsStrInSlice(e, indexExprs) {
				// Return true if any expression is not indexed, indicating a potential issue.
				violate = true
				break
			}
		}
		return violate
	}

	// 所有select语句
	selectList := astutil.GetSelectStmt(input.Node)
	for _, sel := range selectList {
		if checkWhere(sel, sel.Where) {
			AddResult(input.Res, input.Rule, DMLAvoidFunctionOnWhereField)
			return nil
		}
	}
	switch stmt := input.Node.(type) {
	case *ast.UpdateStmt:
		if checkWhere(stmt, stmt.Where) {
			AddResult(input.Res, input.Rule, DMLAvoidFunctionOnWhereField)
			return nil
		}
	case *ast.DeleteStmt:
		if checkWhere(stmt, stmt.Where) {
			AddResult(input.Res, input.Rule, DMLAvoidFunctionOnWhereField)
			return nil
		}
	}

	return nil
}

const (
	DMLAvoidLargePaginationOffset = "dml_avoid_large_pagination_offset"
)

func checkDMLAvoidLargePaginationOffset(input *RuleHandlerInput) error {
	// 获取规则参数 max_offset_size
	param := input.Rule.Params.GetParam(DefaultSingleParamKeyName)
	if param == nil {
		return fmt.Errorf("param %s not found", DefaultSingleParamKeyName)
	}

	// 将 max_offset_size 转换为整数
	maxOffsetSize, err := strconv.Atoi(param.Value)
	if err != nil {
		return fmt.Errorf("parameter 'max_offset_size' must be an integer, got '%s'", param.Value)
	}

	// 根据输入节点的类型进行不同的处理
	switch stmt := input.Node.(type) {
	case *ast.SelectStmt:
		// 处理 SELECT 语句
		for _, selectStmt := range astutil.GetSelectStmt(stmt) {
			offset := astutil.GetLimitOffsetValue(selectStmt)
			if offset > int64(maxOffsetSize) {
				AddResult(input.Res, input.Rule, DMLAvoidLargePaginationOffset, maxOffsetSize)
				return nil
			}
		}

	case *ast.InsertStmt:
		// 处理 INSERT ... SELECT 语句
		for _, selectStmt := range astutil.GetSelectStmt(stmt) {
			offset := astutil.GetLimitOffsetValue(selectStmt)
			if offset > int64(maxOffsetSize) {
				AddResult(input.Res, input.Rule, DMLAvoidLargePaginationOffset, maxOffsetSize)
				return nil
			}
		}

	case *ast.UnionStmt:
		// 处理 UNION 和 UNION ALL 语句
		for _, selectStmt := range astutil.GetSelectStmt(stmt) {
			offset := astutil.GetLimitOffsetValue(selectStmt)
			if offset > int64(maxOffsetSize) {
				AddResult(input.Res, input.Rule, DMLAvoidLargePaginationOffset, maxOffsetSize)
				return nil
			}
		}
		offset := astutil.GetLimitOffsetValueByUnionStmt(stmt)
		if offset > int64(maxOffsetSize) {
			AddResult(input.Res, input.Rule, DMLAvoidLargePaginationOffset, maxOffsetSize)
			return nil
		}
	}
	return nil
}

const (
	DMLAvoidSelectStar = "dml_avoid_select_star"
)

func checkDMLAvoidSelectStar(input *RuleHandlerInput) error {
	// 获取所有 SELECT 子句，包括嵌套的子查询
	selectStmts := astutil.GetSelectStmt(input.Node)

	// 检查是否成功获取 SELECT 子句
	if len(selectStmts) == 0 {
		return nil // 如果没有 SELECT 子句，则不违反规则
	}

	// 遍历每个 SELECT 子句
	for _, selectStmt := range selectStmts {
		// 检查 SELECT 子句是否为空
		if selectStmt.Fields == nil || len(selectStmt.Fields.Fields) == 0 {
			continue // 如果 SELECT 子句为空，则继续下一个
		}

		// 遍历 SELECT 列表中的每一项，包含 '*'，则违反规则
		for _, field := range selectStmt.Fields.Fields {
			if field.WildCard != nil {
				AddResult(input.Res, input.Rule, DMLAvoidSelectStar)
			}

		}
	}
	return nil
}

const (
	DMLAliasNotSameAsTableOrColumn = "dml_alias_not_same_as_table_or_column"
)

func checkDMLAliasNotSameAsTableOrColumn(input *RuleHandlerInput) error {
	var originNameList []string // 记录表名和列名
	var asNamelist []string     // 记录别名

	switch stmt := input.Node.(type) {
	case *ast.SelectStmt, *ast.UnionStmt, *ast.InsertStmt, *ast.DeleteStmt, *ast.UpdateStmt:
		// 对于 SELECT 和 UNION 语句，获取所有的 SELECT 子句
		for _, selectStmt := range astutil.GetSelectStmt(stmt) {
			if selectStmt.From != nil && selectStmt.From.TableRefs != nil {
				tableSources := astutil.GetTableSourcesFromJoin(selectStmt.From.TableRefs)
				for _, tableSource := range tableSources {
					if tableName, ok := tableSource.Source.(*ast.TableName); ok {
						originNameList = append(originNameList, tableName.Name.L)
						if tableSource.AsName.L != "" {
							asNamelist = append(asNamelist, tableSource.AsName.L)
						}
					}
				}
			}

			// 获取列别名和表别名
			if selectStmt.Fields != nil {
				for _, field := range selectStmt.Fields.Fields {
					if selectColumn, ok := field.Expr.(*ast.ColumnNameExpr); ok && selectColumn.Name.Name.L != "" {
						originNameList = append(originNameList, selectColumn.Name.Name.L)
						if field.AsName.L != "" {
							asNamelist = append(asNamelist, field.AsName.L)
						}
					}
				}
			}
		}
		// 对于"WITH..."语句
		// TODO 待实现
	}

	// 1、别名之间是否有重复的
	if astutil.HasDuplicateInStrings(asNamelist) {
		AddResult(input.Res, input.Rule, DMLAliasNotSameAsTableOrColumn)
		return nil

	}
	// 2、别名与 表/列名是否有重复的
	if astutil.HasDuplicateIn2Strings(originNameList, asNamelist) {
		AddResult(input.Res, input.Rule, DMLAliasNotSameAsTableOrColumn)
		return nil
	}
	return nil
}

const (
	DMLProhibitSubstringOrSuffixSearch = "dml_prohibit_substring_or_suffix_search"
)

func checkDMLProhibitSubstringOrSuffixSearch(input *RuleHandlerInput) error {
	whereList := astutil.GetWhereExprFromDMLStmt(input.Node)
	negative := false
	astutil.ScanWhereStmt(func(expr ast.ExprNode) (skip bool) {
		switch x := expr.(type) {
		case *ast.PatternLikeExpr:
			switch pattern := x.Pattern.(type) {
			case *parserdriver.ValueExpr:
				datum := pattern.Datum.GetString()
				if strings.HasPrefix(datum, "%") ||
					strings.HasPrefix(datum, "_") {
					negative = true
					return true
				}
			}
		}
		return false
	}, whereList...)

	// 对于"WITH..."语句
	// TODO 待实现

	if negative {
		AddResult(input.Res, input.Rule, DMLProhibitSubstringOrSuffixSearch)
	}
	return nil
}

const (
	DMLInParameterCountLimit = "dml_in_parameter_count_limit"
)

func checkDMLInParameterCountLimit(input *RuleHandlerInput) error {
	inListThresholdParam := input.Rule.Params.GetParam(DefaultSingleParamKeyName)
	if inListThresholdParam == nil {
		return fmt.Errorf("param not found")
	}
	inListThreshold, err := strconv.Atoi(inListThresholdParam.Value)
	if err != nil {
		return fmt.Errorf("param should be an integer, got: %v", inListThresholdParam.Value)
	}

	// 内部匿名的辅助函数
	calculateScanRows := func(plans []*metadata.ExplainRecord) int64 {
		totalRows := int64(0)
		for _, record := range plans {
			totalRows += record.Rows
		}
		return totalRows
	}

	if _, ok := input.Node.(ast.DMLNode); !ok {
		return nil
	}
	whereList := astutil.GetWhereExprFromDMLStmt(input.Node)
	for _, where := range whereList {
		isViolate := false
		astutil.ScanWhereStmt(func(expr ast.ExprNode) (skip bool) {
			switch e := expr.(type) {
			case *ast.PatternInExpr:
				if len(e.List) > inListThreshold {
					isViolate = true
					return true
				}
				if e.Sel != nil {
					if subExpr, ok := e.Sel.(*ast.SubqueryExpr); ok {
						executionPlan, err := astutil.GetExecutionPlan(input.Ctx, subExpr.Query.Text()) // SelectStmt、UnionStmt
						if err != nil {
							logging.Errorf("Failed to get execution plan for subquery: %v", err)
							return false
						}
						scanRows := calculateScanRows(executionPlan.Plan)
						if scanRows > int64(inListThreshold) {
							isViolate = true
							return true
						}
					}
				}
			}
			return true
		}, where)

		if isViolate {
			AddResult(input.Res, input.Rule, DMLInParameterCountLimit)
			return nil
		}
	}

	return nil
}

const (
	DMLPreferUnionAll = "dml_prefer_union_all"
)

func checkDMLPreferUnionAll(input *RuleHandlerInput) error {
	// 内部匿名的辅助函数

	hasUnionWithoutAll := func(uStmt *ast.UnionStmt) bool {
		for _, ss := range uStmt.SelectList.Selects {
			if ss.IsAfterUnionDistinct {
				return true
			}
		}
		return false
	}

	switch stmt := input.Node.(type) {
	case *ast.UnionStmt:
		if hasUnionWithoutAll(stmt) {
			AddResult(input.Res, input.Rule, DMLPreferUnionAll)
			return nil
		}
	case *ast.InsertStmt:
		if uStmt, ok := stmt.Select.(*ast.UnionStmt); ok {
			if hasUnionWithoutAll(uStmt) {
				AddResult(input.Res, input.Rule, DMLPreferUnionAll)
				return nil
			}
		}
	}

	switch stmt := input.Node.(type) {
	case *ast.SelectStmt, *ast.UpdateStmt, *ast.DeleteStmt, *ast.InsertStmt, *ast.UnionStmt:
		// 获取所有相关的 SELECT 语句
		subs := astutil.GetSubquery(stmt)
		for _, sub := range subs {
			// 检查 SELECT 语句中是否存在 UNION 而没有 UNION ALL
			if uStmt, ok := sub.Query.(*ast.UnionStmt); ok {
				if hasUnionWithoutAll(uStmt) {
					AddResult(input.Res, input.Rule, DMLPreferUnionAll)
					return nil
				}
			}
		}
	}
	return nil
}

const (
	DMLUseAngleOperatorInsteadOfExclamation = "dml_use_angle_operator_instead_of_exclamation"
)

func checkDMLUseAngleOperatorInsteadOfExclamation(input *RuleHandlerInput) error {
	switch input.Node.(type) {
	case *ast.SelectStmt, *ast.UpdateStmt, *ast.DeleteStmt, *ast.InsertStmt:
		// 获取 DML 语句中的 WHERE 条件
		whereList := astutil.GetWhereExprFromDMLStmt(input.Node)

		// 遍历 WHERE 条件中的每个表达式
		astutil.ScanWhereStmt(func(expr ast.ExprNode) (skip bool) {
			switch x := expr.(type) {
			case *ast.BinaryOperationExpr:
				// 检查'!="'不等于操作符
				if x.Op == opcode.NE {
					if strings.Contains(input.Node.Text(), "!=") {
						AddResult(input.Res, input.Rule, DMLUseAngleOperatorInsteadOfExclamation)
						return true
					}
				}
			}
			return false
		}, whereList...)
	}
	return nil
}

const (
	DMLAvoidSelectForUpdate = "dml_avoid_select_for_update"
)

func checkDMLAvoidSelectForUpdate(input *RuleHandlerInput) error {
	switch stmt := input.Node.(type) {
	case *ast.SelectStmt, *ast.UnionStmt, *ast.InsertStmt:
		for _, selectStmt := range astutil.GetSelectStmt(stmt) {
			// "select..."
			if selectStmt.LockTp == ast.SelectLockForUpdate {
				//"select..." with "FOR UPDATE"
				AddResult(input.Res, input.Rule, DMLAvoidSelectForUpdate)
				return nil
			}
		}

	}
	return nil
}

const (
	DMLBreakLongSql = "dml_break_long_sql"
)

func checkDMLBreakLongSql(input *RuleHandlerInput) error {
	param := input.Rule.Params.GetParam(DefaultSingleParamKeyName)
	if param == nil {
		return fmt.Errorf("param %s not found", DefaultSingleParamKeyName)
	}
	threshold, err := strconv.Atoi(param.Value)
	if err != nil {
		return fmt.Errorf("param should be an integer, got: %v", param.Value)
	}

	if stmt, ok := input.Node.(ast.DMLNode); ok {
		if len(stmt.Text()) > threshold {
			AddResult(input.Res, input.Rule, DMLBreakLongSql)
		}
	}
	return nil
}

const (
	DMLSubqueryNestingDepthLimit = "dml_subquery_nesting_depth_limit"
)

func checkDMLSubqueryNestingDepthLimit(input *RuleHandlerInput) error {
	// 获取子查询嵌套阈值参数
	param := input.Rule.Params.GetParam(DefaultSingleParamKeyName)
	if param == nil {
		return fmt.Errorf("param %s not found", DefaultSingleParamKeyName)
	}
	threshold, err := strconv.Atoi(param.Value)
	if err != nil {
		return fmt.Errorf("param should be an integer, got: %v", param.Value)
	}

	// 定义一个递归函数，用于计算子查询的最大嵌套层数
	var getMaxSubqueryDepth func(node ast.Node) int
	getMaxSubqueryDepth = func(node ast.Node) int {
		maxDepth := 0
		// 获取当前节点中的所有子查询
		subqueries := astutil.GetSubquery(node)
		for _, subquery := range subqueries {
			// 对每个子查询，递归计算其嵌套层数
			depth := 1 + getMaxSubqueryDepth(subquery.Query)
			if depth > maxDepth {
				maxDepth = depth
			}
		}
		return maxDepth
	}

	// 定义一个函数，用于检查给定节点的子查询嵌套层数是否超过阈值
	checkAndReport := func(node ast.Node) {
		depth := getMaxSubqueryDepth(node)
		if depth > threshold {
			// 记录规则违规
			AddResult(input.Res, input.Rule, DMLSubqueryNestingDepthLimit)
		}
	}

	// 根据输入节点的类型，执行相应的检查
	switch stmt := input.Node.(type) {
	case *ast.SelectStmt, *ast.UpdateStmt, *ast.DeleteStmt, *ast.InsertStmt:
		// 对于SELECT、INSERT、UPDATE、DELETE语句，检查其子查询嵌套层数
		checkAndReport(stmt)

	case *ast.UnionStmt:
		// 对于UNION语句，分别检查每个SELECT子句的子查询嵌套层数
		for _, selectStmt := range stmt.SelectList.Selects {
			checkAndReport(selectStmt)
		}

	// Removed the case for *ast.WithStmt to fix the compilation error
	// TODO 针对WITH语句（CTE），解析器暂时不支持
	default:
		// 其他类型的语句不处理
	}

	return nil
}

const (
	DMLProhibitLimitInSubquery = "dml_prohibit_limit_in_subquery"
)

func checkDMLProhibitLimitInSubquery(input *RuleHandlerInput) error {
	// 定义一个递归函数，用于检查SELECT节点中是否包含LIMIT子句
	var checkSelectForLimit func(stmt *ast.SelectStmt) bool
	checkSelectForLimit = func(stmt *ast.SelectStmt) bool {
		// 如果当前SELECT语句包含LIMIT子句，则违反规则
		if stmt.Limit != nil {
			return true
		}

		// 检查当前SELECT语句中的所有子查询
		subqueries := astutil.GetSubquery(stmt)
		for _, subquery := range subqueries {
			// 获取子查询中的SELECT语句
			selectStmts := astutil.GetSelectStmt(subquery.Query)
			for _, subSelect := range selectStmts {
				// 递归检查子查询中的SELECT语句
				if checkSelectForLimit(subSelect) {
					return true
				}
			}
		}

		return false
	}

	// 定义一个函数，用于遍历并检查不同类型的SQL语句
	traverseAndCheck := func(node ast.Node) bool {
		switch stmt := node.(type) {
		case *ast.UpdateStmt, *ast.DeleteStmt, *ast.SelectStmt, *ast.InsertStmt:
			// 获取当前语句中的所有SELECT语句
			selectStmts := astutil.GetSelectStmt(stmt)
			for _, selectStmt := range selectStmts {
				// 如果当前SELECT语句或其子查询中包含LIMIT子句，则违反规则
				if checkSelectForLimit(selectStmt) {
					return true
				}
			}
		case *ast.UnionStmt:
			// 递归检查UNION中的每个SELECT部分
			for _, selectStmt := range stmt.SelectList.Selects {
				if checkSelectForLimit(selectStmt) {
					return true
				}
			}
		}
		return false
	}

	// 执行遍历和检查
	if traverseAndCheck(input.Node) {
		// 如果发现违反规则的情况，记录结果
		AddResult(input.Res, input.Rule, DMLProhibitLimitInSubquery)
		return nil
	}

	// 如果没有发现任何违规，返回nil
	return nil
}

const (
	DMLAvoidExpressionOnCondition = "dml_avoid_expression_on_condition"
)

func checkDMLAvoidExpressionOnCondition(input *RuleHandlerInput) error {

	// Define an inner function to check if expressions in the WHERE clause have corresponding indexes.
	checkExprAndIndex := func(stmt ast.Node, whereClause ast.ExprNode, input *RuleHandlerInput) bool {
		// Return false immediately if there's no WHERE clause to check.
		if whereClause == nil {
			return false
		}
		// Check for mathematical operations in the WHERE clause. If any are found, return true to indicate a potential issue.
		mathExpr := astutil.GetMathOpExpr(whereClause)
		if len(mathExpr) > 0 {
			return true
		}

		// Check for function calls in the WHERE clause.
		funcExpr := astutil.GetFuncExpr(whereClause)
		// If there are no function expressions, then there's no issue.
		if len(funcExpr) == 0 {
			return false
		}

		// Retrieve the names of all tables involved in the statement.
		tables := astutil.GetTableNames(stmt)
		// Fetch the expressions for all indexes associated with these tables.
		indexExprs, err := astutil.GetIndexExpressionsForTables(input.Ctx, tables)
		if err != nil {
			// Log an error if fetching index expressions fails.
			logging.Errorf("get table index failed, sql: %v, error: %v", input.Node.Text(), err)
			return false
		}

		// Check if each function expression has a corresponding index.
		for _, e := range funcExpr {
			if !astutil.IsStrInSlice(e, indexExprs) {
				// Return true if any expression is not indexed, indicating a potential issue.
				return true
			}
		}
		return false
	}

	// Handle different types of SQL statements.
	switch stmt := input.Node.(type) {
	case *ast.SelectStmt, *ast.UnionStmt:
		// Iterate through all SELECT statements (including those within UNION statements).
		for _, selectStmt := range astutil.GetSelectStmt(stmt) {
			// Apply the check to each SELECT statement's WHERE clause.
			if checkExprAndIndex(stmt, selectStmt.Where, input) {
				// Add a rule violation result if an issue is found.
				AddResult(input.Res, input.Rule, DMLAvoidExpressionOnCondition)
			}
		}

	case *ast.UpdateStmt:
		// For UPDATE statements, apply the check directly to the WHERE clause.
		if checkExprAndIndex(stmt, stmt.Where, input) {
			// Add a rule violation result if an issue is found.
			AddResult(input.Res, input.Rule, DMLAvoidExpressionOnCondition)
		}
	case *ast.DeleteStmt:
		// For DELETE statements, apply the check directly to the WHERE clause.
		if checkExprAndIndex(stmt, stmt.Where, input) {
			// Add a rule violation result if an issue is found.
			AddResult(input.Res, input.Rule, DMLAvoidExpressionOnCondition)
		}
	default:
		// No action needed for other types of statements.
		return nil
	}
	return nil
}

func checkDMLWhereTypeMismatch(input *RuleHandlerInput) error {
	// 当前解析器的弊端：对于值类型，没法准确判断其类型，例如100会被判断成TypeLong实际上应该是INT
	// 因此这里需要手动判断类型是否兼容
	var defaultTable string
	var alias []*astutil.TableAliasInfo
	getTableName := func(col *ast.ColumnNameExpr) string {
		if col.Name.Table.L != "" {
			for _, a := range alias {
				if a.TableAliasName == col.Name.Table.String() {
					return a.TableName
				}
			}
			return col.Name.Table.O
		}
		return defaultTable
	}

	// 内部辅助函数：获取表达式的类型和UNSIGNED信息
	getExprTypeInfo := func(expr ast.ExprNode) (byte, bool, error) {
		switch node := expr.(type) {
		case *ast.ColumnNameExpr:
			// 获取列的表名
			tableName := getTableName(node)

			// 获取CREATE TABLE语句
			createTableStmt, err := astutil.GetCreateTableStmt(input.Ctx, &ast.TableName{Name: model.NewCIStr(tableName)})
			if err != nil {
				return 0, false, err
			}
			// 获取列定义
			for _, colDef := range createTableStmt.Cols {
				if strings.EqualFold(astutil.GetColumnName(colDef), node.Name.Name.O) {
					isUnsigned := mysql.HasUnsignedFlag(colDef.Tp.Flag)
					return colDef.Tp.Tp, isUnsigned, nil
				}
			}
			return 0, false, fmt.Errorf("列未找到: %s", node.Name.Name.O)
		case *ast.FuncCallExpr:
			names := astutil.GetFuncName(node)
			if len(names) == 1 {
				switch strings.ToUpper(names[0]) {
				case "CURRENT_DATE":
					return mysql.TypeDate, false, nil
				case "CURRENT_TIME", "NOW":
					return mysql.TypeDatetime, false, nil
				case "CURRENT_TIMESTAMP":
					return mysql.TypeTimestamp, false, nil
				case "CURDATE":
					return mysql.TypeDate, false, nil
				}
			}
			return 0, false, fmt.Errorf("不支持的函数: %s", strings.Join(names, "."))
		case *parserdriver.ValueExpr:
			// 直接使用解析器确定的精确类型，而不是通过 Datum.Kind() 手动映射
			return node.Type.Tp, false, nil
		default:
			return 0, false, fmt.Errorf("不支持的表达式类型: %T", expr)
		}
	}

	switch stmt := input.Node.(type) {
	case *ast.SelectStmt, *ast.UpdateStmt, *ast.DeleteStmt, *ast.InsertStmt, *ast.UnionStmt:
		// 获取DELETE、UPDATE语句的表
		alias = astutil.GetTableAliasInfoFromJoin(astutil.GetFirstJoinNodeFromStmt(stmt))

		for _, selectStmt := range astutil.GetSelectStmt(stmt) {
			// 获取默认表名
			if t := astutil.GetDefaultTable(selectStmt); t != nil {
				defaultTable = t.Name.O
			}

			// 获取表别名信息
			if selectStmt.From != nil && selectStmt.From.TableRefs != nil {
				// 获取FROM子句中的所有表及其别名
				alias = append(alias, astutil.GetTableAliasInfoFromJoin(selectStmt.From.TableRefs)...)
			}

			// 获取所有WHERE和ON条件表达式
			whereExprs := astutil.GetWhereExprFromDMLStmt(selectStmt)
			onExprs := []ast.ExprNode{}
			usingExprs := [][]*ast.ColumnName{}
			for _, join := range astutil.GetAllJoinsFromNode(selectStmt) {
				if join != nil && join.On != nil {
					onExprs = append(onExprs, join.On.Expr)
				}
				if join != nil && join.Using != nil {
					usingExprs = append(usingExprs, join.Using)
				}
			}

			// Combine WHERE and ON expressions
			allExprs := append(whereExprs, onExprs...)

			// 遍历所有条件表达式
			for _, expr := range allExprs {
				// 遍历表达式中的所有二元操作
				astutil.ScanWhereStmt(func(subExpr ast.ExprNode) (skip bool) {
					binExpr, ok := subExpr.(*ast.BinaryOperationExpr)
					if !ok {
						return false
					}

					// 仅处理等于操作符
					if binExpr.Op != opcode.EQ {
						return false
					}

					// 获取左侧和右侧的类型和UNSIGNED信息
					leftType, leftIsUnsigned, err := getExprTypeInfo(binExpr.L)
					if err != nil {
						// 记录错误但不阻止其他检查
						logging.Errorf("获取左侧表达式类型失败: %v", err)
						return false
					}

					rightType, rightIsUnsigned, err := getExprTypeInfo(binExpr.R)
					if err != nil {
						logging.Errorf("获取右侧表达式类型失败: %v", err)
						return false
					}

					// 比较类型是否兼容
					if !isTypeCompatible(leftType, rightType, binExpr.L, binExpr.R, leftIsUnsigned, rightIsUnsigned) {
						// 报告违规
						AddResult(input.Res, input.Rule, DMLWhereTypeMismatch)
					}
					return false
				}, expr)
			}
			for _, using := range usingExprs {
				for _, column := range using {
					colTyp := make(map[byte]struct{})
					for _, aliasInfo := range alias {
						tableName := &ast.TableName{Schema: model.NewCIStr(aliasInfo.SchemaName), Name: model.NewCIStr(aliasInfo.TableName)}
						createTableStmt, err := astutil.GetCreateTableStmt(input.Ctx, tableName)
						if err != nil {
							logging.Errorf("获取表 %s 的CREATE TABLE语句失败: %v", tableName.Name.L, err)
							continue
						}

						for _, colDef := range createTableStmt.Cols {
							if strings.EqualFold(astutil.GetColumnName(colDef), column.Name.L) {
								colTyp[colDef.Tp.Tp] = struct{}{}
							}
						}
					}

					if len(colTyp) > 1 {
						AddResult(input.Res, input.Rule, DMLWhereTypeMismatch)
					}
				}
			}
		}

	}

	switch stmt := input.Node.(type) {
	case *ast.UpdateStmt:
		// 获取默认表名
		if t := astutil.GetTableNames(stmt); len(t) != 0 {
			defaultTable = t[0].Name.O
		}

		// 获取表别名信息
		if stmt.TableRefs != nil && stmt.TableRefs.TableRefs != nil {
			// 获取FROM子句中的所有表及其别名
			alias = astutil.GetTableAliasInfoFromJoin(stmt.TableRefs.TableRefs)
		}

		// 获取所有WHERE和ON条件表达式
		whereExprs := astutil.GetWhereExprFromDMLStmt(stmt)
		onExprs := []ast.ExprNode{}
		joinExpr := astutil.GetFirstJoinNodeFromStmt(stmt)
		if joinExpr != nil && joinExpr.On != nil {
			onExprs = append(onExprs, joinExpr.On.Expr)
		}
		// Combine WHERE and ON expressions
		allExprs := append(whereExprs, onExprs...)

		// 遍历所有条件表达式
		for _, expr := range allExprs {
			// 遍历表达式中的所有二元操作
			astutil.ScanWhereStmt(func(subExpr ast.ExprNode) (skip bool) {
				binExpr, ok := subExpr.(*ast.BinaryOperationExpr)
				if !ok {
					return false
				}

				// 仅处理等于操作符
				if binExpr.Op != opcode.EQ {
					return false
				}

				// 获取左侧和右侧的类型和UNSIGNED信息
				leftType, leftIsUnsigned, err := getExprTypeInfo(binExpr.L)
				if err != nil {
					// 记录错误但不阻止其他检查
					logging.Errorf("获取左侧表达式类型失败: %v", err)
					return false
				}

				rightType, rightIsUnsigned, err := getExprTypeInfo(binExpr.R)
				if err != nil {
					logging.Errorf("获取右侧表达式类型失败: %v", err)
					return false
				}

				// 比较类型是否兼容
				if !isTypeCompatible(leftType, rightType, binExpr.L, binExpr.R, leftIsUnsigned, rightIsUnsigned) {
					// 报告违规
					AddResult(input.Res, input.Rule, DMLWhereTypeMismatch)
				}
				return false
			}, expr)
		}
	case *ast.DeleteStmt:
		// 获取默认表名
		if t := astutil.GetTableNames(stmt); len(t) != 0 {
			defaultTable = t[0].Name.O
		}

		// 获取表别名信息
		if stmt.TableRefs != nil && stmt.TableRefs.TableRefs != nil {
			// 获取FROM子句中的所有表及其别名
			alias = astutil.GetTableAliasInfoFromJoin(stmt.TableRefs.TableRefs)
		}

		// 获取所有WHERE和ON条件表达式
		whereExprs := astutil.GetWhereExprFromDMLStmt(stmt)
		onExprs := []ast.ExprNode{}
		joinExpr := astutil.GetFirstJoinNodeFromStmt(stmt)
		if joinExpr != nil && joinExpr.On != nil {
			onExprs = append(onExprs, joinExpr.On.Expr)
		}
		// Combine WHERE and ON expressions
		allExprs := append(whereExprs, onExprs...)
		// 遍历所有条件表达式
		for _, expr := range allExprs {
			// 遍历表达式中的所有二元操作
			astutil.ScanWhereStmt(func(subExpr ast.ExprNode) (skip bool) {
				binExpr, ok := subExpr.(*ast.BinaryOperationExpr)
				if !ok {
					return false
				}

				// 仅处理等于操作符
				if binExpr.Op != opcode.EQ {
					return false
				}

				// 获取左侧和右侧的类型和UNSIGNED信息
				leftType, leftIsUnsigned, err := getExprTypeInfo(binExpr.L)
				if err != nil {
					// 记录错误但不阻止其他检查
					logging.Errorf("获取左侧表达式类型失败: %v", err)
					return false
				}

				rightType, rightIsUnsigned, err := getExprTypeInfo(binExpr.R)
				if err != nil {
					logging.Errorf("获取右侧表达式类型失败: %v", err)
					return false
				}

				// 比较类型是否兼容
				if !isTypeCompatible(leftType, rightType, binExpr.L, binExpr.R, leftIsUnsigned, rightIsUnsigned) {
					// 报告违规
					AddResult(input.Res, input.Rule, DMLWhereTypeMismatch)
				}
				return false
			}, expr)
		}
	}

	return nil
}

const (
	DMLAvoidScalarSubquery = "dml_avoid_scalar_subquery"
)

func checkDMLAvoidScalarSubquery(input *RuleHandlerInput) error {
	checkExprScalarSubquery := func(expr ast.ExprNode) {
		for _, subquery := range astutil.GetSubquery(expr) {
			// the expr is a subquery
			// Check if the number of fields fetched by the subquery is only one
			for _, s := range astutil.GetSelectStmt(subquery.Query) {
				if len(s.Fields.Fields) == 1 {
					AddResult(input.Res, input.Rule, DMLAvoidScalarSubquery)
					return
				}
			}
		}
	}

	checkWhereScalarSubquery := func(where ast.ExprNode) {
		// check scalar subquery for the where condition
		astutil.ScanWhereStmt(func(expr ast.ExprNode) (skip bool) {
			if whereExpr, ok := expr.(*ast.BinaryOperationExpr); ok {
				// In subquery is not a scalar subquery
				if whereExpr.Op != opcode.In {
					checkExprScalarSubquery(expr)
				}
			}
			return false
		}, where)

	}

	switch stmt := input.Node.(type) {
	case *ast.SelectStmt, *ast.UnionStmt, *ast.InsertStmt, *ast.DeleteStmt, *ast.UpdateStmt:
		// "SELECT...", "UNION...", "INSERT...", "DELETE...", "UPDATE..."
		for _, selectStmt := range astutil.GetSelectStmt(stmt) {
			// "SELECT..."

			// check scalar subquery for the field fetched in the select
			if selectStmt.Fields != nil {

				for _, field := range selectStmt.Fields.Fields {
					checkExprScalarSubquery(field.Expr)
				}
			}

			// check scalar subquery for the where condition
			if selectStmt.Where != nil {
				checkWhereScalarSubquery(selectStmt.Where)
			}
		}
	}

	switch stmt := input.Node.(type) {
	case *ast.InsertStmt:
		// "INSERT..."

		// checks whether the scalar subquery is used in the values
		for _, list := range stmt.Lists {
			for _, expr := range list {
				checkExprScalarSubquery(expr)
			}
		}

		// checks whether the scalar subquery is used in the SET clause
		for _, assignment := range stmt.Setlist {
			checkExprScalarSubquery(assignment.Expr)
		}

	case *ast.DeleteStmt:
		// "DELETE..."

		// check scalar subquery for the where condition
		if stmt.Where != nil {
			checkWhereScalarSubquery(stmt.Where)
		}
	case *ast.UpdateStmt:
		// "UPDATE..."

		// checks whether the scalar subquery is used in the SET clause
		for _, assignment := range stmt.List {
			checkExprScalarSubquery(assignment.Expr)
		}

	}
	return nil

}

const (
	DMLGroupByRequiresOrderBy = "dml_group_by_requires_order_by"
)

func checkDMLGroupByRequiresOrderBy(input *RuleHandlerInput) error {
	switch stmt := input.Node.(type) {
	case *ast.SelectStmt, *ast.InsertStmt, *ast.UnionStmt, *ast.UpdateStmt, *ast.DeleteStmt:
		// "SELECT..." "INSERT..." "UNION..." "UPDATE..." "DELETE..."
		for _, selectStmt := range astutil.GetSelectStmt(stmt) {
			// Apply the check to each select statement in a "union"
			groupByClause := selectStmt.GroupBy
			if groupByClause != nil && len(groupByClause.Items) > 0 {
				// "GROUP BY" is present in the SQL statement
				orderByClause := selectStmt.OrderBy
				if orderByClause != nil && len(orderByClause.Items) > 0 {
					// "ORDER BY" is present in the SQL statement
					return nil
				}
				// "ORDER BY" is not present in the SQL statement
				AddResult(input.Res, input.Rule, DMLGroupByRequiresOrderBy)
				return nil
			}
		}
	}
	return nil
}

const (
	DMLAvoidInNull = "dml_avoid_in_null"
)

func checkDMLAvoidInNull(input *RuleHandlerInput) error {
	// 获取所有 DML 语句的 WHERE 子句
	whereList := astutil.GetWhereExprFromDMLStmt(input.Node)

	containsNull := func(exprList []ast.ExprNode) bool {
		for _, expr := range exprList {
			if expr.GetType().Tp == mysql.TypeNull {
				return true
			}
		}
		return false
	}

	// 遍历每个 WHERE 条件表达式
	for _, whereExpr := range whereList {
		astutil.ScanWhereStmt(func(expr ast.ExprNode) (skip bool) {
			switch x := expr.(type) {
			case *ast.PatternInExpr:
				// 检查 IN、NOT IN 子句中的值是否包含 NULL
				if containsNull(x.List) {
					AddResult(input.Res, input.Rule, DMLAvoidInNull)
					return true
				}
			}
			return false
		}, whereExpr)
	}
	// TODO WHIT语法

	return nil
}

const (
	DMLLimitQueryRequiresOrderBy = "dml_limit_query_requires_order_by"
)

func checkDMLLimitQueryRequiresOrderBy(input *RuleHandlerInput) error {
	switch stmt := input.Node.(type) {
	case *ast.SelectStmt, *ast.UnionStmt, *ast.InsertStmt, *ast.UpdateStmt, *ast.DeleteStmt:
		// "SELECT...", "UNION...", "INSERT...", "UPDATE...", "DELETE..."
		for _, selectStmt := range astutil.GetSelectStmt(stmt) {
			// "SELECT..."
			// Check if the limit keyword is present in the sentence
			if selectStmt.Limit != nil {
				// "LIMIT" is present in the SQL statement
				if selectStmt.OrderBy == nil || len(selectStmt.OrderBy.Items) == 0 {
					//"ORDER BY" is not present in the SQL statement
					AddResult(input.Res, input.Rule, DMLLimitQueryRequiresOrderBy)
					return nil
				}
			}
		}
	}
	return nil
}

const (
	DMLAvoidGroupByColumnNumber = "dml_avoid_group_by_column_number"
)

func checkDMLAvoidGroupByColumnNumber(input *RuleHandlerInput) error {

	switch stmt := input.Node.(type) {
	case *ast.SelectStmt, *ast.InsertStmt, *ast.DeleteStmt, *ast.UnionStmt, *ast.UpdateStmt:
		// "SELECT..." "INSERT..." "DELETE..." "UNION..." "UPDATE..."
		for _, selectStmt := range astutil.GetSelectStmt(stmt) {
			// Apply the check to each select statement in a "union"
			groupByClause := selectStmt.GroupBy
			if groupByClause != nil {
				// Check if the GROUP BY clause is using numbers
				for _, item := range groupByClause.Items {
					if _, ok := item.Expr.(*ast.PositionExpr); ok {
						// the expr is a position number
						AddResult(input.Res, input.Rule, DMLAvoidGroupByColumnNumber)
						return nil
					}
				}
			}
		}
	}
	return nil
}

const (
	DMLAvoidExpressionInOrderBy = "dml_avoid_expression_in_order_by"
)

func checkDMLAvoidExpressionInOrderBy(input *RuleHandlerInput) error {

	switch stmt := input.Node.(type) {
	case *ast.SelectStmt, *ast.UnionStmt:
		// "select..." or "union..."
		for _, selectStmt := range astutil.GetSelectStmt(stmt) {
			// Apply the check to each order by items
			orderBy := selectStmt.OrderBy
			if orderBy != nil {
				for _, item := range orderBy.Items {
					if item.Expr == nil {
						continue
					}
					// Check for mathematical operations in the expr. If any are found, return true to indicate a potential issue.
					mathExpr := astutil.GetMathOpExpr(item.Expr)
					if len(mathExpr) > 0 {
						// Add a rule violation result if an issue is found.
						AddResult(input.Res, input.Rule, DMLAvoidExpressionInOrderBy)
					}

					// Check for function calls in the expr.
					funcExpr := astutil.GetFuncExpr(item.Expr)
					// If there are no function expressions, then there's no issue.
					if len(funcExpr) > 0 {
						// Add a rule violation result if an issue is found.
						AddResult(input.Res, input.Rule, DMLAvoidExpressionInOrderBy)
					}
				}
			}
		}
	}
	return nil
}

const (
	DMLAvoidHaving = "dml_avoid_having"
)

func checkDMLAvoidHaving(input *RuleHandlerInput) error {
	switch stmt := input.Node.(type) {
	case *ast.SelectStmt, *ast.UnionStmt, *ast.InsertStmt, *ast.DeleteStmt, *ast.UpdateStmt:
		for _, selectStmt := range astutil.GetSelectStmt(stmt) {
			// "select..."
			if selectStmt.Having != nil {
				// "select..." with "having"
				AddResult(input.Res, input.Rule, DMLAvoidHaving)
				return nil
			}
		}
	}
	return nil
}

const (
	DMLAvoidOrderByRand = "dml_avoid_order_by_rand"
)

func checkDMLAvoidOrderByRand(input *RuleHandlerInput) error {

	switch stmt := input.Node.(type) {
	case *ast.SelectStmt, *ast.InsertStmt, *ast.UnionStmt:
		// "SELECT...", "INSERT...", "UNION..."
		for _, selectStmt := range astutil.GetSelectStmt(stmt) {
			// Apply the check to each order by items
			orderBy := selectStmt.OrderBy
			if orderBy != nil {
				for _, item := range orderBy.Items {
					if item.Expr == nil {
						continue
					}

					// Check for function calls in the expr.
					funcNames := astutil.GetFuncName(item.Expr)
					for _, name := range funcNames {
						// Check if the function is the one we want to check.
						if name == "rand" {
							// Add a rule violation result if an issue is found.
							AddResult(input.Res, input.Rule, DMLAvoidOrderByRand)
						}
					}
				}
			}
		}
	}
	return nil
}

const (
	DMLAvoidSubquery = "dml_avoid_subquery"
)

func checkDMLAvoidSubquery(input *RuleHandlerInput) error {
	switch stmt := input.Node.(type) {
	case *ast.SelectStmt, *ast.UnionStmt, *ast.InsertStmt, *ast.UpdateStmt, *ast.DeleteStmt:
		if len(astutil.GetSubquery(stmt)) > 0 {
			AddResult(input.Res, input.Rule, DMLAvoidSubquery)
		}
		return nil
	}
	return nil
}

const (
	DMLSpecifyDatabaseName = "dml_specify_database_name"
)

func checkDMLSpecifyDatabaseName(input *RuleHandlerInput) error {
	// Helper function to check if an object has a schema specified
	hasSchema := func(schema string) bool {
		return schema != ""
	}

	// Helper function to check if any object lacks schema
	anyObjectMissingSchema := func(objects []*ast.TableName) bool {
		for _, obj := range objects {
			if !hasSchema(obj.Schema.O) {
				return true
			}
		}
		return false
	}

	// Handle different types of SQL statements
	switch stmt := input.Node.(type) {
	// DML Statements: SELECT, INSERT, UPDATE, DELETE
	case *ast.SelectStmt, *ast.InsertStmt, *ast.UpdateStmt, *ast.DeleteStmt:
		tables := astutil.GetTableNames(stmt)
		if anyObjectMissingSchema(tables) {
			AddResult(input.Res, input.Rule, DMLSpecifyDatabaseName)
			return nil
		}

	// UNION Statements
	case *ast.UnionStmt:
		selectStmts := astutil.GetSelectStmt(stmt)
		for _, selectStmt := range selectStmts {
			tables := astutil.GetTableNames(selectStmt)
			if anyObjectMissingSchema(tables) {
				AddResult(input.Res, input.Rule, DMLSpecifyDatabaseName)
				return nil
			}
		}

	// DDL Statements: CREATE, ALTER, DROP
	case *ast.CreateTableStmt:
		// Check the table being created
		tableName := stmt.Table.Name
		if tableName.O != "" && (!hasSchema(stmt.Table.Schema.O)) {
			AddResult(input.Res, input.Rule, DMLSpecifyDatabaseName)
			return nil
		}

	case *ast.CreateViewStmt:
		// Check the view being created
		viewName := stmt.ViewName.Name
		if viewName.O != "" && (!hasSchema(stmt.ViewName.Schema.O)) {
			AddResult(input.Res, input.Rule, DMLSpecifyDatabaseName)
			return nil
		}

		// Check tables referenced in the view definition
		tables := astutil.GetTableNames(stmt)
		if anyObjectMissingSchema(tables) {
			AddResult(input.Res, input.Rule, DMLSpecifyDatabaseName)
			return nil
		}

	case *ast.AlterTableStmt:
		tables := astutil.GetTableNames(stmt)
		if anyObjectMissingSchema(tables) {
			AddResult(input.Res, input.Rule, DMLSpecifyDatabaseName)
			return nil
		}

	case *ast.DropTableStmt:
		if anyObjectMissingSchema(stmt.Tables) {
			AddResult(input.Res, input.Rule, DMLSpecifyDatabaseName)
			return nil
		}

	case *ast.RenameTableStmt:
		// Check for all old and new names
		for _, tablePair := range stmt.TableToTables {
			if !hasSchema(tablePair.OldTable.Schema.O) || !hasSchema(tablePair.NewTable.Schema.O) {
				AddResult(input.Res, input.Rule, DMLSpecifyDatabaseName)
				return nil
			}
		}

	// TODO: Stored Procedure Calls

	// Other DDL Statements: CREATE INDEX, ALTER INDEX, etc.
	case *ast.CreateIndexStmt:
		indexName := stmt.IndexName
		if indexName != "" {
			tableName := stmt.Table
			if tableName != nil && (!hasSchema(tableName.Schema.O)) {
				AddResult(input.Res, input.Rule, DMLSpecifyDatabaseName)
				return nil
			}
		}

		tables := astutil.GetTableNames(stmt)
		if anyObjectMissingSchema(tables) {
			AddResult(input.Res, input.Rule, DMLSpecifyDatabaseName)
			return nil
		}

	// Handle other statement types as needed
	default:
		tables := astutil.GetTableNames(stmt)
		if anyObjectMissingSchema(tables) {
			AddResult(input.Res, input.Rule, DMLSpecifyDatabaseName)
			return nil
		}
	}

	return nil
}

const (
	DMLAvoidHintDirective = "dml_avoid_hint_directive"
)

func checkDMLAvoidHintDirective(input *RuleHandlerInput) error {
	hasIndexHint := func(node ast.Node) bool {
		tableNames := astutil.GetTableNames(node)
		for _, tableName := range tableNames {
			if len(tableName.IndexHints) > 0 {
				return true
			}
		}
		return false
	}

	hasStraighJoin := func(node ast.Node) bool {
		joinNode := astutil.GetFirstJoinNodeFromStmt(input.Node)
		if joinNode == nil {
			return false
		}
		var checkJoinNode func(joinNode *ast.Join) bool
		checkJoinNode = func(joinNode *ast.Join) bool {
			if joinNode.StraightJoin {
				return true
			} else {
				if l, ok := joinNode.Left.(*ast.Join); ok {
					if checkJoinNode(l) {
						return true
					}
				}
			}
			return false
		}
		return checkJoinNode(joinNode)
	}
	if _, ok := input.Node.(ast.DMLNode); !ok {
		return nil
	}
	for _, selectStmt := range astutil.GetSelectStmt(input.Node) {
		if selectStmt.SelectStmtOpts.StraightJoin || len(selectStmt.TableHints) > 0 || hasIndexHint(selectStmt) || hasStraighJoin(selectStmt) {
			AddResult(input.Res, input.Rule, DMLAvoidHintDirective)
			return nil
		}
	}

	switch stmt := input.Node.(type) {
	case *ast.DeleteStmt:
		if len(stmt.TableHints) > 0 || hasIndexHint(stmt) || hasStraighJoin(stmt) {
			AddResult(input.Res, input.Rule, DMLAvoidHintDirective)
		}
	case *ast.InsertStmt:
		if len(stmt.TableHints) > 0 || hasIndexHint(stmt) || hasStraighJoin(stmt) {
			AddResult(input.Res, input.Rule, DMLAvoidHintDirective)
		}
	case *ast.UpdateStmt:
		if len(stmt.TableHints) > 0 || hasIndexHint(stmt) || hasStraighJoin(stmt) {
			AddResult(input.Res, input.Rule, DMLAvoidHintDirective)
		}
		// TODO 无法解析 delete/update/insert /*+ index(xx,xx) */...
		// TODO 无法解析 delete/update/insert /*+ set_var(xx) */...
	}
	return nil
}

const (
	DMLOrderByFieldCountLimit = "dml_order_by_field_count_limit"
)

func checkDMLOrderByFieldCountLimit(input *RuleHandlerInput) error {
	// get expected param value
	param := input.Rule.Params.GetParam(DefaultSingleParamKeyName)
	if param == nil {
		return fmt.Errorf("param %s not found", DefaultSingleParamKeyName)
	}
	maxOrderByCount := param.Int()

	switch stmt := input.Node.(type) {
	case *ast.SelectStmt, *ast.InsertStmt, *ast.UnionStmt:
		// "select", "insert", "union"
		for _, selectStmt := range astutil.GetSelectStmt(stmt) {
			if selectStmt.OrderBy == nil {
				continue
			}

			if len(selectStmt.OrderBy.Items) > maxOrderByCount {
				AddResult(input.Res, input.Rule, DMLOrderByFieldCountLimit, maxOrderByCount)
			}
		}
	}
	return nil
}

const (
	DMLAvoidImplicitTypeConversion = "dml_avoid_implicit_type_conversion"
)

func checkDMLAvoidImplicitTypeConversion(input *RuleHandlerInput) error {
	switch stmt := input.Node.(type) {
	case *ast.SelectStmt, *ast.InsertStmt, *ast.UpdateStmt, *ast.DeleteStmt:
		// "select...", "insert...", "update...", "delete..."
		plan, err := astutil.GetExecutionPlan(input.Ctx, stmt.Text())
		if err != nil {
			logging.Errorf("get execution plan failed, sql: %v, error: %v", stmt.Text(), err)
			return nil
		}
		for _, warning := range plan.Warnings {
			// "due to type or collation conversion on field"
			if strings.Contains(warning.Message, "due to type or collation conversion on field") {
				AddResult(input.Res, input.Rule, DMLAvoidImplicitTypeConversion)
				return nil
			}
		}
	}
	return nil
}

const (
	DMLAvoidCountWithoutWhere = "dml_avoid_count_without_where"
)

func checkDMLAvoidCountWithoutWhere(input *RuleHandlerInput) error {
	// Helper function to determine if any field contains count(*) or count(1)
	hasCountStarOrOne := func(fields []*ast.SelectField) bool {
		for _, field := range fields {
			funcCall, ok := field.Expr.(*ast.AggregateFuncExpr)
			if !ok {
				continue
			}
			// 检查函数名是否为 "count"
			if !strings.EqualFold(funcCall.F, "count") {
				continue
			}
			// 检查 count 函数的参数是否为 * 或 1
			if len(funcCall.Args) != 1 {
				continue
			}

			if _, ok := funcCall.Args[0].(*parserdriver.ValueExpr); ok {
				return true
			}
		}
		return false
	}

	// 处理 SELECT 语句
	for _, selectStmt := range astutil.GetSelectStmt(input.Node) {
		if hasCountStarOrOne(selectStmt.Fields.Fields) {
			if selectStmt.Where == nil {
				// 违反规则: 存在 count(*) 或 count(1) 且没有 WHERE 条件或 WHERE 恒真
				AddResult(input.Res, input.Rule, DMLAvoidCountWithoutWhere)
			}
		}
	}
	// TODO 解析器不支持WITH（CTE)语法
	return nil
}

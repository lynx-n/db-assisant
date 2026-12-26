// 索引规则实现（索引规范、索引优化、索引失效）。

package rule

import (
	"fmt"
	"sort"
	"strings"

	"DBAssistant/pkg/audit/mysql/internal/rule/astutil"
	"DBAssistant/pkg/audit/mysql/internal/rule/util"
	"DBAssistant/pkg/logging"
	"DBAssistant/pkg/utils"

	"github.com/pingcap/parser/ast"
	"github.com/pingcap/parser/model"
	"github.com/pingcap/parser/mysql"
	"github.com/pingcap/parser/opcode"
)

func checkMathComputationOrFuncOnIndex(input *RuleHandlerInput) error {
	switch stmt := input.Node.(type) {
	case *ast.SelectStmt:
		selectStmtExtractor := util.SelectStmtExtractor{}
		stmt.Accept(&selectStmtExtractor)

		for _, selectStmt := range selectStmtExtractor.SelectStmts {
			if ExistMathComputationOrFuncOnIndex(input, selectStmt, selectStmt.Where) {
				addResult(input.Res, input.Rule, DMLCheckMathComputationOrFuncOnIndex)
			}
		}
	case *ast.UpdateStmt:
		if ExistMathComputationOrFuncOnIndex(input, stmt, stmt.Where) {
			addResult(input.Res, input.Rule, DMLCheckMathComputationOrFuncOnIndex)
		}
	case *ast.DeleteStmt:
		if ExistMathComputationOrFuncOnIndex(input, stmt, stmt.Where) {
			addResult(input.Res, input.Rule, DMLCheckMathComputationOrFuncOnIndex)
		}
	default:
		return nil
	}

	return nil
}

func checkIndexesExistBeforeCreatConstraints(input *RuleHandlerInput) error {
	switch stmt := input.Node.(type) {
	case *ast.AlterTableStmt:
		constraintMap := make(map[string]struct{})
		cols := []string{}
		for _, spec := range util.GetAlterTableSpecByTp(stmt.Specs, ast.AlterTableAddConstraint, ast.AlterTableModifyColumn) {
			if spec.Constraint != nil {
				// 处理外键约束
				if spec.Constraint.Tp == ast.ConstraintForeignKey {
					for _, key := range spec.Constraint.Keys {
						cols = append(cols, key.Column.Name.String())
					}
				}
				// 处理CHECK约束
				if spec.Constraint.Tp == ast.ConstraintCheck {
					expr := spec.Constraint.Expr
					if binaryExpr, ok := expr.(*ast.BinaryOperationExpr); ok {
						if columnExpr, ok := binaryExpr.L.(*ast.ColumnNameExpr); ok {
							cols = append(cols, columnExpr.Name.String())
						}
					}
				}
			}
			// 处理DEFAULT约束和非空约束
			for _, column := range spec.NewColumns {
				for _, option := range column.Options {
					if option.Tp == ast.ColumnOptionDefaultValue || option.Tp == ast.ColumnOptionNotNull {
						cols = append(cols, column.Name.String())
						break
					}
				}
			}
		}
		createTableStmt, exist, err := input.Ctx.GetCreateTableStmt(stmt.Table)
		if err != nil {
			return err
		}
		if !exist {
			return nil
		}
		for _, constraints := range createTableStmt.Constraints {
			for _, key := range constraints.Keys {
				constraintMap[key.Column.Name.String()] = struct{}{}
			}
		}
		for _, col := range cols {
			if _, ok := constraintMap[col]; !ok {
				addResult(input.Res, input.Rule, DDLCheckIndexesExistBeforeCreateConstraints)
				return nil
			}
		}
	}
	return nil
}

func checkPrimaryKey(input *RuleHandlerInput) error {
	var pkIsAutoIncrement = false
	var pkIsBigIntUnsigned = false
	inspectCol := func(col *ast.ColumnDef) {
		if util.IsAllInOptions(col.Options, ast.ColumnOptionAutoIncrement) {
			pkIsAutoIncrement = true
		}
		if col.Tp.Tp == mysql.TypeLonglong && mysql.HasUnsignedFlag(col.Tp.Flag) {
			pkIsBigIntUnsigned = true
		}
	}

	switch stmt := input.Node.(type) {
	case *ast.CreateTableStmt:
		var hasPk = false
		var pkColumnExist = false

		if stmt.ReferTable != nil {
			return nil
		}
		// check primary key
		// TODO: tidb parser not support keyword for SERIAL; it is a alias for "BIGINT UNSIGNED NOT NULL AUTO_INCREMENT UNIQUE"
		/*
			match sql like:
			CREATE TABLE  tb1 (
			a1.id int(10) unsigned NOT NULL AUTO_INCREMENT PRIMARY KEY,
			);
		*/
		for _, col := range stmt.Cols {
			if util.IsAllInOptions(col.Options, ast.ColumnOptionPrimaryKey) {
				hasPk = true
				pkColumnExist = true
				inspectCol(col)
			}
		}
		/*
			match sql like:
			CREATE TABLE  tb1 (
			a1.id int(10) unsigned NOT NULL AUTO_INCREMENT,
			PRIMARY KEY (id)
			);
		*/
		for _, constraint := range stmt.Constraints {
			if constraint.Tp == ast.ConstraintPrimaryKey {
				hasPk = true
				if len(constraint.Keys) == 1 {
					columnName := constraint.Keys[0].Column.Name.String()
					for _, col := range stmt.Cols {
						if col.Name.Name.String() == columnName {
							pkColumnExist = true
							inspectCol(col)
						}
					}
				}
			}
		}
		if !hasPk {
			addResult(input.Res, input.Rule, DDLCheckPKNotExist)
		}
		if hasPk && pkColumnExist && !pkIsAutoIncrement {
			addResult(input.Res, input.Rule, DDLCheckPKWithoutAutoIncrement)
		}
		if hasPk && pkColumnExist && pkIsAutoIncrement {
			addResult(input.Res, input.Rule, DDLCheckPKProhibitAutoIncrement)
		}
		if hasPk && pkColumnExist && !pkIsBigIntUnsigned {
			addResult(input.Res, input.Rule, DDLCheckPKWithoutBigintUnsigned)
		}
	case *ast.AlterTableStmt:
		var alterPK bool
		if originTable, exist, err := input.Ctx.GetCreateTableStmt(stmt.Table); err == nil && exist {
			for _, spec := range stmt.Specs {
				switch spec.Tp {
				case ast.AlterTableAddColumns:
					for _, newColumn := range spec.NewColumns {
						if util.IsAllInOptions(newColumn.Options, ast.ColumnOptionPrimaryKey) {
							alterPK = true
							inspectCol(newColumn)
						}
					}
				case ast.AlterTableAddConstraint:
					if spec.Constraint.Tp == ast.ConstraintPrimaryKey {
						if len(spec.Constraint.Keys) == 1 {
							for _, col := range originTable.Cols {
								if col.Name.Name.L == spec.Constraint.Keys[0].Column.Name.L {
									alterPK = true
									inspectCol(col)
								}
							}
						}
					}
				}
			}

			if originPK, exist := util.GetPrimaryKey(originTable); exist {
				for _, spec := range stmt.Specs {
					switch spec.Tp {
					case ast.AlterTableModifyColumn:
						for _, newColumn := range spec.NewColumns {
							if _, exist := originPK[newColumn.Name.Name.L]; exist {
								alterPK = true
								inspectCol(newColumn)
							}
						}
					case ast.AlterTableChangeColumn:
						if _, exist = originPK[spec.OldColumnName.Name.L]; exist {
							for _, newColumn := range spec.NewColumns {
								alterPK = true
								inspectCol(newColumn)
							}
						}
					}
				}
			}
		}
		if alterPK && !pkIsAutoIncrement {
			addResult(input.Res, input.Rule, DDLCheckPKWithoutAutoIncrement)
		}
		if alterPK && pkIsAutoIncrement {
			addResult(input.Res, input.Rule, DDLCheckPKProhibitAutoIncrement)
		}
		if alterPK && !pkIsBigIntUnsigned {
			addResult(input.Res, input.Rule, DDLCheckPKWithoutBigintUnsigned)
		}
	default:
		return nil
	}
	return nil
}

func disableAddIndexForColumnsTypeBlob(input *RuleHandlerInput) error {
	isTypeBlobCols := map[string]bool{}
	indexDataTypeIsBlob := false
	switch stmt := input.Node.(type) {
	case *ast.CreateTableStmt:
		for _, col := range stmt.Cols {
			if util.MysqlDataTypeIsBlob(col.Tp.Tp) {
				if util.HasOneInOptions(col.Options, ast.ColumnOptionUniqKey) {
					indexDataTypeIsBlob = true
					break
				}
				isTypeBlobCols[col.Name.Name.String()] = true
			} else {
				isTypeBlobCols[col.Name.Name.String()] = false
			}
		}
		for _, constraint := range stmt.Constraints {
			switch constraint.Tp {
			case ast.ConstraintIndex, ast.ConstraintUniqIndex, ast.ConstraintKey, ast.ConstraintUniqKey:
				for _, col := range constraint.Keys {
					if isTypeBlobCols[col.Column.Name.String()] {
						indexDataTypeIsBlob = true
						break
					}
				}
			}
		}
	case *ast.AlterTableStmt:
		// collect columns type from original table
		createTableStmt, exist, err := input.Ctx.GetCreateTableStmt(stmt.Table)
		if err != nil {
			return err
		}
		if exist {
			for _, col := range createTableStmt.Cols {
				if util.MysqlDataTypeIsBlob(col.Tp.Tp) {
					isTypeBlobCols[col.Name.Name.String()] = true
				} else {
					isTypeBlobCols[col.Name.Name.String()] = false
				}
			}
		}
		// collect columns type from alter table
		for _, spec := range util.GetAlterTableSpecByTp(stmt.Specs, ast.AlterTableAddColumns, ast.AlterTableModifyColumn,
			ast.AlterTableChangeColumn) {
			if spec.NewColumns == nil {
				continue
			}
			for _, col := range spec.NewColumns {
				if util.MysqlDataTypeIsBlob(col.Tp.Tp) {
					if util.HasOneInOptions(col.Options, ast.ColumnOptionUniqKey) {
						indexDataTypeIsBlob = true
						break
					}
					isTypeBlobCols[col.Name.Name.String()] = true
				} else {
					isTypeBlobCols[col.Name.Name.String()] = false
				}
			}
		}
		for _, spec := range util.GetAlterTableSpecByTp(stmt.Specs, ast.AlterTableAddConstraint) {
			switch spec.Constraint.Tp {
			case ast.ConstraintIndex, ast.ConstraintUniq:
				for _, col := range spec.Constraint.Keys {
					if isTypeBlobCols[col.Column.Name.String()] {
						indexDataTypeIsBlob = true
						break
					}
				}
			}
		}
	case *ast.CreateIndexStmt:
		createTableStmt, exist, err := input.Ctx.GetCreateTableStmt(stmt.Table)
		if err != nil || !exist {
			return err
		}
		for _, col := range createTableStmt.Cols {
			if util.MysqlDataTypeIsBlob(col.Tp.Tp) {
				isTypeBlobCols[col.Name.Name.String()] = true
			} else {
				isTypeBlobCols[col.Name.Name.String()] = false
			}
		}
		for _, indexColumns := range stmt.IndexPartSpecifications {
			if isTypeBlobCols[indexColumns.Column.Name.String()] {
				indexDataTypeIsBlob = true
				break
			}
		}
	default:
		return nil
	}
	if indexDataTypeIsBlob {
		addResult(input.Res, input.Rule, DDLCheckIndexedColumnWithBlob)
	}
	return nil
}

func checkForeignKey(input *RuleHandlerInput) error {
	hasFk := false

	switch stmt := input.Node.(type) {
	case *ast.CreateTableStmt:
		for _, constraint := range stmt.Constraints {
			if constraint.Tp == ast.ConstraintForeignKey {
				hasFk = true
				break
			}
		}
	case *ast.AlterTableStmt:
		for _, spec := range stmt.Specs {
			if spec.Constraint != nil && spec.Constraint.Tp == ast.ConstraintForeignKey {
				hasFk = true
				break
			}
		}
	default:
		return nil
	}
	if hasFk {
		addResult(input.Res, input.Rule, DDLDisableFK)
	}
	return nil
}

func checkIndex(input *RuleHandlerInput) error {
	indexCounter := 0
	compositeIndexMax := 0
	singleIndexCounter := map[string] /*index*/ int /*count*/ {}
	tableIndexs, newIndexs := []index{}, []index{}
	switch stmt := input.Node.(type) {
	case *ast.CreateTableStmt:
		// check index
		for _, constraint := range stmt.Constraints {
			switch constraint.Tp {
			case ast.ConstraintIndex, ast.ConstraintUniqIndex, ast.ConstraintKey, ast.ConstraintUniqKey:
				indexCounter++
				if compositeIndexMax < len(constraint.Keys) {
					compositeIndexMax = len(constraint.Keys)
				}
			}
			singleConstraint := index{Name: constraint.Name, Column: []string{}}
			for _, key := range constraint.Keys {
				singleConstraint.Column = append(singleConstraint.Column, key.Column.Name.L)
				singleIndexCounter[key.Column.Name.L]++
			}
			if constraint.Tp != ast.ConstraintCheck {
				newIndexs = append(newIndexs, singleConstraint)
			}
		}
	case *ast.AlterTableStmt:
		hasAddConstraint := false
		for _, spec := range stmt.Specs {
			if spec.Constraint == nil {
				continue
			}
			switch spec.Constraint.Tp {
			case ast.ConstraintIndex, ast.ConstraintUniqIndex, ast.ConstraintKey, ast.ConstraintUniqKey:
				indexCounter++
				if compositeIndexMax < len(spec.Constraint.Keys) {
					compositeIndexMax = len(spec.Constraint.Keys)
				}
			}
			switch spec.Tp {
			case ast.AlterTableAddConstraint:
				hasAddConstraint = true
				singleConstraint := index{Name: spec.Constraint.Name, Column: []string{}}
				for _, key := range spec.Constraint.Keys {
					singleConstraint.Column = append(singleConstraint.Column, key.Column.Name.L)
					singleIndexCounter[key.Column.Name.L]++
				}
				newIndexs = append(newIndexs, singleConstraint)
			}
		}
		createTableStmt, exist, err := input.Ctx.GetCreateTableStmt(stmt.Table)
		if err != nil {
			return err
		}
		if exist {
			for _, constraint := range createTableStmt.Constraints {
				switch constraint.Tp {
				case ast.ConstraintIndex, ast.ConstraintUniqIndex, ast.ConstraintKey, ast.ConstraintUniqKey:
					indexCounter++
				}
				singleConstraint := index{Name: constraint.Name, Column: []string{}}
				for _, key := range constraint.Keys {
					singleConstraint.Column = append(singleConstraint.Column, key.Column.Name.L)
					if hasAddConstraint {
						singleIndexCounter[key.Column.Name.L]++
					}
				}
				tableIndexs = append(tableIndexs, singleConstraint)
			}
		}

	case *ast.CreateIndexStmt:
		indexCounter++
		if compositeIndexMax < len(stmt.IndexPartSpecifications) {
			compositeIndexMax = len(stmt.IndexPartSpecifications)
		}
		singleConstraint := index{Name: stmt.IndexName, Column: []string{}}
		for _, key := range stmt.IndexPartSpecifications {
			singleConstraint.Column = append(singleConstraint.Column, key.Column.Name.L)
			singleIndexCounter[key.Column.Name.L]++
		}
		newIndexs = append(newIndexs, singleConstraint)
		createTableStmt, exist, err := input.Ctx.GetCreateTableStmt(stmt.Table)
		if err != nil {
			return err
		}
		if exist {
			for _, constraint := range createTableStmt.Constraints {
				switch constraint.Tp {
				case ast.ConstraintIndex, ast.ConstraintUniqIndex, ast.ConstraintKey, ast.ConstraintUniqKey:
					indexCounter++
				}
				singleConstraint := index{Name: constraint.Name, Column: []string{}}
				for _, key := range constraint.Keys {
					singleConstraint.Column = append(singleConstraint.Column, key.Column.Name.L)
					singleIndexCounter[key.Column.Name.L]++
				}
				tableIndexs = append(tableIndexs, singleConstraint)
			}
		}
	default:
		return nil
	}
	//value, err := strconv.Atoi(input.Rule.Value)
	//if err != nil {
	//	return fmt.Errorf("parsing input.Rule[%v] value error: %v", input.Rule.Name, err)
	//}
	expectCounter := input.Rule.Params.GetParam(DefaultSingleParamKeyName).Int()
	if input.Rule.Name == DDLCheckIndexCount && indexCounter > expectCounter {
		addResult(input.Res, input.Rule, DDLCheckIndexCount, expectCounter)
	}
	if input.Rule.Name == DDLCheckCompositeIndexMax && compositeIndexMax > expectCounter {
		addResult(input.Res, input.Rule, DDLCheckCompositeIndexMax, expectCounter)
	}
	if input.Rule.Name == DDLCheckIndexTooMany {
		manyKeys := []string{}
		for s, i := range singleIndexCounter {
			if i > expectCounter {
				manyKeys = append(manyKeys, s)
			}
		}
		if len(manyKeys) > 0 {
			addResult(input.Res, input.Rule, DDLCheckIndexTooMany, strings.Join(manyKeys, " , "), expectCounter)
		}
	}
	if input.Rule.Name == DDLCheckRedundantIndex {
		// here's a false positive
		//nolint:staticcheck
		repeat, redundancy := []string{}, map[string]string{}
		if len(tableIndexs) == 0 {
			repeat, redundancy = checkRedundantIndex(newIndexs)
		} else {
			repeat, redundancy = checkAlterTableRedundantIndex(newIndexs, tableIndexs)
		}

		errStr := ""
		if len(repeat) > 0 {
			errStr = fmt.Sprintf("存在重复索引:%v; ", strings.Join(repeat, " , "))
		}
		for red, source := range redundancy {
			errStr += fmt.Sprintf("已存在索引 %v , 索引 %v 为冗余索引; ", source, red)
		}
		if errStr != "" {
			addResult(input.Res, input.Rule, DDLCheckRedundantIndex, errStr)
		}
	}
	return nil
}

func checkIndexNotNullConstraint(input *RuleHandlerInput) error {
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
	if len(idxColsWithoutNotNull) > 0 {
		addResult(input.Res, input.Rule, input.Rule.Name, strings.Join(idxColsWithoutNotNull, ","))
	}
	return nil
}

func checkIndexOption(input *RuleHandlerInput) error {

	var tableName *ast.TableName
	indexColumns := make([]string, 0)
	switch stmt := input.Node.(type) {
	case *ast.AlterTableStmt:
		tableName = stmt.Table
		for _, spec := range util.GetAlterTableSpecByTp(stmt.Specs, ast.AlterTableAddConstraint) {
			if spec.Constraint == nil {
				continue
			}
			for _, key := range spec.Constraint.Keys {
				indexColumns = append(indexColumns, key.Column.Name.String())
			}
		}
	case *ast.CreateIndexStmt:
		tableName = stmt.Table
		for _, indexCol := range stmt.IndexPartSpecifications {
			indexColumns = append(indexColumns, indexCol.Column.Name.String())
		}
	default:
		return nil
	}
	if len(indexColumns) == 0 {
		return nil
	}

	columnSelectivityMap, err := input.Ctx.GetSelectivityOfColumns(tableName, indexColumns)
	if err != nil {
		logging.Errorf("get selectivity of columns failed, sql: %v, error: %v", input.Node.Text(), err)
		return nil
	}

	max := input.Rule.Params.GetParam(DefaultSingleParamKeyName).Int()
	var maxSelectivity float64 = -1
	for _, selectivity := range columnSelectivityMap {
		if selectivity > maxSelectivity {
			maxSelectivity = selectivity
		}
	}
	if maxSelectivity > 0 && maxSelectivity < float64(max) {
		addResult(input.Res, input.Rule, input.Rule.Name, strings.Join(indexColumns, ", "), max)
	}
	return nil
}

func mustMatchLeftMostPrefix(input *RuleHandlerInput) error {
	tables := []*ast.TableSource{}
	type colSets struct {
		AllCols    []string
		ColsWithEq []string
		ColsWithOr []string
	}
	tablesFromCondition := make(map[string]colSets)
	defaultTable := ""
	getTableName := func(tableName string) string {
		if tableName == "" {
			return defaultTable
		}
		return tableName
	}

	gatherColsWithOr := func(expr ast.ExprNode) {
		var col *ast.ColumnNameExpr
		var ok bool
		switch x := expr.(type) {
		case *ast.BinaryOperationExpr:
			col, ok = x.L.(*ast.ColumnNameExpr)
			if !ok {
				return
			}
		case *ast.PatternInExpr:
			col, ok = x.Expr.(*ast.ColumnNameExpr)
			if !ok {
				return
			}
		case *ast.PatternLikeExpr:
			col, ok = x.Expr.(*ast.ColumnNameExpr)
			if !ok {
				return
			}
		}

		if col == nil {
			return
		}
		tableName := getTableName(col.Name.Table.L)
		sets := tablesFromCondition[tableName]
		sets.AllCols = append(tablesFromCondition[tableName].AllCols, col.Name.Name.L)
		sets.ColsWithOr = append(tablesFromCondition[tableName].ColsWithOr, col.Name.Name.L)
		tablesFromCondition[tableName] = sets
	}
	var gatherColFromConditions func(expr ast.ExprNode) (skip bool)
	gatherColFromConditions = func(expr ast.ExprNode) (skip bool) {
		switch x := expr.(type) {
		case *ast.BinaryOperationExpr:
			if x.Op == opcode.LogicOr || x.Op == opcode.LogicXor {
				gatherColsWithOr(x.L)
				gatherColsWithOr(x.R)
				return false
			}
			// select * from tb1 where a > 1
			// select * from tb1 where a = 1
			col, ok := x.L.(*ast.ColumnNameExpr)
			if !ok {
				return false
			}
			tableName := getTableName(col.Name.Table.L)
			if x.Op == opcode.EQ {
				sets := tablesFromCondition[tableName]
				sets.AllCols = append(tablesFromCondition[tableName].AllCols, col.Name.Name.L)
				sets.ColsWithEq = append(tablesFromCondition[tableName].ColsWithEq, col.Name.Name.L)
				tablesFromCondition[tableName] = sets
			} else {
				sets := tablesFromCondition[tableName]
				sets.AllCols = append(tablesFromCondition[tableName].AllCols, col.Name.Name.L)
				tablesFromCondition[tableName] = sets
			}
		case *ast.SubqueryExpr:
			if selectStmt, ok := x.Query.(*ast.SelectStmt); ok && selectStmt != nil {
				util.ScanWhereStmt(gatherColFromConditions, selectStmt.Where)
			}
		case *ast.PatternInExpr:
			//select * from tb1 where a IN(1,2)
			col, ok := x.Expr.(*ast.ColumnNameExpr)
			if !ok {
				return false
			}
			tableName := getTableName(col.Name.Table.L)
			sets := tablesFromCondition[tableName]
			sets.AllCols = append(tablesFromCondition[tableName].AllCols, col.Name.Name.L)
			tablesFromCondition[tableName] = sets
		case *ast.PatternLikeExpr:
			// select * from tb1 where a LIKE '%abc'
			// todo issue1783
			//col, ok := x.Expr.(*ast.ColumnNameExpr)
			//if !ok {
			//	return false
			//}
			//tableName := getTableName(col.Name.Table.L)
			//tablesFromCondition[tableName] = colSets{
			//	AllCols:    append(tablesFromCondition[tableName].AllCols, col.Name.Name.L),
			//	ColsWithEq: tablesFromCondition[tableName].ColsWithEq,
			//}
		}
		return false
	}

	switch stmt := input.Node.(type) {
	case *ast.SelectStmt:
		if stmt.From == nil || stmt.Where == nil {
			return nil
		}
		if t, ok := stmt.From.TableRefs.Left.(*ast.TableSource); ok && t != nil {
			if name, ok := t.Source.(*ast.TableName); ok && name != nil {
				defaultTable = name.Name.L
			}
		}
		tables = util.GetTableSources(stmt.From.TableRefs)
		util.ScanWhereStmt(gatherColFromConditions, stmt.Where)
	case *ast.UpdateStmt:
		if stmt.Where == nil {
			return nil
		}
		if t, ok := stmt.TableRefs.TableRefs.Left.(*ast.TableSource); ok && t != nil {
			if name, ok := t.Source.(*ast.TableName); ok && name != nil {
				defaultTable = name.Name.L
			}
		}
		tables = util.GetTableSources(stmt.TableRefs.TableRefs)
		util.ScanWhereStmt(gatherColFromConditions, stmt.Where)
	case *ast.DeleteStmt:
		if stmt.Where == nil {
			return nil
		}
		if t, ok := stmt.TableRefs.TableRefs.Left.(*ast.TableSource); ok && t != nil {
			if name, ok := t.Source.(*ast.TableName); ok && name != nil {
				defaultTable = name.Name.L
			}
		}
		tables = util.GetTableSources(stmt.TableRefs.TableRefs)
		util.ScanWhereStmt(gatherColFromConditions, stmt.Where)
	case *ast.UnionStmt:
		for _, selectStmt := range stmt.SelectList.Selects {
			if selectStmt.Where == nil {
				continue
			}
			tables = util.GetTableSources(selectStmt.From.TableRefs)
			if t, ok := selectStmt.From.TableRefs.Left.(*ast.TableSource); ok && t != nil {
				if name, ok := t.Source.(*ast.TableName); ok && name != nil {
					defaultTable = name.Name.L
				}
			}
			util.ScanWhereStmt(gatherColFromConditions, selectStmt.Where)
		}
	default:
		return nil
	}

	isAllSubquery := true
	for _, table := range tables {
		if _, ok := table.Source.(*ast.TableName); ok {
			isAllSubquery = false
			break
		}
	}
	if isAllSubquery {
		return nil
	}

	for alias, cols := range tablesFromCondition {
		table, err := util.ConvertAliasToTable(alias, tables)
		if err != nil {
			logging.Errorf("convert table alias failed, sql: %v, error: %v", input.Node.Text(), err)
			return nil
		}
		createTable, exist, err := input.Ctx.GetCreateTableStmt(table)
		if err != nil {
			logging.Errorf("get create table statement failed: %v", err)
			return nil
		}
		if !exist {
			logging.Errorf("table [%v] doesn't exist", table.Name.O)
			return nil
		}

		if input.Rule.Name == DMLMustMatchLeftMostPrefix {
			if !isColumnMatchedALeftMostPrefix(cols.AllCols, cols.ColsWithEq, cols.ColsWithOr, createTable.Constraints) {
				addResult(input.Res, input.Rule, input.Rule.Name)
			}
		} else if input.Rule.Name == DMLMustUseLeftMostPrefix {
			if !isPassLeftmostPrefixCheck(cols.AllCols, createTable.Constraints) {
				addResult(input.Res, input.Rule, input.Rule.Name)
			}
		}
	}
	return nil
}

func checkJoinFieldUseIndex(input *RuleHandlerInput) error {
	isUsingIndex, err := judgeJoinFieldUseIndex(input)
	if err == nil && !isUsingIndex {
		addResult(input.Res, input.Rule, input.Rule.Name)
	}
	return nil
}

func checkJoinFieldCharacterSetAndCollation(input *RuleHandlerInput) error {
	tableNameCreateTableStmtMap, onConditions := getCreateTableAndOnCondition(input)
	if tableNameCreateTableStmtMap == nil || onConditions == nil {
		return nil
	}

	// 存储表名和列名的字符集排序规则映射关系, {tableName: {columnName: columnCSCollation}}
	tableColumnCSCT := make(map[string]map[string]columnCSCollation)
	for tableName, createTableStmt := range tableNameCreateTableStmtMap {
		tableDefaultCS := getTableDefaultCharset(createTableStmt)
		tableDefaultCollation := getTableDefaultCollation(createTableStmt)
		for _, col := range createTableStmt.Cols {
			cSCollation := columnCSCollation{}
			charset, hasCharset := getSingleColumnCSFromColumnsDef(col)
			if !hasCharset {
				continue
			}
			if charset == "" {
				charset = tableDefaultCS
			}
			cSCollation.Charset = charset
			for _, op := range col.Options {
				if op.Tp == ast.ColumnOptionCollate {
					cSCollation.Collation = op.StrValue
					break
				}
			}
			if cSCollation.Collation == "" {
				cSCollation.Collation = tableDefaultCollation
			}
			if tableColumnCSCT[tableName] == nil {
				tableColumnCSCT[tableName] = make(map[string]columnCSCollation)
			}
			tableColumnCSCT[tableName][col.Name.Name.L] = cSCollation
		}
	}

	for _, onCondition := range onConditions {
		leftCSCollation, righCSCollation := getOnConditionLeftAndRightCSCollation(onCondition, tableColumnCSCT)
		if leftCSCollation.Charset == "" || righCSCollation.Charset == "" {
			continue
		}
		if leftCSCollation.Charset != righCSCollation.Charset {
			addResult(input.Res, input.Rule, input.Rule.Name)
			return nil
		}
		if leftCSCollation.Collation != righCSCollation.Collation {
			addResult(input.Res, input.Rule, input.Rule.Name)
			return nil
		}

	}

	return nil
}

const (
	INDEXUseHighCardinalityColumn = "index_use_high_cardinality_column"
)

func checkIndexUseHighCardinalityColumn(input *RuleHandlerInput) error {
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

		discrimination, err := astutil.CalculateIndexDiscrimination(input.Ctx, tableName, indexColumns)
		if err != nil {
			logging.Errorf("get index discrimination failed, sql: %v, error: %v", input.Node.Text(), err)
			return nil
		}

		// the table has index, check the discrimination
		for col, d := range discrimination {
			if d < threshold {
				AddResult(input.Res, input.Rule, INDEXUseHighCardinalityColumn, col, threshold)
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

		discrimination, err := astutil.CalculateIndexDiscrimination(input.Ctx, tableName, indexColumns)
		if err != nil {
			logging.Errorf("get index discrimination failed, sql: %v, error: %v", input.Node.Text(), err)
			return nil
		}

		// the table has index, check the discrimination
		for col, d := range discrimination {
			if d < threshold {
				AddResult(input.Res, input.Rule, INDEXUseHighCardinalityColumn, col, threshold)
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
				discrimination, err := astutil.CalculateIndexDiscrimination(input.Ctx, tableName, indexColumns)
				if err != nil {
					logging.Errorf("get index discrimination failed, sql: %v, error: %v", input.Node.Text(), err)
					return nil
				}

				// has index, check the discrimination
				for col, d := range discrimination {
					if d < threshold {
						AddResult(input.Res, input.Rule, INDEXUseHighCardinalityColumn, col, threshold)
					}
				}

			}
		}

	}

	return nil
}

const (
	INDEXSingleColumnIndexCountLimit = "index_single_column_index_count_limit"
)

func checkIndexSingleColumnIndexCountLimit(input *RuleHandlerInput) error {
	// get expected param value
	param := input.Rule.Params.GetParam(DefaultSingleParamKeyName)
	if param == nil {
		return fmt.Errorf("param %s not found", DefaultSingleParamKeyName)
	}
	maxIndexCount := param.Int()

	indexCounter := map[string] /*col name*/ int{}

	switch stmt := input.Node.(type) {
	case *ast.CreateTableStmt:
		// "create table..."

		// count index column in column definition
		for _, col := range stmt.Cols {
			if astutil.IsColumnHasOption(col, ast.ColumnOptionUniqKey) || astutil.IsColumnPrimaryKey(col) {
				indexCounter[astutil.GetColumnName(col)]++
			}
		}

		constraints := astutil.GetTableConstraints(stmt.Constraints, astutil.GetIndexConstraintTypes()...)
		// count index column in table constraint
		for _, constraint := range constraints {
			for _, key := range constraint.Keys {
				indexCounter[astutil.GetIndexColName(key)]++
			}
		}

	case *ast.CreateIndexStmt:
		// "create index..."

		// get create table stmt in context
		createTableStmt, err := astutil.GetCreateTableStmt(input.Ctx, stmt.Table)
		if nil != err {
			return err
		}

		// count existed index column in table constraint
		for _, constraint := range astutil.GetTableConstraints(createTableStmt.Constraints, astutil.GetIndexConstraintTypes()...) {
			for _, key := range constraint.Keys {
				indexCounter[astutil.GetIndexColName(key)]++
			}
		}

		// count index in "create index ..."
		for _, col := range stmt.IndexPartSpecifications {
			//"create index... column..."
			indexCounter[astutil.GetIndexColName(col)]++
		}
	case *ast.AlterTableStmt:
		// "alter table"

		// get create table stmt in context
		createTableStmt, err := astutil.GetCreateTableStmt(input.Ctx, stmt.Table)
		if nil != err {
			return err
		}

		// count existed index column in table constraint
		for _, constraint := range astutil.GetTableConstraints(createTableStmt.Constraints, astutil.GetIndexConstraintTypes()...) {
			for _, key := range constraint.Keys {
				indexCounter[astutil.GetIndexColName(key)]++
			}
		}

		for _, spec := range astutil.GetAlterTableCommandsByTypes(stmt, ast.AlterTableAddConstraint) {
			// count index column in table constraint
			for _, constraint := range astutil.GetTableConstraints([]*ast.Constraint{spec.Constraint}, astutil.GetIndexConstraintTypes()...) {
				for _, key := range constraint.Keys {
					indexCounter[astutil.GetIndexColName(key)]++
				}
			}
		}

	}
	// check if the column counter in index is more than param
	for col, count := range indexCounter {
		if count > maxIndexCount {
			AddResult(input.Res, input.Rule, INDEXSingleColumnIndexCountLimit, col, maxIndexCount)
		}
	}
	return nil
}

const (
	INDEXAvoidRedundantIndex = "index_avoid_redundant_index"
)

func checkIndexAvoidRedundantIndex(input *RuleHandlerInput) error {
	switch stmt := input.Node.(type) {
	case *ast.CreateTableStmt:
		// "create table..."
		colIndexes := map[string][]string{}
		// 获取列定义中的索引列
		for _, col := range stmt.Cols {
			if astutil.IsColumnHasOption(col, ast.ColumnOptionUniqKey) {
				colIndexes["UNIQUE["+col.Name.Name.O+"]"] = []string{astutil.GetColumnName(col)}
			}
			if astutil.IsColumnPrimaryKey(col) {
				colIndexes["Primary Key"] = []string{astutil.GetColumnName(col)}
			}
		}

		// 获取表约束中的索引列
		constraintsIndexes := extractIndexesFromConstraints(astutil.GetTableConstraints(stmt.Constraints, astutil.GetIndexConstraintTypes()...))
		// 此处要聚合到一个map中，否则无法获取存在于表约束中的冗余索引
		mergeMap := mergeIndexsMaps(colIndexes, constraintsIndexes)
		// 获取冗余索引
		existsIndexs, redundantIndexs := GroupDuplicatesByValue(mergeMap)
		buildAuditResult(input, existsIndexs, redundantIndexs)

	case *ast.CreateIndexStmt:
		// "create index..."

		createTableStmt, err := astutil.GetCreateTableStmt(input.Ctx, stmt.Table)
		if nil != err {
			return err
		}

		indexes := extractIndexesFromConstraints(astutil.GetTableConstraints(createTableStmt.Constraints, astutil.GetIndexConstraintTypes()...))
		newIndexMap := make(map[string][]string)
		newIndexMap[stmt.IndexName] = extractIndexesFromIndexStmt(stmt.IndexPartSpecifications)
		// 获取冗余索引
		existsIndexs, redundantIndexs := GetIntersectionByValue(indexes, newIndexMap)
		buildAuditResult(input, existsIndexs, redundantIndexs)

	case *ast.AlterTableStmt:
		// "alter table"

		createTableStmt, err := astutil.GetCreateTableStmt(input.Ctx, stmt.Table)
		if nil != err {
			return err
		}

		indexes := extractIndexesFromConstraints(astutil.GetTableConstraints(createTableStmt.Constraints, astutil.GetIndexConstraintTypes()...))
		constraints := make([]*ast.Constraint, 0)
		for _, spec := range astutil.GetAlterTableCommandsByTypes(stmt, ast.AlterTableAddConstraint) {
			// "alter table... add index..."
			constraints = append(constraints, spec.Constraint)
		}

		// // 获取冗余索引
		newIndexs := extractIndexesFromConstraints(astutil.GetTableConstraints(constraints, astutil.GetIndexConstraintTypes()...))
		existsIndexs, redundantIndexs := GetIntersectionByValue(indexes, newIndexs)
		buildAuditResult(input, existsIndexs, redundantIndexs)
	}

	return nil
}

func buildAuditResult(input *RuleHandlerInput, existsIndexs, redundantIndexs map[string][]string) {
	idxNames := make([]string, 0, len(existsIndexs))
	idxColNames := make([][]string, 0, len(existsIndexs))
	redundantIdxNames := make([]string, 0, len(redundantIndexs))
	for key, idx := range existsIndexs {
		idxNames = append(idxNames, key)
		idxColNames = append(idxColNames, idx)
	}
	for key := range redundantIndexs {
		redundantIdxNames = append(redundantIdxNames, key)
	}
	if len(idxNames) > 0 && len(idxColNames) > 0 && len(redundantIdxNames) > 0 {
		AddResult(input.Res, input.Rule, INDEXAvoidRedundantIndex, idxColNames, strings.Join(idxNames, "、"), redundantIdxNames)
	}
}

func extractIndexesFromConstraints(constraints []*ast.Constraint) map[string][]string {
	indexes := make(map[string][]string)

	// Iterate over all constraints to extract index columns.
	for _, constraint := range constraints {
		indexCols := []string{}

		// Collect all column names that are part of the index represented by the constraint.
		for _, key := range constraint.Keys {
			colName := astutil.GetIndexColName(key)
			if colName != "" {
				indexCols = append(indexCols, colName)
			}
		}

		// Only append to indexes if indexCols is not empty, avoiding adding empty index definitions.
		if len(indexCols) > 0 {
			key := constraint.Name
			if key == "" && constraint.Tp == ast.ConstraintPrimaryKey {
				key = "Primary Key"
			}
			indexes[key] = indexCols
		}
	}

	return indexes
}

func mergeIndexsMaps(m1, m2 map[string][]string,
) map[string][]string {
	result := make(map[string][]string, len(m1)+len(m2))
	for k, v := range m1 {
		result[k] = v
	}
	for k, v := range m2 {
		result[k] = v
	}
	return result
}

func extractIndexesFromIndexStmt(index []*ast.IndexPartSpecification) []string {
	// Initialize the slice that will hold the column names for the index.
	var indexCols []string

	// Iterate over each IndexPartSpecification to extract the column names.
	for _, col := range index {
		if colName := astutil.GetIndexColName(col); colName != "" {
			indexCols = append(indexCols, colName)
		}
	}

	// Return the indexes as a slice of a single index if indexCols is not empty.
	if len(indexCols) > 0 {
		return indexCols
	}
	return []string{} // Return an empty slice of indexes if no index columns were found.
}

// GetIntersectionByValue 比较两个映射的值集合，返回两个结果映射：
//
//	commonInLeft:  左映射中，其值集合（或其左前缀）出现在右映射中的条目
//	commonInRight: 右映射中，其值集合（或其左前缀）出现在左映射中的条目
//
// 参数：
//
//	leftMap  - 键到字符串切片的映射，作为左侧数据源
//	rightMap - 键到字符串切片的映射，作为右侧数据源
//
// 返回：
//
//	commonInLeft  - 所有 leftMap 中，其值（或左前缀）能在 rightMap 中找到的项
//	commonInRight - 所有 rightMap 中，其值（或左前缀）能在 leftMap 中找到的项
func GetIntersectionByValue(leftMap, rightMap map[string][]string) (commonInLeft map[string][]string, commonInRight map[string][]string) {

	// 初始化返回容器
	commonInLeft = make(map[string][]string)
	commonInRight = make(map[string][]string)

	// --- 构建 rightFullIndex：右侧完整切片的快速查找索引 ---
	// 示例：rightMap 中有 entry ["a","b","c"]，则索引中添加 "a,b,c"
	rightFullIndex := make(map[string]bool)
	for _, values := range rightMap {
		fullKey := strings.Join(values, ",")
		rightFullIndex[fullKey] = true
	}

	// --- 扫描 leftMap，检测左侧切片或其左前缀是否命中 rightFullIndex ---
	for key, values := range leftMap {
		// 从最长前缀到最短前缀依次尝试
		for length := len(values); length > 0; length-- {
			prefixKey := strings.Join(values[:length], ",")
			if rightFullIndex[prefixKey] {
				// 一旦命中，记录该 leftMap 条目为 commonInLeft，跳出前缀循环
				commonInLeft[key] = copySlice(values)
				break
			}
		}
	}

	// --- 构造 leftPrefixIndex：左侧所有可能前缀的索引 ---
	// 为了对称地支持右侧完整切片的匹配，需要将左侧每个 values 的所有左前缀都注册
	// 例如 values=["a","b","c"]，则注册 "a"，"a,b"，"a,b,c"
	leftPrefixIndex := make(map[string]bool)
	for _, values := range leftMap {
		for i := 1; i <= len(values); i++ {
			sig := strings.Join(values[:i], ",")
			leftPrefixIndex[sig] = true
		}
	}

	// --- 扫描 rightMap，检测右侧完整切片是否命中 leftPrefixIndex ---
	for key, values := range rightMap {
		fullKey := strings.Join(values, ",")
		if leftPrefixIndex[fullKey] {
			// 如果右侧完整切片恰好是左侧某个切片的左前缀，则记录为 commonInRight
			commonInRight[key] = copySlice(values)
		}
	}

	return
}

// GroupDuplicatesByValue 检测值集合重复的键，返回分组结果：
// - originals: 每个唯一值集合（或其最长左前缀）首次出现的键及其值
// - duplicates: 后续出现且与某已登记左前缀匹配的键及其值
func GroupDuplicatesByValue(inputMap map[string][]string) (originals map[string][]string, duplicates map[string][]string) {
	originals = make(map[string][]string)
	duplicates = make(map[string][]string)

	// prefixIndex：将“值切片左前缀签名”映射到首次出现该前缀的 key
	prefixIndex := make(map[string]string)

	// 为保证稳定性，先对所有 key 排序
	keys := make([]string, 0, len(inputMap))
	for k := range inputMap {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	for _, key := range keys {
		values := inputMap[key]
		matched := false

		// 从最长前缀到最短前缀尝试匹配
		for length := len(values); length > 0; length-- {
			sig := strings.Join(values[:length], ",")
			if origKey, exists := prefixIndex[sig]; exists {
				// 找到已有前缀，归为 duplicates
				if !matched {
					// 确保 originals 中保留最早出现的完整值
					if _, ok := originals[origKey]; !ok {
						originals[origKey] = copySlice(inputMap[origKey])
					}
					matched = true
				}
				duplicates[key] = copySlice(values)
				break
			}
		}
		if !matched {
			// 全新起点，将自身所有左前缀注册
			for length := len(values); length > 0; length-- {
				sig := strings.Join(values[:length], ",")
				prefixIndex[sig] = key
			}
		}
	}

	return
}

// copySlice 深拷贝字符串slice
func copySlice(src []string) []string {
	dst := make([]string, len(src))
	copy(dst, src)
	return dst
}

const (
	INDEXAvoidNegativeQuery = "index_avoid_negative_query"
)

func checkIndexAvoidNegativeQuery(input *RuleHandlerInput) error {

	// get where condition from DML statement
	whereList := astutil.GetWhereExprFromDMLStmt(input.Node)

	negative := false
	astutil.ScanWhereStmt(func(expr ast.ExprNode) (skip bool) {
		switch x := expr.(type) {
		case *ast.UnaryOperationExpr:
			// NOT
			if x.Op == opcode.Not {
				negative = true
				return true
			}
		case *ast.BinaryOperationExpr:
			//  not equal to, NOT
			if x.Op == opcode.NE || x.Op == opcode.NullEQ {
				negative = true
				return true
			}
			if x.Op == opcode.Not {
				// except not null
				if v, ok := x.R.(*ast.ValuesExpr); ok && v.Type.Tp == mysql.TypeNull {
					return true
				}
				negative = true
				return true
			}
		case *ast.PatternInExpr:
			// NOT IN
			if x.Not {
				negative = true
				return true
			}
		case *ast.PatternLikeExpr:
			// NOT LIKE
			if x.Not {
				negative = true
				return true
			}
		case *ast.ExistsSubqueryExpr:
			// NOT EXISTS
			if v, ok := x.Sel.(*ast.SubqueryExpr); ok && x.Not && v.Exists {
				negative = true
				return true
			}
		case *ast.BetweenExpr:
			// NOT BETWEEN
			if x.Not {
				negative = true
				return true
			}
		}
		return false
	}, whereList...)

	if negative {
		AddResult(input.Res, input.Rule, INDEXAvoidNegativeQuery)
	}
	return nil
}

const (
	INDEXProhibitTruncate = "index_prohibit_truncate"
)

func checkIndexProhibitTruncate(input *RuleHandlerInput) error {

	switch input.Node.(type) {
	case *ast.TruncateTableStmt:
		// "For TRUNCATE TABLE..."
		AddResult(input.Res, input.Rule, INDEXProhibitTruncate)
	}
	return nil
}

const (
	INDEXAvoidCrossTableOr = "index_avoid_cross_table_or"
)

func checkIndexAvoidCrossTableOr(input *RuleHandlerInput) error {
	// Create a collection to store elements of the WHERE and JOIN conditions
	var collection []ast.ExprNode

	switch stmt := input.Node.(type) {
	case *ast.SelectStmt, *ast.InsertStmt, *ast.DeleteStmt, *ast.UnionStmt, *ast.UpdateStmt:
		// "SELECT...", "INSERT...", "DELETE...", "UNION...", "UPDATE..."
		for _, selectStmt := range astutil.GetSelectStmt(stmt) {
			if selectStmt.From != nil && selectStmt.From.TableRefs != nil {
				if len(astutil.GetTableSourcesFromJoin(selectStmt.From.TableRefs)) <= 1 {
					// The statement not involves joining multiple tables
					continue
				}
			}

			// Gather WHERE conditions
			if selectStmt.Where != nil {
				collection = append(collection, selectStmt.Where)
			}

			// Gather JOIN conditions
			if selectStmt.From != nil && selectStmt.From.TableRefs != nil && selectStmt.From.TableRefs.On != nil {
				collection = append(collection, selectStmt.From.TableRefs.On.Expr)
			}
		}
	}

	// Check if there are any OR conditions involving columns from different tables
	for _, node := range collection {
		extractedExpr, ok := node.(*ast.BinaryOperationExpr)
		if !ok {
			continue
		}

		// Check if the expression is an OR
		if extractedExpr.Op != opcode.LogicOr {
			continue
		}
		// Check if conditions involving columns from different tables
		for _, node := range collection {
			if binaryExpr, ok := node.(*ast.BinaryOperationExpr); ok && binaryExpr.Op == opcode.LogicOr {
				leftColNames := astutil.GetColumnNameInExpr(binaryExpr.L)
				rightColNames := astutil.GetColumnNameInExpr(binaryExpr.R)
				t := make(map[string] /*table name*/ int)
				for _, col := range append(leftColNames, rightColNames...) {
					if _, ok := t[col.Name.Table.L]; ok {
						AddResult(input.Res, input.Rule, INDEXAvoidCrossTableOr)
						return nil
					}
					t[col.Name.Table.L] = 1
				}
			}
		}

	}
	return nil
}

const (
	INDEXCompositeIndexLeftmostField = "index_composite_index_leftmost_field"
)

func checkIndexCompositeIndexLeftmostField(input *RuleHandlerInput) error {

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

	switch stmt := input.Node.(type) {
	case *ast.SelectStmt, *ast.UnionStmt, *ast.InsertStmt:
		// "SELECT...", "INSERT...", "UNION..."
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
			// get column names in join condition
			if selectStmt.From != nil && selectStmt.From.TableRefs != nil && selectStmt.From.TableRefs.On != nil {
				for _, col := range astutil.GetColumnNameInExpr(selectStmt.From.TableRefs.On.Expr) {
					table2colNames[getTableName(col)] = append(table2colNames[getTableName(col)], col.Name)
				}
			}

			// get column names in where condition
			for _, col := range astutil.GetColumnNameInExpr(selectStmt.Where) {
				table2colNames[getTableName(col)] = append(table2colNames[getTableName(col)], col.Name)
			}

			if selectStmt.Where == nil || astutil.IsExprConstTrue(input.Ctx, selectStmt.Where, alias) {
				// get column names in group by when there is no where condition
				if selectStmt.GroupBy != nil {
					for _, item := range selectStmt.GroupBy.Items {
						for _, col := range astutil.GetColumnNameInExpr(item.Expr) {
							table2colNames[getTableName(col)] = append(table2colNames[getTableName(col)], col.Name)
						}
					}
				}
				// get column names in order by when there is no where condition
				if selectStmt.OrderBy != nil {
					for _, item := range selectStmt.OrderBy.Items {
						for _, col := range astutil.GetColumnNameInExpr(item.Expr) {
							table2colNames[getTableName(col)] = append(table2colNames[getTableName(col)], col.Name)
						}
					}
				}
			}

			for table, colNames := range table2colNames {
				// get index of the table
				indexesInfo, err := astutil.GetTableIndexes(input.Ctx, table, colNames[0].Schema.L)
				if err != nil {
					logging.Errorf("get table indexes failed, sql: %v, error: %v", input.Node.Text(), err)
					return nil
				}

			LOOP:
				for _, colName := range colNames {
					// check if the column in the union index and is not the leftmost column
					for _, cols := range indexesInfo {
						for i, col := range cols {
							if colName.Name.String() == col && i == 0 {
								continue LOOP
							}
						}
					}
					AddResult(input.Res, input.Rule, INDEXCompositeIndexLeftmostField, colName.Name.String())
				}
			}
		}

	}
	return nil
}

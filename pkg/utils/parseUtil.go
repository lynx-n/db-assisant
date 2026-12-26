package utils

import (
	"errors"
	"fmt"

	"github.com/pingcap/tidb/types"
	driver "github.com/pingcap/tidb/types/parser_driver"

	"github.com/pingcap/parser"
	"github.com/pingcap/parser/ast"
)

// parseStatements 使用 TiDB/PingCAP parser 拆句；UnparsedStmt 由调用方决定是否接受。
func parseStatements(sql string) ([]ast.StmtNode, error) {
	p := parser.New()
	p.EnableWindowFunc(true)
	stmts, _, err := p.PerfectParse(sql, "", "")
	if err != nil {
		return nil, err
	}
	return stmts, nil
}

func ParseSql(sql string) ([]ast.StmtNode, error) {
	stmts, err := parseStatements(sql)
	if err != nil {
		return nil, err
	}
	for _, stmt := range stmts {
		if _, ok := stmt.(*ast.UnparsedStmt); ok {
			return nil, fmt.Errorf("SQL 解析失败，存在无法解析的语句: %s", stmt.Text())
		}
	}
	return stmts, nil
}

// ParseSqlAllowUnparsed 返回包含 UnparsedStmt 的解析结果。
// 仅方言层在识别出已知的存储过程/函数/触发器语法时使用，普通调用方仍应使用 ParseSql，
// 避免把真正无法解析的 SQL 放入审核或执行链路。
func ParseSqlAllowUnparsed(sql string) ([]ast.StmtNode, error) {
	return parseStatements(sql)
}

func ParseOneSql(sql string) (ast.StmtNode, error) {
	p := parser.New()
	p.EnableWindowFunc(true)
	stmt, err := p.ParseOneStmt(sql, "", "")
	if err != nil {
		fmt.Printf("parse error: %v\nsql: %v", err, sql)
		return nil, err
	}
	return stmt, nil
}

// IsQuerySQL 判断SQL是否是查询语句
func IsQuerySQL(sql string) (bool, error) {
	stmt, err := ParseOneSql(sql)
	if err != nil {
		return false, err
	}

	// 根据语句类型判断是否是查询语句
	switch stmt.(type) {
	case *ast.SelectStmt, *ast.ShowStmt, *ast.ExplainStmt:
		// SELECT, SHOW, EXPLAIN 语句都被视为查询语句
		return true, nil
	case *ast.UnionStmt:
		// UNION 查询也是查询语句
		return true, nil
	default:
		// 其他语句（如INSERT, UPDATE, DELETE等）不是查询语句
		return false, nil
	}
}

func GetStatementType(stmt ast.StmtNode) string {
	// 检查参数是否为nil
	if stmt == nil {
		return ""
	}

	// 根据语句类型判断SQL类别
	switch stmt.(type) {
	// DDL (Data Definition Language) 语句
	case *ast.CreateDatabaseStmt, *ast.DropDatabaseStmt, *ast.CreateTableStmt, *ast.DropTableStmt,
		*ast.AlterTableStmt, *ast.CreateIndexStmt, *ast.DropIndexStmt, *ast.TruncateTableStmt,
		*ast.RenameTableStmt, *ast.CreateViewStmt, *ast.CreateSequenceStmt, *ast.DropSequenceStmt:
		return "DDL"

	// DML (Data Manipulation Language) 语句
	case *ast.InsertStmt, *ast.DeleteStmt, *ast.UpdateStmt:
		return "DML"

	// DQL (Data Query Language) 语句
	case *ast.SelectStmt, *ast.UnionStmt, *ast.ShowStmt, *ast.ExplainStmt:
		return "DQL"

	// DCL (Data Control Language) 语句
	case *ast.GrantStmt, *ast.RevokeStmt, *ast.SetStmt, *ast.SetPwdStmt,
		*ast.FlushStmt, *ast.BeginStmt, *ast.CommitStmt, *ast.RollbackStmt:
		return "DCL"

	// 其他类型的语句
	default:
		return "UNKNOWN"
	}
}

func GetSelectNodeFromSelect(stmt *ast.SelectStmt) *ast.SelectStmt {
	newSelect := newSelectWithCount()

	// todo: hint
	// todo: union
	if stmt.From != nil {
		newSelect.From = stmt.From
	}

	if stmt.Where != nil {
		newSelect.Where = stmt.Where
	}

	if stmt.OrderBy != nil {
		newSelect.OrderBy = stmt.OrderBy
	}

	if stmt.Limit != nil {
		newSelect.Limit = stmt.Limit
	}

	return newSelect
}

func GetAlterTableSpecByTp(specs []*ast.AlterTableSpec, ts ...ast.AlterTableType) []*ast.AlterTableSpec {
	s := []*ast.AlterTableSpec{}
	if specs == nil {
		return s
	}
	for _, spec := range specs {
		for _, tp := range ts {
			if spec.Tp == tp {
				s = append(s, spec)
			}
		}
	}
	return s
}

func CheckSql(affectRowSql string) error {
	node, err := ParseOneSql(affectRowSql)
	if err != nil {
		return err
	}

	fieldExtractor := new(SelectFieldExtractor)
	node.Accept(fieldExtractor)

	if !fieldExtractor.IsSelectOnlyIncludeCountFunc {
		return errors.New("affectRowSql error")
	}

	return nil
}

func GetSelectNodeFromDelete(stmt *ast.DeleteStmt) *ast.SelectStmt {
	newSelect := newSelectWithCount()

	if stmt.TableRefs != nil {
		newSelect.From = stmt.TableRefs
	}

	if stmt.Where != nil {
		newSelect.Where = stmt.Where
	}

	if stmt.Order != nil {
		newSelect.OrderBy = stmt.Order
	}

	if stmt.Limit != nil {
		newSelect.Limit = stmt.Limit
	}

	return newSelect
}

func GetSelectNodeFromUpdate(stmt *ast.UpdateStmt) *ast.SelectStmt {
	newSelect := newSelectWithCount()

	if stmt.TableRefs != nil {
		newSelect.From = stmt.TableRefs
	}

	if stmt.Where != nil {
		newSelect.Where = stmt.Where
	}

	if stmt.Order != nil {
		newSelect.OrderBy = stmt.Order
	}

	if stmt.Limit != nil {
		newSelect.Limit = stmt.Limit
	}

	return newSelect
}

func newSelectWithCount() *ast.SelectStmt {
	newSelect := new(ast.SelectStmt)
	a := new(ast.SelectStmtOpts)
	a.SQLCache = true
	newSelect.SelectStmtOpts = a

	newSelect.Fields = getCountFieldList()
	return newSelect
}

// getCountFieldList
// 获取count(*)函数的字段列表
func getCountFieldList() *ast.FieldList {
	datum := new(types.Datum)
	datum.SetInt64(1)

	return &ast.FieldList{
		Fields: []*ast.SelectField{
			{
				Expr: &ast.AggregateFuncExpr{
					F: ast.AggFuncCount,
					Args: []ast.ExprNode{
						&driver.ValueExpr{
							Datum: *datum,
						},
					},
				},
			},
		},
	}
}

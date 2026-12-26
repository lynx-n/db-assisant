// 规则核心类型、注册输入和默认参数 key。

package rule

import (
	"fmt"
	"regexp"
	"strings"

	"DBAssistant/pkg/audit"
	"DBAssistant/pkg/audit/mysql/internal/rule/session"

	"github.com/pingcap/parser/ast"
	"github.com/pingcap/parser/opcode"
	tidbTypes "github.com/pingcap/tidb/types"
	parserdriver "github.com/pingcap/tidb/types/parser_driver"
)

// 计算单位
const (
	TenThousand = 10000
)

type RuleHandlerInput struct {
	Ctx  *session.Context
	Rule *audit.Rule
	Res  *AuditResults
	Node ast.Node
}

// AuditResults bridges the ported rule functions to audit.Report. The adapter
// injects AddRuleResult before invoking a rule.
type AuditResults struct {
	AddRuleResult func(args ...interface{})
}

type RuleHandlerFunc func(input *RuleHandlerInput) error

const DefaultSingleParamKeyName = "first_key"

const (
	DefaultMultiParamsFirstKeyName  = "multi_params_first_key"
	DefaultMultiParamsSecondKeyName = "multi_params_second_key"
)

type mathComputationOrFuncExtractor struct {
	columnList []*ast.ColumnName
}

func (mc *mathComputationOrFuncExtractor) Enter(in ast.Node) (node ast.Node, skipChildren bool) {
	switch stmt := in.(type) {
	case *ast.FuncCallExpr:
		for _, columnNameExpr := range stmt.Args {
			col, ok := columnNameExpr.(*ast.ColumnNameExpr)
			if !ok {
				continue
			}
			mc.columnList = append(mc.columnList, col.Name)
		}
	case *ast.BinaryOperationExpr:
		// https://dev.mysql.com/doc/refman/8.0/en/arithmetic-functions.html
		if !IsMathComputation(stmt) {
			return stmt, false
		}

		if col, ok := stmt.L.(*ast.ColumnNameExpr); ok {
			mc.columnList = append(mc.columnList, col.Name)
		}

		if col, ok := stmt.R.(*ast.ColumnNameExpr); ok {
			mc.columnList = append(mc.columnList, col.Name)
		}
	case *ast.UnaryOperationExpr:
		if stmt.Op == opcode.Minus {
			col, ok := stmt.V.(*ast.ColumnNameExpr)
			if !ok {
				return stmt, false
			}
			mc.columnList = append(mc.columnList, col.Name)
		}
	}

	return in, false
}

func (mc *mathComputationOrFuncExtractor) Leave(in ast.Node) (node ast.Node, ok bool) {
	return in, true
}

// MySQL column index
type index struct {
	Name   string
	Column []string
}

func (i index) ColumnString() string {
	return strings.Join(i.Column, ",")
}

func (i index) String() string {
	return fmt.Sprintf("%v(%v)", i.Name, i.ColumnString())
}

type functionVisitor struct {
	functions []string
}

func (v *functionVisitor) Enter(in ast.Node) (node ast.Node, skipChildren bool) {
	switch node := in.(type) {
	case *ast.FuncCallExpr:
		v.functions = append(v.functions, node.FnName.O)
	}
	return in, false
}

func (v *functionVisitor) Leave(n ast.Node) (node ast.Node, ok bool) {
	return n, true
}

var createTriggerReg1 = regexp.MustCompile(`(?i)create[\s]+trigger[\s]+[\S\s]+(before|after)+`)

var createTriggerReg2 = regexp.MustCompile(`(?i)create[\s]+[\s\S]+[\s]+trigger[\s]+[\S\s]+(before|after)+`)

var createFunctionReg1 = regexp.MustCompile(`(?i)create[\s]+function[\s]+[\S\s]+returns`)

var createFunctionReg2 = regexp.MustCompile(`(?i)create[\s]+[\s\S]+[\s]+function[\s]+[\S\s]+returns`)

var createProcedureReg1 = regexp.MustCompile(`(?i)create[\s]+procedure[\s]+[\S\s]+`)

var createProcedureReg2 = regexp.MustCompile(`(?i)create[\s]+[\s\S]+[\s]+procedure[\s]+[\S\s]+`)

type checkSpacesAroundTheStringVisitor struct {
	HasPrefixOrSuffixSpace bool
}

func (g *checkSpacesAroundTheStringVisitor) Enter(n ast.Node) (node ast.Node, skipChildren bool) {
	if g.HasPrefixOrSuffixSpace {
		return n, false
	}

	if stmt, ok := n.(*parserdriver.ValueExpr); ok && stmt.Datum.Kind() == tidbTypes.KindString {
		if strings.HasPrefix(stmt.GetDatumString(), " ") || strings.HasSuffix(stmt.GetDatumString(), " ") {
			g.HasPrefixOrSuffixSpace = true
		}
	}

	return n, false
}

func (g *checkSpacesAroundTheStringVisitor) Leave(n ast.Node) (node ast.Node, ok bool) {
	return n, true
}

type checkTransactionNotCommittedBeforeDDLTableInfo struct {
	Schema string
	Table  string
}

func (c checkTransactionNotCommittedBeforeDDLTableInfo) String() string {
	if c.Table == "" {
		return c.Schema
	}
	if c.Schema == "" {
		return c.Table
	}
	return fmt.Sprintf("%s.%s", c.Schema, c.Table)
}

type tableColumnMap map[string] /*table name or alias name*/ map[string] /*column name*/ struct{}

func (m tableColumnMap) add(tableName, columnName string) {
	if m[tableName] == nil {
		m[tableName] = make(map[string]struct{})
	}
	m[tableName][columnName] = struct{}{}
}

type columnCSCollation struct {
	Charset   string
	Collation string
}

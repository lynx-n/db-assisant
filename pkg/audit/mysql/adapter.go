package mysql

import (
	"errors"
	"fmt"

	"DBAssistant/pkg/audit"
	rulepkg "DBAssistant/pkg/audit/mysql/internal/rule"

	"github.com/pingcap/parser/ast"
)

// wrapRuleFunc converts a ported rule function into the unified audit.Handler interface.
func wrapRuleFunc(fn rulepkg.RuleHandlerFunc) audit.Handler {
	return audit.HandlerFunc(func(ctx *audit.AuditContext) error {
		session, ok := ctx.Session.(*Session)
		if !ok || session == nil {
			return errors.New("mysql audit: rule requires mysql session")
		}

		results := &rulepkg.AuditResults{
			AddRuleResult: func(args ...interface{}) {
				ctx.AddResult(args...)
			},
		}
		node, ok := ctx.Statement.Node.(ast.Node)
		if !ok {
			return fmt.Errorf("mysql audit: unsupported AST node type %T", ctx.Statement.Node)
		}
		// 移植的规则函数把 Rule.Name 当作规则 ID 使用；数据库中的
		// audit.Rule.Name 是可读名称，这里构造只换 Name 的副本。
		ruleForInput := *ctx.Rule
		ruleForInput.Name = ctx.Rule.ID
		input := &rulepkg.RuleHandlerInput{
			Ctx:  session.ruleContext(),
			Rule: &ruleForInput,
			Res:  results,
			Node: node,
		}
		return fn(input)
	})
}

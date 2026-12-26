package mysql

import (
	"DBAssistant/pkg/audit"
	rulepkg "DBAssistant/pkg/audit/mysql/internal/rule"
)

// Handlers 返回 MySQL 已移植规则的审核函数。key 是 handler_key，
// 由 t_db_audit_rule.handler_key 引用；规则本身来自数据库。
// 279 条有审核函数的规则通过 wrapRuleFunc 适配为 audit.Handler。
func Handlers() map[string]audit.Handler {
	handlers := make(map[string]audit.Handler, len(rulepkg.Handlers))
	for handlerKey, fn := range rulepkg.Handlers {
		handlers[handlerKey] = wrapRuleFunc(fn)
	}

	return handlers
}

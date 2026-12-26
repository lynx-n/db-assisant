package audit

import (
	"context"
	"fmt"
	"strings"
)

// Handler 是审核函数的统一接口。一条规则的审核行为必须实现该接口；
// 规则的元数据和配置从数据库读取，通过 AuditContext 传入。
type Handler interface {
	Audit(ctx *AuditContext) error
}

// HandlerFunc 让普通函数也适配 Handler 接口。
type HandlerFunc func(ctx *AuditContext) error

func (f HandlerFunc) Audit(ctx *AuditContext) error {
	return f(ctx)
}

// AuditContext 是一次规则执行的上下文。
type AuditContext struct {
	Ctx            context.Context
	Rule           *Rule
	Statement      *Statement
	StatementIndex int
	Session        Session
	Report         *Report
}

// AddResult 表示当前规则命中，args 用来填充规则 Message 中的占位符。
func (c *AuditContext) AddResult(args ...any) {
	if c.Report == nil || c.Rule == nil {
		return
	}
	c.Report.AddResult(c.Rule, c.Statement, c.StatementIndex, args...)
}

// AddResultMessage 表示当前规则命中，并使用 Handler 自己生成的文案。
func (c *AuditContext) AddResultMessage(message string) {
	if c.Report == nil || c.Rule == nil {
		return
	}
	result := &AuditResult{
		RuleID:         c.Rule.ID,
		RuleName:       c.Rule.Name,
		Category:       c.Rule.Category,
		Description:    c.Rule.Description,
		RuleImpact:     c.Rule.Impact,
		Level:          c.Rule.Level,
		RiskLevel:      c.Rule.Level.RiskLevel(),
		Message:        message,
		StatementIndex: c.StatementIndex,
	}
	if c.Statement != nil {
		result.Statement = c.Statement.Text
	}
	c.Report.Results = append(c.Report.Results, result)
}

// ParamInt 读取当前规则整型参数。
func (c *AuditContext) ParamInt(key string, defaultVal int) int {
	if c.Rule == nil {
		return defaultVal
	}
	return c.Rule.ParamInt(key, defaultVal)
}

// HandlerRegistry 按数据库类型和 handler_key 保存审核函数实现。规则与 handler_key
// 的对应关系来自数据库，代码只负责注册可用的 Handler。
type HandlerRegistry struct {
	handlers map[string]map[string]Handler
}

func NewHandlerRegistry() *HandlerRegistry {
	return &HandlerRegistry{handlers: make(map[string]map[string]Handler)}
}

// Register 注册一个 handler_key 对应的审核函数。database 规则通过 t_db_audit_rule 的
// handler_key 引用该实现。
func (r *HandlerRegistry) Register(dbType, handlerKey string, handler Handler) error {
	dbType = normalizeDBType(dbType)
	if dbType == "" {
		return fmt.Errorf("audit: handler db type is empty")
	}
	if handlerKey == "" {
		return fmt.Errorf("audit: handler key is empty")
	}
	if handler == nil {
		return fmt.Errorf("audit: handler for %s/%s is nil", dbType, handlerKey)
	}
	if r.handlers == nil {
		r.handlers = make(map[string]map[string]Handler)
	}
	if r.handlers[dbType] == nil {
		r.handlers[dbType] = make(map[string]Handler)
	}
	if _, exists := r.handlers[dbType][handlerKey]; exists {
		return fmt.Errorf("audit: handler for %s/%s already registered", dbType, handlerKey)
	}
	r.handlers[dbType][handlerKey] = handler
	return nil
}

// Get 查询某数据库类型下某个 handler_key 的 Handler。
func (r *HandlerRegistry) Get(dbType, handlerKey string) (Handler, bool) {
	if r == nil || r.handlers == nil {
		return nil, false
	}
	dbType = normalizeDBType(dbType)
	handler, ok := r.handlers[dbType][handlerKey]
	return handler, ok
}

// Count 返回某数据库类型已注册的 Handler 数量。
func (r *HandlerRegistry) Count(dbType string) int {
	if r == nil || r.handlers == nil {
		return 0
	}
	return len(r.handlers[normalizeDBType(dbType)])
}

func normalizeDBType(dbType string) string {
	return strings.ToLower(strings.TrimSpace(dbType))
}

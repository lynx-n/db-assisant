package audit

import (
	"context"
	"fmt"
)

// Engine 是审核能力的入口：按数据库类型选择方言，再把审核委托给 Template。
// 新增数据库时调用 RegisterDialect 和 RegisterHandlers 各一次即可。
type Engine struct {
	store    RuleStore
	dialects map[string]Dialect
	handlers *HandlerRegistry
}

func NewEngine(store RuleStore) *Engine {
	return &Engine{
		store:    store,
		dialects: make(map[string]Dialect),
		handlers: NewHandlerRegistry(),
	}
}

// RegisterDialect 注册一个数据库方言。
func (e *Engine) RegisterDialect(dialect Dialect) error {
	if dialect == nil {
		return fmt.Errorf("audit: dialect is nil")
	}
	dbType := normalizeDBType(dialect.DBType())
	if dbType == "" {
		return fmt.Errorf("audit: dialect db type is empty")
	}
	if _, exists := e.dialects[dbType]; exists {
		return fmt.Errorf("audit: dialect for %s already registered", dbType)
	}
	e.dialects[dbType] = dialect
	return nil
}

// RegisterHandler 注册一个 handler_key 对应的审核函数。
func (e *Engine) RegisterHandler(dbType, handlerKey string, handler Handler) error {
	return e.handlers.Register(dbType, handlerKey, handler)
}

// RegisterHandlers 批量注册一个数据库类型的审核函数，map 的 key 是 handler_key。
func (e *Engine) RegisterHandlers(dbType string, handlers map[string]Handler) error {
	for handlerKey, handler := range handlers {
		if err := e.handlers.Register(dbType, handlerKey, handler); err != nil {
			return err
		}
	}
	return nil
}

// Handlers 返回底层 Handler 注册表，便于测试或后续扩展。
func (e *Engine) Handlers() *HandlerRegistry {
	return e.handlers
}

// OpenSession 为指定数据库类型创建会话。调用方可以在多条 SQL 审核之间复用
// 同一个 Session，并在结束时调用 Close（若会话实现了 io.Closer）。
func (e *Engine) OpenSession(ctx context.Context, req Request) (Session, error) {
	dbType := normalizeDBType(req.DBType)
	if dbType == "" {
		return nil, fmt.Errorf("%w: empty db type", ErrUnsupportedDBType)
	}
	dialect, ok := e.dialects[dbType]
	if !ok {
		return nil, fmt.Errorf("%w: %s", ErrUnsupportedDBType, req.DBType)
	}
	req.DBType = dbType
	return dialect.NewSession(ctx, req)
}

// Parse 使用对应数据库方言解析 SQL。上传脚本、审计和后续执行应共用同一套
// 方言解析能力，新增数据库只需要实现 audit.Dialect。
func (e *Engine) Parse(ctx context.Context, dbType, sql string) ([]Statement, error) {
	dbType = normalizeDBType(dbType)
	if dbType == "" {
		return nil, fmt.Errorf("%w: empty db type", ErrUnsupportedDBType)
	}
	dialect, ok := e.dialects[dbType]
	if !ok {
		return nil, fmt.Errorf("%w: %s", ErrUnsupportedDBType, dbType)
	}
	return dialect.Parse(ctx, sql)
}

// Audit 按请求中的 DBType 路由到对应方言并执行审核。
func (e *Engine) Audit(ctx context.Context, req Request) (*Report, error) {
	dbType := normalizeDBType(req.DBType)
	if dbType == "" {
		return nil, fmt.Errorf("%w: empty db type", ErrUnsupportedDBType)
	}
	dialect, ok := e.dialects[dbType]
	if !ok {
		return nil, fmt.Errorf("%w: %s", ErrUnsupportedDBType, req.DBType)
	}
	req.DBType = dbType

	return NewTemplate(dialect, e.store, e.handlers).Audit(ctx, req)
}

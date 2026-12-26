package audit

import (
	"context"
	"fmt"
	"io"
	"strings"
)

// Template 实现 SQL 审核的固定流程（模板方法）：
//
//  1. 按数据库类型从 RuleStore（数据库）读取已启用规则；
//  2. 调用方言 Parse 将 SQL 拆成语句；
//  3. 创建方言 Session；
//  4. 语句级执行：BeforeStatement -> 每条规则执行 Handler -> AfterStatement；
//  5. 收尾：AfterAudit。
//
// 方言只实现 Dialect 的钩子，规则只实现 Handler 接口，二者都不需要关心
// 审核流程本身。这样新增数据库类型时只需实现 Dialect 并注册 Handler。
type Template struct {
	dialect  Dialect
	store    RuleStore
	handlers *HandlerRegistry
}

func NewTemplate(dialect Dialect, store RuleStore, handlers *HandlerRegistry) *Template {
	return &Template{dialect: dialect, store: store, handlers: handlers}
}

// Audit 执行标准审核流程。
func (t *Template) Audit(ctx context.Context, req Request) (*Report, error) {
	if t.dialect == nil {
		return nil, fmt.Errorf("audit: dialect is nil")
	}
	if t.store == nil {
		return nil, ErrNilRuleStore
	}
	if strings.TrimSpace(req.SQL) == "" {
		return nil, ErrEmptySQL
	}

	dbType := normalizeDBType(t.dialect.DBType())
	if dbType == "" {
		return nil, fmt.Errorf("audit: dialect db type is empty")
	}

	rules, err := t.store.ListEnabledRules(ctx, dbType)
	if err != nil {
		return nil, fmt.Errorf("audit: load rules for %s: %w", dbType, err)
	}
	if len(rules) == 0 {
		return nil, fmt.Errorf("%w: %s", ErrNoRules, dbType)
	}

	// 没有注册任何 Handler 时直接失败，避免“规则空转”导致审核静默通过。
	if t.handlers == nil || t.handlers.Count(dbType) == 0 {
		return nil, fmt.Errorf("%w: %s", ErrNoHandlers, dbType)
	}

	statements, err := t.dialect.Parse(ctx, req.SQL)
	if err != nil {
		return nil, fmt.Errorf("audit: parse sql: %w", err)
	}
	if len(statements) == 0 {
		return nil, ErrEmptySQL
	}

	session := req.Session
	createdSession := false
	if session == nil {
		session, err = t.dialect.NewSession(ctx, req)
		if err != nil {
			return nil, fmt.Errorf("audit: create session: %w", err)
		}
		createdSession = true
	}
	if createdSession {
		if closer, ok := session.(io.Closer); ok {
			defer func() {
				_ = closer.Close()
			}()
		}
	}

	report := &Report{
		DBType:     dbType,
		Statements: statements,
	}

	if err := t.dialect.BeforeAudit(ctx, session, statements); err != nil {
		return nil, fmt.Errorf("audit: before audit: %w", err)
	}

	mode := req.Mode
	if mode == "" {
		mode = ModeOnline
	}

	for i := range statements {
		statement := &statements[i]

		if err := t.dialect.BeforeStatement(ctx, session, statement, i); err != nil {
			return nil, fmt.Errorf("audit: before statement %d: %w", i, err)
		}

		for _, rule := range rules {
			if rule == nil || !rule.Enabled {
				continue
			}
			if mode == ModeOffline && !rule.AllowOffline {
				continue
			}

			handler, ok := t.handlers.Get(dbType, rule.HandlerKey)
			if !ok {
				// 数据库规则引用的 handler_key 尚未在代码中注册：跳过并记录缺口。
				report.recordMissingHandler(rule.ID)
				continue
			}

			ruleCtx := &AuditContext{
				Ctx:            ctx,
				Rule:           rule,
				Statement:      statement,
				StatementIndex: i,
				Session:        session,
				Report:         report,
			}
			if err := runHandler(handler, ruleCtx); err != nil {
				report.Errors = append(report.Errors, RuleError{
					RuleID:         rule.ID,
					StatementIndex: i,
					Message:        err.Error(),
				})
				report.AddRuleError(rule, statement, i, err)
			}
		}

		if err := t.dialect.AfterStatement(ctx, session, statement, i, report); err != nil {
			return nil, fmt.Errorf("audit: after statement %d: %w", i, err)
		}
	}

	if err := t.dialect.AfterAudit(ctx, session, statements, report); err != nil {
		return nil, fmt.Errorf("audit: after audit: %w", err)
	}

	return report, nil
}

// runHandler 隔离单条规则的 panic，避免一条规则拖垮整次审核。
func runHandler(handler Handler, ctx *AuditContext) (err error) {
	defer func() {
		if recovered := recover(); recovered != nil {
			err = fmt.Errorf("panic: %v", recovered)
		}
	}()
	return handler.Audit(ctx)
}

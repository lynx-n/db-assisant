package mysql

import (
	"DBAssistant/pkg/audit/mysql/internal/metadata"
	ruleSession "DBAssistant/pkg/audit/mysql/internal/rule/session"
	"DBAssistant/pkg/executor"
)

// Session 是 MySQL 审核会话。Executor 可为空，表示只做离线（纯语法）审核。
type Session struct {
	Schema   string
	Executor executor.Executor
	ruleCtx  *ruleSession.Context
}

func (s *Session) Close() error {
	if s == nil || s.Executor == nil {
		return nil
	}
	s.Executor.Close()
	s.Executor = nil
	return nil
}

// ruleContext 按需创建规则审核上下文。上下文所需的所有元数据查询
// 都通过 DBAssistant 的共享 executor 执行，不会建立第二条数据库连接。
func (s *Session) ruleContext() *ruleSession.Context {
	if s == nil {
		return nil
	}
	if s.ruleCtx != nil {
		return s.ruleCtx
	}
	if s.Executor == nil {
		ctx := ruleSession.NewContext(nil)
		ctx.SetCurrentSchema(s.Schema)
		s.ruleCtx = ctx
		return s.ruleCtx
	}

	reader := metadata.NewReader(s.Executor)
	ctx := ruleSession.NewContext(nil, ruleSession.WithExecutor(reader))
	ctx.SetCurrentSchema(s.Schema)
	s.ruleCtx = ctx
	return s.ruleCtx
}

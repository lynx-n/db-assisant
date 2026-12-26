package mysql

import (
	"context"
	"fmt"
	"regexp"

	"DBAssistant/pkg/audit"
	"DBAssistant/pkg/constant"
	"DBAssistant/pkg/executor"
	"DBAssistant/pkg/utils"

	"github.com/pingcap/parser/ast"
)

// DBType 是 MySQL 在规则表 db_type 字段中的取值。
const DBType = "mysql"

// supportedUnparsedStatement 标记 PingCAP parser 暂不支持、但 MySQL 合法的存储过程/
// 函数/触发器语句。审核规则会按 UnparsedStmt 的文本识别并阻断它们；
// 其余无法解析的 SQL 仍在解析边界直接拒绝，避免非法 SQL 进入执行链路。
var supportedUnparsedStatement = regexp.MustCompile(`(?is)\b(?:create\b[\s\S]*?\b(?:procedure|function|trigger)\b|alter\s+procedure\b|drop\s+(?:procedure|function|trigger)\b)`)

// ExecutorFactory 按实例创建只读执行器。审核阶段一律使用 db_query 账号。
type ExecutorFactory func(ctx context.Context, instanceID, schema string) (executor.Executor, error)

// Dialect 是 MySQL 审核方言。SQL 解析、会话创建由它负责，
// 规则流程本身由 audit.Template 统一编排。
type Dialect struct {
	audit.BaseDialect
	execFactory ExecutorFactory
}

func NewDialect() *Dialect {
	return &Dialect{execFactory: defaultExecutorFactory}
}

func defaultExecutorFactory(_ context.Context, instanceID, schema string) (executor.Executor, error) {
	return executor.NewExecutor(instanceID, schema, constant.ACCOUNT_QUERY_TYPE)
}

func (d *Dialect) DBType() string {
	return DBType
}

// Parse 使用 TiDB/PingCAP parser 将 SQL 拆成语句。
// 存储过程/函数/触发器语法先放行到审核规则，由规则返回明确的阻断结论，
// 而不是在上传阶段变成泛化的“无法解析的语句”。
func (d *Dialect) Parse(_ context.Context, sql string) ([]audit.Statement, error) {
	nodes, err := utils.ParseSqlAllowUnparsed(sql)
	if err != nil {
		return nil, err
	}

	statements := make([]audit.Statement, 0, len(nodes))
	for _, node := range nodes {
		if node == nil {
			continue
		}
		statementType := utils.GetStatementType(node)
		if unparsed, ok := node.(*ast.UnparsedStmt); ok {
			if !supportedUnparsedStatement.MatchString(unparsed.Text()) {
				return nil, fmt.Errorf("SQL 解析失败，存在无法解析的语句: %s", unparsed.Text())
			}
			if statementType == "UNKNOWN" {
				statementType = "DDL"
			}
		}
		statements = append(statements, audit.Statement{
			Text: node.Text(),
			Type: audit.SQLType(statementType),
			Node: node,
		})
	}
	return statements, nil
}

// NewSession 为一次审核创建会话。请求带了实例 ID 时会通过工厂连接实例，
// 供需要读取表结构、表大小、影响行数的规则使用。
func (d *Dialect) NewSession(ctx context.Context, req audit.Request) (audit.Session, error) {
	session := &Session{Schema: req.Schema}
	if req.InstanceID == "" {
		return session, nil
	}
	if d.execFactory == nil {
		return nil, fmt.Errorf("mysql audit: executor factory is nil")
	}
	exec, err := d.execFactory(ctx, req.InstanceID, req.Schema)
	if err != nil {
		return nil, err
	}
	session.Executor = exec
	return session, nil
}

// AfterStatement 同步规则审核上下文中的 Schema 与历史 SQL 状态，
// 使后续语句仍能看到前面 DDL/USE 的效果。
func (d *Dialect) AfterStatement(_ context.Context, session audit.Session, statement *audit.Statement, _ int, _ *audit.Report) error {
	if s, ok := session.(*Session); ok && s != nil && s.ruleCtx != nil {
		if node, ok := statement.Node.(ast.Node); ok {
			s.ruleCtx.UpdateContext(node)
		}
	}
	return nil
}

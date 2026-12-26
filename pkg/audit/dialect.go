package audit

import "context"

// SQLType 是 SQL 语句大类。
type SQLType string

const (
	SQLTypeDDL     SQLType = "DDL"
	SQLTypeDML     SQLType = "DML"
	SQLTypeDQL     SQLType = "DQL"
	SQLTypeDCL     SQLType = "DCL"
	SQLTypeUnknown SQLType = "UNKNOWN"
)

// Statement 是方言解析后的一条语句。Node 保存方言自己的语法树，
// 规则 Handler 通过类型断言读取它。
type Statement struct {
	Text string
	Type SQLType
	Node any
}

// Mode 是审核模式。离线审核不会连接数据库，只能执行 AllowOffline 规则。
type Mode string

const (
	ModeOnline  Mode = "online"
	ModeOffline Mode = "offline"
)

// Request 是一次审核请求。
type Request struct {
	DBType     string
	SQL        string
	Schema     string
	InstanceID string
	Mode       Mode
	// Session 可由调用方注入；为空时由方言的 NewSession 创建。
	Session Session
}

// Session 保存一次审核过程中的方言运行时状态，例如数据库连接、Schema 缓存。
// 核心引擎不关心它的具体内容，由方言定义和消费。
type Session interface{}

// Dialect 是不同数据库的扩展点。审核的固定流程由 Template 编排，
// 方言只负责：解析 SQL、创建会话、以及少量生命周期钩子。
type Dialect interface {
	DBType() string
	Parse(ctx context.Context, sql string) ([]Statement, error)
	NewSession(ctx context.Context, req Request) (Session, error)

	BeforeAudit(ctx context.Context, session Session, statements []Statement) error
	BeforeStatement(ctx context.Context, session Session, statement *Statement, index int) error
	AfterStatement(ctx context.Context, session Session, statement *Statement, index int, report *Report) error
	AfterAudit(ctx context.Context, session Session, statements []Statement, report *Report) error
}

// BaseDialect 提供默认的空钩子，新方言可以嵌入它，只实现自己关心的阶段。
type BaseDialect struct{}

func (BaseDialect) BeforeAudit(context.Context, Session, []Statement) error {
	return nil
}

func (BaseDialect) BeforeStatement(context.Context, Session, *Statement, int) error {
	return nil
}

func (BaseDialect) AfterStatement(context.Context, Session, *Statement, int, *Report) error {
	return nil
}

func (BaseDialect) AfterAudit(context.Context, Session, []Statement, *Report) error {
	return nil
}

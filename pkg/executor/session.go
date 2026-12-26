package executor

import (
	"context"
	"database/sql"
	"fmt"
	"strconv"
	"strings"

	"DBAssistant/pkg/constant"
)

// Session 是执行一次 SQL 变更任务时使用的固定数据库会话。
// 与其他查询不同，任务执行必须固定在同一个底层连接上：这样记录下来的
// session ID 才是真正正在执行 SQL 的连接，也才能被精确 KILL。
type Session interface {
	ID() string
	Exec(ctx context.Context, query string) (sql.Result, error)
	Close() error
}

// SessionOpener 由具体数据库的底层执行器实现，用于把连接池中的一条连接固定下来。
// 新增数据库时实现这个接口即可复用 OpenSession。
type SessionOpener interface {
	OpenSession(ctx context.Context) (Session, error)
}

// SessionKiller 由具体数据库的底层执行器实现。MySQL 使用 KILL <connection_id>，
// 其他数据库按自身机制实现即可。
type SessionKiller interface {
	KillSession(ctx context.Context, sessionID string) error
}

// OpenSession 为指定实例创建一个固定的数据库执行会话。
// 账号类型由调用方决定：SQL 变更任务使用 db_change 系统账号。
func OpenSession(ctx context.Context, instanceID, schema, accountType string) (Session, error) {
	exec, err := NewExecutor(instanceID, schema, accountType)
	if err != nil {
		return nil, err
	}
	opener, ok := exec.(SessionOpener)
	if !ok {
		exec.Close()
		return nil, fmt.Errorf("executor: %s does not support pinned sessions", accountType)
	}
	session, err := opener.OpenSession(ctx)
	if err != nil {
		exec.Close()
		return nil, err
	}
	return session, nil
}

// KillSession 终止指定实例上的一条数据库会话。
func KillSession(ctx context.Context, instanceID, sessionID string) error {
	exec, err := NewExecutor(instanceID, "", constant.ACCOUNT_CHANGE_TYPE)
	if err != nil {
		return err
	}
	defer exec.Close()

	killer, ok := exec.(SessionKiller)
	if !ok {
		return fmt.Errorf("executor: database type does not support killing sessions")
	}
	return killer.KillSession(ctx, sessionID)
}

// SessionExists 判断指定数据库连接 ID 是否仍存在。
// 用于服务重启后核对 RUNNING 执行是否还持有目标数据库会话。
func SessionExists(ctx context.Context, instanceID, sessionID string) (bool, error) {
	id, err := strconv.ParseInt(strings.TrimSpace(sessionID), 10, 64)
	if err != nil || id <= 0 {
		return false, fmt.Errorf("invalid mysql session id %q", sessionID)
	}
	exec, err := NewExecutor(instanceID, "", constant.ACCOUNT_CHANGE_TYPE)
	if err != nil {
		return false, err
	}
	defer exec.Close()
	rows, err := exec.Query(fmt.Sprintf("SELECT 1 FROM information_schema.processlist WHERE ID = %d", id))
	if err != nil {
		return false, err
	}
	return len(rows) > 0, nil
}

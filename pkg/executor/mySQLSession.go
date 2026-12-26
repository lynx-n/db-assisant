package executor

import (
	"context"
	"database/sql"
	"fmt"
	"strconv"
	"strings"
)

type mysqlSession struct {
	conn *sql.Conn
	base *MySQLExecutor
	id   string
}

var _ Session = (*mysqlSession)(nil)
var _ SessionOpener = (*MySQLExecutor)(nil)
var _ SessionKiller = (*MySQLExecutor)(nil)

// OpenSession 从 MySQLExecutor 的连接池中固定一条连接，并记录该连接的真实 CONNECTION_ID。
func (m *MySQLExecutor) OpenSession(ctx context.Context) (Session, error) {
	conn, err := m.db.Conn(ctx)
	if err != nil {
		return nil, fmt.Errorf("acquire mysql session: %w", err)
	}
	var id string
	if err := conn.QueryRowContext(ctx, "SELECT CONNECTION_ID()").Scan(&id); err != nil {
		_ = conn.Close()
		return nil, fmt.Errorf("get mysql connection id: %w", err)
	}
	return &mysqlSession{conn: conn, base: m, id: id}, nil
}

func (s *mysqlSession) ID() string {
	return s.id
}

func (s *mysqlSession) Exec(ctx context.Context, query string) (sql.Result, error) {
	return s.conn.ExecContext(ctx, query)
}

func (s *mysqlSession) Close() error {
	err := s.conn.Close()
	if s.base != nil {
		s.base.Close()
		s.base = nil
	}
	return err
}

// KillSession 使用 MySQL KILL 终止指定 connection id 的会话。
func (m *MySQLExecutor) KillSession(ctx context.Context, sessionID string) error {
	id, err := strconv.ParseInt(strings.TrimSpace(sessionID), 10, 64)
	if err != nil || id <= 0 {
		return fmt.Errorf("invalid mysql session id %q", sessionID)
	}
	if _, err := m.db.ExecContext(ctx, fmt.Sprintf("KILL %d", id)); err != nil {
		return fmt.Errorf("kill mysql session %d: %w", id, err)
	}
	return nil
}

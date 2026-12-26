package service

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	dbhelper "DBAssistant/pkg/middlerware/db"
)

// ErrTaskOperationInProgress 表示同一审核任务正在被另一个审核/执行操作占用。
var ErrTaskOperationInProgress = errors.New("该任务正在审核或执行中")

type taskLockFunc func(ctx context.Context, auditTaskID int64) (func(), error)

// acquireTaskOperationLock 使用 MySQL 命名锁串行化同一审核任务的审核与执行启动。
// 锁由数据库连接持有，进程异常退出时连接断开自动释放；锁覆盖整个审核过程，
// 避免“审核进行中仍能启动执行”以及并发启动两次审核。
func acquireTaskOperationLock(ctx context.Context, auditTaskID int64) (func(), error) {
	if dbhelper.DB == nil {
		return nil, errors.New("数据库未初始化")
	}
	sqlDB, err := dbhelper.DB.DB()
	if err != nil {
		return nil, fmt.Errorf("获取数据库连接失败: %w", err)
	}
	conn, err := sqlDB.Conn(ctx)
	if err != nil {
		return nil, fmt.Errorf("获取任务锁连接失败: %w", err)
	}
	name := taskOperationLockName(auditTaskID)
	var acquired sql.NullInt64
	if err := conn.QueryRowContext(ctx, "SELECT GET_LOCK(?, 0)", name).Scan(&acquired); err != nil {
		_ = conn.Close()
		return nil, fmt.Errorf("获取任务锁失败: %w", err)
	}
	if !acquired.Valid || acquired.Int64 != 1 {
		_ = conn.Close()
		return nil, ErrTaskOperationInProgress
	}
	release := func() {
		var released sql.NullInt64
		_ = conn.QueryRowContext(context.Background(), "SELECT RELEASE_LOCK(?)", name).Scan(&released)
		_ = conn.Close()
	}
	return release, nil
}

func taskOperationLockName(auditTaskID int64) string {
	return fmt.Sprintf("change_service_task_%d", auditTaskID)
}

func noopTaskOperationLock(context.Context, int64) (func(), error) {
	return func() {}, nil
}

func (s *scriptServiceImpl) lockTaskOperation(ctx context.Context, auditTaskID int64) (func(), error) {
	if s.lockTask != nil {
		return s.lockTask(ctx, auditTaskID)
	}
	return acquireTaskOperationLock(ctx, auditTaskID)
}

func (s *executionServiceImpl) lockTaskOperation(ctx context.Context, auditTaskID int64) (func(), error) {
	if s.lockTask != nil {
		return s.lockTask(ctx, auditTaskID)
	}
	return acquireTaskOperationLock(ctx, auditTaskID)
}

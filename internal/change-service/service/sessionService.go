package service

import (
	"DBAssistant/internal/change-service/model"
	"DBAssistant/internal/change-service/repository"
	"database/sql"
	"errors"
	"fmt"
)

// SessionService 会话服务接口
type SessionService interface {
	GetActiveSessions(params *model.SessionQueryParams) ([]*model.Session, error)
	KillSession(instanceId string, request *model.KillSessionRequest, killedBy string) error
	GetSessionHistory(instanceId string, processId int64) (*model.Session, error)
	SyncSessions(instanceId string) error
}

// sessionService 会话服务实现
type sessionService struct {
	sessionRepo repository.SessionRepository
	dbManager   DBManager
}

// DBManager 数据库管理器接口
type DBManager interface {
	GetDBConnection(instanceId string) (*sql.DB, error)
	QueryProcessList(db *sql.DB) ([]*model.Session, error)
	KillProcess(db *sql.DB, processId int64) error
}

// NewSessionService 创建会话服务实例
func NewSessionService(sessionRepo repository.SessionRepository, dbManager DBManager) SessionService {
	return &sessionService{
		sessionRepo: sessionRepo,
		dbManager:   dbManager,
	}
}

// GetActiveSessions 获取活跃会话列表
func (s *sessionService) GetActiveSessions(params *model.SessionQueryParams) ([]*model.Session, error) {
	// 先尝试同步最新会话信息
	if err := s.SyncSessions(params.InstanceID); err != nil {
		return nil, fmt.Errorf("同步会话信息失败: %w", err)
	}

	// 查询活跃会话
	return s.sessionRepo.GetActiveSessions(params)
}

// KillSession 终止会话
func (s *sessionService) KillSession(instanceId string, request *model.KillSessionRequest, killedBy string) error {
	// 获取数据库连接
	db, err := s.dbManager.GetDBConnection(instanceId)
	if err != nil {
		return fmt.Errorf("获取数据库连接失败: %w", err)
	}

	// 执行kill命令
	if err := s.dbManager.KillProcess(db, request.ProcessId); err != nil {
		return fmt.Errorf("终止会话失败: %w", err)
	}

	// 更新会话状态
	if err := s.sessionRepo.KillSession(instanceId, request.ProcessId, killedBy, request.KillReason); err != nil {
		return fmt.Errorf("更新会话状态失败: %w", err)
	}

	return nil
}

// GetSessionHistory 获取会话历史记录
func (s *sessionService) GetSessionHistory(instanceId string, processId int64) (*model.Session, error) {
	session, err := s.sessionRepo.GetSessionHistory(instanceId, processId)
	if err != nil {
		return nil, err
	}
	if session == nil {
		return nil, errors.New("未找到会话历史记录")
	}
	return session, nil
}

// SyncSessions 同步数据库会话信息
func (s *sessionService) SyncSessions(instanceId string) error {
	// 获取数据库连接
	db, err := s.dbManager.GetDBConnection(instanceId)
	if err != nil {
		return fmt.Errorf("获取数据库连接失败: %w", err)
	}

	// 查询进程列表
	sessions, err := s.dbManager.QueryProcessList(db)
	if err != nil {
		return fmt.Errorf("查询进程列表失败: %w", err)
	}

	// 记录会话信息
	for _, session := range sessions {
		session.InstanceID = instanceId
		if err := s.sessionRepo.RecordSession(session); err != nil {
			// 记录错误但继续处理其他会话
			fmt.Printf("记录会话信息失败: %v\n", err)
		}
	}

	return nil
}

// 以下是DBManager的一个示例实现，实际使用时需要根据具体的数据库类型进行实现

// MySQLManager MySQL数据库管理器
type MySQLManager struct {
	// 数据库连接池或配置
	connections map[string]*sql.DB
}

// NewMySQLManager 创建MySQL管理器实例
func NewMySQLManager() *MySQLManager {
	return &MySQLManager{
		connections: make(map[string]*sql.DB),
	}
}

// GetDBConnection 获取数据库连接
func (m *MySQLManager) GetDBConnection(instanceId string) (*sql.DB, error) {
	// 检查是否已有连接
	if db, ok := m.connections[instanceId]; ok && db.Ping() == nil {
		return db, nil
	}

	// TODO: 根据instanceID获取连接信息并建立连接
	// 这里需要实现从配置或数据库中获取实例连接信息的逻辑
	// 示例代码：
	// connStr := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s", user, password, host, port, dbName)
	// db, err := sql.Open("mysql", connStr)
	// if err != nil {
	//     return nil, err
	// }
	// m.connections[instanceID] = db
	// return db, nil

	return nil, errors.New("未实现的数据库连接逻辑")
}

// QueryProcessList 查询进程列表
func (m *MySQLManager) QueryProcessList(db *sql.DB) ([]*model.Session, error) {
	// 查询MySQL进程列表
	rows, err := db.Query("SHOW FULL PROCESSLIST")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var sessions []*model.Session
	for rows.Next() {
		var id int64
		var user, host, db, command, state, info sql.NullString
		var time int64

		if err := rows.Scan(&id, &user, &host, &db, &command, &time, &state, &info); err != nil {
			return nil, err
		}

		session := &model.Session{
			ProcessId: id,
			User:      user.String,
			Host:      host.String,
			Database:  db.String,
			Command:   command.String,
			Time:      time,
			State:     state.String,
			Info:      info.String,
		}

		sessions = append(sessions, session)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return sessions, nil
}

// KillProcess 终止进程
func (m *MySQLManager) KillProcess(db *sql.DB, processId int64) error {
	_, err := db.Exec(fmt.Sprintf("KILL %d", processId))
	return err
}

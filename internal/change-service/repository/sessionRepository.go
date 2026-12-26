package repository

import (
	"DBAssistant/internal/change-service/model"
	"errors"
	"fmt"
	"time"

	"gorm.io/gorm"
)

// SessionRepository 会话仓库接口
type SessionRepository interface {
	GetActiveSessions(params *model.SessionQueryParams) ([]*model.Session, error)
	RecordSession(session *model.Session) error
	KillSession(instanceId string, processId int64, killedBy string, killReason string) error
	GetSessionHistory(instanceId string, processId int64) (*model.Session, error)
}

// sessionRepository 会话仓库实现
type sessionRepository struct {
	db *gorm.DB
}

// NewSessionRepository 创建会话仓库实例
func NewSessionRepository(db *gorm.DB) SessionRepository {
	return &sessionRepository{
		db: db,
	}
}

// GetActiveSessions 获取活跃会话列表
func (r *sessionRepository) GetActiveSessions(params *model.SessionQueryParams) ([]*model.Session, error) {
	var sessions []*model.Session

	query := r.db.Model(&model.Session{}).
		Where("instance_id = ? AND killed_at IS NULL", params.InstanceID)

	// 应用过滤条件
	if params.User != "" {
		query = query.Where("user = ?", params.User)
	}
	if params.Database != "" {
		query = query.Where("database = ?", params.Database)
	}
	if params.MinTime > 0 {
		query = query.Where("time >= ?", params.MinTime)
	}
	if params.State != "" {
		query = query.Where("state = ?", params.State)
	}

	if err := query.Order("time DESC").Find(&sessions).Error; err != nil {
		return nil, fmt.Errorf("获取活跃会话失败: %w", err)
	}

	return sessions, nil
}

// RecordSession 记录会话信息
func (r *sessionRepository) RecordSession(session *model.Session) error {
	if err := r.db.Create(session).Error; err != nil {
		return fmt.Errorf("记录会话信息失败: %w", err)
	}
	return nil
}

// KillSession 终止会话
func (r *sessionRepository) KillSession(instanceId string, processId int64, killedBy string, killReason string) error {
	now := time.Now()
	updates := map[string]interface{}{
		"killed_by":   killedBy,
		"killed_at":   now,
		"kill_reason": killReason,
	}

	result := r.db.Model(&model.Session{}).
		Where("instance_id = ? AND process_id = ? AND killed_at IS NULL", instanceId, processId).
		Updates(updates)

	if result.Error != nil {
		return fmt.Errorf("更新会话状态失败: %w", result.Error)
	}

	if result.RowsAffected == 0 {
		return errors.New("未找到指定的活跃会话")
	}

	return nil
}

// GetSessionHistory 获取会话历史记录
func (r *sessionRepository) GetSessionHistory(instanceId string, processId int64) (*model.Session, error) {
	var session model.Session
	if err := r.db.Where("instance_id = ? AND process_id = ?", instanceId, processId).
		Order("record_created_at DESC").
		First(&session).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, fmt.Errorf("获取会话历史记录失败: %w", err)
	}
	return &session, nil
}

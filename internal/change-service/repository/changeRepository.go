package repository

import (
	"DBAssistant/internal/change-service/model"
	"DBAssistant/pkg/middlerware/db"
	"errors"
	"fmt"
	"time"

	"gorm.io/gorm"
)

// ChangeRepository 变更任务仓库接口
type ChangeRepository interface {
	Create(change *model.Change) (*model.Change, error)
	GetById(id uint64) (*model.Change, error)
	List(params *model.ChangeQueryParams) ([]*model.Change, int64, error)
	Update(change *model.Change) error
	UpdateStatus(id uint64, status model.ChangeStatus, remarks string) error
	Delete(id uint64) error
}

// changeRepository 变更任务仓库实现
type changeRepository struct {
	db *gorm.DB
}

// NewChangeRepository 创建变更任务仓库实例
func NewChangeRepository() ChangeRepository {
	return &changeRepository{
		db: db.DB,
	}
}

// Create 创建变更任务
func (r *changeRepository) Create(change *model.Change) (*model.Change, error) {
	if err := r.db.Create(change).Error; err != nil {
		return nil, fmt.Errorf("创建变更任务失败: %w", err)
	}
	return change, nil
}

// GetByID 根据ID获取变更任务
func (r *changeRepository) GetById(id uint64) (*model.Change, error) {
	var change model.Change
	if err := r.db.First(&change, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, fmt.Errorf("获取变更任务失败: %w", err)
	}
	return &change, nil
}

// List 获取变更任务列表
func (r *changeRepository) List(params *model.ChangeQueryParams) ([]*model.Change, int64, error) {
	var changes []*model.Change
	var count int64

	query := r.db.Model(&model.Change{})

	// 应用过滤条件
	if params.Status != "" {
		query = query.Where("status = ?", params.Status)
	}
	if params.Applicant != "" {
		query = query.Where("applicant = ?", params.Applicant)
	}
	if params.Instance != "" {
		query = query.Where("database_instance = ?", params.Instance)
	}
	if params.StartDate != "" {
		startDate, err := time.Parse("2006-01-02", params.StartDate)
		if err == nil {
			query = query.Where("created_at >= ?", startDate)
		}
	}
	if params.EndDate != "" {
		endDate, err := time.Parse("2006-01-02", params.EndDate)
		if err == nil {
			// 添加一天，使查询包含结束日期当天
			endDate = endDate.AddDate(0, 0, 1)
			query = query.Where("created_at < ?", endDate)
		}
	}

	// 计算总数
	if err := query.Count(&count).Error; err != nil {
		return nil, 0, fmt.Errorf("计算变更任务总数失败: %w", err)
	}

	// 分页查询
	offset := (params.Page - 1) * params.PageSize
	if err := query.Order("created_at DESC").
		Offset(offset).
		Limit(params.PageSize).
		Find(&changes).Error; err != nil {
		return nil, 0, fmt.Errorf("查询变更任务列表失败: %w", err)
	}

	return changes, count, nil
}

// Update 更新变更任务
func (r *changeRepository) Update(change *model.Change) error {
	if err := r.db.Save(change).Error; err != nil {
		return fmt.Errorf("更新变更任务失败: %w", err)
	}
	return nil
}

// UpdateStatus 更新变更任务状态
func (r *changeRepository) UpdateStatus(id uint64, status model.ChangeStatus, remarks string) error {
	updates := map[string]interface{}{
		"status": status,
	}

	if remarks != "" {
		updates["remarks"] = remarks
	}

	// 根据状态设置额外字段
	now := time.Now()
	if status == model.ChangeStatusInProgress {
		updates["execution_time"] = now
	} else if status == model.ChangeStatusCompleted || status == model.ChangeStatusFailed {
		updates["completion_time"] = now
	}

	if err := r.db.Model(&model.Change{}).Where("id = ?", id).Updates(updates).Error; err != nil {
		return fmt.Errorf("更新变更任务状态失败: %w", err)
	}
	return nil
}

// Delete 删除变更任务
func (r *changeRepository) Delete(id uint64) error {
	if err := r.db.Delete(&model.Change{}, id).Error; err != nil {
		return fmt.Errorf("删除变更任务失败: %w", err)
	}
	return nil
}

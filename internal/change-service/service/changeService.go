package service

import (
	"DBAssistant/internal/change-service/model"
	"DBAssistant/internal/change-service/repository"
	"errors"
	"fmt"
)

// ChangeService 变更服务接口
type ChangeService interface {
	CreateChange(change *model.Change) (*model.Change, error)
	GetChangeById(id uint64) (*model.Change, error)
	ListChanges(params *model.ChangeQueryParams) ([]*model.Change, int64, error)
	UpdateChange(change *model.Change) error
	ApproveChange(id uint64, approver string) error
	RejectChange(id uint64, approver string, reason string) error
	ExecuteChange(id uint64) error
	CompleteChange(id uint64, remarks string) error
	FailChange(id uint64, reason string) error
	CancelChange(id uint64, reason string) error
}

// changeServiceImpl 变更服务实现
type changeServiceImpl struct {
	changeRepo repository.ChangeRepository
	scriptRepo repository.AuditRepository
}

// NewChangeService 创建变更服务实例
func NewChangeService() ChangeService {
	return &changeServiceImpl{
		changeRepo: repository.NewChangeRepository(),
	}
}

// CreateChange 创建变更任务
func (s *changeServiceImpl) CreateChange(change *model.Change) (*model.Change, error) {
	// 验证关联脚本是否存在
	if change.ScriptId > 0 {
		script, err := s.scriptRepo.GetAuditTaskById(change.ScriptId)
		if err != nil {
			return nil, fmt.Errorf("验证脚本失败: %w", err)
		}
		if script == nil {
			return nil, errors.New("关联的脚本不存在")
		}

		// 验证脚本状态
		if script.AuditStatus != model.ScriptStatusApproved {
			return nil, errors.New("关联的脚本未通过审核，无法创建变更任务")
		}
	}

	// 设置初始状态
	change.Status = model.ChangeStatusPendingReview

	// 创建变更任务
	return s.changeRepo.Create(change)
}

// GetChangeByID 根据ID获取变更任务
func (s *changeServiceImpl) GetChangeById(id uint64) (*model.Change, error) {
	change, err := s.changeRepo.GetById(id)
	if err != nil {
		return nil, err
	}
	if change == nil {
		return nil, errors.New("变更任务不存在")
	}
	return change, nil
}

// ListChanges 获取变更任务列表
func (s *changeServiceImpl) ListChanges(params *model.ChangeQueryParams) ([]*model.Change, int64, error) {
	return s.changeRepo.List(params)
}

// UpdateChange 更新变更任务
func (s *changeServiceImpl) UpdateChange(change *model.Change) error {
	// 验证变更任务是否存在
	existingChange, err := s.changeRepo.GetById(change.ID)
	if err != nil {
		return err
	}
	if existingChange == nil {
		return errors.New("变更任务不存在")
	}

	// 只有待审核状态的变更任务才能更新
	if existingChange.Status != model.ChangeStatusPendingReview {
		return errors.New("只有待审核状态的变更任务才能更新")
	}

	// 保留原始状态
	change.Status = existingChange.Status

	return s.changeRepo.Update(change)
}

// ApproveChange 批准变更任务
func (s *changeServiceImpl) ApproveChange(id uint64, approver string) error {
	// 验证变更任务是否存在
	change, err := s.changeRepo.GetById(id)
	if err != nil {
		return err
	}
	if change == nil {
		return errors.New("变更任务不存在")
	}

	// 只有待审核状态的变更任务才能批准
	if change.Status != model.ChangeStatusPendingReview {
		return errors.New("只有待审核状态的变更任务才能批准")
	}

	// 更新审批人和状态
	change.Approver = approver
	change.Status = model.ChangeStatusApproved

	return s.changeRepo.Update(change)
}

// RejectChange 拒绝变更任务
func (s *changeServiceImpl) RejectChange(id uint64, approver string, reason string) error {
	// 验证变更任务是否存在
	change, err := s.changeRepo.GetById(id)
	if err != nil {
		return err
	}
	if change == nil {
		return errors.New("变更任务不存在")
	}

	// 只有待审核状态的变更任务才能拒绝
	if change.Status != model.ChangeStatusPendingReview {
		return errors.New("只有待审核状态的变更任务才能拒绝")
	}

	// 更新审批人、状态和备注
	change.Approver = approver
	change.Status = model.ChangeStatusRejected
	change.Remarks = reason

	return s.changeRepo.Update(change)
}

// ExecuteChange 执行变更任务
func (s *changeServiceImpl) ExecuteChange(id uint64) error {
	// 验证变更任务是否存在
	change, err := s.changeRepo.GetById(id)
	if err != nil {
		return err
	}
	if change == nil {
		return errors.New("变更任务不存在")
	}

	// 只有已批准状态的变更任务才能执行
	if change.Status != model.ChangeStatusApproved {
		return errors.New("只有已批准状态的变更任务才能执行")
	}

	// 更新状态为处理中
	return s.changeRepo.UpdateStatus(id, model.ChangeStatusInProgress, "")
}

// CompleteChange 完成变更任务
func (s *changeServiceImpl) CompleteChange(id uint64, remarks string) error {
	// 验证变更任务是否存在
	change, err := s.changeRepo.GetById(id)
	if err != nil {
		return err
	}
	if change == nil {
		return errors.New("变更任务不存在")
	}

	// 只有处理中状态的变更任务才能标记为完成
	if change.Status != model.ChangeStatusInProgress {
		return errors.New("只有处理中状态的变更任务才能标记为完成")
	}

	// 更新状态为已完成
	return s.changeRepo.UpdateStatus(id, model.ChangeStatusCompleted, remarks)
}

// FailChange 标记变更任务执行失败
func (s *changeServiceImpl) FailChange(id uint64, reason string) error {
	// 验证变更任务是否存在
	change, err := s.changeRepo.GetById(id)
	if err != nil {
		return err
	}
	if change == nil {
		return errors.New("变更任务不存在")
	}

	// 只有处理中状态的变更任务才能标记为失败
	if change.Status != model.ChangeStatusInProgress {
		return errors.New("只有处理中状态的变更任务才能标记为失败")
	}

	// 更新状态为执行失败
	return s.changeRepo.UpdateStatus(id, model.ChangeStatusFailed, reason)
}

// CancelChange 取消变更任务
func (s *changeServiceImpl) CancelChange(id uint64, reason string) error {
	// 验证变更任务是否存在
	change, err := s.changeRepo.GetById(id)
	if err != nil {
		return err
	}
	if change == nil {
		return errors.New("变更任务不存在")
	}

	// 只有待审核或已批准状态的变更任务才能取消
	if change.Status != model.ChangeStatusPendingReview && change.Status != model.ChangeStatusApproved {
		return errors.New("只有待审核或已批准状态的变更任务才能取消")
	}

	// 更新状态为已取消
	return s.changeRepo.UpdateStatus(id, model.ChangeStatusCancelled, reason)
}

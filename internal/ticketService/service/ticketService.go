package service

import (
	"errors"
	"strconv"

	"DBAssistant/internal/ticketService/model"
	"DBAssistant/internal/ticketService/repository"
)

// TicketService 处理工单业务逻辑
type TicketService struct {
	ticketRepo *repository.TicketRepository
}

// NewTicketService 创建一个新的TicketService实例
func NewTicketService(ticketRepo *repository.TicketRepository) *TicketService {
	return &TicketService{
		ticketRepo: ticketRepo,
	}
}

// CreateTicket 创建新工单
func (s *TicketService) CreateTicket(ticket *model.Ticket) (*model.Ticket, error) {
	// 设置初始状态为待审核
	ticket.Status = model.TicketStatusPendingReview

	// 调用repository保存工单
	return s.ticketRepo.Create(ticket)
}

// GetTicket 获取工单详情
func (s *TicketService) GetTicket(id string) (*model.Ticket, error) {
	ticketID, err := strconv.ParseUint(id, 10, 64)
	if err != nil {
		return nil, errors.New("无效的工单ID")
	}

	return s.ticketRepo.GetByID(ticketID)
}

// ListTickets 获取工单列表
func (s *TicketService) ListTickets(status string, applicant string) ([]*model.Ticket, error) {
	// 构建查询条件
	conditions := make(map[string]interface{})

	if status != "" {
		conditions["status"] = status
	}

	if applicant != "" {
		conditions["applicant"] = applicant
	}

	return s.ticketRepo.List(conditions)
}

// UpdateTicketStatus 更新工单状态
func (s *TicketService) UpdateTicketStatus(id string, status model.TicketStatus, remarks string) error {
	ticketID, err := strconv.ParseUint(id, 10, 64)
	if err != nil {
		return errors.New("无效的工单ID")
	}

	// 获取当前工单
	ticket, err := s.ticketRepo.GetByID(ticketID)
	if err != nil {
		return err
	}

	if ticket == nil {
		return errors.New("工单不存在")
	}

	// 验证状态转换是否有效
	if !s.isValidStatusTransition(ticket.Status, status) {
		return errors.New("无效的状态转换")
	}

	// 更新状态和备注
	ticket.Status = status
	if remarks != "" {
		ticket.Remarks = remarks
	}

	// 如果状态是已批准，可能需要执行SQL（或者安排执行）
	if status == model.TicketStatusApproved {
		// TODO: 安排SQL执行或通知相关服务
	}

	return s.ticketRepo.Update(ticket)
}

// UpdateTicket 更新工单信息
func (s *TicketService) UpdateTicket(id string, ticketData *model.Ticket) error {
	ticketID, err := strconv.ParseUint(id, 10, 64)
	if err != nil {
		return errors.New("无效的工单ID")
	}

	// 获取当前工单
	ticket, err := s.ticketRepo.GetByID(ticketID)
	if err != nil {
		return err
	}

	if ticket == nil {
		return errors.New("工单不存在")
	}

	// 只有待审核状态的工单才能修改
	if ticket.Status != model.TicketStatusPendingReview {
		return errors.New("只有待审核状态的工单才能修改")
	}

	// 更新可修改的字段
	ticket.Title = ticketData.Title
	ticket.Description = ticketData.Description
	ticket.SqlContent = ticketData.SqlContent

	return s.ticketRepo.Update(ticket)
}

// isValidStatusTransition 检查状态转换是否有效
func (s *TicketService) isValidStatusTransition(from, to model.TicketStatus) bool {
	// 定义有效的状态转换
	validTransitions := map[model.TicketStatus][]model.TicketStatus{
		model.TicketStatusPendingReview: {
			model.TicketStatusApproved,
			model.TicketStatusRejected,
			model.TicketStatusCancelled,
		},
		model.TicketStatusApproved: {
			model.TicketStatusInProgress,
		},
		model.TicketStatusInProgress: {
			model.TicketStatusCompleted,
			model.TicketStatusFailed,
		},
	}

	// 检查转换是否有效
	validTargets, exists := validTransitions[from]
	if !exists {
		return false
	}

	for _, validTarget := range validTargets {
		if validTarget == to {
			return true
		}
	}

	return false
}

package model

import "time"

// TicketStatus 定义工单的可能状态
type TicketStatus string

const (
	TicketStatusPendingReview TicketStatus = "PENDING_REVIEW" // 待审核
	TicketStatusApproved      TicketStatus = "APPROVED"       // 已批准
	TicketStatusRejected      TicketStatus = "REJECTED"       // 已驳回
	TicketStatusInProgress    TicketStatus = "IN_PROGRESS"    // 处理中
	TicketStatusCompleted     TicketStatus = "COMPLETED"      // 已完成
	TicketStatusFailed        TicketStatus = "FAILED"         // 执行失败
	TicketStatusCancelled     TicketStatus = "CANCELLED"      // 已取消
)

// Ticket 表示数据库变更任务的工单
type Ticket struct {
	ID               uint64       `gorm:"column:id;primaryKey" json:"id"`
	Title            string       `gorm:"column:title;type:varchar(255);not null" json:"title"`                           // 工单标题
	TicketType       string       `gorm:"column:ticket_type;type:varchar(50);not null" json:"ticketType"`                 // 工单类型
	Description      string       `gorm:"column:description;type:text" json:"description"`                                // 工单描述
	DatabaseInstance string       `gorm:"column:database_instance;type:varchar(255);not null" json:"databaseInstance"`    // 目标数据库实例
	SqlContent       string       `gorm:"column:sql_content;type:text;not null" json:"sqlContent"`                        // SQL变更内容
	Applicant        string       `gorm:"column:applicant;type:varchar(100);not null" json:"applicant"`                   // 申请人
	Approver         string       `gorm:"column:approver;type:varchar(100)" json:"approver,omitempty"`                    // 审批人
	Status           TicketStatus `gorm:"column:status;type:varchar(50);not null;default:'PENDING_REVIEW'" json:"status"` // 工单状态
	Remarks          string       `gorm:"column:remarks;type:text" json:"remarks,omitempty"`                              // 备注（如驳回原因、完成说明等）
	CreatedAt        time.Time    `gorm:"column:created_at;autoCreateTime" json:"createdAt"`
	UpdatedAt        time.Time    `gorm:"column:updated_at;autoUpdateTime" json:"updatedAt"`
}

// TableName 指定Ticket模型的表名
func (Ticket) TableName() string {
	return "tickets"
}

package model

import (
	"time"
)

// ChangeStatus 表示数据库变更状态的枚举类型
type ChangeStatus string

const (
	ChangeStatusPendingReview ChangeStatus = "PENDING_REVIEW" // 待审核
	ChangeStatusApproved      ChangeStatus = "APPROVED"       // 已批准
	ChangeStatusRejected      ChangeStatus = "REJECTED"       // 已驳回
	ChangeStatusInProgress    ChangeStatus = "IN_PROGRESS"    // 处理中
	ChangeStatusCompleted     ChangeStatus = "COMPLETED"      // 已完成
	ChangeStatusFailed        ChangeStatus = "FAILED"         // 执行失败
	ChangeStatusCancelled     ChangeStatus = "CANCELLED"      // 已取消
)

// Change 表示数据库变更任务
type Change struct {
	ID               uint64       `gorm:"column:id;primaryKey" json:"id"`
	Title            string       `gorm:"column:title;type:varchar(255);not null" json:"title"`                           // 变更标题
	ChangeType       string       `gorm:"column:change_type;type:varchar(50);not null" json:"changeType"`                 // 变更类型
	Description      string       `gorm:"column:description;type:text" json:"description"`                                // 变更描述
	DatabaseInstance string       `gorm:"column:database_instance;type:varchar(255);not null" json:"databaseInstance"`    // 目标数据库实例
	ScriptId         int64        `gorm:"column:script_id;type:bigint" json:"scriptId"`                                   // 关联的脚本ID
	Applicant        string       `gorm:"column:applicant;type:varchar(100);not null" json:"applicant"`                   // 申请人
	Approver         string       `gorm:"column:approver;type:varchar(100)" json:"approver,omitempty"`                    // 审批人
	Status           ChangeStatus `gorm:"column:status;type:varchar(50);not null;default:'PENDING_REVIEW'" json:"status"` // 变更状态
	Remarks          string       `gorm:"column:remarks;type:text" json:"remarks,omitempty"`                              // 备注
	ExecutionTime    *time.Time   `gorm:"column:execution_time" json:"executionTime,omitempty"`                           // 执行时间
	CompletionTime   *time.Time   `gorm:"column:completion_time" json:"completionTime,omitempty"`                         // 完成时间
	CreatedAt        time.Time    `gorm:"column:created_at;autoCreateTime" json:"createdAt"`
	UpdatedAt        time.Time    `gorm:"column:updated_at;autoUpdateTime" json:"updatedAt"`
}

// TableName 指定Change模型的表名
func (Change) TableName() string {
	return "changes"
}

// ChangeQueryParams 查询变更任务的参数
type ChangeQueryParams struct {
	Status    string `json:"status" form:"status"`
	Applicant string `json:"applicant" form:"applicant"`
	Instance  string `json:"instance" form:"instance"`
	StartDate string `json:"startDate" form:"startDate"`
	EndDate   string `json:"endDate" form:"endDate"`
	Page      int    `json:"page" form:"page" binding:"required,min=1"`
	PageSize  int    `json:"pageSize" form:"pageSize" binding:"required,min=1,max=100"`
}

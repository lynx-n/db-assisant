package model

import "mime/multipart"

// ScriptType 表示脚本类型的枚举
type ScriptType string

const (
	ScriptTypeSQL  ScriptType = "SQL"  // SQL脚本
	ScriptTypeFile ScriptType = "FILE" // 上传的文件
)

// AuditStatus 表示脚本状态的枚举

const (
	ScriptStatusPending  AuditStatus = "PENDING"  // 待审核
	ScriptStatusApproved AuditStatus = "APPROVED" // 已通过审核
	ScriptStatusRejected AuditStatus = "REJECTED" // 已拒绝
)

type AuditTaskCreateParams struct {
	File       *multipart.FileHeader `form:"file"`       // 脚本名称
	Title      string                `form:"title"`      // 任务名称
	InstanceID string                `form:"instanceId"` // 实例id
	DBType     string                `form:"dbType"`     // 数据库类型
	SchemaName string                `form:"schemaName"` // 数据库名称
	Remark     string                `form:"remark"`     // 变更说明
}

// AuditTaskQueryParams 查询脚本的参数
type AuditTaskQueryParams struct {
	Type       string `json:"type" form:"type"`
	Status     string `json:"status" form:"status"`
	TaskStatus string `json:"taskStatus" form:"taskStatus"` // 任务状态：PENDING/REJECTED/WAITING/RUNNING/COMPLETED/FAILED/CANCELLED，可逗号分隔
	Keyword    string `json:"keyword" form:"keyword"`       // 标题、实例、库、脚本、创建人模糊搜索
	CreatedBy  string `json:"createdBy" form:"createdBy"`
	StartDate  string `json:"startDate" form:"startDate"`
	EndDate    string `json:"endDate" form:"endDate"`
	PageNum    int    `json:"pageNum" form:"pageNum"`
	PageSize   int    `json:"pageSize" form:"pageSize"`
}

type AuditRuleSQLQueryParams struct {
	AuditTaskId int    `json:"auditTaskId" form:"auditTaskId"`
	Level       string `json:"level" form:"level"`
	Message     string `json:"message" form:"message"`
	Keyword     string `json:"keyword" form:"keyword"`
	Page        int    `json:"pageNum" form:"page"`
	PageSize    int    `json:"pageSize" form:"pageSize"`
}

type AuditTaskDetailQueryParams struct {
	AuditTaskId     int    `json:"auditTaskId" form:"auditTaskId"` // 审核任务id
	Page            int    `json:"pageNum" form:"page"`
	PageSize        int    `json:"pageSize" form:"pageSize"`
	Keyword         string `json:"keyword" form:"keyword"`
	SQLType         string `json:"sqlType" form:"sqlType"`
	RiskLevel       string `json:"riskLevel" form:"riskLevel"`
	AuditStatus     string `json:"auditStatus" form:"auditStatus"`
	ExecutionStatus string `json:"executionStatus" form:"executionStatus"`
}

// AuditRequest 脚本审核请求
type AuditRequest struct {
	Status      AuditStatus `json:"status" binding:"required"`      // 审核状态
	AuditResult string      `json:"auditResult" binding:"required"` // 审核结果
}

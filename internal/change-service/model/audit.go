package model

import (
	"time"
)

// SQLType 表示SQL语句的类型
type SQLType string

const (
	SQLTypeDDL SQLType = "DDL" // 数据定义语言(CREATE, ALTER, DROP等)
	SQLTypeDML SQLType = "DML" // 数据操作语言(INSERT, UPDATE, DELETE等)
	SQLTypeDQL SQLType = "DQL" // 数据查询语言(SELECT等)
	SQLTypeDCL SQLType = "DCL" // 数据控制语言(GRANT, REVOKE等)
)

// AuditStatus 表示SQL审核状态
type AuditStatus string
type RiskLevel string

const (
	RiskLevelCritical RiskLevel = "CRITICAL"
	RiskLevelHigh     RiskLevel = "HIGH"
	RiskLevelMedium   RiskLevel = "MEDIUM"
	RiskLevelLow      RiskLevel = "LOW"
	RiskLevelNone     RiskLevel = "NONE"
	RiskLevelNotAudit RiskLevel = "NOT_AUDIT"
)

const (
	AuditStatusPending  AuditStatus = "PENDING"  // 待审核
	AuditStatusApproved AuditStatus = "APPROVED" // 审核通过
	AuditStatusRejected AuditStatus = "REJECTED" // 审核拒绝
)

// ExecutionStatus 表示SQL执行状态
type ExecutionStatus string

const (
	ExecutionStatusPending   ExecutionStatus = "PENDING"   // 待执行
	ExecutionStatusRunning   ExecutionStatus = "RUNNING"   // 执行中
	ExecutionStatusCompleted ExecutionStatus = "COMPLETED" // 执行完成
	ExecutionStatusFailed    ExecutionStatus = "FAILED"    // 执行失败
	ExecutionStatusCancelled ExecutionStatus = "CANCELLED" // 执行取消
)

// AuditRuleHit 表示一条被 SQL 命中的审核规则及其命中 SQL 数量。
type AuditRuleHit struct {
	Level   string `json:"level"`
	Message string `json:"message"`
	Count   int    `json:"count"`
}

type AuditTask struct {
	ID              int64       `gorm:"column:id" json:"id,string"`
	Title           string      `gorm:"column:title" json:"title"`
	InstanceID      string      `gorm:"column:instance_id" json:"instanceId"`             // 实例ID
	InstanceName    string      `gorm:"column:instance_name" json:"instanceName"`         // 实例名称
	InstanceIp      string      `gorm:"column:instance_ip" json:"instanceIp"`             // 实例IP
	SchemaName      string      `gorm:"column:schema_name" json:"schemaName"`             // 数据库名
	DBType          string      `gorm:"column:db_type" json:"dbType"`                     // 数据库类型
	FileName        string      `gorm:"column:file_name" json:"fileName"`                 // 脚本名称
	Type            ScriptType  `gorm:"column:type" json:"type"`                          // 脚本类型
	FilePath        string      `gorm:"column:file_path" json:"filePath,omitempty"`       // 文件路径(如果是上传的文件)
	FileSize        int64       `gorm:"column:file_size" json:"fileSize,omitempty"`       // 文件大小(字节)
	FileType        string      `gorm:"column:file_type" json:"fileType,omitempty"`       // 文件MIME类型
	AuditStatus     AuditStatus `gorm:"column:audit_status" json:"auditStatus"`           // 脚本状态
	ExecutionStatus string      `gorm:"-" json:"executionStatus,omitempty"`               // 最近一次执行状态（列表展示）
	Remark          string      `gorm:"column:remark" json:"remark,omitempty"`            // 变更说明
	AuditResult     string      `gorm:"column:audit_result" json:"auditResult,omitempty"` // 审核结果
	AuditedBy       string      `gorm:"column:audited_by" json:"auditedBy,omitempty"`     // 审核人
	Audited_time    *time.Time  `gorm:"column:audited_time" json:"auditedTime,omitempty"` // 审核时间
	CreatedBy       string      `gorm:"column:created_by" json:"createdBy"`               // 创建人
	Created_time    *time.Time  `gorm:"column:created_time" json:"createdTime"`
	Updated_time    *time.Time  `gorm:"column:updated_time" json:"updatedTime"`
}

// AuditInfo 表示解析后的SQL信息
type AuditTaskDetail struct {
	ID              int64           `gorm:"column:id" json:"id,string"`
	AuditTaskId     int64           `gorm:"column:audit_task_id" json:"auditTaskId,string"`
	Statement       string          `gorm:"column:statement;" json:"statement"`                               // 关联的脚本ID
	SQLType         SQLType         `gorm:"column:sql_type;" json:"sqlType"`                                  // SQL类型(DDL/DML/DQL/DCL)
	TableName       string          `gorm:"column:table_name" json:"tableName,omitempty"`                     // 涉及的表名
	DatabaseName    string          `gorm:"column:database_name" json:"databaseName,omitempty"`               // 涉及的数据库名
	AffectedRows    int64           `gorm:"column:affected_rows" json:"affectedRows,omitempty"`               // 预估影响行数
	ExecutionTime   int64           `gorm:"column:execution_time" json:"executionTime"`                       // 执行耗时(毫秒)
	RiskLevel       RiskLevel       `gorm:"column:risk_level" json:"riskLevel,omitempty"`                     // 风险等级
	AuditStatus     AuditStatus     `gorm:"column:audit_status;default:'PENDING'" json:"auditStatus"`         // 审核状态
	ExecutionStatus ExecutionStatus `gorm:"column:execution_status;default:'PENDING'" json:"executionStatus"` // 执行状态
	ExecutionResult string          `gorm:"column:execution_result" json:"executionResult,omitempty"`         // 执行结果
	AuditResult     string          `gorm:"column:audit_result;type:text" json:"auditResult,omitempty"`       // 规则审核结果
	AuditedBy       string          `gorm:"column:audited_by" json:"auditedBy,omitempty"`                     // 审核人
	AuditedTime     *time.Time      `gorm:"column:audited_time" json:"auditedTime,omitempty"`                 // 审核时间
	ExecutedBy      string          `gorm:"column:executed_by" json:"executedBy,omitempty"`                   // 执行人
	ExecutedTime    *time.Time      `gorm:"column:executed_time" json:"executedTime,omitempty"`               // 执行时间
	ExecutionTaskId int64           `gorm:"column:execution_task_id" json:"executionTaskId,string,omitempty"` // 本次执行任务ID
	CreatedBy       string          `gorm:"column:created_by;not null" json:"createdBy"`                      // 创建人
	CreatedTime     time.Time       `gorm:"column:created_time;autoCreateTime" json:"createdTime"`            // 创建时间
}

// AuditRunRequest 运行规则审核的请求。
type AuditRunRequest struct {
	AuditTaskId int64 `json:"auditTaskId,string" binding:"required"`
}

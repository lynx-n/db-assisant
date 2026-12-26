package model

type AccountQueryRequest struct {
	InstanceID      string `json:"instanceId" binding:"required"`      // 实例ID
	AccountType     string `json:"accountType"`                        // 账号类型
	AccountCategory string `json:"accountCategory" binding:"required"` // 账号种类
	Page            int    `json:"page" binding:"required"`            // 页码
	PageSize        int    `json:"pageSize" binding:"required"`
}

type AccountExistRequest struct {
	InstanceID  string `json:"instanceId" binding:"required"`  // 实例ID
	AccountType string `json:"accountType" binding:"required"` // 账号类型
	Username    string `json:"username" binding:"required"`    // 用户名
	Host        string `json:"host" binding:"required"`        // 主机
}

type AccountCreateRequest struct {
	InstanceID       string `json:"instanceId" binding:"required"`      // 实例ID
	AccountType      string `json:"accountType" binding:"required"`     // 账号类型
	AccountCategory  string `json:"accountCategory" binding:"required"` // 账号类型
	Username         string `json:"username" binding:"required"`        // 用户名
	SchemaName       string `json:"schemaName" `                        // schema名称
	Host             string `json:"host" binding:"required"`            // 主机
	EncryptionPlugin string `json:"encryptionPlugin"`                   // 加密plugin
	Password         string `json:"password"`                           // 密码
}

type AccountRotationRequest struct {
	ID             string `json:"id" binding:"required"`
	RotationMonths int    `json:"rotationMonths" binding:"required"`
}

type SystemAccountEnsureRequest struct {
	InstanceID string `json:"instanceId" binding:"required"`
}

type AccountUpdateRequest struct {
	ID        string `json:"id" binding:"required"`
	Password  string `json:"password"`
	Lifecycle string `json:"lifecycle"`
}

type AccountGrantRequest struct {
	InstanceID       string   `json:"instanceId" binding:"required"` // 实例ID
	Username         string   `json:"username" binding:"required"`   // 用户名
	SchemaName       string   `json:"schemaName" `                   // schema名称
	Host             string   `json:"host" binding:"required"`       // 主机
	GlobalPrivileges []string `json:"globalPrivileges"`              // 全局权限
	SchemaPrivileges []string `json:"schemaPrivileges"`              // schema权限
}

type InstanceRequest struct {
	Page         int      `json:"page"`
	PageSize     int      `json:"pageSize"`
	InstanceIDs  []string `json:"instanceIds"`
	DBType       string   `json:"dbType"`
	IP           string   `json:"ip"`
	Port         int      `json:"port"`
	Version      string   `json:"version"`
	InstanceName string   `json:"instanceName"`
	Status       string   `json:"status"`
	// Keyword 模糊匹配：平台 ID / 云实例 ID / 实例名称
	Keyword   string `json:"keyword"`
	ProjectID int64  `json:"-"`
}

type MetaRequest struct {
	InstanceID string `json:"instanceId"`
	SchemaName string `json:"schemaName"`
	TableName  string `json:"tableName"`
}

type TableMetaRequest struct {
	InstanceID string `json:"instanceId"`
	SchemaName string `json:"schemaName"`
	TableName  string `json:"tableName"`
}

type ColumnMetaRequest struct {
	InstanceID string `json:"instanceId" binding:"required"`
	SchemaName string `json:"schemaName" binding:"required"`
	TableName  string `json:"tableName" binding:"required"`
}

type IndexMetaRequest struct {
	InstanceID string `json:"instanceId" binding:"required"`
	SchemaName string `json:"schemaName" binding:"required"`
	TableName  string `json:"tableName" binding:"required"`
}

type SchemaMetaRequest struct {
	InstanceID string `json:"instanceId"`
}

type ViewMetaRequest struct {
	InstanceID string `json:"instanceId" binding:"required"`
	SchemaName string `json:"schemaName" binding:"required"`
}

type FunctionMetaRequest struct {
	InstanceID string `json:"instanceId" binding:"required"`
	SchemaName string `json:"schemaName" binding:"required"`
}

type TriggerMetaRequest struct {
	InstanceID string `json:"instanceId" binding:"required"`
	SchemaName string `json:"schemaName" binding:"required"`
}

type ProcedureMetaRequest struct {
	InstanceID string `json:"instanceId" binding:"required"`
	SchemaName string `json:"schemaName" binding:"required"`
}

type PermissionMetaRequest struct {
	// 添加权限元数据查询所需字段
}

type TableStructureMetaRequest struct {
	InstanceID string `json:"instanceId" binding:"required"`
	SchemaName string `json:"schemaName" binding:"required"`
	TableName  string `json:"tableName" binding:"required"`
}

// SchemaCreateRequest 创建 Schema 请求结构体
type SchemaCreateRequest struct {
	InstanceID string `json:"instanceId" binding:"required"`
	SchemaName string `json:"schemaName" binding:"required"`
	Charset    string `json:"charset"`   // 字符集
	Collation  string `json:"collation"` // 排序规则
}

// SchemaUpdateRequest 修改 Schema 字符集/排序规则
type SchemaUpdateRequest struct {
	ID        string `json:"id" binding:"required"`
	Charset   string `json:"charset" binding:"required"`
	Collation string `json:"collation" binding:"required"`
}

type SysConfigRequest struct {
	ConfigModel string `json:"config_model"`
	ConfigCode  string `json:"config_code"`
}

type AccountPrivilegeRequest struct {
	InstanceID string `json:"instanceId" form:"instanceId" binding:"required"`
	SchemaName string `json:"schemaName" form:"schemaName"`
	Username   string `json:"username" form:"username" binding:"required"`
	Host       string `json:"host" form:"host" binding:"required"`
}

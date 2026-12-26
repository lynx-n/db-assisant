package models

// SaveSQLRequest 保存SQL请求
type SaveSQLRequest struct {
	Title      string `json:"title" binding:"required"`
	Content    string `json:"content" binding:"required"`
	Scope      string `json:"scope" binding:"required"` // 'current' 或 'all'
	InstanceID string `json:"instanceId"`               // 如果scope为'current'则必填
	SchemaName string `json:"schemaName"`               // 如果scope为'current'则必填
}

// UpdateSQLRequest 更新SQL请求
type UpdateSQLRequest struct {
	ID      string `json:"id" binding:"required"`
	Title   string `json:"title" binding:"required"`
	Content string `json:"content" binding:"required"`
	Scope   string `json:"scope" binding:"required"` // 'current' 或 'all'
}

// DeleteSQLRequest 删除SQL请求
type DeleteSQLRequest struct {
	ID string `json:"id" binding:"required"`
}

// QueryHistoryRequest 查询历史记录请求
type QueryHistoryRequest struct {
	InstanceID string `form:"instanceId" binding:"required"`
	SchemaName string `form:"schemaName"`
	Page       int    `form:"page" binding:"required"`
	PageSize   int    `form:"pageSize" binding:"required"`
}

// KillSessionRequest 终止会话请求
type KillSessionRequest struct {
	InstanceID string `json:"instanceId" binding:"required"`
	SessionId  string `json:"sessionId" binding:"required"`
}

// ExecutionPlanRequest 执行计划请求
type ExecutionPlanRequest struct {
	InstanceID string `json:"instanceId" binding:"required"`
	SchemaName string `json:"schemaName" binding:"required"`
	SQL        string `json:"sql" binding:"required"`
}

// AddHistoryRequest 添加查询历史记录请求
type AddHistoryRequest struct {
	InstanceID  string  `json:"instanceId" binding:"required"`
	SchemaName  string  `json:"schemaName" binding:"required"`
	SQL         string  `json:"sql" binding:"required"`
	Status      string  `json:"status" binding:"required"` // success, error, running
	Result      string  `json:"result"`                    // 简短结果描述
	ExecuteTime float64 `json:"executeTime"`               // 执行时间（秒）
}

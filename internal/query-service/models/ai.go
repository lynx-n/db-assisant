package models

// AISQLRequest 中文转 SQL 请求
type AISQLRequest struct {
	InstanceID string `json:"instanceId" binding:"required"`
	SchemaName string `json:"schemaName" binding:"required"`
	Question   string `json:"question" binding:"required"`
	TableName  string `json:"tableName"` // 可选：优先提供字段信息的表
}

// AISQLResponse 中文转 SQL 结果
type AISQLResponse struct {
	SQL         string   `json:"sql"`
	Explanation string   `json:"explanation,omitempty"`
	Tables      []string `json:"tables,omitempty"`
	Warning     string   `json:"warning,omitempty"`
	Model       string   `json:"model,omitempty"`
}

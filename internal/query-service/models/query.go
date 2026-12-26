package models

import (
	"github.com/emirpasic/gods/maps/linkedhashmap"
	"time"
)

// QueryRequest 查询请求参数
type QueryRequest struct {
	InstanceID string `json:"instanceId" binding:"required"`
	SchemaName string `json:"schemaName" binding:"required"`
	SQL        string `json:"sql" binding:"required"`
	Timeout    int    `json:"timeout"` // 超时时间，单位毫秒，可选
}

// QueryResponse 查询结果响应
type QueryResponse struct {
	Result      []linkedhashmap.Map `json:"result"`      // 结果
	ExecuteTime float64             `json:"executeTime"` // 执行时间（秒）
	Message     string              `json:"message"`     // 消息
}

// ExecutionPlanItem 执行计划项
type ExecutionPlanItem struct {
	ID           int     `json:"id"`
	SelectType   string  `json:"selectType"`
	Table        string  `json:"table"`
	Type         string  `json:"type"`
	PossibleKeys string  `json:"possibleKeys"`
	Key          string  `json:"key"`
	KeyLen       string  `json:"keyLen"`
	Ref          string  `json:"ref"`
	Rows         int     `json:"rows"`
	Filtered     float64 `json:"filtered"`
	Extra        string  `json:"extra"`
}

// SavedSQL 保存的SQL
type SavedSQL struct {
	ID         string    `json:"id"`
	Title      string    `json:"title" binding:"required"`
	Content    string    `json:"content" binding:"required"`
	Scope      string    `json:"scope" binding:"required"` // 'current' 或 'all'
	InstanceID string    `json:"instanceId"`               // 如果scope为'current'则必填
	SchemaName string    `json:"schemaName"`               // 如果scope为'current'则必填
	CreateTime time.Time `json:"createTime"`
	UpdateTime time.Time `json:"updateTime"`
}

// QueryHistory 查询历史记录
type QueryHistory struct {
	ID          string    `json:"id"`
	InstanceID  string    `json:"instanceId"`
	SchemaName  string    `json:"schemaName"`
	SQL         string    `json:"sql"`
	Status      string    `json:"status"` // success, error, running
	Result      string    `json:"result"` // 简短结果描述
	ExecuteTime float64   `json:"executeTime"`
	CreateTime  time.Time `json:"createTime"`
}

// QueryHistoryResponse 查询历史记录响应
type QueryHistoryResponse struct {
	Total   int64          `json:"total"`
	Records []QueryHistory `json:"records"`
}

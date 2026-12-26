package models

import (
	"time"
)

// 操作类型常量
const (
	OperationTypeCreate = "create" // 创建
	OperationTypeRead   = "read"   // 读取
	OperationTypeUpdate = "update" // 更新
	OperationTypeDelete = "delete" // 删除
	OperationTypeLogin  = "login"  // 登录
	OperationTypeLogout = "logout" // 登出
	OperationTypeExport = "export" // 导出
	OperationTypeImport = "import" // 导入
	OperationTypeQuery  = "query"  // 查询
	OperationTypeOther  = "other"  // 其他
)

// 操作结果常量
const (
	OperationResultSuccess = "success" // 成功
	OperationResultFailed  = "failed"  // 失败
)

// 操作日志请求参数
type OperationLogRequest struct {
	Page      int    `form:"page" binding:"required"`     // 页码
	PageSize  int    `form:"pageSize" binding:"required"` // 每页数量
	Module    string `form:"module"`                      // 模块
	Type      string `form:"type"`                        // 操作类型
	Username  string `form:"username"`                    // 用户名
	Result    string `form:"result"`                      // 操作结果
	StartTime string `form:"startTime"`                   // 开始时间
	EndTime   string `form:"endTime"`                     // 结束时间
}

// 操作日志
type OperationLog struct {
	ID          string    `json:"id"`                    // 日志ID
	Username    string    `json:"username"`              // 用户名
	Module      string    `json:"module"`                // 模块
	Type        string    `json:"type"`                  // 操作类型
	Action      string    `json:"action"`                // 操作动作
	Content     string    `json:"content"`               // 操作内容
	Result      string    `json:"result"`                // 操作结果
	IP          string    `json:"ip"`                    // 操作IP
	UserAgent   string    `json:"userAgent"`             // 浏览器代理
	RequestPath string    `json:"requestPath"`           // 请求路径
	RequestData string    `json:"requestData,omitempty"` // 请求数据（可选）
	CreateTime  time.Time `json:"createTime"`            // 创建时间
}

// 添加操作日志请求
type AddOperationLogRequest struct {
	Username    string `json:"username"`              // 用户名
	Module      string `json:"module"`                // 模块
	Type        string `json:"type"`                  // 操作类型
	Action      string `json:"action"`                // 操作动作
	Content     string `json:"content"`               // 操作内容
	Result      string `json:"result"`                // 操作结果
	IP          string `json:"ip"`                    // 操作IP
	UserAgent   string `json:"userAgent"`             // 浏览器代理
	RequestPath string `json:"requestPath"`           // 请求路径
	RequestData string `json:"requestData,omitempty"` // 请求数据（可选）
}

// 操作日志响应
type OperationLogResponse struct {
	Total   int64          `json:"total"`   // 总数
	Records []OperationLog `json:"records"` // 记录
}

// 删除操作日志请求
type DeleteOperationLogRequest struct {
	Ids []string `json:"ids" binding:"required"` // 日志ID列表
}

// 导出操作日志请求
type ExportOperationLogRequest struct {
	Ids []string `json:"ids"` // 日志ID列表，为空表示导出所有
}

package logger

import (
	"DBAssistant/internal/log-service/models"
	"DBAssistant/internal/log-service/service"
	"log"
)

// OperationLogger 操作日志记录器
type OperationLogger struct {
	logService service.OperationLogService
	module     string
}

// NewOperationLogger 创建操作日志记录器
func NewOperationLogger(module string) *OperationLogger {
	return &OperationLogger{
		logService: service.NewOperationLogService(),
		module:     module,
	}
}

// LogOperation 记录操作
func (l *OperationLogger) LogOperation(username, operationType, action, content, result, ip, userAgent, requestPath string, requestData interface{}) {
	// 处理请求数据
	var requestDataStr string
	if requestData != nil {
		switch v := requestData.(type) {
		case string:
			requestDataStr = v
		default:
			// 对于其他类型，可以添加序列化逻辑
			requestDataStr = ""
		}
	}

	// 创建操作日志请求
	req := &models.AddOperationLogRequest{
		Username:    username,
		Module:      l.module,
		Type:        operationType,
		Action:      action,
		Content:     content,
		Result:      result,
		IP:          ip,
		UserAgent:   userAgent,
		RequestPath: requestPath,
		RequestData: requestDataStr,
	}

	// 异步记录操作日志
	go func() {
		_, err := l.logService.AddOperationLog(req)
		if err != nil {
			log.Printf("记录操作日志失败: %v", err)
		}
	}()
}

// LogCreate 记录创建操作
func (l *OperationLogger) LogCreate(username, action, content, result, ip, userAgent, requestPath string, requestData interface{}) {
	l.LogOperation(username, models.OperationTypeCreate, action, content, result, ip, userAgent, requestPath, requestData)
}

// LogRead 记录读取操作
func (l *OperationLogger) LogRead(username, action, content, result, ip, userAgent, requestPath string, requestData interface{}) {
	l.LogOperation(username, models.OperationTypeRead, action, content, result, ip, userAgent, requestPath, requestData)
}

// LogUpdate 记录更新操作
func (l *OperationLogger) LogUpdate(username, action, content, result, ip, userAgent, requestPath string, requestData interface{}) {
	l.LogOperation(username, models.OperationTypeUpdate, action, content, result, ip, userAgent, requestPath, requestData)
}

// LogDelete 记录删除操作
func (l *OperationLogger) LogDelete(username, action, content, result, ip, userAgent, requestPath string, requestData interface{}) {
	l.LogOperation(username, models.OperationTypeDelete, action, content, result, ip, userAgent, requestPath, requestData)
}

// LogLogin 记录登录操作
func (l *OperationLogger) LogLogin(username, content, result, ip, userAgent string) {
	l.LogOperation(username, models.OperationTypeLogin, "登录", content, result, ip, userAgent, "/login", nil)
}

// LogLogout 记录登出操作
func (l *OperationLogger) LogLogout(username, content, result, ip, userAgent string) {
	l.LogOperation(username, models.OperationTypeLogout, "登出", content, result, ip, userAgent, "/logout", nil)
}

// LogExport 记录导出操作
func (l *OperationLogger) LogExport(username, action, content, result, ip, userAgent, requestPath string, requestData interface{}) {
	l.LogOperation(username, models.OperationTypeExport, action, content, result, ip, userAgent, requestPath, requestData)
}

// LogImport 记录导入操作
func (l *OperationLogger) LogImport(username, action, content, result, ip, userAgent, requestPath string, requestData interface{}) {
	l.LogOperation(username, models.OperationTypeImport, action, content, result, ip, userAgent, requestPath, requestData)
}

// LogQuery 记录查询操作
func (l *OperationLogger) LogQuery(username, action, content, result, ip, userAgent, requestPath string, requestData interface{}) {
	l.LogOperation(username, models.OperationTypeQuery, action, content, result, ip, userAgent, requestPath, requestData)
}

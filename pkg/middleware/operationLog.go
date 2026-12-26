package middleware

import (
	"DBAssistant/internal/log-service/models"
	"DBAssistant/internal/log-service/service"
	"bytes"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

// 请求内容缓存
type bodyLogWriter struct {
	gin.ResponseWriter
	body *bytes.Buffer
}

// 重写Write方法，同时将响应内容写入缓存
func (w bodyLogWriter) Write(b []byte) (int, error) {
	w.body.Write(b)
	return w.ResponseWriter.Write(b)
}

// OperationLogConfig 操作日志中间件配置
type OperationLogConfig struct {
	// 模块名称
	Module string
	// 是否记录请求内容
	LogRequestBody bool
	// 是否记录响应内容
	LogResponseBody bool
	// 忽略的路径前缀
	IgnorePaths []string
	// 操作类型映射函数，根据请求方法和路径映射操作类型
	// 默认根据HTTP方法映射: GET->read, POST->create, PUT->update, DELETE->delete
	TypeMapper func(method, path string) string
	// 操作动作映射函数，根据请求方法和路径映射操作动作
	// 默认使用路径的最后一段作为操作动作
	ActionMapper func(method, path string) string
	// 内容描述映射函数，根据请求方法和路径映射操作内容
	// 默认为空
	ContentMapper func(method, path string, req interface{}) string
}

// OperationLog 操作日志中间件
func OperationLog(config OperationLogConfig) gin.HandlerFunc {
	// 创建操作日志服务
	logService := service.NewOperationLogService()

	// 默认的操作类型映射函数
	if config.TypeMapper == nil {
		config.TypeMapper = func(method, path string) string {
			switch method {
			case http.MethodGet:
				return models.OperationTypeRead
			case http.MethodPost:
				return models.OperationTypeCreate
			case http.MethodPut, http.MethodPatch:
				return models.OperationTypeUpdate
			case http.MethodDelete:
				return models.OperationTypeDelete
			default:
				return models.OperationTypeOther
			}
		}
	}

	// 默认的操作动作映射函数
	if config.ActionMapper == nil {
		config.ActionMapper = func(method, path string) string {
			parts := strings.Split(path, "/")
			if len(parts) > 0 {
				return parts[len(parts)-1]
			}
			return path
		}
	}

	// 默认的内容描述映射函数
	if config.ContentMapper == nil {
		config.ContentMapper = func(method, path string, req interface{}) string {
			return ""
		}
	}

	return func(c *gin.Context) {
		// 检查是否忽略当前路径
		for _, ignorePath := range config.IgnorePaths {
			if strings.HasPrefix(c.Request.URL.Path, ignorePath) {
				c.Next()
				return
			}
		}

		// 记录开始时间
		startTime := time.Now()

		// 获取请求体
		var requestBody []byte
		if config.LogRequestBody && c.Request.Body != nil {
			var err error
			requestBody, err = io.ReadAll(c.Request.Body)
			if err == nil {
				// 重新设置请求体
				c.Request.Body = io.NopCloser(bytes.NewBuffer(requestBody))
			}
		}

		// 获取用户信息
		username := "unknown"
		if userClaims, exists := c.Get("user"); exists {
			// 根据您的用户认证系统调整此处代码
			if claims, ok := userClaims.(map[string]interface{}); ok {
				if name, exists := claims["username"]; exists {
					username = name.(string)
				}
			}
		}

		// 包装响应体写入器
		blw := &bodyLogWriter{body: bytes.NewBufferString(""), ResponseWriter: c.Writer}
		c.Writer = blw

		// 处理请求
		c.Next()

		// 记录结果
		result := models.OperationResultSuccess
		if c.Writer.Status() >= 400 {
			result = models.OperationResultFailed
		}

		// 获取请求数据
		var requestData string
		if config.LogRequestBody && len(requestBody) > 0 {
			requestData = string(requestBody)
		}

		// 获取操作类型和动作
		operationType := config.TypeMapper(c.Request.Method, c.Request.URL.Path)
		action := config.ActionMapper(c.Request.Method, c.Request.URL.Path)

		// 解析请求体为接口类型
		var reqInterface interface{}
		if len(requestBody) > 0 {
			json.Unmarshal(requestBody, &reqInterface)
		}

		// 获取内容描述
		content := config.ContentMapper(c.Request.Method, c.Request.URL.Path, reqInterface)

		// 创建操作日志
		logReq := &models.AddOperationLogRequest{
			Username:    username,
			Module:      config.Module,
			Type:        operationType,
			Action:      action,
			Content:     content,
			Result:      result,
			IP:          c.ClientIP(),
			UserAgent:   c.Request.UserAgent(),
			RequestPath: c.Request.URL.Path,
			RequestData: requestData,
		}

		// 异步记录操作日志
		go func() {
			_, err := logService.AddOperationLog(logReq)
			if err != nil {
				log.Printf("记录操作日志失败: %v", err)
			}
		}()
	}
}

package middleware

import (
	"log/slog"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"DBAssistant/pkg/middlerware/authz"
)

// RequestLogMiddleware 输出结构化访问日志，携带 requestID/traceID、用户和项目作用域。
// 不记录请求体和 query，避免密码、AK/SK 等敏感信息进入运行日志。
func RequestLogMiddleware(logger *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		requestID := c.GetHeader("X-Request-Id")
		if requestID == "" {
			requestID = uuid.NewString()
		}
		c.Set("requestId", requestID)
		c.Header("X-Request-Id", requestID)
		started := time.Now()
		c.Next()

		identity, _ := authz.IdentityFromContext(c)
		actor := c.GetString("username")
		if identity != nil && identity.Username != "" {
			actor = identity.Username
		}
		logger.Info("http_request",
			"method", c.Request.Method,
			"path", c.Request.URL.Path,
			"status", c.Writer.Status(),
			"duration_ms", time.Since(started).Milliseconds(),
			"request_id", requestID,
			"trace_id", requestID,
			"actor", actor,
			"project_id", authz.ProjectIDFromContext(c),
			"ip", c.ClientIP(),
		)
	}
}

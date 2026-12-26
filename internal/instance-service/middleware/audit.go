package middleware

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	model "DBAssistant/internal/instance-service/models"
	"DBAssistant/internal/instance-service/service"
	"DBAssistant/pkg/middlerware/authz"
)

// AuditMiddleware 只记录有副作用的请求。
// 请求体不落库，避免密码、AK/SK 等敏感信息进入审计表。
func AuditMiddleware(audit service.AuditLogService) gin.HandlerFunc {
	return func(c *gin.Context) {
		requestID := c.GetString("requestId")
		if requestID == "" {
			requestID = c.GetHeader("X-Request-Id")
		}
		if requestID == "" {
			requestID = uuid.NewString()
		}
		c.Set("requestId", requestID)
		c.Header("X-Request-Id", requestID)
		started := time.Now()
		c.Next()
		if !shouldAudit(c) {
			return
		}

		plane := model.AuditPlaneTenant
		if strings.HasPrefix(c.Request.URL.Path, "/tenant/api/v1/system/") {
			plane = model.AuditPlaneAdmin
		}
		result := model.AuditResultSuccess
		if c.Writer.Status() >= http.StatusBadRequest {
			result = model.AuditResultFailed
		}
		resourceType, action := auditAction(c.Request.Method, c.Request.URL.Path)
		detail, _ := json.Marshal(map[string]string{"query": c.Request.URL.RawQuery})
		entry := &model.AuditLog{
			Plane:        plane,
			ProjectID:    authz.ProjectIDFromContext(c),
			ActorID:      c.GetInt64("userId"),
			ActorName:    c.GetString("username"),
			Action:       action,
			ResourceType: resourceType,
			ResourceID:   resourceID(c),
			Method:       c.Request.Method,
			Path:         c.Request.URL.Path,
			Result:       result,
			StatusCode:   c.Writer.Status(),
			DurationMS:   time.Since(started).Milliseconds(),
			IP:           c.ClientIP(),
			UserAgent:    c.Request.UserAgent(),
			RequestID:    requestID,
			TraceID:      requestID,
			DetailJSON:   string(detail),
		}
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		if err := audit.RecordLog(ctx, entry); err != nil {
			log.Printf("写入审计日志失败: %v", err)
		}
	}
}

func shouldAudit(c *gin.Context) bool {
	method := c.Request.Method
	if method == http.MethodGet || method == http.MethodHead || method == http.MethodOptions {
		return false
	}
	path := c.Request.URL.Path
	if strings.HasSuffix(path, "/list") || strings.Contains(path, "/meta") ||
		strings.HasSuffix(path, "/query") || strings.HasSuffix(path, "/options") {
		return false
	}
	return true
}

func auditAction(method, path string) (string, string) {
	resource := "unknown"
	segments := strings.Split(strings.Trim(path, "/"), "/")
	for i, segment := range segments {
		if segment == "v1" && i+1 < len(segments) {
			resource = segments[i+1]
			break
		}
	}
	if strings.Contains(path, "/system/jobs") {
		resource = "scheduled_job"
	}
	action := strings.ToLower(method)
	switch {
	case strings.HasSuffix(path, "/grant"):
		action = "grant"
	case strings.HasSuffix(path, "/rotate"):
		action = "rotate"
	case strings.HasSuffix(path, "/sync"):
		action = "sync"
	case strings.HasSuffix(path, "/ensure"):
		action = "ensure"
	case strings.HasSuffix(path, "/rotation"):
		action = "rotation"
	case strings.HasSuffix(path, "/run"):
		action = "run"
	case strings.HasSuffix(path, "/operation"):
		action = "operate"
	case strings.Contains(path, "/provision") && method == http.MethodPost && !strings.HasSuffix(path, "/options"):
		action = "create"
	case method == http.MethodPost:
		action = "create"
	case method == http.MethodPut:
		action = "update"
	case method == http.MethodDelete:
		action = "delete"
	}
	return resource, resource + "." + action
}

func resourceID(c *gin.Context) string {
	for _, key := range []string{"id", "instanceId", "taskId", "accountId"} {
		if value := c.Param(key); value != "" {
			return value
		}
	}
	return ""
}

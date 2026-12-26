package middleware

import (
	"DBAssistant/internal/aim-service/models"
	"DBAssistant/internal/aim-service/service"
	"errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

// RBAC权限验证中间件配置
type RBACConfig struct {
	// RBAC服务
	RBACService service.RBACService
	// 项目ID获取函数，从请求中获取项目ID
	ProjectIdGetter func(c *gin.Context) (string, error)
	// 用户ID获取函数，从请求上下文中获取当前用户ID
	UserIdGetter func(c *gin.Context) (string, error)
	// 忽略路径前缀，这些路径不做权限验证
	IgnorePaths []string
	// 权限编码映射函数，根据请求方法和路径映射到权限编码
	PermissionMapper func(method, path string) string
}

// RBAC 权限验证中间件
func RBAC(config RBACConfig) gin.HandlerFunc {
	return func(c *gin.Context) {
		// 检查是否忽略当前路径
		for _, ignorePath := range config.IgnorePaths {
			if strings.HasPrefix(c.Request.URL.Path, ignorePath) {
				c.Next()
				return
			}
		}

		// 从请求中获取项目ID
		projectId, err := config.ProjectIdGetter(c)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "获取项目ID失败: " + err.Error()})
			c.Abort()
			return
		}

		// 从上下文中获取用户ID
		userId, err := config.UserIdGetter(c)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "获取用户ID失败: " + err.Error()})
			c.Abort()
			return
		}

		// 获取当前请求需要的权限编码
		permissionCode := config.PermissionMapper(c.Request.Method, c.Request.URL.Path)
		if permissionCode == "" {
			// 未设置权限编码，默认放行
			c.Next()
			return
		}

		// 检查用户是否有权限
		checkReq := &models.CheckPermissionRequest{
			UserID:     userId,
			ProjectID:  projectId,
			Permission: permissionCode,
		}

		checkResp, err := config.RBACService.CheckPermission(checkReq)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "权限检查失败: " + err.Error()})
			c.Abort()
			return
		}

		if !checkResp.HasPermission {
			c.JSON(http.StatusForbidden, gin.H{"error": "没有访问权限"})
			c.Abort()
			return
		}

		// 有权限，继续处理请求
		c.Next()
	}
}

// DefaultProjectIDGetter 默认的项目ID获取函数
// 从请求头、URL参数或表单数据中获取项目ID
func DefaultProjectIdGetter(c *gin.Context) (string, error) {
	// 从请求头中获取
	projectId := c.GetHeader("X-Project-Id")
	if projectId != "" {
		return projectId, nil
	}

	// 从URL参数中获取
	projectId = c.Query("projectId")
	if projectId != "" {
		return projectId, nil
	}

	// 从表单数据中获取
	projectId = c.PostForm("projectId")
	if projectId != "" {
		return projectId, nil
	}

	// 从请求体JSON中获取
	var jsonData map[string]interface{}
	if err := c.ShouldBindJSON(&jsonData); err == nil {
		if val, ok := jsonData["projectId"]; ok {
			if projectId, ok := val.(string); ok {
				return projectId, nil
			}
		}
	}

	return "", errors.New("项目ID不存在")
}

// DefaultUserIDGetter 默认的用户ID获取函数
// 从上下文中获取当前用户ID
func DefaultUserIdGetter(c *gin.Context) (string, error) {
	// 从上下文中获取用户信息
	userObj, exists := c.Get("user")
	if !exists {
		return "", errors.New("用户未登录")
	}

	// 尝试获取用户ID
	if user, ok := userObj.(map[string]interface{}); ok {
		if id, exists := user["id"]; exists {
			if userId, ok := id.(string); ok {
				return userId, nil
			}
		}
	}

	if user, ok := userObj.(models.User); ok {
		return user.ID, nil
	}

	return "", errors.New("无法获取用户ID")
}

// DefaultPermissionMapper 默认的权限编码映射函数
// 根据请求方法和路径映射到权限编码
func DefaultPermissionMapper(method, path string) string {
	// 提取路径中的资源类型和操作
	parts := strings.Split(path, "/")
	if len(parts) < 3 {
		return ""
	}

	// 资源类型，例如：users, roles, permissions等
	resource := parts[len(parts)-2]
	if resource == "api" || resource == "v1" {
		resource = parts[len(parts)-1]
	}

	// 根据HTTP方法和资源类型生成权限编码
	var action string
	switch method {
	case http.MethodGet:
		action = "read"
	case http.MethodPost:
		action = "create"
	case http.MethodPut:
		action = "update"
	case http.MethodDelete:
		action = "delete"
	default:
		action = "other"
	}

	return resource + ":" + action
}

// 创建默认的RBAC中间件配置
func NewDefaultRBACConfig(rbacService service.RBACService) RBACConfig {
	return RBACConfig{
		RBACService:      rbacService,
		ProjectIdGetter:  DefaultProjectIdGetter,
		UserIdGetter:     DefaultUserIdGetter,
		IgnorePaths:      []string{"/api/rbac/login", "/api/health", "/api/docs"},
		PermissionMapper: DefaultPermissionMapper,
	}
}

// Package authz 提供 instance-service 对 IAM 的权限校验。
// 不把角色/权限写进业务 JWT，避免 token 续期时丢失授权信息。
package authz

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

const (
	accessTokenHeader = "Access_token"
	defaultServiceURL = "http://127.0.0.1:8084"
	cacheTTL          = 30 * time.Second
	httpTimeout       = 3 * time.Second
)

type Scope struct {
	ScopeType       string   `json:"scopeType"`
	ScopeId         int64    `json:"scopeId"`
	ScopeName       string   `json:"scopeName"`
	PermissionCodes []string `json:"permissionCodes"`
}

type Identity struct {
	UserID          int64    `json:"-"`
	Username        string   `json:"-"`
	IsPlatformAdmin bool     `json:"isPlatformAdmin"`
	PermissionCodes []string `json:"permissionCodes"`
	Scopes          []Scope  `json:"scopes"`
}

type Client struct {
	baseURL string
	http    *http.Client
	mu      sync.RWMutex
	cache   map[string]cacheEntry
}

type cacheEntry struct {
	identity *Identity
	expires  time.Time
}

func NewClient() *Client {
	baseURL := strings.TrimRight(os.Getenv("AUTH_SERVICE_URL"), "/")
	if baseURL == "" {
		baseURL = defaultServiceURL
	}
	return &Client{
		baseURL: baseURL,
		http:    &http.Client{Timeout: httpTimeout},
		cache:   make(map[string]cacheEntry),
	}
}

func (c *Client) Me(ctx context.Context, token, refreshToken string) (*Identity, error) {
	if strings.TrimSpace(token) == "" {
		return nil, errors.New("缺少访问令牌")
	}
	key := tokenKey(token)
	c.mu.RLock()
	entry, ok := c.cache[key]
	c.mu.RUnlock()
	if ok && time.Now().Before(entry.expires) {
		return entry.identity, nil
	}

	request, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+"/tenant/api/v1/auth/me", nil)
	if err != nil {
		return nil, err
	}
	request.Header.Set(accessTokenHeader, token)
	request.Header.Set("Refresh_token", refreshToken)
	response, err := c.http.Do(request)
	if err != nil {
		return nil, fmt.Errorf("读取 IAM 权限失败: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode == http.StatusUnauthorized {
		return nil, errors.New("登录已失效")
	}
	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("IAM 返回状态 %d", response.StatusCode)
	}

	var envelope struct {
		Code int      `json:"code"`
		Data Identity `json:"data"`
	}
	if err := json.NewDecoder(response.Body).Decode(&envelope); err != nil {
		return nil, fmt.Errorf("解析 IAM 权限失败: %w", err)
	}
	if envelope.Code != http.StatusOK && envelope.Code != 0 {
		return nil, errors.New("IAM 权限响应异常")
	}
	identity := &envelope.Data
	c.mu.Lock()
	c.cache[key] = cacheEntry{identity: identity, expires: time.Now().Add(cacheTTL)}
	// 简单清理，避免 token 轮换导致 map 无限增长。
	if len(c.cache) > 1024 {
		now := time.Now()
		for k, v := range c.cache {
			if now.After(v.expires) {
				delete(c.cache, k)
			}
		}
	}
	c.mu.Unlock()
	return identity, nil
}

func tokenKey(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

func IdentityFromContext(c *gin.Context) (*Identity, bool) {
	value, ok := c.Get("authzIdentity")
	if !ok {
		return nil, false
	}
	identity, ok := value.(*Identity)
	return identity, ok
}

// Context 在业务路由前加载 IAM 身份并校验项目作用域。
// 结果缓存 30 秒；租户切换项目时通过 X-Project-ID 传递上下文。
func Context(client *Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		identity, err := client.Me(c.Request.Context(), c.GetHeader(accessTokenHeader), c.GetHeader("Refresh_token"))
		if err != nil {
			abort(c, http.StatusUnauthorized, err.Error())
			return
		}
		projectID, _ := strconv.ParseInt(c.GetHeader("X-Project-Id"), 10, 64)
		if projectID > 0 && !identity.IsPlatformAdmin && !hasProject(identity, projectID) {
			abort(c, http.StatusForbidden, "没有该项目权限")
			return
		}
		c.Set("authzIdentity", identity)
		c.Set("authzProjectID", projectID)
		c.Next()
	}
}

func hasProject(identity *Identity, projectID int64) bool {
	for _, scope := range identity.Scopes {
		if scope.ScopeType == "project" && scope.ScopeId == projectID {
			return true
		}
	}
	return false
}

func ProjectIDFromContext(c *gin.Context) int64 {
	value, _ := c.Get("authzProjectID")
	projectID, _ := value.(int64)
	return projectID
}

// LoadIDentity 只加载身份，不校验权限；供租户面日志等接口使用。
func LoadIdentity(client *Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		identity, err := client.Me(c.Request.Context(), c.GetHeader(accessTokenHeader), c.GetHeader("Refresh_token"))
		if err != nil {
			abort(c, http.StatusUnauthorized, err.Error())
			return
		}
		c.Set("authzIdentity", identity)
		c.Next()
	}
}

// ProjectIDs 返回当前身份可访问的项目作用域。
func ProjectIDs(identity *Identity) []int64 {
	if identity == nil {
		return nil
	}
	seen := map[int64]bool{}
	result := make([]int64, 0)
	for _, scope := range identity.Scopes {
		if scope.ScopeType != "project" || seen[scope.ScopeId] {
			continue
		}
		seen[scope.ScopeId] = true
		result = append(result, scope.ScopeId)
	}
	return result
}

// RequirePlatformAdmin 管理面接口：只允许平台管理员。
func RequirePlatformAdmin(client *Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		identity, ok := IdentityFromContext(c)
		if !ok {
			var err error
			identity, err = client.Me(c.Request.Context(), c.GetHeader(accessTokenHeader), c.GetHeader("Refresh_token"))
			if err != nil {
				abort(c, http.StatusUnauthorized, err.Error())
				return
			}
			c.Set("authzIdentity", identity)
		}
		if !identity.IsPlatformAdmin {
			abort(c, http.StatusForbidden, "仅平台管理员可操作")
			return
		}
		c.Set("authzIdentity", identity)
		c.Next()
	}
}

// RequirePermission 管理面接口：平台管理员或拥有权限码的用户。
func RequirePermission(client *Client, permission string) gin.HandlerFunc {
	return func(c *gin.Context) {
		identity, ok := IdentityFromContext(c)
		if !ok {
			var err error
			identity, err = client.Me(c.Request.Context(), c.GetHeader(accessTokenHeader), c.GetHeader("Refresh_token"))
			if err != nil {
				abort(c, http.StatusUnauthorized, err.Error())
				return
			}
			c.Set("authzIdentity", identity)
		}
		if !identity.IsPlatformAdmin && !contains(identity.PermissionCodes, permission) {
			abort(c, http.StatusForbidden, "没有访问权限")
			return
		}
		c.Set("authzIdentity", identity)
		c.Next()
	}
}

func contains(values []string, target string) bool {
	for _, value := range values {
		if value == target {
			return true
		}
	}
	return false
}

func abort(c *gin.Context, status int, message string) {
	c.AbortWithStatusJSON(status, gin.H{"code": status, "msg": message, "data": nil})
}

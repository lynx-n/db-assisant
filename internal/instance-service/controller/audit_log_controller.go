package controller

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"DBAssistant/internal/instance-service/service"
	"DBAssistant/internal/instance-service/service/audit"
	"DBAssistant/pkg/middlerware/authz"
	response "DBAssistant/pkg/response"

	"github.com/gin-gonic/gin"
)

type AuditLogController struct {
	audit audit.AuditLogService
}

func NewAuditLogController() *AuditLogController {
	return &AuditLogController{audit: service.NewAuditLogService()}
}

// ListTenantLogs 租户面日志：只返回当前用户项目作用域内的 tenant plane 日志。
func (c *AuditLogController) ListTenantLogs(ctx *gin.Context) {
	query, err := parseAuditQuery(ctx)
	if err != nil {
		response.RespErr(ctx, http.StatusBadRequest, err)
		return
	}
	identity, _ := authz.IdentityFromContext(ctx)
	projectIDs := authz.ProjectIDs(identity)
	if projectID := authz.ProjectIDFromContext(ctx); projectID > 0 {
		projectIDs = []int64{projectID}
	}
	scope := service.AuditScope{ProjectIDs: projectIDs}
	logs, total, err := c.audit.ListLogs(ctx.Request.Context(), query, scope)
	if err != nil {
		response.RespErr(ctx, http.StatusInternalServerError, err)
		return
	}
	response.RespOKWithPage(ctx, http.StatusOK, logs, query.Page, query.PageSize, total)
}

// ListAdminLogs 管理面日志：管理员可看全部 plane。
func (c *AuditLogController) ListAdminLogs(ctx *gin.Context) {
	query, err := parseAuditQuery(ctx)
	if err != nil {
		response.RespErr(ctx, http.StatusBadRequest, err)
		return
	}
	logs, total, err := c.audit.ListLogs(ctx.Request.Context(), query, service.AuditScope{IsPlatformAdmin: true})
	if err != nil {
		response.RespErr(ctx, http.StatusInternalServerError, err)
		return
	}
	response.RespOKWithPage(ctx, http.StatusOK, logs, query.Page, query.PageSize, total)
}

func parseAuditQuery(ctx *gin.Context) (service.AuditLogQuery, error) {
	page, _ := strconv.Atoi(ctx.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(ctx.DefaultQuery("pageSize", "20"))
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 || pageSize > 200 {
		pageSize = 20
	}
	query := service.AuditLogQuery{
		Plane:    strings.TrimSpace(ctx.Query("plane")),
		Actor:    strings.TrimSpace(ctx.Query("actor")),
		Action:   strings.TrimSpace(ctx.Query("action")),
		Result:   strings.TrimSpace(ctx.Query("result")),
		Keyword:  strings.TrimSpace(ctx.Query("keyword")),
		Page:     page,
		PageSize: pageSize,
	}
	if from := ctx.Query("from"); from != "" {
		value, err := parseAuditTime(from)
		if err != nil {
			return query, err
		}
		query.From = &value
	}
	if to := ctx.Query("to"); to != "" {
		value, err := parseAuditTime(to)
		if err != nil {
			return query, err
		}
		query.To = &value
	}
	return query, nil
}

func parseAuditTime(value string) (time.Time, error) {
	for _, layout := range []string{time.RFC3339, "2006-01-02 15:04:05", "2006-01-02"} {
		if parsed, err := time.ParseInLocation(layout, value, time.Local); err == nil {
			return parsed, nil
		}
	}
	return time.Time{}, &time.ParseError{Layout: time.RFC3339, Value: value}
}

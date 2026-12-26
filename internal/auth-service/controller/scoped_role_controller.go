package controller

import (
	"DBAssistant/internal/auth-service/models"
	"DBAssistant/internal/auth-service/service"
	response "DBAssistant/pkg/response"
	"log"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type ScopedRoleController struct {
	scopedRoleService service.ScopedRoleService
}

func NewScopedRoleController() *ScopedRoleController {
	return &ScopedRoleController{
		scopedRoleService: service.NewScopedRoleService(),
	}
}

// AssignScopedRole 在组织节点上授予角色（POST /auth/user/role/scoped）
func (c *ScopedRoleController) AssignScopedRole(ctx *gin.Context) {
	var req models.AssignScopedRoleRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.RespErr(ctx, http.StatusBadRequest, err)
		return
	}

	grantedBy := currentUserId(ctx)
	log.Printf("AssignScopedRole: user=%d scope=%s/%d roles=%v by=%d",
		req.UserID, req.ScopeType, req.ScopeId, req.RoleIds, grantedBy)

	if err := c.scopedRoleService.AssignRoles(req.UserID, req.ScopeType, req.ScopeId, req.RoleIds, grantedBy); err != nil {
		response.RespErr(ctx, http.StatusBadRequest, err)
		return
	}
	response.RespOK(ctx, http.StatusOK, nil)
}

// RemoveScopedRole 移除某个作用域上的角色（DELETE /auth/user/role/scoped）
func (c *ScopedRoleController) RemoveScopedRole(ctx *gin.Context) {
	var req struct {
		UserID    int64  `json:"UserId" binding:"required"`
		ScopeType string `json:"ScopeType" binding:"required"`
		ScopeId   int64  `json:"ScopeId" binding:"required"`
		RoleId    int64  `json:"RoleId" binding:"required"`
	}
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.RespErr(ctx, http.StatusBadRequest, err)
		return
	}
	if err := c.scopedRoleService.RemoveRole(req.UserID, req.ScopeType, req.ScopeId, req.RoleId); err != nil {
		response.RespErr(ctx, http.StatusInternalServerError, err)
		return
	}
	response.RespOK(ctx, http.StatusOK, nil)
}

// MyScopes 当前登录用户在各界面的角色与权限（GET /auth/me/scopes）
func (c *ScopedRoleController) MyScopes(ctx *gin.Context) {
	userId := currentUserId(ctx)
	if userId == 0 {
		response.RespErr(ctx, http.StatusUnauthorized, "未登录")
		return
	}
	bindings, err := c.scopedRoleService.EffectiveBindings(userId)
	if err != nil {
		response.RespErr(ctx, http.StatusInternalServerError, err)
		return
	}
	response.RespOK(ctx, http.StatusOK, bindings)
}

// BindingsOfUser 管理员查看某用户的全部作用域（GET /auth/user/role/scopes?UserID=）
func (c *ScopedRoleController) BindingsOfUser(ctx *gin.Context) {
	var req struct {
		UserID int64 `form:"UserId" binding:"required"`
	}
	if err := ctx.ShouldBindQuery(&req); err != nil {
		response.RespErr(ctx, http.StatusBadRequest, err)
		return
	}
	bindings, err := c.scopedRoleService.EffectiveBindings(req.UserID)
	if err != nil {
		response.RespErr(ctx, http.StatusInternalServerError, err)
		return
	}
	response.RespOK(ctx, http.StatusOK, bindings)
}

// MembersOfOrg 某个组织节点下的成员与角色（GET /auth/organization/:id/members）
func (c *ScopedRoleController) MembersOfOrg(ctx *gin.Context) {
	id, err := strconv.ParseInt(ctx.Param("id"), 10, 64)
	if err != nil || id == 0 {
		response.RespErr(ctx, http.StatusBadRequest, "组织 id 无效")
		return
	}
	members, err := c.scopedRoleService.Members(service.ScopeOrganization, id)
	if err != nil {
		response.RespErr(ctx, http.StatusInternalServerError, err)
		return
	}
	response.RespOK(ctx, http.StatusOK, members)
}

// ListBindings 授权总览（GET /auth/role/binding）
func (c *ScopedRoleController) ListBindings(ctx *gin.Context) {
	var req models.ListRoleBindingRequest
	if err := ctx.ShouldBindQuery(&req); err != nil {
		response.RespErr(ctx, http.StatusBadRequest, err)
		return
	}
	rows, total, err := c.scopedRoleService.ListBindings(&req)
	if err != nil {
		response.RespErr(ctx, http.StatusInternalServerError, err)
		return
	}
	page := req.Page
	if page <= 0 {
		page = 1
	}
	pageSize := req.PageSize
	if pageSize <= 0 {
		pageSize = 10
	}
	response.RespOKWithPage(ctx, http.StatusOK, rows, page, pageSize, int(total))
}

// currentUserID 从中间件写入的上下文取当前用户 id（claims.ID 为 uint）
func currentUserId(ctx *gin.Context) int64 {
	raw, ok := ctx.Get("Id")
	if !ok {
		return 0
	}
	switch v := raw.(type) {
	case uint:
		return int64(v)
	case int64:
		return v
	case int:
		return int64(v)
	case float64:
		return int64(v)
	default:
		return 0
	}
}

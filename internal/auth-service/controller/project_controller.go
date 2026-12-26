package controller

import (
	"DBAssistant/internal/auth-service/models"
	"DBAssistant/internal/auth-service/service"
	response "DBAssistant/pkg/response"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type ProjectController struct {
	projectService service.ProjectService
	scopedRole     service.ScopedRoleService
}

func NewProjectController() *ProjectController {
	return &ProjectController{
		projectService: service.NewProjectService(),
		scopedRole:     service.NewScopedRoleService(),
	}
}

// List 项目列表（GET /auth/project）
func (c *ProjectController) List(ctx *gin.Context) {
	var req models.ListProjectRequest
	if err := ctx.ShouldBindQuery(&req); err != nil {
		response.RespErr(ctx, http.StatusBadRequest, err)
		return
	}
	items, total, err := c.projectService.List(&req)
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
	response.RespOKWithPage(ctx, http.StatusOK, items, page, pageSize, int(total))
}

// Create 新建项目（POST /auth/project）
func (c *ProjectController) Create(ctx *gin.Context) {
	var req models.CreateProjectRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.RespErr(ctx, http.StatusBadRequest, err)
		return
	}
	if req.CreatorId == 0 {
		req.CreatorId = currentUserId(ctx)
	}
	project, err := c.projectService.Create(&req)
	if err != nil {
		response.RespErr(ctx, http.StatusBadRequest, err)
		return
	}
	response.RespOK(ctx, http.StatusOK, project)
}

// Update 更新项目（PUT /auth/project）
func (c *ProjectController) Update(ctx *gin.Context) {
	var req models.UpdateProjectRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.RespErr(ctx, http.StatusBadRequest, err)
		return
	}
	if err := c.projectService.Update(&req); err != nil {
		response.RespErr(ctx, http.StatusBadRequest, err)
		return
	}
	response.RespOK(ctx, http.StatusOK, nil)
}

// Delete 归档/删除项目（DELETE /auth/project/:id）
func (c *ProjectController) Delete(ctx *gin.Context) {
	id, err := strconv.ParseInt(ctx.Param("id"), 10, 64)
	if err != nil || id == 0 {
		response.RespErr(ctx, http.StatusBadRequest, "项目 id 无效")
		return
	}
	if err := c.projectService.Delete(id); err != nil {
		response.RespErr(ctx, http.StatusBadRequest, err)
		return
	}
	response.RespOK(ctx, http.StatusOK, nil)
}

// Members 项目成员（GET /auth/project/:id/members）
func (c *ProjectController) Members(ctx *gin.Context) {
	id, err := strconv.ParseInt(ctx.Param("id"), 10, 64)
	if err != nil || id == 0 {
		response.RespErr(ctx, http.StatusBadRequest, "项目 id 无效")
		return
	}
	members, err := c.scopedRole.Members("project", id)
	if err != nil {
		response.RespErr(ctx, http.StatusInternalServerError, err)
		return
	}
	response.RespOK(ctx, http.StatusOK, members)
}

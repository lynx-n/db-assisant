package controller

import (
	"DBAssistant/internal/auth-service/models"
	"DBAssistant/internal/auth-service/service"
	"DBAssistant/pkg/constant"
	response "DBAssistant/pkg/response"
	"log"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type PermissionController struct {
	permissionService service.PermissionService
}

func NewPermissionController() *PermissionController {
	return &PermissionController{
		permissionService: service.NewPermissionService(),
	}
}

func (p *PermissionController) CreatePermission(c *gin.Context) {
	var req models.CreatePermissionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Printf("CreatePermission: failed to bind JSON: %v", err)
		response.RespErr(c, http.StatusBadRequest, err)
		return
	}

	log.Printf("CreatePermission: received create request: %+v", req)
	tenant, err := p.permissionService.CreatePermission(&req)
	if err != nil {
		log.Printf("CreatePermission: failed to create permission: %v", err)
		response.RespErr(c, http.StatusInternalServerError, err)
		return
	}
	response.RespOK(c, http.StatusCreated, tenant)
}

func (p *PermissionController) ListPermission(c *gin.Context) {
	var req models.ListPermissionRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		log.Printf("ListTeants: failed to bind query params: %v", err)
		response.RespErr(c, http.StatusBadRequest, err)
		return
	}

	log.Printf("ListPermission: querying permission with params: %+v", req)
	projects, total, err := p.permissionService.ListPermission(req)
	if err != nil {
		log.Printf("ListPermission: failed to query permissions: %v", err)
		response.RespErr(c, http.StatusInternalServerError, err)
		return
	}

	log.Printf("ListPermission: successfully retrieved %d permissions (total: %d)", len(projects), total)
	response.RespOKWithPage(c, http.StatusOK, projects, req.Page, req.PageSize, int(total))
}

// UpdateProject 更新项目
func (p *PermissionController) UpdatePermission(c *gin.Context) {
	var req models.UpdatePermissionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Printf("UpdatePermission: failed to bind JSON: %v", err)
		response.RespErr(c, http.StatusBadRequest, err)
		return
	}

	log.Printf("UpdatePermission: received update request for permission Id %v: %+v", req.ID, req)
	if err := p.permissionService.UpdatePermission(&req); err != nil {
		log.Printf("UpdatePermission: failed to update permission %v: %v", req.ID, err)
		response.RespErr(c, http.StatusInternalServerError, err)
		return
	}

	log.Printf("UpdateTenant: successfully updated permission %v", req.ID)
	response.RespOK(c, http.StatusOK, nil)
}

func (p *PermissionController) DeletePermission(c *gin.Context) {
	pid := c.Param("id")
	if pid == "" {
		log.Printf("DeletePrDeletePermission oject: empty id")
		response.RespErr(c, http.StatusBadRequest, constant.ErrProjectIdEmpty)
		return
	}
	id, err := strconv.ParseInt(pid, 10, 64)
	if err != nil {
		return
	}
	log.Printf("DeleteRolePermission : deleting permission %s", pid)
	if err := p.permissionService.DeletePermission(id); err != nil {
		log.Printf("DeleteRolePermission: failed to delete permission %s: %v", pid, err)
		response.RespErr(c, http.StatusInternalServerError, err)
		return
	}

	response.RespOK(c, http.StatusOK, nil)
}

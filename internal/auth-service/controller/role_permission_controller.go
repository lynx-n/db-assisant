package controller

import (
	"DBAssistant/internal/auth-service/models"
	"DBAssistant/internal/auth-service/service"
	response "DBAssistant/pkg/response"
	"github.com/gin-gonic/gin"
	"log"
	"net/http"
)

type RolePermissionController struct {
	rolePermissionService service.RolePermissionService
}

func NewRolePermissionController() *RolePermissionController {
	return &RolePermissionController{
		rolePermissionService: service.NewRolePermissionService(),
	}
}

func (p *RolePermissionController) AssignRolePermissions(c *gin.Context) {
	var req models.AssignRolePermissionsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Printf("AssignRolePermissions: failed to bind JSON: %v", err)
		response.RespErr(c, http.StatusBadRequest, err)
		return
	}

	log.Printf("AssignRolePermissions: received assign role permissions request: %+v", req)
	err := p.rolePermissionService.AssignPermissionsToRole(req.RoleId, req.PermissionIds)
	if err != nil {
		log.Printf("AssignRolePermissions: failed to assign permission: %v", err)
		response.RespErr(c, http.StatusInternalServerError, err)
		return
	}
	response.RespOK(c, http.StatusCreated, "")
}

func (p *RolePermissionController) ListRolePermission(c *gin.Context) {
	var req models.ListRolePermissionsRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		log.Printf("listRolePermission failed to bind query params: %v", err)
		response.RespErr(c, http.StatusBadRequest, err)
		return
	}

	log.Printf("ListRolePermission: querying permission with params: %+v", req)
	projects, total, err := p.rolePermissionService.ListRolePermissions(req.RoleId, req.Page, req.PageSize)
	if err != nil {
		log.Printf("ListRolePermission: failed to query role permissions: %v", err)
		response.RespErr(c, http.StatusInternalServerError, err)
		return
	}

	log.Printf("ListRolePermission: successfully retrieved %d permissions (total: %d)", len(projects), total)
	response.RespOKWithPage(c, http.StatusOK, projects, req.Page, req.PageSize, int(total))
}

func (p *RolePermissionController) DeletePermissionFromRole(c *gin.Context) {
	var req models.DeletePermissionFromRoleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Printf("DeletePermissionFromRoleRequest: failed to bind JSON: %v", err)
		response.RespErr(c, http.StatusBadRequest, err)
		return
	}

	if err := p.rolePermissionService.DeletePermissionFromRole(req.RoleId, req.PermissionId); err != nil {
		log.Printf("DeleteMenuFromRole: failed to delete permission %v: %v", req.RoleId, err)
		response.RespErr(c, http.StatusInternalServerError, err)
		return
	}

	log.Printf("DeleteMenuFromRole: successfully delete permission %v", req.RoleId)
	response.RespOK(c, http.StatusOK, nil)
}

func (p *RolePermissionController) DeleteRolePermission(c *gin.Context) {
	var req models.DeletePermissionFromRoleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Printf("listRolePermission failed to bind query params: %v", err)
		response.RespErr(c, http.StatusBadRequest, err)
		return
	}
	if err := p.rolePermissionService.DeletePermissionFromRole(req.RoleId, req.PermissionId); err != nil {
		log.Printf("DeleteRolePermission: failed to delete permission %s: %v", req.RoleId, err)
		response.RespErr(c, http.StatusInternalServerError, err)
		return
	}

	response.RespOK(c, http.StatusOK, nil)
}

func (p *RolePermissionController) UpdateRolePermission(c *gin.Context) {
	var req models.UpdateRolePermissionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Printf("UpdateRolePermission failed to bind query params: %v", err)
		response.RespErr(c, http.StatusBadRequest, err)
		return
	}
	if err := p.rolePermissionService.UpdateRolePermissions(req.RoleId, req.PermissionIds); err != nil {
		log.Printf("UpdateRolePermission: failed to update permission %d: %v", req.RoleId, err)
		response.RespErr(c, http.StatusInternalServerError, err)
		return
	}

	response.RespOK(c, http.StatusOK, nil)
}

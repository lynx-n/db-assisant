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

type RoelController struct {
	roleService service.RoleService
}

func NewRoleController() *RoelController {
	return &RoelController{
		roleService: service.NewRoleService(),
	}
}

func (p *RoelController) CreateRole(c *gin.Context) {
	var req models.CreateRoleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Printf("CreateRole: failed to bind JSON: %v", err)
		response.RespErr(c, http.StatusBadRequest, err)
		return
	}

	log.Printf("CreateRole: received create request: %+v", req)
	project, err := p.roleService.CreateRole(&req)
	if err != nil {
		log.Printf("CreateRole: failed to create project: %v", err)
		response.RespErr(c, http.StatusInternalServerError, err)
		return
	}

	log.Printf("CreateRole: successfully created project with Id %v", project.ID)
	response.RespOK(c, http.StatusOK, project)
}

func (p *RoelController) ListRoles(c *gin.Context) {
	var req models.ListRoleRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		log.Printf("ListRoles: failed to bind query params: %v", err)
		response.RespErr(c, http.StatusBadRequest, err)
		return
	}

	log.Printf("ListRoles: querying projects with params: %+v", req)
	projects, total, err := p.roleService.ListRole(req)
	if err != nil {
		log.Printf("ListRoles: failed to query roles: %v", err)
		response.RespErr(c, http.StatusInternalServerError, err)
		return
	}

	log.Printf("ListRoles: successfully retrieved %d roles (total: %d)", len(projects), total)
	response.RespOKWithPage(c, http.StatusOK, projects, req.Page, req.PageSize, int(total))
}

func (p *RoelController) UpdateRole(c *gin.Context) {
	var req models.UpdateRoleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Printf("UpdateRole: failed to bind JSON: %v", err)
		response.RespErr(c, http.StatusBadRequest, err)
		return
	}

	log.Printf("UpdateRole: received update request for project Id %v: %+v", req.ID, req)
	if err := p.roleService.UpdateRole(&req); err != nil {
		log.Printf("UpdateRole: failed to update role %v: %v", req.ID, err)
		response.RespErr(c, http.StatusInternalServerError, err)
		return
	}

	log.Printf("UpdateRole: successfully updated role %v", req.ID)
	response.RespOK(c, http.StatusOK, nil)
}

func (p *RoelController) DeleteRole(c *gin.Context) {
	roleId := c.Param("roleId")
	if roleId == "" {
		log.Printf("DeleteRole: empty roleId")
		response.RespErr(c, http.StatusBadRequest, constant.ErrProjectIdEmpty)
		return
	}
	rid, err := strconv.ParseInt(roleId, 10, 64)
	if err != nil {
		return
	}
	log.Printf("DeleteRole: deleting roleId %s", roleId)
	if err := p.roleService.DeleteRole(rid); err != nil {
		log.Printf("DeleteRole: failed to delete roleId %v: %v", roleId, err)
		response.RespErr(c, http.StatusInternalServerError, err)
		return
	}

	log.Printf("DeleteProject: successfully deleted project %s", roleId)
	response.RespOK(c, http.StatusOK, nil)
}

package controller

import (
	"DBAssistant/internal/auth-service/models"
	"DBAssistant/internal/auth-service/service"
	response "DBAssistant/pkg/response"
	"github.com/gin-gonic/gin"
	"log"
	"net/http"
)

type RoleMenuController struct {
	roleMenuService service.RoleMenuService
}

func NewRoleMenuController() *RoleMenuController {
	return &RoleMenuController{
		roleMenuService: service.NewRoleMenuService(),
	}
}

func (p *RoleMenuController) AssignRoleMenu(c *gin.Context) {
	var req models.AssignRoleMenuRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Printf("AssignRoleMenu: failed to bind JSON: %v", err)
		response.RespErr(c, http.StatusBadRequest, err)
		return
	}

	log.Printf("AssignRoleMenu: received assign role menu request: %+v", req)
	err := p.roleMenuService.AssignMenuToRole(req.RoleId, req.MenuIds)
	if err != nil {
		log.Printf("AssignRoleMenu: failed to assign menu: %v", err)
		response.RespErr(c, http.StatusInternalServerError, err)
		return
	}
	response.RespOK(c, http.StatusCreated, "")
}

func (p *RoleMenuController) ListRoleMenu(c *gin.Context) {
	var req models.ListRoleMenuRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		log.Printf("ListRoleMenu failed to bind query params: %v", err)
		response.RespErr(c, http.StatusBadRequest, err)
		return
	}

	log.Printf("ListRoleMenu: querying permission with params: %+v", req)
	projects, total, err := p.roleMenuService.ListRoleMenu(req.RoleId, req.Page, req.PageSize)
	if err != nil {
		log.Printf("ListRoleMenu: failed to query role menu: %v", err)
		response.RespErr(c, http.StatusInternalServerError, err)
		return
	}

	log.Printf("ListRoleMenu: successfully retrieved %d menu (total: %d)", len(projects), total)
	response.RespOKWithPage(c, http.StatusOK, projects, req.Page, req.PageSize, int(total))
}

func (p *RoleMenuController) DeleteMenuFromRole(c *gin.Context) {
	var req models.DeleteMenuFromRoleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Printf("DeleteMenuFromRoleRequest: failed to bind JSON: %v", err)
		response.RespErr(c, http.StatusBadRequest, err)
		return
	}

	if err := p.roleMenuService.DeleteMenuFromRole(req.RoleId, req.MenuId); err != nil {
		log.Printf("DeleteMenuFromRole: failed to delete permission %v: %v", req.RoleId, err)
		response.RespErr(c, http.StatusInternalServerError, err)
		return
	}

	log.Printf("DeleteMenuFromRole: successfully delete permission %v", req.RoleId)
	response.RespOK(c, http.StatusOK, nil)
}

func (p *RoleMenuController) DeleteRoleMenu(c *gin.Context) {
	var req models.DeleteMenuFromRoleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Printf("DeleteRoleMenu failed to bind query params: %v", err)
		response.RespErr(c, http.StatusBadRequest, err)
		return
	}
	if err := p.roleMenuService.DeleteMenuFromRole(req.RoleId, req.MenuId); err != nil {
		log.Printf("DeleteMenuFromRole: failed to delete permission %s: %v", req.RoleId, err)
		response.RespErr(c, http.StatusInternalServerError, err)
		return
	}

	response.RespOK(c, http.StatusOK, nil)
}

func (p *RoleMenuController) UpdateRoleMenu(c *gin.Context) {
	var req models.UpdateRoleMenuRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Printf("UpdateRoleMenuRequest failed to bind query params: %v", err)
		response.RespErr(c, http.StatusBadRequest, err)
		return
	}
	if err := p.roleMenuService.UpdateRoleMenu(req.RoleId, req.MenuIds); err != nil {
		log.Printf("UpdateRoleMenu: failed to update permission %d: %v", req.RoleId, err)
		response.RespErr(c, http.StatusInternalServerError, err)
		return
	}

	response.RespOK(c, http.StatusOK, nil)
}

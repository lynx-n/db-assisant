package controller

import (
	"DBAssistant/internal/auth-service/models"
	"DBAssistant/internal/auth-service/service"
	response "DBAssistant/pkg/response"
	"github.com/gin-gonic/gin"
	"log"
	"net/http"
	"strconv"
)

type OrganizationController struct {
	organizationService service.OrganizationService
}

func NewOrganizationController() *OrganizationController {
	return &OrganizationController{
		service.NewOrganizationService(),
	}
}

// CreateOrganization 创建组织
func (o *OrganizationController) CreateOrganization(c *gin.Context) {
	var req *models.CreateOrganizationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Printf("CreateOrganizationRequest: failed to bind JSON: %v", err)
		response.RespErr(c, http.StatusBadRequest, err)
		return
	}

	log.Printf("CreateOrganization: received create request: %+v", req)
	organization, err := o.organizationService.CreateOrganization(req)
	if err != nil {
		response.RespErr(c, http.StatusInternalServerError, err)
		return
	}
	response.RespOK(c, http.StatusOK, organization)
	return
}

func (o *OrganizationController) UpdateOrganization(c *gin.Context) {
	var req *models.UpdateOrganizationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Printf("UpdateOrganizationRequest: failed to bind JSON: %v", err)
		response.RespErr(c, http.StatusBadRequest, err)
		return
	}

	log.Printf("UpdateOrganization: received update request: %+v", req)
	err := o.organizationService.UpdatePOrganization(req)
	if err != nil {
		response.RespErr(c, http.StatusInternalServerError, err)
		return
	}
	response.RespOK(c, http.StatusOK, req)
	return
}

// DeleteOrganization 删除组织
func (o *OrganizationController) DeleteOrganization(c *gin.Context) {
	paramId := c.Param("id")
	if paramId == "" {
		response.RespErr(c, http.StatusBadRequest, "id is required")
		return
	}

	id, err := strconv.ParseInt(paramId, 10, 64)
	if err != nil {
		response.RespErr(c, http.StatusBadRequest, err)
		return
	}

	log.Printf("DeleteOrganization: received id : %+v", id)
	err = o.organizationService.DeleteOrganization(id)
	if err != nil {
		response.RespErr(c, http.StatusInternalServerError, err)
		return
	}
	response.RespOK(c, http.StatusOK, id)
	return
}

// ListOrganization 列出组织（简单分页示例）
func (o *OrganizationController) ListOrganization(c *gin.Context) {
	var req models.ListOrganizationRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		log.Printf("ListOrganizationRequest: failed to bind JSON: %v", err)
		response.RespErr(c, http.StatusBadRequest, err)
		return
	}
	log.Printf("ListOrganization: received list request: %+v", req)

	organization, total, err := o.organizationService.ListOrganization(req)
	if err != nil {
		response.RespErr(c, http.StatusInternalServerError, err)
		return
	}
	response.RespOKWithPage(c, http.StatusOK, organization, req.Page, req.PageSize, int(total))
}

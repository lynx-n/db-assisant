package controller

import (
	"errors"
	"log"
	"net/http"

	model "DBAssistant/internal/instance-service/models"
	"DBAssistant/internal/instance-service/service"
	"DBAssistant/internal/instance-service/service/instance"
	"DBAssistant/internal/instance-service/service/schema"
	"DBAssistant/pkg/constant"
	response "DBAssistant/pkg/response"

	"github.com/gin-gonic/gin"
)

type SchemaController struct {
	SchemaService   schema.SchemaService
	instanceService instance.InstanceService
}

func NewSchemaController() *SchemaController {
	return &SchemaController{
		SchemaService:   service.NewSchemaService(),
		instanceService: service.NewInstanceService(),
	}
}

func (s *SchemaController) ListSchemas(c *gin.Context) {
	var params model.SchemaQueryParams
	if err := c.ShouldBindJSON(&params); err != nil {
		log.Printf("ListScheme parameter error: %v", err)
		response.RespErr(c, http.StatusBadRequest, err)
		return
	}

	if _, status, err := authorizeInstance(c, s.instanceService, params.InstanceID); err != nil {
		response.RespErr(c, status, err)
		return
	}
	result, total, err := s.SchemaService.ListSchemas(params)
	if err != nil {
		log.Printf("ListScheme error: %v", err)
		response.RespErr(c, schemaErrStatus(err), err)
		return
	}
	response.RespOKWithPage(c, http.StatusOK, result, params.Page, params.PageSize, total)
}

func (s *SchemaController) CreateSchema(c *gin.Context) {
	var request model.SchemaCreateRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		log.Printf("CreateSchema parameter error: %v", err)
		response.RespErr(c, http.StatusBadRequest, err)
		return
	}

	if _, status, err := authorizeInstance(c, s.instanceService, request.InstanceID); err != nil {
		response.RespErr(c, status, err)
		return
	}
	schema, err := s.SchemaService.CreateSchema(&request)
	if err != nil {
		log.Printf("CreateSchema error: %v", err)
		response.RespErr(c, schemaErrStatus(err), err)
		return
	}
	response.RespOK(c, http.StatusOK, schema)
}

func (s *SchemaController) GetSchemaByID(c *gin.Context) {
	id := c.Param("id")
	if err := s.ensureSchemaAccess(c, id); err != nil {
		response.RespErr(c, accessStatus(err), err)
		return
	}
	result, err := s.SchemaService.GetSchemaByID(id)
	if err != nil {
		log.Printf("GetSchemaByID error: %v", err)
		response.RespErr(c, schemaErrStatus(err), err)
		return
	}
	response.RespOK(c, http.StatusOK, result)
}

func (s *SchemaController) UpdateSchema(c *gin.Context) {
	var request model.SchemaUpdateRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		log.Printf("UpdateSchema parameter error: %v", err)
		response.RespErr(c, http.StatusBadRequest, err)
		return
	}

	if err := s.ensureSchemaAccess(c, request.ID); err != nil {
		response.RespErr(c, accessStatus(err), err)
		return
	}
	if err := s.SchemaService.UpdateSchema(&request); err != nil {
		log.Printf("UpdateSchema error: %v", err)
		response.RespErr(c, schemaErrStatus(err), err)
		return
	}
	response.RespOK(c, http.StatusOK, nil)
}

func (s *SchemaController) DeleteSchema(c *gin.Context) {
	id := c.Param("id")
	if err := s.ensureSchemaAccess(c, id); err != nil {
		response.RespErr(c, accessStatus(err), err)
		return
	}
	if err := s.SchemaService.DeleteSchema(id); err != nil {
		log.Printf("DeleteSchema error: %v", err)
		response.RespErr(c, schemaErrStatus(err), err)
		return
	}
	response.RespOK(c, http.StatusOK, nil)
}

func schemaErrStatus(err error) int {
	switch {
	case errors.Is(err, constant.ErrSchemaNotExists):
		return http.StatusNotFound
	case errors.Is(err, constant.ErrSchemaAlreadyExists),
		errors.Is(err, constant.ErrInstanceIdEmpty):
		return http.StatusBadRequest
	default:
		return http.StatusInternalServerError
	}
}

func (s *SchemaController) ensureSchemaAccess(c *gin.Context, id string) error {
	schema, err := s.SchemaService.GetSchemaByID(id)
	if err != nil {
		return err
	}
	_, status, err := authorizeInstance(c, s.instanceService, schema.InstanceID)
	if err != nil {
		return &accessError{status: status, err: err}
	}
	return nil
}

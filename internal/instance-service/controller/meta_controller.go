package controller

import (
	"DBAssistant/internal/instance-service/engine"
	model "DBAssistant/internal/instance-service/models"
	"DBAssistant/internal/instance-service/repository"
	"DBAssistant/internal/instance-service/service"
	"DBAssistant/internal/instance-service/service/account"
	"DBAssistant/internal/instance-service/service/instance"
	"DBAssistant/pkg/constant"
	response "DBAssistant/pkg/response"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
)

type MetaController struct {
	engines         *engine.Registry
	instances       repository.InstanceRepository
	accountService  account.AccountService
	instanceService instance.InstanceService
}

func (m *MetaController) GrantAccountPrivileges(c *gin.Context) {
	var params *model.AccountGrantRequest
	if err := c.ShouldBindJSON(&params); err != nil {
		log.Printf("GrantAccountPrivileges: failed to bind query params: %v", err)
		response.RespErr(c, http.StatusBadRequest, err)
		return
	}

	if _, status, err := authorizeInstance(c, m.instanceService, params.InstanceID); err != nil {
		response.RespErr(c, status, err)
		return
	}
	if err := m.accountService.GrantPrivileges(params); err != nil {
		log.Printf("GrantAccountPrivileges: failed to grant account privileges: %v", err)
		response.RespErr(c, accountErrStatus(err), err)
		return
	}
	response.RespOK(c, http.StatusOK, true)
}

func (m *MetaController) QueryAccountPrivileges(c *gin.Context) {
	var params model.AccountPrivilegeRequest
	if err := c.ShouldBindQuery(&params); err != nil {
		log.Printf("QueryAccountPrivileges: failed to bind query params: %v", err)
		response.RespErr(c, http.StatusBadRequest, err)
		return
	}
	if _, status, err := authorizeInstance(c, m.instanceService, params.InstanceID); err != nil {
		response.RespErr(c, status, err)
		return
	}
	reader, err := m.metaReader(params.InstanceID)
	if err != nil {
		response.RespErr(c, http.StatusInternalServerError, err)
		return
	}
	privilege, err := reader.QueryAccountPrivilege(params)
	if err != nil {
		log.Printf("QueryAccountPrivileges: failed to query account privileges: %v", err)
		response.RespErr(c, http.StatusInternalServerError, err)
		return
	}
	response.RespOK(c, http.StatusOK, privilege)
}

func (m *MetaController) QueryMetaInfo(c *gin.Context) {
	metaType := c.Param("metaType")
	switch metaType {
	case constant.META_TYPE_SCHEMA:
		var params *model.SchemaMetaRequest
		if err := c.ShouldBindJSON(&params); err != nil {
			log.Printf("lstMetaInfo: failed to bind query params: %v", err)
			response.RespErr(c, http.StatusBadRequest, err)
			return
		}
		if _, status, err := authorizeInstance(c, m.instanceService, params.InstanceID); err != nil {
			response.RespErr(c, status, err)
			return
		}
		reader, err := m.metaReader(params.InstanceID)
		if err != nil {
			response.RespErr(c, http.StatusInternalServerError, err)
			return
		}
		schemas, err := reader.QuerySchemas(&model.SchemaMetaRequest{InstanceID: params.InstanceID})
		if err != nil {
			log.Printf("ListMetaInfo: failed to list meta info: %v", err)
			response.RespErr(c, http.StatusInternalServerError, err)
			return
		}
		response.RespOK(c, http.StatusOK, schemas)
		return
	case constant.META_TYPE_TABLE:
		var params *model.TableMetaRequest
		if err := c.ShouldBindJSON(&params); err != nil {
			log.Printf("lstMetaInfo: failed to bind query params: %v", err)
			response.RespErr(c, http.StatusBadRequest, err)
			return
		}
		if _, status, err := authorizeInstance(c, m.instanceService, params.InstanceID); err != nil {
			response.RespErr(c, status, err)
			return
		}
		reader, err := m.metaReader(params.InstanceID)
		if err != nil {
			response.RespErr(c, http.StatusInternalServerError, err)
			return
		}
		tables, err := reader.QueryTables(params)
		if err != nil {
			log.Printf("ListMetaInfo: failed to list table meta info: %v", err)
			response.RespErr(c, http.StatusInternalServerError, err)
			return
		}
		response.RespOK(c, http.StatusOK, tables)
		return
	case constant.META_TYPE_COLUMN:
		var params *model.ColumnMetaRequest
		if err := c.ShouldBindJSON(&params); err != nil {
			log.Printf("lstMetaInfo: failed to bind query params: %v", err)
			response.RespErr(c, http.StatusBadRequest, err)
			return
		}
		if _, status, err := authorizeInstance(c, m.instanceService, params.InstanceID); err != nil {
			response.RespErr(c, status, err)
			return
		}
		reader, err := m.metaReader(params.InstanceID)
		if err != nil {
			response.RespErr(c, http.StatusInternalServerError, err)
			return
		}
		columns, err := reader.QueryColumns(params)
		if err != nil {
			log.Printf("ListMetaInfo: failed to list column meta info: %v", err)
			response.RespErr(c, http.StatusInternalServerError, err)
			return
		}
		response.RespOK(c, http.StatusOK, columns)
		return
	case constant.META_TYPE_INDEX:
		var params *model.IndexMetaRequest
		if err := c.ShouldBindJSON(&params); err != nil {
			log.Printf("lstMetaInfo: failed to bind query params: %v", err)
			response.RespErr(c, http.StatusBadRequest, err)
			return
		}
		if _, status, err := authorizeInstance(c, m.instanceService, params.InstanceID); err != nil {
			response.RespErr(c, status, err)
			return
		}
		reader, err := m.metaReader(params.InstanceID)
		if err != nil {
			response.RespErr(c, http.StatusInternalServerError, err)
			return
		}
		indexes, err := reader.QueryIndexes(params)
		if err != nil {
			log.Printf("ListMetaInfo: failed to list index meta info: %v", err)
		}
		response.RespOK(c, http.StatusOK, indexes)
		return
	case constant.META_TYPE_FUNC:
		var params *model.FunctionMetaRequest
		if err := c.ShouldBindJSON(&params); err != nil {
			log.Printf("lstMetaInfo: failed to bind query params: %v", err)
			response.RespErr(c, http.StatusBadRequest, err)
			return
		}
		if _, status, err := authorizeInstance(c, m.instanceService, params.InstanceID); err != nil {
			response.RespErr(c, status, err)
			return
		}
		reader, err := m.metaReader(params.InstanceID)
		if err != nil {
			response.RespErr(c, http.StatusInternalServerError, err)
			return
		}
		functions, err := reader.QueryFunctions(params)
		if err != nil {
			log.Printf("ListMetaInfo: failed to list function meta info: %v", err)
		}
		response.RespOK(c, http.StatusOK, functions)
		return
	case constant.META_TYPE_VIEW:
		var params *model.ViewMetaRequest
		if err := c.ShouldBindJSON(&params); err != nil {
			log.Printf("lstMetaInfo: failed to bind query params: %v", err)
			response.RespErr(c, http.StatusBadRequest, err)
			return
		}
		if _, status, err := authorizeInstance(c, m.instanceService, params.InstanceID); err != nil {
			response.RespErr(c, status, err)
			return
		}
		reader, err := m.metaReader(params.InstanceID)
		if err != nil {
			response.RespErr(c, http.StatusInternalServerError, err)
			return
		}
		views, err := reader.QueryViews(params)
		if err != nil {
			log.Printf("ListMetaInfo: failed to list view meta info: %v", err)
			response.RespErr(c, http.StatusInternalServerError, err)
		}
		response.RespOK(c, http.StatusOK, views)
		return
	case constant.META_TYPE_TRIGGER:
		var params *model.TriggerMetaRequest
		if err := c.ShouldBindJSON(&params); err != nil {
			log.Printf("lstMetaInfo: failed to bind query params: %v", err)
			response.RespErr(c, http.StatusBadRequest, err)
			return
		}
		if _, status, err := authorizeInstance(c, m.instanceService, params.InstanceID); err != nil {
			response.RespErr(c, status, err)
			return
		}
		reader, err := m.metaReader(params.InstanceID)
		if err != nil {
			response.RespErr(c, http.StatusInternalServerError, err)
			return
		}
		triggers, err := reader.QueryTriggers(params)
		if err != nil {
			log.Printf("ListMetaInfo: failed to list trigger meta info: %v", err)
			response.RespErr(c, http.StatusInternalServerError, err)
		}
		response.RespOK(c, http.StatusOK, triggers)
		return
	case constant.META_TYPE_PROC:
		var params *model.ProcedureMetaRequest
		if err := c.ShouldBindJSON(&params); err != nil {
			log.Printf("lstMetaInfo: failed to bind query params: %v", err)
			response.RespErr(c, http.StatusBadRequest, err)
			return
		}
		if _, status, err := authorizeInstance(c, m.instanceService, params.InstanceID); err != nil {
			response.RespErr(c, status, err)
			return
		}
		reader, err := m.metaReader(params.InstanceID)
		if err != nil {
			response.RespErr(c, http.StatusInternalServerError, err)
			return
		}
		procedures, err := reader.QueryProcedures(params)
		if err != nil {
			log.Printf("ListMetaInfo: failed to list procedure meta info: %v", err)
			response.RespErr(c, http.StatusInternalServerError, err)
		}
		response.RespOK(c, http.StatusOK, procedures)
		return
	}
}

func NewMetaController() MetaController {
	return MetaController{
		engines:         service.NewEngineRegistry(),
		instances:       repository.NewInstanceRepository(),
		instanceService: service.NewInstanceService(),
	}
}

func (m *MetaController) metaReader(instanceID string) (engine.MetaReader, error) {
	instance, err := m.instances.GetInstanceByInstanceID(instanceID)
	if err != nil {
		return nil, err
	}
	if instance == nil {
		return nil, constant.ErrInstanceNotFound
	}
	dbEngine, err := m.engines.Get(instance.DBType)
	if err != nil {
		return nil, err
	}
	reader, err := engine.Meta(dbEngine)
	if err != nil {
		return nil, err
	}
	return reader, nil
}

package controller

import (
	"errors"
	"net/http"
	"strconv"

	"DBAssistant/internal/instance-service/provision"
	"DBAssistant/internal/instance-service/service"
	"DBAssistant/internal/instance-service/service/instance"
	"DBAssistant/internal/instance-service/service/operation"
	response "DBAssistant/pkg/response"

	"github.com/gin-gonic/gin"
)

type InstanceOperationController struct {
	operations      operation.OperationService
	instanceService instance.InstanceService
}

func NewInstanceOperationController() *InstanceOperationController {
	return &InstanceOperationController{
		operations:      service.NewInstanceOperationService(),
		instanceService: service.NewInstanceService(),
	}
}

type operationRequest struct {
	Type             string         `json:"type" binding:"required"`
	CPU              int            `json:"cpu"`
	MemoryMB         int            `json:"memoryMB"`
	StorageGB        int            `json:"storageGB"`
	Password         string         `json:"password"`
	InstanceName     string         `json:"instanceName"`
	SecurityGroupIDs []string       `json:"securityGroupIds"`
	DstSlave         string         `json:"dstSlave"`
	BackupMethod     string         `json:"backupMethod"`
	BackupName       string         `json:"backupName"`
	Options          map[string]any `json:"options"`
}

func (c *InstanceOperationController) Options(ctx *gin.Context) {
	response.RespOK(ctx, http.StatusOK, c.operations.ListOperationOptions())
}

func (c *InstanceOperationController) Submit(ctx *gin.Context) {
	instanceID := ctx.Param("instanceId")
	instance, status, err := authorizeInstance(ctx, c.instanceService, instanceID)
	if err != nil {
		response.RespErr(ctx, status, err)
		return
	}
	var request operationRequest
	if err := ctx.ShouldBindJSON(&request); err != nil {
		response.RespErr(ctx, http.StatusBadRequest, err)
		return
	}
	operation, err := c.operations.SubmitOperation(ctx.Request.Context(), instance, provision.OperationRequest{
		Type:             provision.OperationType(request.Type),
		CPU:              request.CPU,
		MemoryMB:         request.MemoryMB,
		StorageGB:        request.StorageGB,
		Password:         request.Password,
		InstanceName:     request.InstanceName,
		SecurityGroupIDs: request.SecurityGroupIDs,
		DstSlave:         request.DstSlave,
		BackupMethod:     request.BackupMethod,
		BackupName:       request.BackupName,
		Options:          request.Options,
	}, ctx.GetString("username"))
	if err != nil {
		response.RespErr(ctx, operationErrStatus(err), err)
		return
	}
	response.RespOK(ctx, http.StatusOK, operation)
}

func (c *InstanceOperationController) List(ctx *gin.Context) {
	instanceID := ctx.Param("instanceId")
	if _, status, err := authorizeInstance(ctx, c.instanceService, instanceID); err != nil {
		response.RespErr(ctx, status, err)
		return
	}
	page, _ := strconv.Atoi(ctx.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(ctx.DefaultQuery("pageSize", "20"))
	operations, total, err := c.operations.ListOperations(instanceID, page, pageSize)
	if err != nil {
		response.RespErr(ctx, http.StatusInternalServerError, err)
		return
	}
	response.RespOKWithPage(ctx, http.StatusOK, operations, page, pageSize, total)
}

func (c *InstanceOperationController) Get(ctx *gin.Context) {
	operation, err := c.operations.GetOperation(ctx.Param("operationId"))
	if err != nil {
		response.RespErr(ctx, operationErrStatus(err), err)
		return
	}
	if !isPlatformAdmin(ctx) {
		if currentProjectID(ctx) == 0 || operation.ProjectID != currentProjectID(ctx) {
			response.RespErr(ctx, http.StatusForbidden, errProjectForbidden)
			return
		}
	}
	response.RespOK(ctx, http.StatusOK, operation)
}

func operationErrStatus(err error) int {
	switch {
	case errors.Is(err, service.ErrOperationRunning):
		return http.StatusConflict
	case errors.Is(err, service.ErrOperationUnsupported),
		errors.Is(err, service.ErrOperationInvalidState):
		return http.StatusBadRequest
	case errors.Is(err, service.ErrOperationNotFound):
		return http.StatusNotFound
	default:
		return http.StatusBadRequest
	}
}

package controller

import (
	"DBAssistant/internal/log-service/models"
	"DBAssistant/internal/log-service/service"
	response "DBAssistant/pkg/response"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
)

// OperationLogController 操作日志控制器
type OperationLogController struct {
	logService service.OperationLogService
}

// NewOperationLogController 创建操作日志控制器
func NewOperationLogController() *OperationLogController {
	return &OperationLogController{
		logService: service.NewOperationLogService(),
	}
}

// AddOperationLog 添加操作日志
func (c *OperationLogController) AddOperationLog(ctx *gin.Context) {
	var req models.AddOperationLogRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		log.Printf("AddOperationLog: 解析请求参数失败: %v", err)
		response.RespErr(ctx, http.StatusBadRequest, err)
		return
	}

	// 获取客户端IP和User-Agent
	req.IP = ctx.ClientIP()
	req.UserAgent = ctx.GetHeader("User-Agent")
	req.RequestPath = ctx.Request.URL.Path

	log.Printf("AddOperationLog: 收到添加操作日志请求: 用户=%s, 模块=%s, 操作=%s", req.Username, req.Module, req.Action)
	result, err := c.logService.AddOperationLog(&req)
	if err != nil {
		log.Printf("AddOperationLog: 添加操作日志失败: %v", err)
		response.RespErr(ctx, http.StatusInternalServerError, err)
		return
	}

	log.Printf("AddOperationLog: 操作日志添加成功, Id=%s", result.ID)
	response.RespOK(ctx, http.StatusCreated, result)
}

// GetOperationLogs 获取操作日志列表
func (c *OperationLogController) GetOperationLogs(ctx *gin.Context) {
	var req models.OperationLogRequest
	if err := ctx.ShouldBindQuery(&req); err != nil {
		log.Printf("GetOperationLogs: 解析请求参数失败: %v", err)
		response.RespErr(ctx, http.StatusBadRequest, err)
		return
	}

	log.Printf("GetOperationLogs: 收到获取操作日志列表请求: 页码=%d, 每页数量=%d", req.Page, req.PageSize)
	result, err := c.logService.GetOperationLogs(&req)
	if err != nil {
		log.Printf("GetOperationLogs: 获取操作日志列表失败: %v", err)
		response.RespErr(ctx, http.StatusInternalServerError, err)
		return
	}

	log.Printf("GetOperationLogs: 操作日志列表获取成功, 总数=%d", result.Total)
	response.RespOK(ctx, http.StatusOK, result)
}

// DeleteOperationLogs 删除操作日志
func (c *OperationLogController) DeleteOperationLogs(ctx *gin.Context) {
	var req models.DeleteOperationLogRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		log.Printf("DeleteOperationLogs: 解析请求参数失败: %v", err)
		response.RespErr(ctx, http.StatusBadRequest, err)
		return
	}

	log.Printf("DeleteOperationLogs: 收到删除操作日志请求: 日志ID数量=%d", len(req.Ids))
	err := c.logService.DeleteOperationLogs(&req)
	if err != nil {
		log.Printf("DeleteOperationLogs: 删除操作日志失败: %v", err)
		response.RespErr(ctx, http.StatusInternalServerError, err)
		return
	}

	log.Printf("DeleteOperationLogs: 操作日志删除成功")
	response.RespOK(ctx, http.StatusOK, gin.H{"message": "操作日志删除成功"})
}

// ExportOperationLogs 导出操作日志
func (c *OperationLogController) ExportOperationLogs(ctx *gin.Context) {
	var req models.ExportOperationLogRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		log.Printf("ExportOperationLogs: 解析请求参数失败: %v", err)
		response.RespErr(ctx, http.StatusBadRequest, err)
		return
	}

	log.Printf("ExportOperationLogs: 收到导出操作日志请求: 日志ID数量=%d", len(req.Ids))
	logs, err := c.logService.ExportOperationLogs(&req)
	if err != nil {
		log.Printf("ExportOperationLogs: 导出操作日志失败: %v", err)
		response.RespErr(ctx, http.StatusInternalServerError, err)
		return
	}

	log.Printf("ExportOperationLogs: 操作日志导出成功, 共%d条记录", len(logs))
	response.RespOK(ctx, http.StatusOK, logs)
}

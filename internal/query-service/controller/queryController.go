package controller

import (
	"DBAssistant/internal/query-service/models"
	"DBAssistant/internal/query-service/service"
	response "DBAssistant/pkg/response"
	"fmt"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
)

type QueryController struct {
	queryService service.QueryService
}

func NewQueryController() *QueryController {
	return &QueryController{
		queryService: service.NewQueryService(),
	}
}

// ExecuteQuery 执行SQL查询
func (c *QueryController) ExecuteQuery(ctx *gin.Context) {
	var req models.QueryRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		log.Printf("ExecuteQuery: 解析请求参数失败: %v", err)
		response.RespErr(ctx, http.StatusBadRequest, err)
		return
	}
	log.Printf("ExecuteQuery: 收到查询请求: 实例ID=%s, 数据库=%s", req.InstanceID, req.SchemaName)
	result, err := c.queryService.ExecuteQuery(&req)
	if err != nil {
		log.Printf("ExecuteQuery: 执行查询失败: %v", err)
		response.RespErr(ctx, http.StatusInternalServerError, err)
		return
	}
	log.Printf("ExecuteQuery: 查询成功执行, 耗时: %.3f秒", result.ExecuteTime)
	response.RespOK(ctx, http.StatusOK, result)
}

// GetExecutionPlan 获取SQL执行计划
func (c *QueryController) GetExecutionPlan(ctx *gin.Context) {
	var req models.ExecutionPlanRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		log.Printf("GetExecutionPlan: 解析请求参数失败: %v", err)
		response.RespErr(ctx, http.StatusBadRequest, err)
		return
	}

	log.Printf("GetExecutionPlan: 收到获取执行计划请求: 实例ID=%s, 数据库=%s", req.InstanceID, req.SchemaName)
	result, err := c.queryService.GetExecutionPlan(&req)
	if err != nil {
		log.Printf("GetExecutionPlan: 获取执行计划失败: %v", err)
		response.RespErr(ctx, http.StatusInternalServerError, err)
		return
	}

	log.Printf("GetExecutionPlan: 成功获取执行计划, 共%d项", len(result))
	response.RespOK(ctx, http.StatusOK, result)
}

// KillSession 终止会话
func (c *QueryController) KillSession(ctx *gin.Context) {
	var req models.KillSessionRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		log.Printf("KillSession: 解析请求参数失败: %v", err)
		response.RespErr(ctx, http.StatusBadRequest, err)
		return
	}

	log.Printf("KillSession: 收到终止会话请求: 实例ID=%s, 会话ID=%s", req.InstanceID, req.SessionId)
	err := c.queryService.KillSession(&req)
	if err != nil {
		log.Printf("KillSession: 终止会话失败: %v", err)
		response.RespErr(ctx, http.StatusInternalServerError, err)
		return
	}

	log.Printf("KillSession: 成功终止会话")
	response.RespOK(ctx, http.StatusOK, gin.H{"message": "会话已成功终止"})
}

// SaveSQL 保存SQL查询
func (c *QueryController) SaveSQL(ctx *gin.Context) {
	var req models.SaveSQLRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		log.Printf("SaveSQL: 解析请求参数失败: %v", err)
		response.RespErr(ctx, http.StatusBadRequest, err)
		return
	}

	log.Printf("SaveSQL: 收到保存SQL请求: 标题=%s, 范围=%s", req.Title, req.Scope)
	result, err := c.queryService.SaveSQL(&req)
	if err != nil {
		log.Printf("SaveSQL: 保存SQL失败: %v", err)
		response.RespErr(ctx, http.StatusInternalServerError, err)
		return
	}

	log.Printf("SaveSQL: SQL保存成功, Id=%s", result.ID)
	response.RespOK(ctx, http.StatusCreated, result)
}

// UpdateSQL 更新已保存的SQL
func (c *QueryController) UpdateSQL(ctx *gin.Context) {
	var req models.UpdateSQLRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		log.Printf("UpdateSQL: 解析请求参数失败: %v", err)
		response.RespErr(ctx, http.StatusBadRequest, err)
		return
	}

	log.Printf("UpdateSQL: 收到更新SQL请求: Id=%s, 标题=%s", req.ID, req.Title)
	err := c.queryService.UpdateSQL(&req)
	if err != nil {
		log.Printf("UpdateSQL: 更新SQL失败: %v", err)
		response.RespErr(ctx, http.StatusInternalServerError, err)
		return
	}

	log.Printf("UpdateSQL: SQL更新成功")
	response.RespOK(ctx, http.StatusOK, gin.H{"message": "SQL已成功更新"})
}

// DeleteSQL 删除已保存的SQL
func (c *QueryController) DeleteSQL(ctx *gin.Context) {
	var req models.DeleteSQLRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		log.Printf("DeleteSQL: 解析请求参数失败: %v", err)
		response.RespErr(ctx, http.StatusBadRequest, err)
		return
	}

	log.Printf("DeleteSQL: 收到删除SQL请求: Id=%s", req.ID)
	err := c.queryService.DeleteSQL(&req)
	if err != nil {
		log.Printf("DeleteSQL: 删除SQL失败: %v", err)
		response.RespErr(ctx, http.StatusInternalServerError, err)
		return
	}

	log.Printf("DeleteSQL: SQL删除成功")
	response.RespOK(ctx, http.StatusOK, gin.H{"message": "SQL已成功删除"})
}

// GetSavedSQLList 获取已保存的SQL列表
func (c *QueryController) GetSavedSQLList(ctx *gin.Context) {
	instanceId := ctx.Query("instanceId")
	database := ctx.Query("schemaName") // 参数名修改为schemaName

	log.Printf("GetSavedSQLList: 收到获取SQL列表请求: 实例ID=%s, 数据库=%s", instanceId, database)
	result, err := c.queryService.GetSavedSQLList(instanceId, database)
	if err != nil {
		log.Printf("GetSavedSQLList: 获取SQL列表失败: %v", err)
		response.RespErr(ctx, http.StatusInternalServerError, err)
		return
	}

	log.Printf("GetSavedSQLList: 成功获取SQL列表, 共%d条", len(result))
	response.RespOK(ctx, http.StatusOK, result)
}

// GetSQLByID 根据ID获取保存的SQL
func (c *QueryController) GetSQLById(ctx *gin.Context) {
	id := ctx.Param("id")
	if id == "" {
		log.Printf("GetSQLById: 缺少ID参数")
		response.RespErr(ctx, http.StatusBadRequest, fmt.Errorf("缺少ID参数"))
		return
	}

	log.Printf("GetSQLById: 收到获取SQL请求: Id=%s", id)
	result, err := c.queryService.GetSQLById(id)
	if err != nil {
		log.Printf("GetSQLById: 获取SQL失败: %v", err)
		response.RespErr(ctx, http.StatusInternalServerError, err)
		return
	}

	if result == nil {
		log.Printf("GetSQLById: 未找到ID为%s的SQL", id)
		response.RespErr(ctx, http.StatusNotFound, fmt.Errorf("未找到ID为%s的SQL", id))
		return
	}

	log.Printf("GetSQLById: 成功获取SQL: 标题=%s", result.Title)
	response.RespOK(ctx, http.StatusOK, result)
}

// GetQueryHistory 获取查询历史记录
func (c *QueryController) GetQueryHistory(ctx *gin.Context) {
	var req models.QueryHistoryRequest
	if err := ctx.ShouldBindQuery(&req); err != nil {
		log.Printf("GetQueryHistory: 解析请求参数失败: %v", err)
		response.RespErr(ctx, http.StatusBadRequest, err)
		return
	}

	log.Printf("GetQueryHistory: 收到获取历史记录请求: 实例ID=%s, 页码=%d, 每页数量=%d", req.InstanceID, req.Page, req.PageSize)
	result, err := c.queryService.GetQueryHistory(&req)
	if err != nil {
		log.Printf("GetQueryHistory: 获取历史记录失败: %v", err)
		response.RespErr(ctx, http.StatusInternalServerError, err)
		return
	}

	log.Printf("GetQueryHistory: 成功获取历史记录, 总数=%d", result.Total)
	response.RespOK(ctx, http.StatusOK, result)
}

package controller

import (
	"DBAssistant/internal/change-service/model"
	"DBAssistant/internal/change-service/service"
	instance "DBAssistant/internal/instance-service/service"
	response "DBAssistant/pkg/response"
	"errors"
	"github.com/gin-gonic/gin"
	"net/http"
	"strconv"
)

// AuditController 上传控制器
type AuditController struct {
	auditService     service.AuditService
	executionService service.ExecutionService
	instanceService  instance.InstanceService
}

// NewUploadController 创建上传控制器实例
func NewUploadController() *AuditController {
	return &AuditController{
		auditService:     service.NewScriptService(),
		executionService: service.NewExecutionService(),
		instanceService:  instance.NewInstanceService(),
	}
}

// CreateAuditTask 上传审核任务
func (c *AuditController) CreateAuditTask(ctx *gin.Context) {
	// 获取上传文件
	var params *model.AuditTaskCreateParams
	if err := ctx.ShouldBind(&params); err != nil {
		response.RespErr(ctx, http.StatusBadRequest, "请求参数错误: "+err.Error())
		return
	}
	if params == nil || params.File == nil {
		response.RespErr(ctx, http.StatusBadRequest, "请上传 SQL 脚本文件")
		return
	}
	createdBy := ctx.GetString("username")
	if createdBy == "" {
		createdBy = "system"
	}
	// 校验实例是否存在
	task, err := c.auditService.CreateAuditTask(ctx.Request.Context(), params, createdBy)
	if err != nil {
		response.RespErr(ctx, http.StatusInternalServerError, "上传脚本文件失败: "+err.Error())
		return
	}

	auditTask, err := c.auditService.GetAuditTaskById(task.ID)
	if err != nil {
		response.RespErr(ctx, http.StatusInternalServerError, "获取脚本失败: "+err.Error())
		return
	}

	response.RespOK(ctx, http.StatusOK, auditTask)
}

// ListAuditTask 获取脚本列表
func (c *AuditController) ListAuditTask(ctx *gin.Context) {
	var params model.AuditTaskQueryParams
	if err := ctx.ShouldBindQuery(&params); err != nil {
		response.RespErr(ctx, http.StatusBadRequest, "请求参数错误: "+err.Error())
		return
	}

	scripts, total, err := c.auditService.ListAuditTask(&params)
	if err != nil {
		response.RespErr(ctx, http.StatusInternalServerError, "获取脚本列表失败: "+err.Error())
		return
	}

	response.RespOKWithPage(ctx, http.StatusOK, scripts, params.PageNum, params.PageSize, int(total))
}

func (c *AuditController) ListAuditTaskDetail(ctx *gin.Context) {
	var params model.AuditTaskDetailQueryParams
	if err := ctx.ShouldBindQuery(&params); err != nil {
		response.RespErr(ctx, http.StatusBadRequest, "请求参数错误: "+err.Error())
		return
	}
	if params.AuditTaskId <= 0 {
		response.RespErr(ctx, http.StatusBadRequest, "无效的审核任务ID")
		return
	}

	// 设置默认分页参数
	if params.Page <= 0 {
		params.Page = 1
	}
	if params.PageSize <= 0 || params.PageSize > 100 {
		params.PageSize = 10
	}

	scripts, total, err := c.auditService.ListAuditTaskDetail(&params)
	if err != nil {
		response.RespErr(ctx, http.StatusInternalServerError, "获取脚本列表失败: "+err.Error())
		return
	}

	response.RespOKWithPage(ctx, http.StatusOK, scripts, params.Page, params.PageSize, int(total))
}

// ListAuditTaskRuleHits 获取任务中所有 SQL 命中的审核规则。
func (c *AuditController) ListAuditTaskRuleHits(ctx *gin.Context) {
	auditTaskId, err := strconv.ParseInt(ctx.Query("auditTaskId"), 10, 64)
	if err != nil {
		response.RespErr(ctx, http.StatusBadRequest, "无效的审核任务ID")
		return
	}
	hits, err := c.auditService.ListAuditTaskRuleHits(ctx.Request.Context(), auditTaskId)
	if err != nil {
		response.RespErr(ctx, http.StatusInternalServerError, "获取审核规则失败: "+err.Error())
		return
	}
	response.RespOK(ctx, http.StatusOK, hits)
}

// ListAuditTaskRuleSQLs 获取命中指定规则的 SQL 明细。
func (c *AuditController) ListAuditTaskRuleSQLs(ctx *gin.Context) {
	var params model.AuditRuleSQLQueryParams
	if err := ctx.ShouldBindQuery(&params); err != nil {
		response.RespErr(ctx, http.StatusBadRequest, "请求参数错误: "+err.Error())
		return
	}
	sqls, total, err := c.auditService.ListAuditTaskRuleSQLs(ctx.Request.Context(), &params)
	if err != nil {
		response.RespErr(ctx, http.StatusBadRequest, err.Error())
		return
	}
	response.RespOKWithPage(ctx, http.StatusOK, sqls, params.Page, params.PageSize, int(total))
}

// GetScript 获取脚本详情
func (c *AuditController) GetScript(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		response.RespErr(ctx, http.StatusBadRequest, "无效的ID")
		return
	}

	script, err := c.auditService.GetAuditTaskById(id)
	if err != nil {
		response.RespErr(ctx, http.StatusInternalServerError, "获取脚本失败: "+err.Error())
		return
	}

	response.RespOK(ctx, http.StatusOK, script)
}

// AuditScript 审核脚本
func (c *AuditController) AuditScript(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		response.RespErr(ctx, http.StatusBadRequest, "无效的ID")
		return
	}

	var auditReq model.AuditRequest
	if err := ctx.ShouldBindJSON(&auditReq); err != nil {
		response.RespErr(ctx, http.StatusBadRequest, "请求参数错误: "+err.Error())
		return
	}

	// 获取审核人（可以从认证信息中获取）
	auditedBy := ctx.GetString("username")
	if auditedBy == "" {
		auditedBy = "system" // 默认值，实际应从认证中获取
	}

	if err := c.auditService.AuditScript(id, &auditReq, auditedBy); err != nil {
		response.RespErr(ctx, http.StatusInternalServerError, "审核脚本失败: "+err.Error())
		return
	}

	response.RespOK(ctx, http.StatusOK, gin.H{"message": "审核成功"})
}

// RunAuditTask 使用规则引擎审核审核任务
func (c *AuditController) RunAuditTask(ctx *gin.Context) {
	var req model.AuditRunRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.RespErr(ctx, http.StatusBadRequest, "请求参数错误: "+err.Error())
		return
	}

	auditedBy := ctx.GetString("username")
	if auditedBy == "" {
		auditedBy = "system"
	}

	task, err := c.auditService.RunAuditTask(ctx.Request.Context(), req.AuditTaskId, auditedBy)
	if err != nil {
		status := http.StatusInternalServerError
		if errors.Is(err, service.ErrExecutionTaskActive) || errors.Is(err, service.ErrTaskOperationInProgress) {
			status = http.StatusConflict
		}
		response.RespErr(ctx, status, "审核失败: "+err.Error())
		return
	}
	response.RespOK(ctx, http.StatusOK, task)
}

// ListAuditRules 查询数据库中的审核规则
func (c *AuditController) ListAuditRules(ctx *gin.Context) {
	enabledOnly := true
	if ctx.Query("enabled") == "false" {
		enabledOnly = false
	}
	rules, err := c.auditService.ListAuditRules(ctx.Request.Context(), ctx.Query("dbType"), enabledOnly)
	if err != nil {
		response.RespErr(ctx, http.StatusInternalServerError, "获取审核规则失败: "+err.Error())
		return
	}
	response.RespOK(ctx, http.StatusOK, rules)
}

// ExecuteAuditTask 以任务为粒度执行审核任务中的 SQL。
func (c *AuditController) ExecuteAuditTask(ctx *gin.Context) {
	var req model.AuditExecuteRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.RespErr(ctx, http.StatusBadRequest, "请求参数错误: "+err.Error())
		return
	}
	executedBy := ctx.GetString("username")
	if executedBy == "" {
		executedBy = "system"
	}
	task, err := c.executionService.ExecuteAuditTask(ctx.Request.Context(), req.AuditTaskId, executedBy)
	if err != nil {
		writeExecutionError(ctx, err)
		return
	}
	response.RespOK(ctx, http.StatusOK, task)
}

// ListExecutionTasks 查询某审核任务的执行记录。
func (c *AuditController) ListExecutionTasks(ctx *gin.Context) {
	auditTaskId, err := strconv.ParseInt(ctx.Query("auditTaskId"), 10, 64)
	if err != nil || auditTaskId <= 0 {
		response.RespErr(ctx, http.StatusBadRequest, "无效的审核任务ID")
		return
	}
	tasks, err := c.executionService.ListExecutionTasks(ctx.Request.Context(), auditTaskId)
	if err != nil {
		writeExecutionError(ctx, err)
		return
	}
	response.RespOK(ctx, http.StatusOK, tasks)
}

// GetExecutionTask 查询单条执行任务。
func (c *AuditController) GetExecutionTask(ctx *gin.Context) {
	executionTaskId, err := strconv.ParseInt(ctx.Query("executionTaskId"), 10, 64)
	if err != nil || executionTaskId <= 0 {
		response.RespErr(ctx, http.StatusBadRequest, "无效的执行任务ID")
		return
	}
	task, err := c.executionService.GetExecutionTask(ctx.Request.Context(), executionTaskId)
	if err != nil {
		writeExecutionError(ctx, err)
		return
	}
	response.RespOK(ctx, http.StatusOK, task)
}

// KillExecutionTask 终止执行任务对应的数据库会话。
func (c *AuditController) KillExecutionTask(ctx *gin.Context) {
	var req model.AuditExecutionKillRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.RespErr(ctx, http.StatusBadRequest, "请求参数错误: "+err.Error())
		return
	}
	killedBy := ctx.GetString("username")
	if killedBy == "" {
		killedBy = "system"
	}
	task, err := c.executionService.KillExecutionTask(ctx.Request.Context(), req.ExecutionTaskId, killedBy)
	if err != nil {
		writeExecutionError(ctx, err)
		return
	}
	response.RespOK(ctx, http.StatusOK, task)
}

func writeExecutionError(ctx *gin.Context, err error) {
	status := http.StatusInternalServerError
	switch {
	case errors.Is(err, service.ErrAuditTaskNotFound), errors.Is(err, service.ErrExecutionTaskNotFound):
		status = http.StatusNotFound
	case errors.Is(err, service.ErrAuditNotApproved), errors.Is(err, service.ErrNoExecutableStatements), errors.Is(err, service.ErrExecutionTaskNotRunning), errors.Is(err, service.ErrExecutionSessionMissing):
		status = http.StatusBadRequest
	case errors.Is(err, service.ErrExecutionTaskActive), errors.Is(err, service.ErrTaskOperationInProgress):
		status = http.StatusConflict
	}
	response.RespErr(ctx, status, err.Error())
}

// DeleteScript 删除脚本
func (c *AuditController) DeleteScript(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		response.RespErr(ctx, http.StatusBadRequest, "无效的ID")
		return
	}

	if err := c.auditService.DeleteScript(id); err != nil {
		response.RespErr(ctx, http.StatusInternalServerError, "删除脚本失败: "+err.Error())
		return
	}

	response.RespOK(ctx, http.StatusOK, gin.H{"message": "删除成功"})
}

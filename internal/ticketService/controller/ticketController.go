package controller

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"DBAssistant/internal/ticketService/model"
	"DBAssistant/internal/ticketService/service"
	response "DBAssistant/pkg/response"
)

// TicketController 处理工单相关的HTTP请求
type TicketController struct {
	ticketService *service.TicketService
}

// NewTicketController 创建一个新的TicketController实例
func NewTicketController(ticketService *service.TicketService) *TicketController {
	return &TicketController{
		ticketService: ticketService,
	}
}

// RegisterRoutes 注册工单相关的路由
func (c *TicketController) RegisterRoutes(router *gin.Engine) {
	ticketGroup := router.Group("/api/tickets")
	{
		ticketGroup.POST("", c.CreateTicket)
		ticketGroup.GET("", c.ListTickets)
		ticketGroup.GET("/:id", c.GetTicket)
		ticketGroup.PUT("/:id/status", c.UpdateTicketStatus)
		ticketGroup.PUT("/:id", c.UpdateTicket)
	}
}

// CreateTicket 创建新工单
func (c *TicketController) CreateTicket(ctx *gin.Context) {
	var ticketReq model.Ticket
	if err := ctx.ShouldBindJSON(&ticketReq); err != nil {
		response.RespErr(ctx, http.StatusBadRequest, "请求参数错误")
		return
	}

	// TODO: 调用service层创建工单
	ticket, err := c.ticketService.CreateTicket(&ticketReq)
	if err != nil {
		response.RespErr(ctx, http.StatusInternalServerError, "创建工单失败: "+err.Error())
		return
	}

	response.RespOK(ctx, http.StatusCreated, ticket)
}

// ListTickets 获取工单列表
func (c *TicketController) ListTickets(ctx *gin.Context) {
	// TODO: 支持分页和筛选
	status := ctx.Query("status")
	applicant := ctx.Query("applicant")

	// TODO: 调用service层获取工单列表
	tickets, err := c.ticketService.ListTickets(status, applicant)
	if err != nil {
		response.RespErr(ctx, http.StatusInternalServerError, "获取工单列表失败: "+err.Error())
		return
	}

	response.RespOK(ctx, http.StatusOK, tickets)
}

// GetTicket 获取单个工单详情
func (c *TicketController) GetTicket(ctx *gin.Context) {
	id := ctx.Param("id")

	// TODO: 调用service层获取工单详情
	ticket, err := c.ticketService.GetTicket(id)
	if err != nil {
		response.RespErr(ctx, http.StatusInternalServerError, "获取工单详情失败: "+err.Error())
		return
	}

	if ticket == nil {
		response.RespErr(ctx, http.StatusNotFound, "工单不存在")
		return
	}

	response.RespOK(ctx, http.StatusOK, ticket)
}

// UpdateTicketStatus 更新工单状态
func (c *TicketController) UpdateTicketStatus(ctx *gin.Context) {
	id := ctx.Param("id")
	var statusReq struct {
		Status  model.TicketStatus `json:"status"`
		Remarks string             `json:"remarks"`
	}

	if err := ctx.ShouldBindJSON(&statusReq); err != nil {
		response.RespErr(ctx, http.StatusBadRequest, "请求参数错误")
		return
	}

	// TODO: 调用service层更新工单状态
	err := c.ticketService.UpdateTicketStatus(id, statusReq.Status, statusReq.Remarks)
	if err != nil {
		response.RespErr(ctx, http.StatusInternalServerError, "更新工单状态失败: "+err.Error())
		return
	}

	response.RespOK(ctx, http.StatusOK, nil)
}

// UpdateTicket 更新工单信息
func (c *TicketController) UpdateTicket(ctx *gin.Context) {
	id := ctx.Param("id")
	var ticketReq model.Ticket
	if err := ctx.ShouldBindJSON(&ticketReq); err != nil {
		response.RespErr(ctx, http.StatusBadRequest, "请求参数错误")
		return
	}

	// TODO: 调用service层更新工单
	err := c.ticketService.UpdateTicket(id, &ticketReq)
	if err != nil {
		response.RespErr(ctx, http.StatusInternalServerError, "更新工单失败: "+err.Error())
		return
	}

	response.RespOK(ctx, http.StatusOK, nil)
}

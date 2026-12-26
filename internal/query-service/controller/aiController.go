package controller

import (
	"errors"
	"log"
	"net/http"

	"DBAssistant/internal/query-service/models"
	"DBAssistant/internal/query-service/service"
	response "DBAssistant/pkg/response"

	"github.com/gin-gonic/gin"
)

// AIController 中文转 SQL 接口
type AIController struct {
	aiService service.AISQLService
}

func NewAIController() *AIController {
	return &AIController{aiService: service.NewAISQLService()}
}

// GenerateSQL 根据中文需求与当前库表结构生成只读 SQL。
func (c *AIController) GenerateSQL(ctx *gin.Context) {
	var req models.AISQLRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.RespErr(ctx, http.StatusBadRequest, "请求参数错误: "+err.Error())
		return
	}
	result, err := c.aiService.Generate(ctx.Request.Context(), &req)
	if err != nil {
		status := http.StatusInternalServerError
		switch {
		case errors.Is(err, service.ErrAIUnavailable):
			status = http.StatusServiceUnavailable
		case errors.Is(err, service.ErrAIInvalidSQL):
			status = http.StatusUnprocessableEntity
		case errors.Is(err, service.ErrAIUpstream):
			status = http.StatusBadGateway
		case errors.Is(err, service.ErrAIInvalidRequest):
			status = http.StatusBadRequest
		}
		log.Printf("GenerateSQL failed: %v", err)
		response.RespErr(ctx, status, err.Error())
		return
	}
	response.RespOK(ctx, http.StatusOK, result)
}

package service_api

import (
	"DBAssistant/internal/change-service/controller"
	"DBAssistant/pkg/middlerware/authz"
	"github.com/gin-gonic/gin"
)

// RegisterRoutes 注册路由
func InitUploadRoutes(r *gin.Engine) {
	uploadController := controller.NewUploadController()
	uploadGroup := r.Group("/tenant/api/v1/change")
	{
		uploadGroup.POST("/audit/task",
			authz.RequirePermission(authz.NewClient(), "change:write"),
			uploadController.CreateAuditTask,
		)
		//uploadGroup.POST("/sql", c.CreateSqlScript)
		uploadGroup.GET("/audit/task", uploadController.ListAuditTask)
		uploadGroup.GET("/audit/task/detail", uploadController.ListAuditTaskDetail)
		uploadGroup.GET("/audit/task/rules", uploadController.ListAuditTaskRuleHits)
		uploadGroup.GET("/audit/task/rule-sqls", uploadController.ListAuditTaskRuleSQLs)
		uploadGroup.POST("/audit/task/run",
			authz.RequirePermission(authz.NewClient(), "change:write"),
			uploadController.RunAuditTask,
		)
		uploadGroup.POST("/audit/task/execute",
			authz.RequirePermission(authz.NewClient(), "change:write"),
			uploadController.ExecuteAuditTask,
		)
		uploadGroup.GET("/audit/task/executions", uploadController.ListExecutionTasks)
		uploadGroup.GET("/audit/execution", uploadController.GetExecutionTask)
		uploadGroup.POST("/audit/execution/kill",
			authz.RequirePermission(authz.NewClient(), "change:write"),
			uploadController.KillExecutionTask,
		)
		uploadGroup.GET("/audit/rules", uploadController.ListAuditRules)
		//uploadGroup.GET("/:id", c.GetScript)
		//uploadGroup.POST("/:id/audit", c.AuditScript)
		//uploadGroup.DELETE("/:id", c.DeleteScript)
	}
}

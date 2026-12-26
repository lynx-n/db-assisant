package service_api

import (
	"DBAssistant/internal/query-service/controller"
	"github.com/gin-gonic/gin"
)

func InitQueryRouter(r *gin.Engine) {
	queryController := controller.NewQueryController()
	aiController := controller.NewAIController()

	queryGroup := r.Group("/tenant/api/v1/query")
	{
		// 执行SQL查询
		queryGroup.POST("/execute", queryController.ExecuteQuery)
		// 获取执行计划
		queryGroup.POST("/explain", queryController.GetExecutionPlan)
		// 中文转 SQL
		queryGroup.POST("/ai/generate", aiController.GenerateSQL)
		// 终止会话
		queryGroup.POST("/kill", queryController.KillSession)

		// SQL收藏管理
		sqlGroup := queryGroup.Group("/sql")
		{
			// 保存SQL
			sqlGroup.POST("/save", queryController.SaveSQL)
			// 更新SQL
			sqlGroup.PUT("/update", queryController.UpdateSQL)
			// 删除SQL
			sqlGroup.DELETE("/delete/:id", queryController.DeleteSQL)
			// 根据ID获取SQL
			sqlGroup.GET("/get/:id", queryController.GetSQLById)
			// 获取SQL列表
			sqlGroup.GET("/list", queryController.GetSavedSQLList)
		}

		// 查询历史管理
		historyGroup := queryGroup.Group("/history")
		{
			// 获取查询历史
			historyGroup.GET("", queryController.GetQueryHistory)
		}
	}
}

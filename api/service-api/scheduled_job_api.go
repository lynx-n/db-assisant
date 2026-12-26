package service_api

import (
	"DBAssistant/internal/instance-service/controller"
	"DBAssistant/pkg/middlerware/authz"

	"github.com/gin-gonic/gin"
)

// InitScheduledJobRouter 管理面定时任务接口，仅平台管理员可访问。
func InitScheduledJobRouter(r *gin.Engine) {
	jobController := controller.NewScheduledJobController()
	group := r.Group("/tenant/api/v1/system/jobs")
	group.Use(authz.RequirePlatformAdmin(authz.NewClient()))
	{
		group.GET("", jobController.ListJobs)
		group.POST("", jobController.CreateJob)
		group.GET("/handlers", jobController.ListHandlers)
		group.PUT("/:id", jobController.UpdateJob)
		group.DELETE("/:id", jobController.DeleteJob)
		group.POST("/:id/run", jobController.RunNow)
		group.GET("/:id/runs", jobController.ListRuns)
	}
}

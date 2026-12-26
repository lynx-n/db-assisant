package service_api

import (
	"DBAssistant/internal/instance-service/controller"
	"DBAssistant/pkg/middlerware/authz"

	"github.com/gin-gonic/gin"
)

func InitInstanceOperationRouter(r *gin.Engine) {
	operationController := controller.NewInstanceOperationController()
	operationGroup := r.Group("/tenant/api/v1/instance-operation")
	{
		operationGroup.GET("/options", operationController.Options)
		operationGroup.GET("/:operationId", operationController.Get)
	}
	instanceGroup := r.Group("/tenant/api/v1/instance")
	{
		instanceGroup.GET("/:instanceId/operations", operationController.List)
		instanceGroup.POST("/:instanceId/operation",
			authz.RequirePermission(authz.NewClient(), "instance:write"),
			operationController.Submit,
		)
	}
}

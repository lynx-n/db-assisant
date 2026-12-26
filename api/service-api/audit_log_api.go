package service_api

import (
	"DBAssistant/internal/instance-service/controller"
	"DBAssistant/pkg/middlerware/authz"

	"github.com/gin-gonic/gin"
)

func InitAuditLogRouter(r *gin.Engine) {
	logController := controller.NewAuditLogController()
	tenantGroup := r.Group("/tenant/api/v1/logs")
	{
		tenantGroup.GET("", logController.ListTenantLogs)
	}
	adminGroup := r.Group("/tenant/api/v1/system/logs")
	adminGroup.Use(authz.RequirePlatformAdmin(authz.NewClient()))
	{
		adminGroup.GET("", logController.ListAdminLogs)
	}
}

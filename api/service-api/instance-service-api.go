package service_api

import (
	"DBAssistant/internal/instance-service/controller"

	"github.com/gin-gonic/gin"
)

func InitInstanceRouter(r *gin.Engine) {
	instanceController := controller.NewInstanceController()
	instanceGroup := r.Group("/tenant/api/v1/instance")
	{
		instanceGroup.POST("", instanceController.ImportInstance)
		instanceGroup.POST("/list", instanceController.ListInstances)
		instanceGroup.POST("/:instanceId/sync", instanceController.SyncInstance)
		instanceGroup.GET("/:instanceId", instanceController.GetInstanceDetail)
		instanceGroup.PUT("/:instanceId", instanceController.UpdateInstance)
		instanceGroup.DELETE("/:instanceId", instanceController.DeleteInstance)
	}

	provisionController := controller.NewProvisionController()
	provisionGroup := r.Group("/tenant/api/v1/instance/provision")
	{
		provisionGroup.POST("", provisionController.SubmitCreateTask)
		// 静态路由必须放在 :taskID 前面
		provisionGroup.GET("/options", provisionController.ListCreateOptions)
		provisionGroup.GET("/tasks", provisionController.ListCreateTasks)
		provisionGroup.GET("/:taskId", provisionController.GetCreateTask)
	}
}

func InitSchemaRouter(r *gin.Engine) {
	schemaController := controller.NewSchemaController()
	schemaGroup := r.Group("/tenant/api/v1/schema")
	{
		schemaGroup.POST("", schemaController.CreateSchema)
		schemaGroup.POST("/list", schemaController.ListSchemas)
		schemaGroup.GET("/:id", schemaController.GetSchemaByID)
		schemaGroup.PUT("", schemaController.UpdateSchema)
		schemaGroup.DELETE("/:id", schemaController.DeleteSchema)
	}
}

func InitAccountRouter(r *gin.Engine) {
	accountController := controller.NewAccountController()
	accountGroup := r.Group("/tenant/api/v1/account")
	{
		accountGroup.POST("", accountController.CreateAccount)
		accountGroup.POST("/list", accountController.ListAccounts)
		accountGroup.POST("/grant", accountController.GrantAccountPrivileges)
		accountGroup.POST("/system/ensure", accountController.EnsureSystemAccounts)
		accountGroup.PUT("/rotation", accountController.UpdateAccountRotation)
		accountGroup.POST("/:id/rotate", accountController.RotateSystemAccount)
		accountGroup.GET("/:id", accountController.GetAccountByID)
		accountGroup.PUT("", accountController.UpdateAccount)
		accountGroup.DELETE("/:id", accountController.DeleteAccount)
	}
}

func InitMetaRouter(r *gin.Engine) {
	metaController := controller.NewMetaController()
	metaGroup := r.Group("/tenant/api/v1/meta")
	{
		metaGroup.POST("/:metaType", metaController.QueryMetaInfo)
		metaGroup.GET("/privilege", metaController.QueryAccountPrivileges)
		metaGroup.POST("/privilege", metaController.GrantAccountPrivileges)
	}
}

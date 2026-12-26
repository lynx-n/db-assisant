package api

import (
	"DBAssistant/internal/auth-service/controller"
	middleware "DBAssistant/pkg/middlerware/auth"
	"github.com/gin-gonic/gin"
)

func InitIAMRouter(r *gin.Engine) {
	InitRoleRouter(r)
	InitPermissionRouter(r)
	InitRelationRouter(r)
	InitUserRouter(r)
	InitAuthRouter(r)
	InitOrganizationRouter(r)
	InitMenuRouter(r)
}

func InitOrganizationRouter(r *gin.Engine) {
	// 初始化项目管理路由
	organizationController := controller.NewOrganizationController()
	organizationGroup := r.Group("/tenant/api/v1/auth/organization")
	organizationGroup.Use(middleware.AuthMiddleware())
	{
		organizationGroup.POST("", organizationController.CreateOrganization)
		organizationGroup.PUT("", organizationController.UpdateOrganization)
		organizationGroup.GET("", organizationController.ListOrganization)
		organizationGroup.DELETE("/:id", organizationController.DeleteOrganization)
		organizationGroup.GET("/:id/members", controller.NewScopedRoleController().MembersOfOrg)
	}
}

func InitRoleRouter(r *gin.Engine) {
	roleController := controller.NewRoleController()
	roleGroup := r.Group("/tenant/api/v1/auth/role")
	roleGroup.Use(middleware.AuthMiddleware())
	{
		roleGroup.POST("", roleController.CreateRole)
		roleGroup.GET("", roleController.ListRoles)
		roleGroup.PUT("", roleController.UpdateRole)
		roleGroup.DELETE("/:roleId", roleController.DeleteRole)
		roleGroup.GET("/binding", controller.NewScopedRoleController().ListBindings)
	}
}

func InitPermissionRouter(r *gin.Engine) {
	permissionController := controller.NewPermissionController()
	permissionGroup := r.Group("/tenant/api/v1/auth/permission")
	permissionGroup.Use(middleware.AuthMiddleware())
	{
		permissionGroup.POST("", permissionController.CreatePermission)
		permissionGroup.GET("", permissionController.ListPermission)
		permissionGroup.PUT("", permissionController.UpdatePermission)
		permissionGroup.DELETE("/:id", permissionController.DeletePermission)
	}

}

func InitRelationRouter(r *gin.Engine) {
	rolePermissionController := controller.NewRolePermissionController()
	rolePermissionGroup := r.Group("/tenant/api/v1/auth/role/permission")
	rolePermissionGroup.Use(middleware.AuthMiddleware())
	{
		rolePermissionGroup.GET("", rolePermissionController.ListRolePermission)
		rolePermissionGroup.POST("", rolePermissionController.AssignRolePermissions)
		rolePermissionGroup.DELETE("", rolePermissionController.DeleteRolePermission)
		rolePermissionGroup.PUT("", rolePermissionController.UpdateRolePermission)
	}

	roleMenuController := controller.NewRoleMenuController()
	roleMenuGroup := r.Group("/tenant/api/v1/auth/role/menu")
	roleMenuGroup.Use(middleware.AuthMiddleware())
	{
		roleMenuGroup.GET("", roleMenuController.ListRoleMenu)
		roleMenuGroup.POST("", roleMenuController.AssignRoleMenu)
		roleMenuGroup.DELETE("", roleMenuController.DeleteMenuFromRole)
		roleMenuGroup.PUT("", roleMenuController.UpdateRoleMenu)
	}

	projectController := controller.NewProjectController()
	projectGroup := r.Group("/tenant/api/v1/auth/project")
	projectGroup.Use(middleware.AuthMiddleware())
	{
		projectGroup.GET("", projectController.List)
		projectGroup.POST("", projectController.Create)
		projectGroup.PUT("", projectController.Update)
		projectGroup.DELETE("/:id", projectController.Delete)
		projectGroup.GET("/:id/members", projectController.Members)
	}

	scopedRoleController := controller.NewScopedRoleController()
	userRoleGroup := r.Group("/tenant/api/v1/auth/user/role")
	userRoleGroup.Use(middleware.AuthMiddleware())
	{

		// 标准企业模型：角色绑定到组织作用域，按 scope 校验
		userRoleGroup.POST("/scoped", scopedRoleController.AssignScopedRole)
		userRoleGroup.DELETE("/scoped", scopedRoleController.RemoveScopedRole)
		userRoleGroup.GET("/scopes", scopedRoleController.BindingsOfUser)
	}
}

func InitUserRouter(r *gin.Engine) {
	userController := controller.NewUserController()
	userGroup := r.Group("/tenant/api/v1/user")
	userGroup.Use(middleware.AuthMiddleware())
	{
		userGroup.POST("", userController.CreateUser)
		userGroup.POST("/list", userController.ListUser)
		userGroup.GET("/info", userController.SearchUserInfo)
		userGroup.PUT("", userController.UpdateUser)
		userGroup.DELETE("/:id", userController.DeleteUser)
	}
}

func InitMenuRouter(r *gin.Engine) {
	menuController := controller.NewMenuController()
	menuGroup := r.Group("/tenant/api/v1/auth/menu")
	menuGroup.Use(middleware.AuthMiddleware())
	{
		menuGroup.POST("", menuController.CreateMenu)
		menuGroup.GET("", menuController.ListMenu)
		menuGroup.PUT("", menuController.UpdateMenu)
		menuGroup.DELETE("/:id", menuController.DeleteMenu)
	}
}

func InitAuthRouter(r *gin.Engine) {
	authController := controller.NewAuthController()
	authGroup := r.Group("/tenant/api/v1/auth")
	{
		authGroup.POST("/login", authController.Login)
		authGroup.POST("/logout", authController.Logout)
		authGroup.GET("/me", middleware.AuthMiddleware(), authController.Me)
		authGroup.GET("/me/scopes", middleware.AuthMiddleware(), controller.NewScopedRoleController().MyScopes)
	}
}

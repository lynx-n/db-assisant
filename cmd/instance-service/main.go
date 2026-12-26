package main

import (
	"context"

	service_api "DBAssistant/api/service-api"
	"DBAssistant/internal/instance-service/middleware"
	"DBAssistant/internal/instance-service/repository"
	"DBAssistant/internal/instance-service/service"
	"DBAssistant/pkg/logging"
	"DBAssistant/pkg/middlerware/db"
	"DBAssistant/pkg/utils"
	"fmt"
	"log"
	"log/slog"
	"os"
	"time"

	_ "DBAssistant/api/swagger/docs"

	authmw "DBAssistant/pkg/middlerware/auth"
	"DBAssistant/pkg/middlerware/authz"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	ginSwagger "github.com/swaggo/gin-swagger"
	"github.com/swaggo/gin-swagger/swaggerFiles"
)

func main() {
	logging.Init("instance-service")
	// 加载配置
	config, err := utils.LoadConfig("/Users/darren/go/src/DBAssistant/cmd/instance-service/config-dev.yml")
	if err != nil {
		log.Fatal("无法加载配置文件:", err)
	}

	// 初始化数据库
	err = db.InitDBFromConfig(db.ConfigFromDB(config.DBConfig))
	if err != nil {
		log.Fatal("数据库连接失败:", err)
	}
	// 单实例部署：进程重启后，之前处于 RUNNING 的任务已无法继续，标记为中断。
	if err := repository.NewProvisionTaskRepository().MarkInterrupted(); err != nil {
		log.Printf("标记历史创建任务为中断失败（首次部署可忽略）: %v", err)
	}
	jobCtx, cancelJobs := context.WithCancel(context.Background())
	defer cancelJobs()
	scheduledJobs := service.NewScheduledJobService()
	if err := scheduledJobs.EnsureBuiltinJobs(jobCtx); err != nil {
		log.Printf("初始化内置定时任务失败: %v", err)
	}
	service.StartScheduledJobLoop(jobCtx, 30*time.Second, scheduledJobs)

	// 创建Gin实例：访问日志统一走结构化 RequestLogMiddleware，避免重复 plaintext 日志。
	if os.Getenv("GIN_MODE") == "" {
		gin.SetMode(gin.ReleaseMode)
	}
	r := gin.New()
	r.Use(gin.Recovery())

	// 统一鉴权：Access_token / Refresh_token 由 IAM 签发
	r.Use(authmw.AuthMiddleware())
	// 业务路由前加载 IAM 作用域，租户请求带 X-Project-ID 时校验项目权限。
	r.Use(middleware.RequestLogMiddleware(slog.Default()))
	r.Use(authz.Context(authz.NewClient()))
	r.Use(middleware.AuditMiddleware(service.NewAuditLogService()))

	// 设置CORS中间件
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"*"}, // 允许所有来源
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization", "Access_token", "Refresh_token", "X-Project-Id", "X-Request-Id"},
		ExposeHeaders:    []string{"Content-Length", "Access_token", "Refresh_token", "X-Request-Id"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	service_api.InitInstanceRouter(r)
	service_api.InitInstanceOperationRouter(r)
	service_api.InitSchemaRouter(r)
	service_api.InitAccountRouter(r)
	service_api.InitMetaRouter(r)
	service_api.InitScheduledJobRouter(r)
	service_api.InitAuditLogRouter(r)

	// 添加Swagger路由
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// 启动服务
	err = r.Run(fmt.Sprintf(":%s", config.ServerConfig.Port))
	if err != nil {
		log.Fatal("服务启动失败:", err)
	}
}

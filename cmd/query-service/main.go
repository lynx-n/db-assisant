package main

import (
	service_api "DBAssistant/api/service-api"
	"DBAssistant/pkg/middlerware/db"
	"DBAssistant/pkg/utils"
	"fmt"
	"log"
	"time"

	_ "DBAssistant/api/swagger/docs"

	authmw "DBAssistant/pkg/middlerware/auth"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	ginSwagger "github.com/swaggo/gin-swagger"
	"github.com/swaggo/gin-swagger/swaggerFiles"
)

func main() {
	// 加载配置
	config, err := utils.LoadConfig("/Users/darren/go/src/DBAssistant/cmd/query-service/config-dev.yml")
	if err != nil {
		log.Fatal("无法加载配置文件:", err)
	}

	// 初始化数据库
	err = db.InitDBFromConfig(db.ConfigFromDB(config.DBConfig))
	if err != nil {
		log.Fatal("数据库连接失败:", err)
	}
	// 创建Gin实例
	r := gin.Default()

	// 统一鉴权：Access_token / Refresh_token 由 IAM 签发
	r.Use(authmw.AuthMiddleware())

	// 设置CORS中间件
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"*"}, // 允许所有来源
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: false,
		MaxAge:           12 * time.Hour,
	}))

	service_api.InitQueryRouter(r)

	// 添加Swagger路由
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// 启动服务
	err = r.Run(fmt.Sprintf(":%s", config.ServerConfig.Port))
	if err != nil {
		log.Fatal("服务启动失败:", err)
	}
}

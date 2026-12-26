package main

import (
	service_api "DBAssistant/internal/auth-service/api"
	"DBAssistant/pkg/config"
	"DBAssistant/pkg/middlerware/db"
	"DBAssistant/pkg/utils"
	"flag"
	"fmt"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/spf13/viper"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"log"
	"os"
	"time"
)

var (
	configFile string
	port       int
)

func init() {
	flag.StringVar(&configFile, "config", "configDev.yml", "配置文件路径")
	flag.IntVar(&port, "port", 8083, "服务端口")
}

func main() {
	// 加载配置
	if err := config.InitConfig("/Users/darren/go/src/DBAssistant/internal/auth-service/"); err != nil {
		log.Fatalf("Failed to initialize config: %v", err)
	}

	cfg := config.GetConfig()

	// 初始化数据库
	err := db.InitDBFromConfig(config.GetConfig().Database)
	if err != nil {
		log.Fatal("数据库连接失败:", err)
	}

	// 创建Gin实例
	r := gin.Default()

	// 设置CORS中间件
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"*"}, // 允许所有来源
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))
	// 注册路由
	service_api.InitIAMRouter(r)

	err = utils.InitSnowflake(1) // 参数为机器ID，范围0-1023
	if err != nil {
		log.Fatal("初始化ID失败", err)
	}

	// 启动服务
	err = r.Run(fmt.Sprintf(":%s", fmt.Sprint(cfg.App.Port)))
	if err != nil {
		log.Fatal("服务启动失败:", err)
	}
}

// 加载配置
func loadConfig(configFile string) (*viper.Viper, error) {
	config := viper.New()
	config.SetConfigFile(configFile)
	if err := config.ReadInConfig(); err != nil {
		return nil, fmt.Errorf("读取配置文件失败: %w", err)
	}
	return config, nil
}

// 初始化数据库连接
func initDB(config *viper.Viper) (*gorm.DB, error) {
	dbConfig := config.GetStringMapString("database")
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		dbConfig["username"],
		dbConfig["password"],
		dbConfig["host"],
		dbConfig["port"],
		dbConfig["dbname"])

	// 配置GORM日志
	gormLogger := logger.New(
		log.New(os.Stdout, "\r\n", log.LstdFlags),
		logger.Config{
			SlowThreshold: 200,
			LogLevel:      logger.Info,
			Colorful:      true,
		},
	)

	// 连接数据库
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{
		Logger: gormLogger,
	})
	if err != nil {
		return nil, fmt.Errorf("连接数据库失败: %w", err)
	}

	return db, nil
}

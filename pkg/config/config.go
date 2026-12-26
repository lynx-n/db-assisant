package config

import (
	"fmt"
	"github.com/spf13/viper"
	"log"
	"strings"
)

type AppConfig struct {
	Name    string `mapstructure:"name"`
	Version string `mapstructure:"version"`
	Port    int    `mapstructure:"port"`
	Mode    string `mapstructure:"mode"`
}

type DatabaseConfig struct {
	Driver       string `mapstructure:"driver"`
	TablePrefix  string `mapstructure:"tablePrefix"`
	Host         string `mapstructure:"host"`
	Port         int    `mapstructure:"port"`
	Username     string `mapstructure:"username"`
	Password     string `mapstructure:"password"`
	SchemaName   string `mapstructure:"schemaName"`
	MaxOpenConns int    `mapstructure:"maxOpenConns"`
	MaxIdleConns int    `mapstructure:"maxIdleCon"`
}

type RedisConfig struct {
	Driver   string `mapstructure:"driver"`
	Host     string `mapstructure:"host"`
	Port     int    `mapstructure:"port"`
	Password string `mapstructure:"password"`
	DB       int    `mapstructure:"db"`
	PoolSize int    `mapstructure:"pool_size"`
}

type JWTConfig struct {
	Secret                  string `mapstructure:"secret"`
	TokenExpireHours        int    `mapstructure:"token_expire_hours"`
	Issuer                  string `mapstructure:"issuer"`
	RefreshTokenExpireHours int    `mapstructure:"refresh_token_expire_hours"`
}

type LogConfig struct {
	Level      string `mapstructure:"level"`
	Path       string `mapstructure:"path"`
	MaxSize    int    `mapstructure:"max_size"`
	MaxBackups int    `mapstructure:"max_backups"`
	MaxAge     int    `mapstructure:"max_age"`
}

type Config struct {
	App      AppConfig      `mapstructure:"server"`
	Database DatabaseConfig `mapstructure:"database"`
	Redis    RedisConfig    `mapstructure:"redis"`
	JWT      JWTConfig      `mapstructure:"jwt"`
	Log      LogConfig      `mapstructure:"log"`
}

var GlobalConfig *Config

func InitConfig(configPath string) error {
	if configPath == "" {
		configPath = "./config"
	}

	// 如果路径以 .yaml 或 .yml 结尾，则视为完整文件路径
	if strings.HasSuffix(configPath, ".yaml") || strings.HasSuffix(configPath, ".yml") {
		viper.SetConfigFile(configPath)
	} else {
		viper.SetConfigName("config")   // 配置文件名（无扩展名）
		viper.SetConfigType("yaml")     // 配置文件类型
		viper.AddConfigPath(configPath) // 配置文件路径
	}

	// 设置环境变量前缀，支持从环境变量覆盖配置
	viper.SetEnvPrefix("APP")
	viper.AutomaticEnv()
	viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))

	// 读取配置文件
	if err := viper.ReadInConfig(); err != nil {
		return fmt.Errorf("failed to read config file: %v", err)
	}

	// 将配置解析到结构体
	if err := viper.Unmarshal(&GlobalConfig); err != nil {
		return fmt.Errorf("failed to unmarshal config: %v", err)
	}

	log.Printf("Config loaded successfully from %s", viper.ConfigFileUsed())
	return nil
}

// GetConfig 获取全局配置（线程安全）
func GetConfig() *Config {
	return GlobalConfig
}

// 热重载配置（可选）
func WatchConfig() {
	viper.WatchConfig()
	// 可以添加配置变更的回调函数
}

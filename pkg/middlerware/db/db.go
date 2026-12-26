package db

import (
	"DBAssistant/pkg/config"
	"DBAssistant/pkg/models"
	"fmt"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/schema"
)

var DB *gorm.DB

// ConfigFromDB 把旧版 models.DBConfig 转成新版 config.DatabaseConfig
func ConfigFromDB(c models.DBConfig) config.DatabaseConfig {
	return config.DatabaseConfig{
		Driver:       c.Driver,
		TablePrefix:  c.TablePrefix,
		Host:         c.Host,
		Port:         c.Port,
		Username:     c.Username,
		Password:     c.Password,
		SchemaName:   c.SchemaName,
		MaxOpenConns: c.MaxOpenCon,
		MaxIdleConns: c.MaxIdleCon,
	}
}

// InitDBFromConfig 从配置初始化数据库连接
func InitDBFromConfig(config config.DatabaseConfig) error {
	// 创建新的数据库连接
	db, err := createDBConnection(config)
	if err != nil {
		return err
	}

	DB = db
	return nil
}

// createDBConnection 创建数据库连接
func createDBConnection(config config.DatabaseConfig) (*gorm.DB, error) {
	var dsn string
	var dialector gorm.Dialector

	// 根据驱动类型创建不同的连接
	switch config.Driver {
	case "mysql", "":
		// 默认使用MySQL
		dsn = fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=Local&readTimeout=10s",
			config.Username, config.Password, config.Host, config.Port, config.SchemaName)

		mysqlConfig := mysql.Config{
			DSN:                       dsn,
			DefaultStringSize:         256,
			DisableDatetimePrecision:  true,
			DontSupportRenameIndex:    true,
			DontSupportRenameColumn:   true,
			SkipInitializeWithVersion: true,
		}
		dialector = mysql.New(mysqlConfig)

	default:
		return nil, fmt.Errorf("unsupported database driver: %s", config.Driver)
	}

	// 创建GORM配置
	ormConfig := &gorm.Config{
		NamingStrategy: schema.NamingStrategy{
			SingularTable: true,
			TablePrefix:   config.TablePrefix,
		},
	}

	// 连接数据库
	db, err := gorm.Open(dialector, ormConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	// 设置连接池参数
	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("failed to get database connection: %w", err)
	}

	// 设置最大空闲连接数和最大打开连接数
	if config.MaxIdleConns > 0 {
		sqlDB.SetMaxIdleConns(config.MaxIdleConns)
	} else {
		sqlDB.SetMaxIdleConns(10) // 默认值
	}

	if config.MaxOpenConns > 0 {
		sqlDB.SetMaxOpenConns(config.MaxOpenConns)
	} else {
		sqlDB.SetMaxOpenConns(50) // 默认值
	}

	return db, nil
}

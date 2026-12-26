package executor

import (
	"database/sql"
	"database/sql/driver"
	"fmt"
	"log"
	"net"
	"strconv"
	"time"

	"github.com/emirpasic/gods/maps/linkedhashmap"
	"github.com/go-sql-driver/mysql"

	model "DBAssistant/internal/instance-service/models"
	"DBAssistant/internal/instance-service/repository"
	"DBAssistant/pkg/constant"
)

type QueryResult struct {
	Columns []string
	Rows    [][]interface{}
}

type Executor interface {
	Close()
	Ping() error
	Exec(query string) (driver.Result, error)
	Query(query string) ([]linkedhashmap.Map, error)
	GetConnectionID() string
}

// NewExecutor 解析实例的连接账号。
// 平台操作只使用指定类型的系统账号（db_query/db_change）；
// 只有系统账号初始化（ACCOUNT_ADMIN_TYPE）才允许使用实例管理员。
func NewExecutor(instanceID string, schema string, accountType string) (Executor, error) {
	if len(instanceID) == 0 {
		return nil, constant.ErrInstanceIdEmpty
	}

	instanceRepository := repository.NewInstanceRepository()
	accountRepository := repository.NewAccountRepository()

	instance, err := instanceRepository.GetInstanceByInstanceID(instanceID)
	if err != nil || instance == nil {
		log.Printf("NewExecutor GetInstanceByInstanceID %s error: %v", instanceID, err)
		return nil, constant.ErrInstanceNotFound
	}

	candidates := make([]model.Account, 0, 4)
	if accountType != "" {
		accounts, err := accountRepository.GetAccount(model.AccountQueryRequest{
			InstanceID:  instanceID,
			AccountType: accountType,
			Page:        1,
			PageSize:    100,
		})
		if err == nil && accounts != nil {
			candidates = append(candidates, (*accounts)...)
		}
	}

	// 只有系统账号初始化（bootstrap）允许使用实例管理员。
	// db_query/db_change 等平台操作不再回退管理员，缺失系统账号时直接报错。
	if accountType == constant.ACCOUNT_ADMIN_TYPE && instance.AdminAccount != "" && instance.AdminPassword != "" {
		candidates = append([]model.Account{{
			Username:    instance.AdminAccount,
			Password:    instance.AdminPassword,
			Host:        "%",
			AccountType: constant.ACCOUNT_ADMIN_TYPE,
		}}, candidates...)
	}

	if len(candidates) == 0 {
		return nil, fmt.Errorf("%w: 实例缺少 %s 系统账号", constant.ErrAccountNotFound, accountType)
	}

	seen := make(map[string]struct{}, len(candidates))
	var lastErr error
	for i := range candidates {
		account := &candidates[i]
		key := account.Username + "@" + account.Host
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}

		executor, err := newExecutor(instance, account, schema)
		if err != nil {
			log.Printf("NewExecutor connect %s@%s error: %v", account.Username, account.Host, err)
			lastErr = err
			continue
		}
		if err := executor.Ping(); err != nil {
			log.Printf("NewExecutor ping %s@%s error: %v", account.Username, account.Host, err)
			lastErr = err
			executor.Close()
			continue
		}
		return executor, nil
	}
	if lastErr != nil {
		label := accountType
		if accountType == constant.ACCOUNT_ADMIN_TYPE {
			label = "实例管理员(root)"
		}
		return nil, fmt.Errorf("%s 连接数据库失败（请确认服务与实例网络互通；VPC 私网需将服务部署在 VPC，或临时开启公网访问）: %w", label, lastErr)
	}
	return nil, constant.ErrAccountNotFound
}

func newExecutor(instance *model.Instance, account *model.Account, schema string) (Executor, error) {
	switch instance.DBType {
	case constant.DB_TYPE_MYSQL:
		return newMySQLExecutor(instance, account, schema)
	default:
		return nil, constant.ErrDBTypeNotSupport
	}
}

func newMySQLExecutor(instance *model.Instance, account *model.Account, schema string) (Executor, error) {
	host := instance.Host
	if host == "" {
		host = instance.IP
	}
	port := instance.Port
	if port == 0 {
		port = constant.DEFAULT_MYSQL_PORT
	}

	cfg := mysql.NewConfig()
	cfg.User = account.Username
	cfg.Passwd = account.Password
	cfg.Net = "tcp"
	cfg.Addr = net.JoinHostPort(host, strconv.Itoa(port))
	cfg.DBName = schema
	cfg.ParseTime = true
	cfg.Loc = time.Local
	cfg.Timeout = 5 * time.Second
	cfg.ReadTimeout = 10 * time.Second
	cfg.WriteTimeout = 10 * time.Second
	cfg.Params = map[string]string{"charset": "utf8mb4"}

	db, err := sql.Open("mysql", cfg.FormatDSN())
	if err != nil {
		return nil, fmt.Errorf("open mysql %s: %w", cfg.Addr, err)
	}
	db.SetMaxOpenConns(2)
	db.SetMaxIdleConns(1)
	db.SetConnMaxLifetime(5 * time.Minute)
	return NewMySQLExecutor(db), nil
}

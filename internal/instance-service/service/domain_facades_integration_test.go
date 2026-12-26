//go:build integration

package service

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"DBAssistant/internal/instance-service/engine/mysql"
	model "DBAssistant/internal/instance-service/models"
	"DBAssistant/internal/instance-service/repository"
	"DBAssistant/pkg/constant"
	"DBAssistant/pkg/executor"
	"DBAssistant/pkg/middlerware/db"
	"DBAssistant/pkg/utils"
)

// TestSchemaAndAccountLifecycle 用本地 MySQL 作为纳管实例，验证连接回退、Schema CRUD、
// 账号创建/授权/改密/禁用/删除。不会触碰云上实例。
func TestSchemaAndAccountLifecycle(t *testing.T) {
	cfg, err := utils.LoadConfig("../../../cmd/instance-service/config-dev.yml")
	if err != nil {
		t.Skipf("load config: %v", err)
	}
	if err := db.InitDBFromConfig(db.ConfigFromDB(cfg.DBConfig)); err != nil {
		t.Skipf("connect mysql: %v", err)
	}
	if err := utils.InitSnowflake(1); err != nil {
		t.Fatalf("init snowflake: %v", err)
	}

	suffix := time.Now().Format("20060102150405")
	instanceID := "it-local-" + suffix
	schemaName := "it_schema_" + suffix
	username := "it_user_" + suffix
	host := "%"

	instance := &model.Instance{
		ID:              utils.MustGetUID(),
		InstanceID:      instanceID,
		CloudInstanceID: "local-" + suffix,
		InstanceName:    "it-local-" + suffix,
		DBType:          constant.DB_TYPE_MYSQL,
		IP:              "127.0.0.1",
		Host:            "127.0.0.1",
		Port:            constant.DEFAULT_MYSQL_PORT,
		Version:         "8.0",
		Status:          model.InstanceStatusRunning,
		AdminAccount:    "root",
		AdminPassword:   cfg.DBConfig.Password,
		CloudProvider:   "local",
		Source:          model.InstanceSourceImported,
		ChargeType:      model.InstanceChargeTypePostpaid,
		CreatedTime:     time.Now(),
		UpdatedTime:     time.Now(),
	}
	if err := repository.NewInstanceRepository().CreateInstance(instance); err != nil {
		t.Fatalf("create test instance: %v", err)
	}

	schemaService := NewSchemaService()
	accountService := NewAccountServiceWithOptions(AccountServiceOptions{
		SystemAccountPrefix: "it_" + suffix + "_",
	})
	metaService := mysql.NewMetaStore()

	// 系统账号尚未初始化时，平台操作必须失败，不能静默回退到 root。
	if _, _, err := schemaService.ListSchemas(model.SchemaQueryParams{InstanceID: instanceID, Page: 1, PageSize: 10}); !errors.Is(err, constant.ErrAccountNotFound) {
		t.Fatalf("expected ErrAccountNotFound before system accounts, got %v", err)
	}

	// 先初始化平台系统账号；后续 Schema/账号操作只使用 db_query/db_change。
	if err := accountService.EnsureSystemAccount(context.Background(), instanceID, constant.ACCOUNT_QUERY_TYPE); err != nil {
		t.Fatalf("EnsureSystemAccount db_query: %v", err)
	}
	if err := accountService.EnsureSystemAccount(context.Background(), instanceID, constant.ACCOUNT_CHANGE_TYPE); err != nil {
		t.Fatalf("EnsureSystemAccount db_change: %v", err)
	}

	var accountID string
	var globalAccountID string
	var schemaID string
	globalUsername := username + "g"
	t.Cleanup(func() {
		if accountID != "" {
			_ = accountService.DeleteAccount(accountID)
		}
		if globalAccountID != "" {
			_ = accountService.DeleteAccount(globalAccountID)
		}
		if schemaID != "" {
			_ = schemaService.DeleteSchema(schemaID)
		}
		// 兜底清理，避免服务层失败时留下 MySQL 对象。
		if exec, err := executor.NewExecutor(instanceID, "", constant.ACCOUNT_ADMIN_TYPE); err == nil {
			_, _ = exec.Exec(fmt.Sprintf("DROP USER IF EXISTS %s@%s", utils.QuoteSQLString(username), utils.QuoteSQLString(host)))
			_, _ = exec.Exec(fmt.Sprintf("DROP USER IF EXISTS %s@%s", utils.QuoteSQLString(globalUsername), utils.QuoteSQLString(host)))
			_, _ = exec.Exec(fmt.Sprintf("DROP USER IF EXISTS %s@%s", utils.QuoteSQLString("it_"+suffix+"_db_query"), utils.QuoteSQLString("%")))
			_, _ = exec.Exec(fmt.Sprintf("DROP USER IF EXISTS %s@%s", utils.QuoteSQLString("it_"+suffix+"_db_change"), utils.QuoteSQLString("%")))
			_, _ = exec.Exec(fmt.Sprintf("DROP DATABASE IF EXISTS %s", utils.QuoteIdentifier(schemaName)))
			exec.Close()
		}
		_ = db.DB.Exec("DELETE FROM t_db_account WHERE instance_id = ?", instanceID).Error
		_ = db.DB.Exec("DELETE FROM t_db_schema WHERE instance_id = ?", instanceID).Error
		_ = db.DB.Exec("DELETE FROM t_db_instance WHERE instance_id = ?", instanceID).Error
	})

	schema, err := schemaService.CreateSchema(&model.SchemaCreateRequest{
		InstanceID: instanceID,
		SchemaName: schemaName,
		Charset:    "utf8mb4",
		Collation:  "utf8mb4_general_ci",
	})
	if err != nil {
		t.Fatalf("CreateSchema: %v", err)
	}
	schemaID = schema.ID
	if schema.ID == "" || schema.SchemaName != schemaName {
		t.Fatalf("unexpected schema: %+v", schema)
	}

	schemas, total, err := schemaService.ListSchemas(model.SchemaQueryParams{
		InstanceID: instanceID,
		Page:       1,
		PageSize:   50,
		SchemaName: schemaName,
	})
	if err != nil {
		t.Fatalf("ListSchema: %v", err)
	}
	if total != 1 || len(schemas) != 1 || schemas[0].ID == "" {
		t.Fatalf("unexpected schema list: total=%d rows=%+v", total, schemas)
	}
	schemaID = schemas[0].ID

	if err := schemaService.UpdateSchema(&model.SchemaUpdateRequest{
		ID:        schemaID,
		Charset:   "utf8mb4",
		Collation: "utf8mb4_unicode_ci",
	}); err != nil {
		t.Fatalf("UpdateSchema: %v", err)
	}

	password, err := accountService.CreateAccount(&model.AccountCreateRequest{
		InstanceID:      instanceID,
		AccountType:     constant.ACCOUNT_BUSINESS_R_TYPE,
		AccountCategory: constant.ACCOUNT_CATEGORY_BUSINESS,
		Username:        username,
		Host:            host,
		SchemaName:      schemaName,
	})
	if err != nil {
		t.Fatalf("CreateAccount: %v", err)
	}
	if len(password) < 8 {
		t.Fatalf("unexpected password: %q", password)
	}

	// 业务只读账号不允许通过授权接口提升为写权限。
	err = accountService.GrantPrivileges(&model.AccountGrantRequest{
		InstanceID:       instanceID,
		Username:         username,
		Host:             host,
		SchemaName:       schemaName,
		GlobalPrivileges: []string{"SELECT", "PROCESS"},
		SchemaPrivileges: []string{"SELECT", "INSERT"},
	})
	if !errors.Is(err, constant.ErrReadOnlyAccountPrivilege) {
		t.Fatalf("expected ErrReadOnlyAccountPrivilege, got %v", err)
	}

	accounts, total, err := accountService.ListAccounts(&model.AccountQueryRequest{
		InstanceID:      instanceID,
		AccountCategory: constant.ACCOUNT_CATEGORY_BUSINESS,
		Page:            1,
		PageSize:        20,
	})
	if err != nil {
		t.Fatalf("ListAccount: %v", err)
	}
	if total != 1 || len(accounts) != 1 {
		t.Fatalf("unexpected account list: total=%d rows=%+v", total, accounts)
	}
	accountID = accounts[0].ID
	if accounts[0].Lifecycle != constant.ACCOUNT_LIFECYCLE_ACTIVE {
		t.Fatalf("unexpected lifecycle: %s", accounts[0].Lifecycle)
	}

	privileges, err := metaService.QueryAccountPrivilege(model.AccountPrivilegeRequest{
		InstanceID: instanceID,
		SchemaName: schemaName,
		Username:   username,
		Host:       host,
	})
	if err != nil {
		t.Fatalf("QueryAccountPrivilege: %v", err)
	}
	if len(privileges.GlobalPrivileges) == 0 && len(privileges.SchemaPrivileges) == 0 {
		t.Fatalf("expected privileges, got %+v", privileges)
	}

	// 业务只读账号应能连上并查询该 Schema。
	bizExec, err := executor.NewExecutor(instanceID, schemaName, constant.ACCOUNT_BUSINESS_R_TYPE)
	if err != nil {
		t.Fatalf("connect as business account: %v", err)
	}
	if _, err := bizExec.Query("SELECT 1 AS ok"); err != nil {
		bizExec.Close()
		t.Fatalf("business account query: %v", err)
	}
	bizExec.Close()

	if err := accountService.UpdateAccount(&model.AccountUpdateRequest{
		ID:        accountID,
		Password:  "NewPass!12345",
		Lifecycle: constant.ACCOUNT_LIFECYCLE_DISABLED,
	}); err != nil {
		t.Fatalf("UpdateAccount: %v", err)
	}
	if err := accountService.UpdateAccount(&model.AccountUpdateRequest{
		ID:        accountID,
		Lifecycle: constant.ACCOUNT_LIFECYCLE_ACTIVE,
	}); err != nil {
		t.Fatalf("UnlockAccount: %v", err)
	}

	if err := accountService.DeleteAccount(accountID); err != nil {
		t.Fatalf("DeleteAccount: %v", err)
	}
	accountID = ""
	exists, err := metaService.AccountExists(instanceID, username, host)
	if err != nil {
		t.Fatalf("AccountExists: %v", err)
	}
	if exists {
		t.Fatalf("account still exists after delete")
	}

	// 全局账号：不绑定 Schema，business_rw 使用全局 DML 权限。
	globalPassword, err := accountService.CreateAccount(&model.AccountCreateRequest{
		InstanceID:      instanceID,
		AccountType:     constant.ACCOUNT_BUSINESS_RW_TYPE,
		AccountCategory: constant.ACCOUNT_CATEGORY_BUSINESS,
		Username:        globalUsername,
		Host:            host,
		SchemaName:      "",
	})
	if err != nil {
		t.Fatalf("Create global account: %v", err)
	}
	if len(globalPassword) < 8 {
		t.Fatalf("unexpected global password")
	}
	accounts, _, err = accountService.ListAccounts(&model.AccountQueryRequest{
		InstanceID:      instanceID,
		AccountCategory: constant.ACCOUNT_CATEGORY_BUSINESS,
		Page:            1,
		PageSize:        20,
	})
	if err != nil {
		t.Fatalf("ListAccount after global create: %v", err)
	}
	for _, item := range accounts {
		if item.Username == globalUsername {
			globalAccountID = item.ID
			if item.SchemaName != "" {
				t.Fatalf("expected global account, got schema %q", item.SchemaName)
			}
		}
	}
	if globalAccountID == "" {
		t.Fatalf("global account not found")
	}
	globalExec, err := executor.NewExecutor(instanceID, "", constant.ACCOUNT_BUSINESS_RW_TYPE)
	if err != nil {
		t.Fatalf("connect global business account: %v", err)
	}
	if _, err := globalExec.Query("SELECT 1 AS ok"); err != nil {
		globalExec.Close()
		t.Fatalf("global business account query: %v", err)
	}
	globalExec.Close()
	if err := accountService.DeleteAccount(globalAccountID); err != nil {
		t.Fatalf("Delete global account: %v", err)
	}
	globalAccountID = ""

	// 自动改密：把 db_change 的下次改密时间改成已到期，跑一次后台轮换逻辑。
	if err := db.DB.Exec(
		"UPDATE t_db_account SET password_next_rotation_at = DATE_SUB(NOW(), INTERVAL 1 DAY) WHERE instance_id = ? AND username = ?",
		instanceID, "it_"+suffix+"_db_change",
	).Error; err != nil {
		t.Fatalf("mark rotation due: %v", err)
	}
	rotated, err := accountService.RotateDueSystemAccounts(context.Background(), 10)
	if err != nil {
		t.Fatalf("RotateDueSystemAccounts: %v", err)
	}
	if rotated != 1 {
		t.Fatalf("expected 1 rotated account, got %d", rotated)
	}
	// 新密码必须已经同步到平台存储，否则后续 Schema 操作会失败。
	if _, _, err := schemaService.ListSchemas(model.SchemaQueryParams{InstanceID: instanceID, Page: 1, PageSize: 10}); err != nil {
		t.Fatalf("Schema operation after auto rotation: %v", err)
	}

	if err := schemaService.DeleteSchema(schemaID); err != nil {
		t.Fatalf("DeleteSchema: %v", err)
	}
	schemaID = ""
	exists, err = metaService.SchemaExists(instanceID, schemaName)
	if err != nil {
		t.Fatalf("SchemaExists: %v", err)
	}
	if exists {
		t.Fatalf("schema still exists after delete")
	}
}

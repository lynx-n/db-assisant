//go:build integration

package service_api

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	jwtutil "DBAssistant/internal/auth-service/util"
	instanceModel "DBAssistant/internal/instance-service/models"
	"DBAssistant/pkg/constant"
	"DBAssistant/pkg/executor"
	authmw "DBAssistant/pkg/middlerware/auth"
	"DBAssistant/pkg/middlerware/authz"
	"DBAssistant/pkg/middlerware/db"
	"DBAssistant/pkg/utils"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm/logger"
)

type changeITFixture struct {
	t                      *testing.T
	router                 *gin.Engine
	authRouter             *gin.Engine
	authNoPermissionRouter *gin.Engine

	prefix      string
	instanceID  string
	schema      string
	titlePrefix string
	queryUser   string
	changeUser  string
	queryPass   string
	changePass  string

	accessToken  string
	refreshToken string
	userSeq      int64
}

type changeITEnvelope struct {
	Code       int             `json:"code"`
	Msg        string          `json:"msg"`
	Data       json.RawMessage `json:"data"`
	Pagination struct {
		Page     int `json:"page"`
		PageSize int `json:"pageSize"`
		Total    int `json:"total"`
	} `json:"pagination"`
}

type changeITTask struct {
	ID              string `json:"id"`
	Title           string `json:"title"`
	InstanceID      string `json:"instanceId"`
	InstanceName    string `json:"instanceName"`
	SchemaName      string `json:"schemaName"`
	DBType          string `json:"dbType"`
	AuditStatus     string `json:"auditStatus"`
	AuditResult     string `json:"auditResult"`
	ExecutionStatus string `json:"executionStatus"`
}

type changeITDetail struct {
	ID              string `json:"id"`
	AuditTaskID     string `json:"auditTaskId"`
	Statement       string `json:"statement"`
	SQLType         string `json:"sqlType"`
	TableName       string `json:"tableName"`
	RiskLevel       string `json:"riskLevel"`
	AuditStatus     string `json:"auditStatus"`
	ExecutionStatus string `json:"executionStatus"`
	ExecutionResult string `json:"executionResult"`
	AuditResult     string `json:"auditResult"`
	ExecutionTaskID string `json:"executionTaskId"`
	ExecutionTimeMS int64  `json:"executionTime"`
}

type changeITExecution struct {
	ID                  string `json:"id"`
	AuditTaskID         string `json:"auditTaskId"`
	Status              string `json:"status"`
	SessionID           string `json:"sessionId"`
	TotalStatements     int    `json:"totalStatements"`
	ExecutedStatements  int    `json:"executedStatements"`
	SuccessStatements   int    `json:"successStatements"`
	FailedStatements    int    `json:"failedStatements"`
	CancelledStatements int    `json:"cancelledStatements"`
	CancelRequested     bool   `json:"cancelRequested"`
	CancelRequestedBy   string `json:"cancelRequestedBy"`
	ExecutedBy          string `json:"executedBy"`
	ErrorMessage        string `json:"errorMessage"`
}

type changeITRuleHit struct {
	Level   string `json:"level"`
	Message string `json:"message"`
	Count   int    `json:"count"`
}

func newChangeITRouter(identity *authz.Identity, username string, withAuth bool) *gin.Engine {
	r := gin.New()
	r.Use(gin.Recovery())
	if withAuth {
		r.Use(authmw.AuthMiddleware())
	}
	r.Use(func(c *gin.Context) {
		if identity != nil {
			c.Set("authzIdentity", identity)
		}
		if username != "" && c.GetString("username") == "" {
			c.Set("username", username)
		}
		c.Next()
	})
	InitUploadRoutes(r)
	return r
}

func newChangeITFixture(t *testing.T) *changeITFixture {
	t.Helper()
	cfg, err := utils.LoadConfig("../../cmd/instance-service/config-dev.yml")
	if err != nil {
		t.Skipf("load config: %v", err)
	}
	if cfg == nil || cfg.DBConfig.Host == "" {
		t.Skip("mysql config is missing")
	}
	if err := db.InitDBFromConfig(db.ConfigFromDB(cfg.DBConfig)); err != nil {
		t.Skipf("connect mysql: %v", err)
	}
	// Keep integration output focused on test failures instead of every SQL statement.
	db.DB.Logger = logger.Default.LogMode(logger.Silent)
	if err := utils.InitSnowflake(1); err != nil {
		t.Fatalf("init snowflake: %v", err)
	}
	gin.SetMode(gin.TestMode)

	suffix := fmt.Sprintf("%x", time.Now().UnixNano())
	f := &changeITFixture{
		t:           t,
		prefix:      cfg.DBConfig.TablePrefix,
		instanceID:  "change-it-" + suffix,
		schema:      "db_change_it_" + suffix,
		titlePrefix: "change-it-" + suffix,
		queryUser:   "ciq_" + suffix,
		changeUser:  "cic_" + suffix,
		queryPass:   "Qq1!" + suffix,
		changePass:  "Cc1!" + suffix,
	}
	if f.prefix == "" {
		f.prefix = "t_db_"
	}
	t.Cleanup(f.cleanup)

	f.mustExecRoot(fmt.Sprintf("CREATE DATABASE `%s` CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci", f.schema))
	f.mustExecRoot(fmt.Sprintf("CREATE USER '%s'@'%%' IDENTIFIED BY '%s'", f.queryUser, f.queryPass))
	f.mustExecRoot(fmt.Sprintf("CREATE USER '%s'@'%%' IDENTIFIED BY '%s'", f.changeUser, f.changePass))
	f.mustExecRoot(fmt.Sprintf("GRANT SELECT, SHOW VIEW ON `%s`.* TO '%s'@'%%'", f.schema, f.queryUser))
	f.mustExecRoot(fmt.Sprintf("GRANT ALL PRIVILEGES ON `%s`.* TO '%s'@'%%'", f.schema, f.changeUser))
	f.mustExecRoot("FLUSH PRIVILEGES")

	f.mustExecRoot(fmt.Sprintf(`CREATE TABLE %s.change_it_orders (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键',
  user_id BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '用户ID',
  amount DECIMAL(18,2) NOT NULL DEFAULT 0.00 COMMENT '金额',
  create_time DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  update_time DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  PRIMARY KEY (id),
  KEY idx_user_id (user_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='变更测试订单表'`, f.schema))

	instance := &instanceModel.Instance{
		ID:              utils.MustGetUID(),
		InstanceID:      f.instanceID,
		CloudInstanceID: f.instanceID,
		CloudProvider:   "change-it",
		InstanceName:    "change-it-instance",
		IP:              "127.0.0.1",
		Port:            3306,
		DBType:          "MySQL",
		Version:         "8.0",
		Status:          "running",
		Host:            "127.0.0.1",
		Source:          "imported",
		ProjectID:       0,
		CreatedTime:     time.Now(),
		UpdatedTime:     time.Now(),
	}
	if err := db.DB.Create(instance).Error; err != nil {
		t.Fatalf("create test instance: %v", err)
	}
	accounts := []instanceModel.Account{
		{
			ID:              utils.MustGetUIDString(),
			Username:        f.queryUser,
			Password:        f.queryPass,
			Host:            "%",
			SchemaName:      f.schema,
			AccountType:     constant.ACCOUNT_QUERY_TYPE,
			AccountCategory: constant.ACCOUNT_CATEGORY_SYS,
			Lifecycle:       constant.ACCOUNT_LIFECYCLE_ACTIVE,
			InstanceID:      f.instanceID,
		},
		{
			ID:              utils.MustGetUIDString(),
			Username:        f.changeUser,
			Password:        f.changePass,
			Host:            "%",
			SchemaName:      f.schema,
			AccountType:     constant.ACCOUNT_CHANGE_TYPE,
			AccountCategory: constant.ACCOUNT_CATEGORY_SYS,
			Lifecycle:       constant.ACCOUNT_LIFECYCLE_ACTIVE,
			InstanceID:      f.instanceID,
		},
	}
	if err := db.DB.Create(&accounts).Error; err != nil {
		t.Fatalf("create test accounts: %v", err)
	}
	if err := db.DB.Exec(fmt.Sprintf("INSERT INTO %sschema (id, instance_id, schema_name, charset, collation, tables, size) VALUES (?, ?, ?, ?, ?, ?, ?)", f.prefix),
		utils.MustGetUIDString(), f.instanceID, f.schema, "utf8mb4", "utf8mb4_general_ci", 1, "0").Error; err != nil {
		t.Fatalf("create test schema row: %v", err)
	}

	adminIdentity := &authz.Identity{
		UserID:          1,
		Username:        "it-admin",
		IsPlatformAdmin: true,
		PermissionCodes: []string{"change:write"},
	}
	readonlyIdentity := &authz.Identity{
		UserID:          2,
		Username:        "it-readonly",
		IsPlatformAdmin: false,
		PermissionCodes: nil,
	}
	f.router = newChangeITRouter(adminIdentity, "it-admin", false)
	f.authRouter = newChangeITRouter(adminIdentity, "", true)
	f.authNoPermissionRouter = newChangeITRouter(readonlyIdentity, "it-readonly", true)

	f.accessToken, f.refreshToken, err = jwtutil.GenerateToken(1, "admin")
	if err != nil {
		t.Fatalf("generate test token: %v", err)
	}
	return f
}

func (f *changeITFixture) cleanup() {
	if db.DB == nil {
		return
	}
	f.killRunningSessions()
	prefix := f.prefix
	cleanupSQL := []struct {
		query string
		args  []any
	}{
		{fmt.Sprintf("DELETE FROM %saudit_execution_task WHERE audit_task_id IN (SELECT id FROM %saudit_task WHERE instance_id = ?)", prefix, prefix), []any{f.instanceID}},
		{fmt.Sprintf("DELETE FROM %saudit_task_detail WHERE audit_task_id IN (SELECT id FROM %saudit_task WHERE instance_id = ?)", prefix, prefix), []any{f.instanceID}},
		{fmt.Sprintf("DELETE FROM %saudit_task WHERE instance_id = ?", prefix), []any{f.instanceID}},
		{fmt.Sprintf("DELETE FROM %sschema WHERE instance_id = ?", prefix), []any{f.instanceID}},
		{fmt.Sprintf("DELETE FROM %saccount WHERE instance_id = ?", prefix), []any{f.instanceID}},
		{fmt.Sprintf("DELETE FROM %sinstance WHERE instance_id = ?", prefix), []any{f.instanceID}},
	}
	for _, item := range cleanupSQL {
		if err := db.DB.Exec(item.query, item.args...).Error; err != nil {
			f.t.Logf("cleanup exec failed: %v", err)
		}
	}
	if err := db.DB.Exec(fmt.Sprintf("DROP DATABASE IF EXISTS `%s`", f.schema)).Error; err != nil {
		f.t.Logf("drop test database: %v", err)
	}
	for _, user := range []string{f.queryUser, f.changeUser} {
		if err := db.DB.Exec(fmt.Sprintf("DROP USER IF EXISTS '%s'@'%%'", user)).Error; err != nil {
			f.t.Logf("drop test user %s: %v", user, err)
		}
	}
	_ = db.DB.Exec("FLUSH PRIVILEGES").Error
}

func (f *changeITFixture) killRunningSessions() {
	var sessions []string
	_ = db.DB.Raw(fmt.Sprintf("SELECT session_id FROM %saudit_execution_task WHERE instance_id = ? AND status = ?", f.prefix),
		f.instanceID, "RUNNING").Scan(&sessions).Error
	for _, sessionID := range sessions {
		id, err := strconv.ParseInt(strings.TrimSpace(sessionID), 10, 64)
		if err != nil {
			continue
		}
		_ = db.DB.Exec(fmt.Sprintf("KILL %d", id)).Error
	}
	if len(sessions) > 0 {
		time.Sleep(100 * time.Millisecond)
	}
}

func (f *changeITFixture) mustExecRoot(query string, args ...any) {
	f.t.Helper()
	if err := db.DB.Exec(query, args...).Error; err != nil {
		f.t.Fatalf("exec %q: %v", query, err)
	}
}

func (f *changeITFixture) taskTitle(name string) string {
	return f.titlePrefix + " " + name
}

func (f *changeITFixture) nextUserID() int64 {
	f.userSeq++
	return 100000 + f.userSeq
}

func (f *changeITFixture) request(router *gin.Engine, method, path string, body []byte, contentType string, headers map[string]string) (int, []byte, changeITEnvelope) {
	req := httptest.NewRequest(method, path, bytes.NewReader(body))
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	for key, value := range headers {
		req.Header.Set(key, value)
	}
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, req)
	raw := recorder.Body.Bytes()
	var envelope changeITEnvelope
	if len(raw) > 0 {
		_ = json.Unmarshal(raw, &envelope)
	}
	return recorder.Code, raw, envelope
}

func (f *changeITFixture) jsonRequest(router *gin.Engine, method, path string, payload any, headers map[string]string) (int, []byte, changeITEnvelope) {
	var body []byte
	if payload != nil {
		var err error
		body, err = json.Marshal(payload)
		if err != nil {
			f.t.Fatalf("marshal payload: %v", err)
		}
	}
	return f.request(router, method, path, body, "application/json", headers)
}

func (f *changeITFixture) uploadCase(title, filename, content string, includeFile bool, overrides map[string]string) (int, []byte, changeITEnvelope) {
	return f.uploadCaseTo(f.router, nil, title, filename, content, includeFile, overrides)
}

func (f *changeITFixture) uploadCaseTo(router *gin.Engine, headers map[string]string, title, filename, content string, includeFile bool, overrides map[string]string) (int, []byte, changeITEnvelope) {
	var buf bytes.Buffer
	writer := multipart.NewWriter(&buf)
	if includeFile {
		if filename == "" {
			filename = "change-it.sql"
		}
		filePart, err := writer.CreateFormFile("file", filename)
		if err != nil {
			f.t.Fatalf("create multipart file: %v", err)
		}
		if _, err := filePart.Write([]byte(content)); err != nil {
			f.t.Fatalf("write multipart file: %v", err)
		}
	}
	fields := map[string]string{
		"title":      title,
		"instanceId": f.instanceID,
		"dbType":     "MySQL",
		"schemaName": f.schema,
		"remark":     "integration test",
	}
	for key, value := range overrides {
		fields[key] = value
	}
	for key, value := range fields {
		if err := writer.WriteField(key, value); err != nil {
			f.t.Fatalf("write multipart field %s: %v", key, err)
		}
	}
	if err := writer.Close(); err != nil {
		f.t.Fatalf("close multipart writer: %v", err)
	}
	return f.request(router, http.MethodPost, "/tenant/api/v1/change/audit/task", buf.Bytes(), writer.FormDataContentType(), headers)
}

func (f *changeITFixture) upload(taskName, sql string) (int, []byte, changeITEnvelope) {
	return f.uploadCase(f.taskTitle(taskName), "change-it.sql", sql, true, nil)
}

func (f *changeITFixture) uploadOK(t *testing.T, taskName, sql string) changeITTask {
	t.Helper()
	status, raw, env := f.upload(taskName, sql)
	if status != http.StatusOK {
		t.Fatalf("upload %q: status=%d body=%s", taskName, status, raw)
	}
	return decodeITData[changeITTask](t, env)
}

func (f *changeITFixture) auditOK(t *testing.T, taskID string) changeITTask {
	t.Helper()
	status, raw, env := f.jsonRequest(f.router, http.MethodPost, "/tenant/api/v1/change/audit/task/run", map[string]string{"auditTaskId": taskID}, nil)
	if status != http.StatusOK {
		t.Fatalf("audit task %s: status=%d body=%s", taskID, status, raw)
	}
	return decodeITData[changeITTask](t, env)
}

func (f *changeITFixture) executeRaw(router *gin.Engine, taskID string) (int, []byte, changeITEnvelope) {
	return f.jsonRequest(router, http.MethodPost, "/tenant/api/v1/change/audit/task/execute", map[string]string{"auditTaskId": taskID}, nil)
}

func (f *changeITFixture) executeOK(t *testing.T, taskID string) changeITExecution {
	t.Helper()
	status, raw, env := f.executeRaw(f.router, taskID)
	if status != http.StatusOK {
		t.Fatalf("execute task %s: status=%d body=%s", taskID, status, raw)
	}
	return decodeITData[changeITExecution](t, env)
}

func (f *changeITFixture) getDetailsRaw(taskID string, query url.Values) (int, []byte, changeITEnvelope) {
	values := url.Values{}
	for key, items := range query {
		for _, item := range items {
			values.Add(key, item)
		}
	}
	values.Set("auditTaskId", taskID)
	if values.Get("page") == "" {
		values.Set("page", "1")
	}
	if values.Get("pageSize") == "" {
		values.Set("pageSize", "10")
	}
	return f.request(f.router, http.MethodGet, "/tenant/api/v1/change/audit/task/detail?"+values.Encode(), nil, "", nil)
}

func (f *changeITFixture) getDetailsOK(t *testing.T, taskID string, query url.Values) ([]changeITDetail, int) {
	t.Helper()
	status, raw, env := f.getDetailsRaw(taskID, query)
	if status != http.StatusOK {
		t.Fatalf("get details for %s: status=%d body=%s", taskID, status, raw)
	}
	return decodeITData[[]changeITDetail](t, env), env.Pagination.Total
}

func (f *changeITFixture) getTasks(router *gin.Engine, query url.Values) (int, []byte, changeITEnvelope) {
	if query.Get("pageNum") == "" {
		query.Set("pageNum", "1")
	}
	if query.Get("pageSize") == "" {
		query.Set("pageSize", "50")
	}
	return f.request(router, http.MethodGet, "/tenant/api/v1/change/audit/task?"+query.Encode(), nil, "", nil)
}

func (f *changeITFixture) getRuleHits(taskID string) (int, []byte, changeITEnvelope) {
	return f.request(f.router, http.MethodGet, "/tenant/api/v1/change/audit/task/rules?auditTaskId="+url.QueryEscape(taskID), nil, "", nil)
}

func (f *changeITFixture) getRuleSQLs(query url.Values) (int, []byte, changeITEnvelope) {
	return f.request(f.router, http.MethodGet, "/tenant/api/v1/change/audit/task/rule-sqls?"+query.Encode(), nil, "", nil)
}

func (f *changeITFixture) getExecutions(taskID string) (int, []byte, changeITEnvelope) {
	return f.request(f.router, http.MethodGet, "/tenant/api/v1/change/audit/task/executions?auditTaskId="+url.QueryEscape(taskID), nil, "", nil)
}

func (f *changeITFixture) getExecution(executionID string) (int, []byte, changeITEnvelope) {
	return f.request(f.router, http.MethodGet, "/tenant/api/v1/change/audit/execution?executionTaskId="+url.QueryEscape(executionID), nil, "", nil)
}

func (f *changeITFixture) waitExecution(t *testing.T, executionID string, timeout time.Duration, statuses ...string) changeITExecution {
	t.Helper()
	want := make(map[string]bool, len(statuses))
	for _, status := range statuses {
		want[status] = true
	}
	deadline := time.Now().Add(timeout)
	var last changeITExecution
	var lastStatus int
	var lastRaw []byte
	for {
		status, raw, env := f.getExecution(executionID)
		lastStatus, lastRaw = status, raw
		if status == http.StatusOK {
			_ = json.Unmarshal(env.Data, &last)
			if want[last.Status] {
				return last
			}
		}
		if time.Now().After(deadline) {
			t.Fatalf("wait execution %s: timeout, last HTTP=%d body=%s", executionID, lastStatus, lastRaw)
		}
		time.Sleep(100 * time.Millisecond)
	}
}

func (f *changeITFixture) waitDetailStatus(t *testing.T, taskID, detailID string, timeout time.Duration, status string) changeITDetail {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for {
		details, _ := f.getDetailsOK(t, taskID, url.Values{"keyword": {detailID}})
		for _, detail := range details {
			if detail.ID == detailID && detail.ExecutionStatus == status {
				return detail
			}
		}
		if time.Now().After(deadline) {
			t.Fatalf("wait detail %s status=%s: timeout, last details=%+v", detailID, status, details)
		}
		time.Sleep(100 * time.Millisecond)
	}
}

func (f *changeITFixture) tableExists(table string) (bool, error) {
	var count int64
	err := db.DB.Raw("SELECT COUNT(*) FROM information_schema.tables WHERE table_schema = ? AND table_name = ?", f.schema, table).Scan(&count).Error
	return count > 0, err
}

func (f *changeITFixture) orderRowCount(userID int64) (int64, error) {
	var count int64
	err := db.DB.Raw(fmt.Sprintf("SELECT COUNT(*) FROM `%s`.`change_it_orders` WHERE user_id = ?", f.schema), userID).Scan(&count).Error
	return count, err
}

func (f *changeITFixture) sessionExists(sessionID string) (bool, error) {
	id, err := strconv.ParseInt(strings.TrimSpace(sessionID), 10, 64)
	if err != nil {
		return false, err
	}
	var count int64
	err = db.DB.Raw("SELECT COUNT(*) FROM information_schema.processlist WHERE ID = ?", id).Scan(&count).Error
	return count > 0, err
}

func (f *changeITFixture) waitSessionGone(t *testing.T, sessionID string, timeout time.Duration) {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for {
		exists, err := f.sessionExists(sessionID)
		if err != nil {
			t.Fatalf("query session %s: %v", sessionID, err)
		}
		if !exists {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("session %s still exists after %s", sessionID, timeout)
		}
		time.Sleep(100 * time.Millisecond)
	}
}

func (f *changeITFixture) changeUserSessionCount() (int64, error) {
	var count int64
	err := db.DB.Raw("SELECT COUNT(*) FROM information_schema.processlist WHERE USER = ?", f.changeUser).Scan(&count).Error
	return count, err
}

func (f *changeITFixture) account(t *testing.T, accountType string) *instanceModel.Account {
	t.Helper()
	var account instanceModel.Account
	if err := db.DB.Where("instance_id = ? AND account_type = ?", f.instanceID, accountType).First(&account).Error; err != nil {
		t.Fatalf("query %s account: %v", accountType, err)
	}
	return &account
}

func (f *changeITFixture) deleteAccount(t *testing.T, accountType string) {
	t.Helper()
	if err := db.DB.Where("instance_id = ? AND account_type = ?", f.instanceID, accountType).Delete(&instanceModel.Account{}).Error; err != nil {
		t.Fatalf("delete %s account: %v", accountType, err)
	}
}

func (f *changeITFixture) restoreAccount(t *testing.T, account *instanceModel.Account) {
	t.Helper()
	if err := db.DB.Create(account).Error; err != nil {
		t.Fatalf("restore %s account: %v", account.AccountType, err)
	}
}

func (f *changeITFixture) listedTask(t *testing.T, title, taskStatus, taskID, wantExecutionStatus string) changeITTask {
	t.Helper()
	query := url.Values{"keyword": {title}, "pageSize": {"50"}}
	if taskStatus != "" {
		query.Set("taskStatus", taskStatus)
	}
	status, raw, env := f.getTasks(f.router, query)
	if status != http.StatusOK {
		t.Fatalf("list taskStatus=%s status=%d body=%s", taskStatus, status, raw)
	}
	tasks := decodeITData[[]changeITTask](t, env)
	for _, task := range tasks {
		if task.ID != taskID {
			continue
		}
		if wantExecutionStatus != "" && task.ExecutionStatus != wantExecutionStatus {
			t.Fatalf("task %s executionStatus=%s, want %s", task.ID, task.ExecutionStatus, wantExecutionStatus)
		}
		return task
	}
	t.Fatalf("task %s not returned for taskStatus=%s; body=%s", taskID, taskStatus, raw)
	return changeITTask{}
}

func decodeITData[T any](t *testing.T, env changeITEnvelope) T {
	t.Helper()
	var value T
	if err := json.Unmarshal(env.Data, &value); err != nil {
		t.Fatalf("decode response data %q: %v", string(env.Data), err)
	}
	return value
}

func TestChangeServiceIntegration(t *testing.T) {
	f := newChangeITFixture(t)

	t.Run("F01_upload_validation", func(t *testing.T) {
		cases := []struct {
			name        string
			filename    string
			content     string
			includeFile bool
			overrides   map[string]string
			wantStatus  int
			wantMessage string
		}{
			{name: "missing file", includeFile: false, wantStatus: http.StatusBadRequest, wantMessage: "请上传 SQL 脚本文件"},
			{name: "unsupported extension", filename: "change-it.md", content: "SELECT 1;", includeFile: true, wantStatus: http.StatusInternalServerError, wantMessage: "仅支持上传"},
			{name: "invalid sql", filename: "change-it.sql", content: "SELEC invalid;", includeFile: true, wantStatus: http.StatusInternalServerError, wantMessage: "解析 SQL 文件失败"},
			{name: "empty sql", filename: "change-it.sql", content: "", includeFile: true, wantStatus: http.StatusInternalServerError, wantMessage: "不包含有效的 SQL"},
			{name: "missing schema", filename: "change-it.sql", content: "SELECT 1;", includeFile: true, overrides: map[string]string{"schemaName": ""}, wantStatus: http.StatusInternalServerError, wantMessage: "请选择要变更的数据库"},
			{name: "missing instance", filename: "change-it.sql", content: "SELECT 1;", includeFile: true, overrides: map[string]string{"instanceId": "change-it-no-such-instance"}, wantStatus: http.StatusInternalServerError, wantMessage: "instance not found"},
			{name: "remark too long", filename: "change-it.sql", content: "SELECT 1;", includeFile: true, overrides: map[string]string{"remark": strings.Repeat("a", 501)}, wantStatus: http.StatusInternalServerError, wantMessage: "变更说明不能超过 500 字"},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				status, raw, env := f.uploadCase(f.taskTitle("validation "+tc.name), tc.filename, tc.content, tc.includeFile, tc.overrides)
				if status != tc.wantStatus {
					t.Fatalf("status=%d, want %d; body=%s", status, tc.wantStatus, raw)
				}
				if !strings.Contains(env.Msg, tc.wantMessage) {
					t.Fatalf("message=%q, want contains %q", env.Msg, tc.wantMessage)
				}
			})
		}

		status, raw, env := f.getTasks(f.router, url.Values{"keyword": {f.titlePrefix}})
		if status != http.StatusOK {
			t.Fatalf("list after invalid uploads: status=%d body=%s", status, raw)
		}
		if env.Pagination.Total != 0 {
			t.Fatalf("invalid uploads created tasks: total=%d body=%s", env.Pagination.Total, raw)
		}
	})

	t.Run("F02_task_list_filters", func(t *testing.T) {
		pending := f.uploadOK(t, "F02 pending", "SELECT id FROM change_it_orders WHERE user_id = 41001 LIMIT 10;")
		approved := f.uploadOK(t, "F02 approved", "SELECT id FROM change_it_orders WHERE user_id = 41002 LIMIT 10;")
		audited := f.auditOK(t, approved.ID)
		if audited.AuditStatus != "APPROVED" {
			t.Fatalf("approved task status=%s auditResult=%s", audited.AuditStatus, audited.AuditResult)
		}

		assertList := func(name, query string, expected int) []changeITTask {
			t.Helper()
			status, raw, env := f.getTasks(f.router, url.Values{"keyword": {f.titlePrefix}, "status": {query}, "pageSize": {"50"}})
			if status != http.StatusOK {
				t.Fatalf("%s list status=%d body=%s", name, status, raw)
			}
			tasks := decodeITData[[]changeITTask](t, env)
			if env.Pagination.Total < expected {
				t.Fatalf("%s total=%d, want >=%d; body=%s", name, env.Pagination.Total, expected, raw)
			}
			for _, task := range tasks {
				if task.InstanceID != f.instanceID || !strings.Contains(task.Title, f.titlePrefix) {
					t.Fatalf("%s returned unrelated task: %+v", name, task)
				}
			}
			return tasks
		}

		allTasks := assertList("keyword", "", 2)
		foundPending, foundApproved := false, false
		for _, task := range allTasks {
			if task.ID == pending.ID && task.AuditStatus == "PENDING" {
				foundPending = true
			}
			if task.ID == approved.ID && task.AuditStatus == "APPROVED" {
				foundApproved = true
			}
		}
		if !foundPending || !foundApproved {
			t.Fatalf("list did not return both fixture tasks: %+v", allTasks)
		}

		approvedTasks := assertList("status=APPROVED", "APPROVED", 1)
		for _, task := range approvedTasks {
			if task.AuditStatus != "APPROVED" {
				t.Fatalf("status filter returned auditStatus=%s", task.AuditStatus)
			}
		}
		status, raw, env := f.getTasks(f.router, url.Values{"keyword": {f.titlePrefix}, "taskStatus": {"WAITING"}, "pageSize": {"50"}})
		if status != http.StatusOK {
			t.Fatalf("taskStatus=WAITING status=%d body=%s", status, raw)
		}
		waiting := decodeITData[[]changeITTask](t, env)
		if len(waiting) != 1 || waiting[0].ID != approved.ID {
			t.Fatalf("taskStatus=WAITING returned %+v", waiting)
		}
		status, raw, env = f.getTasks(f.router, url.Values{"keyword": {f.titlePrefix}, "taskStatus": {"PENDING"}, "pageSize": {"50"}})
		if status != http.StatusOK {
			t.Fatalf("taskStatus=PENDING status=%d body=%s", status, raw)
		}
		pendingTasks := decodeITData[[]changeITTask](t, env)
		if len(pendingTasks) != 1 || pendingTasks[0].ID != pending.ID {
			t.Fatalf("taskStatus=PENDING returned %+v", pendingTasks)
		}
	})

	t.Run("F03_detail_filters_and_pagination", func(t *testing.T) {
		task := f.uploadOK(t, "F03 detail filters", "SELECT id FROM change_it_orders WHERE user_id = 42001 LIMIT 10;\nUPDATE change_it_orders SET amount = 1.50 WHERE user_id = 42002;")
		audited := f.auditOK(t, task.ID)
		if audited.AuditStatus != "APPROVED" {
			t.Fatalf("task status=%s auditResult=%s", audited.AuditStatus, audited.AuditResult)
		}
		details, total := f.getDetailsOK(t, task.ID, url.Values{"pageSize": {"10"}})
		if total != 2 || len(details) != 2 {
			t.Fatalf("details total=%d len=%d, want 2: %+v", total, len(details), details)
		}

		getTotal := func(query url.Values) ([]changeITDetail, int) {
			t.Helper()
			return f.getDetailsOK(t, task.ID, query)
		}
		dql, dqlTotal := getTotal(url.Values{"sqlType": {"DQL"}})
		if dqlTotal != 1 || len(dql) != 1 || dql[0].SQLType != "DQL" {
			t.Fatalf("DQL filter total=%d details=%+v", dqlTotal, dql)
		}
		dml, dmlTotal := getTotal(url.Values{"sqlType": {"DML"}})
		if dmlTotal != 1 || len(dml) != 1 || dml[0].SQLType != "DML" {
			t.Fatalf("DML filter total=%d details=%+v", dmlTotal, dml)
		}
		_, multiTotal := getTotal(url.Values{"sqlType": {"DQL,DML"}})
		if multiTotal != 2 {
			t.Fatalf("multi sqlType total=%d, want 2", multiTotal)
		}
		_, auditTotal := getTotal(url.Values{"auditStatus": {"APPROVED"}})
		if auditTotal != 2 {
			t.Fatalf("auditStatus total=%d, want 2", auditTotal)
		}
		_, execTotal := getTotal(url.Values{"executionStatus": {"PENDING"}})
		if execTotal != 2 {
			t.Fatalf("executionStatus total=%d, want 2", execTotal)
		}
		if details[0].RiskLevel == "" {
			t.Fatal("audit did not populate risk level")
		}
		riskDetails, riskTotal := getTotal(url.Values{"riskLevel": {details[0].RiskLevel}})
		if riskTotal == 0 {
			t.Fatalf("risk filter returned 0, risk=%q", details[0].RiskLevel)
		}
		for _, detail := range riskDetails {
			if detail.RiskLevel != details[0].RiskLevel {
				t.Fatalf("risk filter returned %q, want %q", detail.RiskLevel, details[0].RiskLevel)
			}
		}
		keywordDetails, keywordTotal := getTotal(url.Values{"keyword": {"UPDATE"}})
		if keywordTotal != 1 || len(keywordDetails) != 1 || !strings.Contains(keywordDetails[0].Statement, "UPDATE") {
			t.Fatalf("keyword filter total=%d details=%+v", keywordTotal, keywordDetails)
		}
		idDetails, idTotal := getTotal(url.Values{"keyword": {details[0].ID}})
		if idTotal != 1 || len(idDetails) != 1 || idDetails[0].ID != details[0].ID {
			t.Fatalf("id keyword filter total=%d details=%+v", idTotal, idDetails)
		}
		page1, page1Total := getTotal(url.Values{"page": {"1"}, "pageSize": {"1"}})
		page2, page2Total := getTotal(url.Values{"page": {"2"}, "pageSize": {"1"}})
		if page1Total != 2 || page2Total != 2 || len(page1) != 1 || len(page2) != 1 || page1[0].ID == page2[0].ID {
			t.Fatalf("pagination page1=%+v page2=%+v", page1, page2)
		}
	})

	t.Run("F04_rule_hits_and_rule_sqls", func(t *testing.T) {
		ddl := `CREATE TABLE IF NOT EXISTS change_it_rule_ddl (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键',
  name VARCHAR(64) NOT NULL DEFAULT '' COMMENT '名称',
  create_time DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  update_time DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  PRIMARY KEY (id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='规则命中测试表';`
		task := f.uploadOK(t, "F04 rule hits", ddl)
		f.auditOK(t, task.ID)
		status, raw, env := f.getRuleHits(task.ID)
		if status != http.StatusOK {
			t.Fatalf("rule hits status=%d body=%s", status, raw)
		}
		hits := decodeITData[[]changeITRuleHit](t, env)
		if len(hits) == 0 {
			t.Fatalf("rule hits is empty for audited DDL")
		}
		hit := hits[0]
		query := url.Values{
			"auditTaskId": {task.ID},
			"level":       {hit.Level},
			"message":     {hit.Message},
			"page":        {"1"},
			"pageSize":    {"10"},
		}
		status, raw, env = f.getRuleSQLs(query)
		if status != http.StatusOK {
			t.Fatalf("rule SQLs status=%d body=%s", status, raw)
		}
		sqls := decodeITData[[]changeITDetail](t, env)
		if env.Pagination.Total == 0 || len(sqls) == 0 {
			t.Fatalf("rule SQLs total=%d details=%+v", env.Pagination.Total, sqls)
		}
		for _, sql := range sqls {
			if !strings.Contains(sql.AuditResult, hit.Message) {
				t.Fatalf("rule SQL detail does not contain message %q: %s", hit.Message, sql.AuditResult)
			}
		}
		status, raw, _ = f.getRuleSQLs(url.Values{"auditTaskId": {task.ID}, "page": {"1"}})
		if status != http.StatusBadRequest {
			t.Fatalf("rule-sqls missing message status=%d body=%s, want 400", status, raw)
		}
	})

	t.Run("S01_execute_ddl_success", func(t *testing.T) {
		ddl := `CREATE TABLE IF NOT EXISTS change_it_exec_ddl (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键',
  name VARCHAR(64) NOT NULL DEFAULT '' COMMENT '名称',
  create_time DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  update_time DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  PRIMARY KEY (id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='执行测试表';`
		task := f.uploadOK(t, "S01 execute ddl", ddl)
		audited := f.auditOK(t, task.ID)
		if audited.AuditStatus != "APPROVED" {
			t.Fatalf("task status=%s auditResult=%s", audited.AuditStatus, audited.AuditResult)
		}
		execution := f.executeOK(t, task.ID)
		if execution.SessionID == "" {
			t.Fatal("execution did not record a session ID")
		}
		final := f.waitExecution(t, execution.ID, 15*time.Second, "COMPLETED")
		if final.SuccessStatements != 1 || final.ExecutedStatements != 1 || final.FailedStatements != 0 {
			t.Fatalf("unexpected execution stats: %+v", final)
		}
		exists, err := f.tableExists("change_it_exec_ddl")
		if err != nil {
			t.Fatalf("check table exists: %v", err)
		}
		if !exists {
			t.Fatal("execution completed but DDL table does not exist")
		}
		details, _ := f.getDetailsOK(t, task.ID, nil)
		if len(details) != 1 || details[0].ExecutionStatus != "COMPLETED" || details[0].ExecutionTaskID != execution.ID {
			t.Fatalf("unexpected execution detail: %+v", details)
		}
		f.waitSessionGone(t, execution.SessionID, 5*time.Second)
		status, raw, env := f.jsonRequest(f.router, http.MethodPost, "/tenant/api/v1/change/audit/execution/kill", map[string]string{"executionTaskId": execution.ID}, nil)
		if status != http.StatusBadRequest {
			t.Fatalf("kill completed execution status=%d body=%s, want 400", status, raw)
		}
		if !strings.Contains(env.Msg, "只有执行中的任务可以终止会话") {
			t.Fatalf("unexpected kill error: %q", env.Msg)
		}
		f.listedTask(t, task.Title, "COMPLETED", task.ID, "COMPLETED")
		status, raw, env = f.executeRaw(f.router, task.ID)
		if status != http.StatusBadRequest {
			t.Fatalf("execute completed task status=%d body=%s, want 400", status, raw)
		}
		if !strings.Contains(env.Msg, "没有待执行的 SQL") {
			t.Fatalf("unexpected execute-after-completed error: %q", env.Msg)
		}
	})

	t.Run("S02_execute_dml_success", func(t *testing.T) {
		userID := f.nextUserID()
		task := f.uploadOK(t, "S02 execute dml", fmt.Sprintf("INSERT INTO change_it_orders (user_id, amount) VALUES (%d, 12.34);", userID))
		audited := f.auditOK(t, task.ID)
		if audited.AuditStatus != "APPROVED" {
			t.Fatalf("task status=%s auditResult=%s", audited.AuditStatus, audited.AuditResult)
		}
		execution := f.executeOK(t, task.ID)
		final := f.waitExecution(t, execution.ID, 15*time.Second, "COMPLETED")
		if final.SuccessStatements != 1 || final.ExecutedStatements != 1 {
			t.Fatalf("unexpected execution stats: %+v", final)
		}
		count, err := f.orderRowCount(userID)
		if err != nil {
			t.Fatalf("count order rows: %v", err)
		}
		if count != 1 {
			t.Fatalf("inserted rows=%d, want 1", count)
		}
		status, raw, env := f.getExecutions(task.ID)
		if status != http.StatusOK {
			t.Fatalf("executions status=%d body=%s", status, raw)
		}
		executions := decodeITData[[]changeITExecution](t, env)
		if len(executions) != 1 || executions[0].ID != execution.ID {
			t.Fatalf("unexpected execution history: %+v", executions)
		}
		f.waitSessionGone(t, execution.SessionID, 5*time.Second)
	})

	t.Run("S03_rejected_task_blocks_execution", func(t *testing.T) {
		task := f.uploadOK(t, "S03 rejected", "DROP TABLE change_it_orders;")
		audited := f.auditOK(t, task.ID)
		if audited.AuditStatus != "REJECTED" {
			t.Fatalf("DROP task status=%s, want REJECTED", audited.AuditStatus)
		}
		status, raw, env := f.executeRaw(f.router, task.ID)
		if status != http.StatusBadRequest {
			t.Fatalf("execute rejected task status=%d body=%s, want 400", status, raw)
		}
		if !strings.Contains(env.Msg, "审核尚未通过") {
			t.Fatalf("unexpected execute error: %q", env.Msg)
		}
		status, raw, env = f.getExecutions(task.ID)
		if status != http.StatusOK {
			t.Fatalf("executions status=%d body=%s", status, raw)
		}
		executions := decodeITData[[]changeITExecution](t, env)
		if len(executions) != 0 {
			t.Fatalf("rejected task created execution records: %+v", executions)
		}
		reaudited := f.auditOK(t, task.ID)
		if reaudited.AuditStatus != "REJECTED" {
			t.Fatalf("re-audit of rejected task status=%s, want REJECTED", reaudited.AuditStatus)
		}
	})

	t.Run("S04_partial_failure_stop_and_retry", func(t *testing.T) {
		userIDs := []int64{f.nextUserID(), f.nextUserID(), f.nextUserID()}
		script := fmt.Sprintf(`INSERT INTO change_it_orders (user_id, amount) VALUES (%d, 10.00);
INSERT INTO change_it_orders (user_id, amount, no_such_column) VALUES (%d, 20.00, 1);
INSERT INTO change_it_orders (user_id, amount) VALUES (%d, 30.00);`, userIDs[0], userIDs[1], userIDs[2])
		task := f.uploadOK(t, "S04 partial failure", script)
		audited := f.auditOK(t, task.ID)
		if audited.AuditStatus != "APPROVED" {
			t.Fatalf("task status=%s auditResult=%s", audited.AuditStatus, audited.AuditResult)
		}
		first := f.executeOK(t, task.ID)
		firstFinal := f.waitExecution(t, first.ID, 15*time.Second, "FAILED")
		if firstFinal.SuccessStatements != 1 || firstFinal.FailedStatements != 1 || firstFinal.ExecutedStatements != 2 {
			t.Fatalf("unexpected first execution stats: %+v", firstFinal)
		}
		details, _ := f.getDetailsOK(t, task.ID, nil)
		if len(details) != 3 ||
			details[0].ExecutionStatus != "COMPLETED" ||
			details[1].ExecutionStatus != "FAILED" ||
			details[2].ExecutionStatus != "PENDING" {
			t.Fatalf("unexpected detail statuses after failure: %+v", details)
		}
		count1, _ := f.orderRowCount(userIDs[0])
		count3, _ := f.orderRowCount(userIDs[2])
		if count1 != 1 || count3 != 0 {
			t.Fatalf("row counts after failure: first=%d third=%d", count1, count3)
		}

		second := f.executeOK(t, task.ID)
		if second.ID == first.ID {
			t.Fatal("retry reused the previous execution task ID")
		}
		secondFinal := f.waitExecution(t, second.ID, 15*time.Second, "FAILED")
		if secondFinal.SuccessStatements != 0 || secondFinal.FailedStatements != 1 || secondFinal.ExecutedStatements != 1 {
			t.Fatalf("unexpected retry stats: %+v", secondFinal)
		}
		retryDetails, _ := f.getDetailsOK(t, task.ID, nil)
		if len(retryDetails) != 3 ||
			retryDetails[0].ExecutionStatus != "COMPLETED" ||
			retryDetails[1].ExecutionStatus != "FAILED" ||
			retryDetails[2].ExecutionStatus != "PENDING" {
			t.Fatalf("unexpected detail statuses after retry: %+v", retryDetails)
		}
		count1Again, _ := f.orderRowCount(userIDs[0])
		count3Again, _ := f.orderRowCount(userIDs[2])
		if count1Again != 1 || count3Again != 0 {
			t.Fatalf("retry executed unexpected rows: first=%d third=%d", count1Again, count3Again)
		}
		f.waitSessionGone(t, first.SessionID, 5*time.Second)
		f.waitSessionGone(t, second.SessionID, 5*time.Second)
	})

	t.Run("S05_kill_running_session", func(t *testing.T) {
		task := f.uploadOK(t, "S05 kill session", "SELECT SLEEP(30);")
		audited := f.auditOK(t, task.ID)
		if audited.AuditStatus != "APPROVED" {
			t.Fatalf("SLEEP task status=%s auditResult=%s", audited.AuditStatus, audited.AuditResult)
		}
		execution := f.executeOK(t, task.ID)
		details, _ := f.getDetailsOK(t, task.ID, nil)
		if len(details) != 1 {
			t.Fatalf("unexpected SLEEP detail count: %d", len(details))
		}
		f.waitDetailStatus(t, task.ID, details[0].ID, 10*time.Second, "RUNNING")
		f.listedTask(t, task.Title, "RUNNING", task.ID, "RUNNING")
		status, raw, env := f.jsonRequest(f.router, http.MethodPost, "/tenant/api/v1/change/audit/task/run", map[string]string{"auditTaskId": task.ID}, nil)
		if status != http.StatusConflict {
			t.Fatalf("audit run during active execution status=%d body=%s, want 409", status, raw)
		}
		if !strings.Contains(env.Msg, "执行中") && !strings.Contains(env.Msg, "正在审核或执行中") {
			t.Fatalf("unexpected audit-during-execution error: %q", env.Msg)
		}
		status, raw, env = f.jsonRequest(f.router, http.MethodPost, "/tenant/api/v1/change/audit/execution/kill", map[string]string{"executionTaskId": execution.ID}, nil)
		if status != http.StatusOK {
			t.Fatalf("kill status=%d body=%s", status, raw)
		}
		_ = env
		final := f.waitExecution(t, execution.ID, 10*time.Second, "CANCELLED")
		if final.CancelledStatements != 1 {
			t.Fatalf("unexpected cancelled execution: %+v", final)
		}
		detailFinal := f.waitDetailStatus(t, task.ID, details[0].ID, 5*time.Second, "CANCELLED")
		if detailFinal.ExecutionStatus != "CANCELLED" {
			t.Fatalf("unexpected cancelled detail: %+v", detailFinal)
		}
		f.waitSessionGone(t, execution.SessionID, 5*time.Second)
		f.listedTask(t, task.Title, "CANCELLED", task.ID, "CANCELLED")
	})

	t.Run("S06_concurrent_execute_guard", func(t *testing.T) {
		task := f.uploadOK(t, "S06 concurrent execute", "SELECT SLEEP(10);")
		audited := f.auditOK(t, task.ID)
		if audited.AuditStatus != "APPROVED" {
			t.Fatalf("concurrency task status=%s auditResult=%s", audited.AuditStatus, audited.AuditResult)
		}
		type result struct {
			status int
			raw    []byte
			env    changeITEnvelope
		}
		results := make([]result, 2)
		start := make(chan struct{})
		var wg sync.WaitGroup
		for i := range results {
			wg.Add(1)
			go func(index int) {
				defer wg.Done()
				<-start
				status, raw, env := f.executeRaw(f.router, task.ID)
				results[index] = result{status: status, raw: raw, env: env}
			}(i)
		}
		close(start)
		wg.Wait()
		okCount, conflictCount := 0, 0
		var winner changeITExecution
		for _, item := range results {
			switch item.status {
			case http.StatusOK:
				okCount++
				winner = decodeITData[changeITExecution](t, item.env)
			case http.StatusConflict:
				conflictCount++
				if !strings.Contains(item.env.Msg, "正在执行中") && !strings.Contains(item.env.Msg, "正在审核或执行中") {
					t.Fatalf("unexpected conflict message: %q", item.env.Msg)
				}
			default:
				t.Fatalf("unexpected concurrent execute status=%d body=%s", item.status, item.raw)
			}
		}
		if okCount != 1 || conflictCount != 1 {
			t.Fatalf("concurrent execute statuses: ok=%d conflict=%d", okCount, conflictCount)
		}
		status, raw, env := f.getExecutions(task.ID)
		if status != http.StatusOK {
			t.Fatalf("executions status=%d body=%s", status, raw)
		}
		executions := decodeITData[[]changeITExecution](t, env)
		if len(executions) != 1 || executions[0].ID != winner.ID {
			t.Fatalf("concurrent execution records: %+v", executions)
		}
		status, raw, _ = f.jsonRequest(f.router, http.MethodPost, "/tenant/api/v1/change/audit/execution/kill", map[string]string{"executionTaskId": winner.ID}, nil)
		if status != http.StatusOK {
			t.Fatalf("kill concurrent winner status=%d body=%s", status, raw)
		}
		f.waitExecution(t, winner.ID, 10*time.Second, "CANCELLED")
		deadline := time.Now().Add(5 * time.Second)
		for {
			count, err := f.changeUserSessionCount()
			if err == nil && count == 0 {
				break
			}
			if time.Now().After(deadline) {
				t.Fatalf("change user sessions remain after concurrency test: count=%d err=%v", count, err)
			}
			time.Sleep(100 * time.Millisecond)
		}
	})

	t.Run("S07_stored_procedure_is_rejected_by_audit", func(t *testing.T) {
		script := `DROP PROCEDURE IF EXISTS change_it_proc;
DELIMITER $$
CREATE PROCEDURE change_it_proc()
BEGIN
  SELECT 1;
END$$
DELIMITER ;`
		task := f.uploadOK(t, "S07 stored procedure", script)
		details, total := f.getDetailsOK(t, task.ID, nil)
		if total != 2 || len(details) != 2 {
			t.Fatalf("stored procedure script should be two auditable statements, total=%d details=%+v", total, details)
		}
		foundCreate := false
		for _, detail := range details {
			if detail.SQLType != "DDL" {
				t.Fatalf("stored procedure detail type=%s, want DDL: %+v", detail.SQLType, detail)
			}
			if strings.Contains(detail.Statement, "CREATE PROCEDURE") {
				foundCreate = true
			}
		}
		if !foundCreate {
			t.Fatalf("stored procedure detail not found: %+v", details)
		}
		audited := f.auditOK(t, task.ID)
		if audited.AuditStatus != "REJECTED" {
			t.Fatalf("stored procedure task status=%s, want REJECTED; auditResult=%s", audited.AuditStatus, audited.AuditResult)
		}
		details, _ = f.getDetailsOK(t, task.ID, nil)
		foundRule := false
		for _, detail := range details {
			if strings.Contains(detail.AuditResult, "禁止使用存储过程") {
				foundRule = true
			}
		}
		if !foundRule {
			t.Fatalf("stored procedure was not rejected by rule engine: %+v", details)
		}
		status, raw, env := f.executeRaw(f.router, task.ID)
		if status != http.StatusBadRequest {
			t.Fatalf("execute stored procedure task status=%d body=%s, want 400", status, raw)
		}
		if !strings.Contains(env.Msg, "审核尚未通过") {
			t.Fatalf("unexpected stored procedure execute error: %q", env.Msg)
		}
		status, raw, env = f.getExecutions(task.ID)
		if status != http.StatusOK {
			t.Fatalf("stored procedure executions status=%d body=%s", status, raw)
		}
		if executions := decodeITData[[]changeITExecution](t, env); len(executions) != 0 {
			t.Fatalf("stored procedure created execution records: %+v", executions)
		}
	})

	t.Run("S08_execute_before_audit_blocked_then_normal_order", func(t *testing.T) {
		userID := f.nextUserID()
		task := f.uploadOK(t, "S08 execute before audit", fmt.Sprintf("INSERT INTO change_it_orders (user_id, amount) VALUES (%d, 7.00);", userID))
		status, raw, env := f.executeRaw(f.router, task.ID)
		if status != http.StatusBadRequest {
			t.Fatalf("execute pending task status=%d body=%s, want 400", status, raw)
		}
		if !strings.Contains(env.Msg, "审核尚未通过") {
			t.Fatalf("unexpected execute-before-audit error: %q", env.Msg)
		}
		status, raw, env = f.getExecutions(task.ID)
		if status != http.StatusOK {
			t.Fatalf("pending executions status=%d body=%s", status, raw)
		}
		if executions := decodeITData[[]changeITExecution](t, env); len(executions) != 0 {
			t.Fatalf("execute-before-audit created execution records: %+v", executions)
		}
		audited := f.auditOK(t, task.ID)
		if audited.AuditStatus != "APPROVED" {
			t.Fatalf("audit after blocked execute status=%s; auditResult=%s", audited.AuditStatus, audited.AuditResult)
		}
		execution := f.executeOK(t, task.ID)
		f.waitExecution(t, execution.ID, 15*time.Second, "COMPLETED")
		count, err := f.orderRowCount(userID)
		if err != nil {
			t.Fatalf("count rows after normal order: %v", err)
		}
		if count != 1 {
			t.Fatalf("normal audit-then-execute rows=%d, want 1", count)
		}
	})

	t.Run("S09_reaudit_after_completed_execution_current_contract", func(t *testing.T) {
		userID := f.nextUserID()
		task := f.uploadOK(t, "S09 reaudit after execute", fmt.Sprintf("INSERT INTO change_it_orders (user_id, amount) VALUES (%d, 8.00);", userID))
		if audited := f.auditOK(t, task.ID); audited.AuditStatus != "APPROVED" {
			t.Fatalf("initial audit status=%s; auditResult=%s", audited.AuditStatus, audited.AuditResult)
		}
		execution := f.executeOK(t, task.ID)
		f.waitExecution(t, execution.ID, 15*time.Second, "COMPLETED")
		// Current product contract: completed tasks can be re-audited, and the
		// execution history must remain intact.
		reaudited := f.auditOK(t, task.ID)
		if reaudited.AuditStatus != "APPROVED" {
			t.Fatalf("re-audit status=%s; auditResult=%s", reaudited.AuditStatus, reaudited.AuditResult)
		}
		status, raw, env := f.getExecutions(task.ID)
		if status != http.StatusOK {
			t.Fatalf("executions after re-audit status=%d body=%s", status, raw)
		}
		executions := decodeITData[[]changeITExecution](t, env)
		if len(executions) != 1 || executions[0].ID != execution.ID {
			t.Fatalf("re-audit changed execution history: %+v", executions)
		}
		details, _ := f.getDetailsOK(t, task.ID, nil)
		if len(details) != 1 || details[0].ExecutionStatus != "COMPLETED" {
			t.Fatalf("re-audit changed completed detail: %+v", details)
		}
	})

	t.Run("S10_concurrent_reaudit_and_execute_serialized", func(t *testing.T) {
		var builder strings.Builder
		for i := 0; i < 100; i++ {
			builder.WriteString(fmt.Sprintf("SELECT %d;\n", i+1))
		}
		task := f.uploadOK(t, "S10 concurrent reaudit", builder.String())
		if audited := f.auditOK(t, task.ID); audited.AuditStatus != "APPROVED" {
			t.Fatalf("initial audit status=%s; auditResult=%s", audited.AuditStatus, audited.AuditResult)
		}

		type auditResult struct {
			status int
			raw    []byte
		}
		auditDone := make(chan auditResult, 1)
		go func() {
			status, raw, _ := f.jsonRequest(f.router, http.MethodPost, "/tenant/api/v1/change/audit/task/run", map[string]string{"auditTaskId": task.ID}, nil)
			auditDone <- auditResult{status: status, raw: raw}
		}()
		time.Sleep(50 * time.Millisecond)
		status, raw, env := f.executeRaw(f.router, task.ID)
		if status != http.StatusConflict {
			t.Fatalf("execute during re-audit status=%d body=%s, want 409", status, raw)
		}
		if !strings.Contains(env.Msg, "正在审核或执行中") {
			t.Fatalf("unexpected execute-during-audit error: %q", env.Msg)
		}
		select {
		case result := <-auditDone:
			t.Fatalf("re-audit finished before the concurrent execute attempt: status=%d body=%s", result.status, result.raw)
		default:
		}
		audit := <-auditDone
		if audit.status != http.StatusOK {
			t.Fatalf("re-audit status=%d body=%s", audit.status, audit.raw)
		}
		execution := f.executeOK(t, task.ID)
		f.waitExecution(t, execution.ID, 15*time.Second, "COMPLETED")
	})

	t.Run("D01_auth_and_permission", func(t *testing.T) {
		headers := map[string]string{
			"Access_token":  f.accessToken,
			"Refresh_token": f.refreshToken,
		}
		status, raw, _ := f.request(f.authRouter, http.MethodGet, "/tenant/api/v1/change/audit/task?pageNum=1&pageSize=1", nil, "", headers)
		if status != http.StatusOK {
			t.Fatalf("authenticated list status=%d body=%s", status, raw)
		}
		status, raw, _ = f.request(f.authRouter, http.MethodGet, "/tenant/api/v1/change/audit/task?pageNum=1&pageSize=1", nil, "", nil)
		if status == http.StatusOK {
			t.Fatalf("request without token unexpectedly succeeded: body=%s", raw)
		}
		status, raw, _ = f.request(f.authRouter, http.MethodGet, "/tenant/api/v1/change/audit/task?pageNum=1&pageSize=1", nil, "", map[string]string{"Access_token": "bad", "Refresh_token": "bad"})
		if status != http.StatusUnauthorized {
			t.Fatalf("invalid token status=%d body=%s, want 401", status, raw)
		}
		status, raw, env := f.jsonRequest(f.authNoPermissionRouter, http.MethodPost, "/tenant/api/v1/change/audit/task/execute", map[string]string{"auditTaskId": "1"}, headers)
		if status != http.StatusForbidden {
			t.Fatalf("execute without permission status=%d body=%s, want 403", status, raw)
		}
		if !strings.Contains(env.Msg, "没有访问权限") {
			t.Fatalf("unexpected permission error: %q", env.Msg)
		}
		status, raw, _ = f.jsonRequest(f.authNoPermissionRouter, http.MethodPost, "/tenant/api/v1/change/audit/execution/kill", map[string]string{"executionTaskId": "1"}, headers)
		if status != http.StatusForbidden {
			t.Fatalf("kill without permission status=%d body=%s, want 403", status, raw)
		}
		pending := f.uploadOK(t, "D01 no-permission audit", "SELECT 1;")
		status, raw, env = f.jsonRequest(f.authNoPermissionRouter, http.MethodPost, "/tenant/api/v1/change/audit/task/run", map[string]string{"auditTaskId": pending.ID}, headers)
		if status != http.StatusForbidden {
			t.Fatalf("audit without permission status=%d body=%s, want 403", status, raw)
		}
		if !strings.Contains(env.Msg, "没有访问权限") {
			t.Fatalf("unexpected audit permission error: %q", env.Msg)
		}
		status, raw, env = f.uploadCaseTo(f.authNoPermissionRouter, headers, f.taskTitle("D01 no-permission upload"), "change-it.sql", "SELECT 1;", true, nil)
		if status != http.StatusForbidden {
			t.Fatalf("upload without permission status=%d body=%s, want 403", status, raw)
		}
		if !strings.Contains(env.Msg, "没有访问权限") {
			t.Fatalf("unexpected upload permission error: %q", env.Msg)
		}
	})

	t.Run("D02_input_injection_and_limits", func(t *testing.T) {
		task := f.uploadOK(t, "D02 pending", "SELECT 1;")
		status, raw, env := f.getDetailsRaw(task.ID, url.Values{"keyword": {"' OR 1=1 --"}})
		if status != http.StatusOK {
			t.Fatalf("injection keyword status=%d body=%s", status, raw)
		}
		if env.Pagination.Total != 0 {
			t.Fatalf("injection keyword returned total=%d body=%s", env.Pagination.Total, raw)
		}
		status, raw, env = f.getDetailsRaw(task.ID, url.Values{"pageSize": {"500"}})
		if status != http.StatusOK {
			t.Fatalf("pageSize cap status=%d body=%s", status, raw)
		}
		if env.Pagination.PageSize != 10 {
			t.Fatalf("pageSize cap=%d, want 10", env.Pagination.PageSize)
		}
		status, raw, env = f.getDetailsRaw(task.ID, url.Values{"page": {"0"}})
		if status != http.StatusOK {
			t.Fatalf("page default status=%d body=%s", status, raw)
		}
		if env.Pagination.Page != 1 {
			t.Fatalf("page default=%d, want 1", env.Pagination.Page)
		}
		status, raw, _ = f.request(f.router, http.MethodGet, "/tenant/api/v1/change/audit/task/detail?auditTaskId=not-a-number", nil, "", nil)
		if status != http.StatusBadRequest {
			t.Fatalf("invalid auditTaskId status=%d body=%s, want 400", status, raw)
		}
		status, raw, _ = f.request(f.router, http.MethodGet, "/tenant/api/v1/change/audit/task/detail?page=1&pageSize=10", nil, "", nil)
		if status != http.StatusBadRequest {
			t.Fatalf("missing auditTaskId status=%d body=%s, want 400", status, raw)
		}
		status, raw, _ = f.request(f.router, http.MethodGet, "/tenant/api/v1/change/audit/task/rule-sqls?auditTaskId="+url.QueryEscape(task.ID), nil, "", nil)
		if status != http.StatusBadRequest {
			t.Fatalf("rule-sqls missing message status=%d body=%s, want 400", status, raw)
		}
		for _, path := range []string{
			"/tenant/api/v1/change/audit/task/run",
			"/tenant/api/v1/change/audit/task/execute",
			"/tenant/api/v1/change/audit/execution/kill",
		} {
			status, raw, _ = f.request(f.router, http.MethodPost, path, []byte("{"), "application/json", nil)
			if status != http.StatusBadRequest {
				t.Fatalf("malformed JSON %s status=%d body=%s, want 400", path, status, raw)
			}
		}
		status, raw, _ = f.request(f.router, http.MethodGet, "/tenant/api/v1/change/audit/execution?executionTaskId=not-a-number", nil, "", nil)
		if status != http.StatusBadRequest {
			t.Fatalf("invalid executionTaskId status=%d body=%s, want 400", status, raw)
		}
		status, raw, _ = f.request(f.router, http.MethodGet, "/tenant/api/v1/change/audit/execution?executionTaskId=999999999999", nil, "", nil)
		if status != http.StatusNotFound {
			t.Fatalf("unknown executionTaskId status=%d body=%s, want 404", status, raw)
		}
	})

	t.Run("D03_dependency_failure_fails_closed", func(t *testing.T) {
		pending := f.uploadOK(t, "D03 missing db_query", "SELECT 1;")
		queryAccount := f.account(t, constant.ACCOUNT_QUERY_TYPE)
		f.deleteAccount(t, constant.ACCOUNT_QUERY_TYPE)
		status, raw, env := f.jsonRequest(f.router, http.MethodPost, "/tenant/api/v1/change/audit/task/run", map[string]string{"auditTaskId": pending.ID}, nil)
		if status == http.StatusOK {
			t.Fatalf("audit without db_query account unexpectedly succeeded: body=%s", raw)
		}
		if !strings.Contains(env.Msg, "db_query") {
			t.Fatalf("unexpected audit dependency error: %q", env.Msg)
		}
		var auditStatus string
		if err := db.DB.Raw(fmt.Sprintf("SELECT audit_status FROM %saudit_task WHERE id = ?", f.prefix), pending.ID).Scan(&auditStatus).Error; err != nil {
			t.Fatalf("query pending task status: %v", err)
		}
		if auditStatus != "PENDING" {
			t.Fatalf("task status changed to %s after failed audit", auditStatus)
		}
		f.restoreAccount(t, queryAccount)
		if audited := f.auditOK(t, pending.ID); audited.AuditStatus != "APPROVED" {
			t.Fatalf("audit after restoring db_query status=%s; auditResult=%s", audited.AuditStatus, audited.AuditResult)
		}

		userID := f.nextUserID()
		task := f.uploadOK(t, "D03 missing db_change", fmt.Sprintf("INSERT INTO change_it_orders (user_id, amount) VALUES (%d, 5.00);", userID))
		audited := f.auditOK(t, task.ID)
		if audited.AuditStatus != "APPROVED" {
			t.Fatalf("dependency task status=%s auditResult=%s", audited.AuditStatus, audited.AuditResult)
		}
		changeAccount := f.account(t, constant.ACCOUNT_CHANGE_TYPE)
		f.deleteAccount(t, constant.ACCOUNT_CHANGE_TYPE)
		status, raw, env = f.executeRaw(f.router, task.ID)
		if status == http.StatusOK {
			t.Fatalf("execute without db_change account unexpectedly succeeded: body=%s", raw)
		}
		if env.Msg == "" {
			t.Fatalf("execute dependency failure returned no message: %s", raw)
		}
		status, raw, env = f.getExecutions(task.ID)
		if status != http.StatusOK {
			t.Fatalf("executions status=%d body=%s", status, raw)
		}
		executions := decodeITData[[]changeITExecution](t, env)
		if len(executions) != 0 {
			t.Fatalf("failed session open created execution records: %+v", executions)
		}
		f.restoreAccount(t, changeAccount)
	})

	t.Run("D04_missing_handler_rule_fails_closed", func(t *testing.T) {
		var originalEnabled int
		if err := db.DB.Raw("SELECT enabled FROM t_db_audit_rule WHERE rule_id = ?", "sql_is_executed").Scan(&originalEnabled).Error; err != nil {
			t.Fatalf("read original rule state: %v", err)
		}
		t.Cleanup(func() {
			_ = db.DB.Exec("UPDATE t_db_audit_rule SET enabled = ? WHERE rule_id = ?", originalEnabled, "sql_is_executed").Error
		})
		if err := db.DB.Exec("UPDATE t_db_audit_rule SET enabled = 1 WHERE rule_id = ?", "sql_is_executed").Error; err != nil {
			t.Fatalf("enable missing-handler rule: %v", err)
		}
		task := f.uploadOK(t, "D04 missing handler", "SELECT 1;")
		audited := f.auditOK(t, task.ID)
		if audited.AuditStatus != "REJECTED" {
			t.Fatalf("enabled rule without handler status=%s, want REJECTED; auditResult=%s", audited.AuditStatus, audited.AuditResult)
		}
		details, _ := f.getDetailsOK(t, task.ID, nil)
		if len(details) != 1 || !strings.Contains(details[0].AuditResult, "审核规则未实现") || !strings.Contains(details[0].AuditResult, "sql_is_executed") {
			t.Fatalf("missing-handler rule was not surfaced: %+v", details)
		}
		if err := db.DB.Exec("UPDATE t_db_audit_rule SET enabled = ? WHERE rule_id = ?", originalEnabled, "sql_is_executed").Error; err != nil {
			t.Fatalf("restore rule state: %v", err)
		}
	})

	t.Run("D05_audit_persistence_is_atomic", func(t *testing.T) {
		task := f.uploadOK(t, "D05 audit atomicity", "SELECT 1;\nSELECT 2;")
		details, total := f.getDetailsOK(t, task.ID, nil)
		if total != 2 || len(details) != 2 {
			t.Fatalf("audit atomicity task details total=%d details=%+v", total, details)
		}
		trigger := fmt.Sprintf("trg_it_fail_%s", details[1].ID)
		triggerSQL := fmt.Sprintf(`CREATE TRIGGER %s BEFORE UPDATE ON t_db_audit_task_detail
FOR EACH ROW
BEGIN
  IF NEW.id = %s THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'forced audit persistence failure';
  END IF;
END`, trigger, details[1].ID)
		if err := db.DB.Exec("DROP TRIGGER IF EXISTS " + trigger).Error; err != nil {
			t.Fatalf("drop stale trigger: %v", err)
		}
		if err := db.DB.Exec(triggerSQL).Error; err != nil {
			t.Fatalf("create audit failure trigger: %v", err)
		}
		t.Cleanup(func() {
			_ = db.DB.Exec("DROP TRIGGER IF EXISTS " + trigger).Error
		})

		status, raw, _ := f.jsonRequest(f.router, http.MethodPost, "/tenant/api/v1/change/audit/task/run", map[string]string{"auditTaskId": task.ID}, nil)
		if status == http.StatusOK {
			t.Fatalf("audit with forced persistence failure unexpectedly succeeded: body=%s", raw)
		}
		detailsAfter, _ := f.getDetailsOK(t, task.ID, nil)
		if len(detailsAfter) != 2 {
			t.Fatalf("details after failed audit: %+v", detailsAfter)
		}
		for _, detail := range detailsAfter {
			if detail.AuditStatus != "PENDING" || detail.RiskLevel != "NOT_AUDIT" || detail.AuditResult != "" {
				t.Fatalf("failed audit left partial detail state: %+v", detail)
			}
		}
		status, raw, env := f.getTasks(f.router, url.Values{"keyword": {task.Title}})
		if status != http.StatusOK {
			t.Fatalf("list task after failed audit status=%d body=%s", status, raw)
		}
		tasks := decodeITData[[]changeITTask](t, env)
		if len(tasks) != 1 || tasks[0].AuditStatus != "PENDING" {
			t.Fatalf("failed audit left task audit status changed: %+v", tasks)
		}
		if err := db.DB.Exec("DROP TRIGGER IF EXISTS " + trigger).Error; err != nil {
			t.Fatalf("drop failure trigger: %v", err)
		}
		audited := f.auditOK(t, task.ID)
		if audited.AuditStatus != "APPROVED" {
			t.Fatalf("retry audit after removing trigger status=%s; auditResult=%s", audited.AuditStatus, audited.AuditResult)
		}
	})

	t.Run("D06_session_exists_probe", func(t *testing.T) {
		session, err := executor.OpenSession(context.Background(), f.instanceID, f.schema, constant.ACCOUNT_CHANGE_TYPE)
		if err != nil {
			t.Fatalf("open execution session: %v", err)
		}
		sessionID := session.ID()
		exists, err := executor.SessionExists(context.Background(), f.instanceID, sessionID)
		if err != nil {
			t.Fatalf("check live session: %v", err)
		}
		if !exists {
			t.Fatalf("live session %s was not detected", sessionID)
		}
		if err := session.Close(); err != nil {
			t.Fatalf("close execution session: %v", err)
		}
		deadline := time.Now().Add(5 * time.Second)
		for {
			exists, err := executor.SessionExists(context.Background(), f.instanceID, sessionID)
			if err != nil {
				t.Fatalf("check closed session: %v", err)
			}
			if !exists {
				break
			}
			if time.Now().After(deadline) {
				t.Fatalf("closed session %s is still reported as alive", sessionID)
			}
			time.Sleep(50 * time.Millisecond)
		}
	})
}

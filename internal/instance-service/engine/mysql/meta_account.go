package mysql

import (
	"fmt"
	"strconv"
	"strings"

	model "DBAssistant/internal/instance-service/models"
	"DBAssistant/pkg/constant"
	"DBAssistant/pkg/utils"
)

func (m *metaStore) CreateAccount(request *model.AccountCreateRequest) error {
	if err := utils.ValidateAccountUser(request.Username); err != nil {
		return err
	}
	if err := utils.ValidateAccountHost(request.Host); err != nil {
		return err
	}
	if err := utils.ValidatePassword(request.Password); err != nil {
		return err
	}

	exec, err := openChangeExecutor(request.InstanceID)
	if err != nil {
		return err
	}
	defer closeExecutor(exec)

	var sql string
	plugin := strings.TrimSpace(request.EncryptionPlugin)
	if plugin != "" {
		if err := utils.ValidateCharset(plugin); err != nil {
			return err
		}
		sql = fmt.Sprintf("CREATE USER %s@%s IDENTIFIED WITH %s BY %s",
			utils.QuoteSQLString(request.Username),
			utils.QuoteSQLString(request.Host),
			utils.QuoteSQLString(plugin),
			utils.QuoteSQLString(request.Password),
		)
	} else {
		sql = fmt.Sprintf("CREATE USER %s@%s IDENTIFIED BY %s",
			utils.QuoteSQLString(request.Username),
			utils.QuoteSQLString(request.Host),
			utils.QuoteSQLString(request.Password),
		)
	}
	_, err = exec.Exec(sql)
	return err
}

func (m *metaStore) AccountExists(instanceID, username, host string) (bool, error) {
	if err := utils.ValidateAccountUser(username); err != nil {
		return false, err
	}
	if err := utils.ValidateAccountHost(host); err != nil {
		return false, err
	}
	exec, err := openQueryExecutor(instanceID)
	if err != nil {
		return false, err
	}
	defer closeExecutor(exec)

	rows, err := exec.Query(fmt.Sprintf(
		"SELECT COUNT(*) AS cnt FROM mysql.user WHERE user = %s AND host = %s",
		utils.QuoteSQLString(username), utils.QuoteSQLString(host),
	))
	if err != nil {
		return false, err
	}
	if len(rows) == 0 {
		return false, nil
	}
	count, _ := strconv.Atoi(rowString(rows[0], "cnt"))
	return count > 0, nil
}

func (m *metaStore) DropAccount(instanceID, username, host string) error {
	if err := utils.ValidateAccountUser(username); err != nil {
		return err
	}
	if err := utils.ValidateAccountHost(host); err != nil {
		return err
	}
	exec, err := openChangeExecutor(instanceID)
	if err != nil {
		return err
	}
	defer closeExecutor(exec)

	_, err = exec.Exec(fmt.Sprintf("DROP USER IF EXISTS %s@%s",
		utils.QuoteSQLString(username), utils.QuoteSQLString(host)))
	return err
}

func (m *metaStore) AlterAccountPassword(instanceID, username, host, password string) error {
	if err := utils.ValidateAccountUser(username); err != nil {
		return err
	}
	if err := utils.ValidateAccountHost(host); err != nil {
		return err
	}
	if err := utils.ValidatePassword(password); err != nil {
		return err
	}
	exec, err := openChangeExecutor(instanceID)
	if err != nil {
		return err
	}
	defer closeExecutor(exec)

	_, err = exec.Exec(fmt.Sprintf("ALTER USER %s@%s IDENTIFIED BY %s",
		utils.QuoteSQLString(username), utils.QuoteSQLString(host), utils.QuoteSQLString(password)))
	return err
}

func (m *metaStore) SetAccountLifecycle(instanceID, username, host, lifecycle string) error {
	if err := utils.ValidateAccountUser(username); err != nil {
		return err
	}
	if err := utils.ValidateAccountHost(host); err != nil {
		return err
	}
	var action string
	switch lifecycle {
	case constant.ACCOUNT_LIFECYCLE_ACTIVE:
		action = "UNLOCK"
	case constant.ACCOUNT_LIFECYCLE_DISABLED:
		action = "LOCK"
	default:
		return fmt.Errorf("不支持的生命周期状态: %s", lifecycle)
	}

	exec, err := openChangeExecutor(instanceID)
	if err != nil {
		return err
	}
	defer closeExecutor(exec)

	_, err = exec.Exec(fmt.Sprintf("ALTER USER %s@%s ACCOUNT %s",
		utils.QuoteSQLString(username), utils.QuoteSQLString(host), action))
	return err
}

func (m *metaStore) SetAccountPrivileges(request *model.AccountGrantRequest) error {
	if err := utils.ValidateAccountUser(request.Username); err != nil {
		return err
	}
	if err := utils.ValidateAccountHost(request.Host); err != nil {
		return err
	}

	globalPrivileges, globalGrantOption, err := utils.NormalizePrivileges(request.GlobalPrivileges)
	if err != nil {
		return err
	}
	schemaPrivileges, schemaGrantOption, err := utils.NormalizePrivileges(request.SchemaPrivileges)
	if err != nil {
		return err
	}
	if len(schemaPrivileges) > 0 {
		if request.SchemaName == "" {
			return fmt.Errorf("授予 Schema 权限时必须指定 schemaName")
		}
		if err := utils.ValidateSchemaName(request.SchemaName); err != nil {
			return err
		}
	}

	exec, err := openChangeExecutor(request.InstanceID)
	if err != nil {
		return err
	}
	defer closeExecutor(exec)

	userRef := fmt.Sprintf("%s@%s", utils.QuoteSQLString(request.Username), utils.QuoteSQLString(request.Host))
	// 覆盖式授权：先清空原有权限，再按页面提交的集合重新授予。
	if _, err := exec.Exec("REVOKE ALL PRIVILEGES, GRANT OPTION FROM " + userRef); err != nil {
		if !strings.Contains(strings.ToLower(err.Error()), "no such grant") {
			return err
		}
	}
	if len(globalPrivileges) > 0 {
		if _, err := exec.Exec(utils.BuildGrantSQL(globalPrivileges, "", request.Username, request.Host, globalGrantOption)); err != nil {
			return err
		}
	}
	if len(schemaPrivileges) > 0 {
		if _, err := exec.Exec(utils.BuildGrantSQL(schemaPrivileges, request.SchemaName, request.Username, request.Host, schemaGrantOption)); err != nil {
			return err
		}
	}
	return nil
}

// EnsureSystemAccount 是平台初始化系统账号的专用入口：只在这里使用实例管理员。
// 创建/改密 + 覆盖式授权完成后，后续平台操作只使用 db_query/db_change。
func (m *metaStore) EnsureSystemAccount(instanceID, username, host, password string, globalPrivileges []string) error {
	if err := utils.ValidateAccountUser(username); err != nil {
		return err
	}
	if err := utils.ValidateAccountHost(host); err != nil {
		return err
	}
	if err := utils.ValidatePassword(password); err != nil {
		return err
	}
	privileges, grantOption, err := utils.NormalizePrivileges(globalPrivileges)
	if err != nil {
		return err
	}
	if len(privileges) == 0 {
		return fmt.Errorf("系统账号至少需要一个全局权限")
	}

	exec, err := openAdminExecutor(instanceID)
	if err != nil {
		return err
	}
	defer closeExecutor(exec)

	rows, err := exec.Query(fmt.Sprintf(
		"SELECT COUNT(*) AS cnt FROM mysql.user WHERE user = %s AND host = %s",
		utils.QuoteSQLString(username), utils.QuoteSQLString(host),
	))
	if err != nil {
		return err
	}
	exists := false
	if len(rows) > 0 {
		count, _ := strconv.Atoi(rowString(rows[0], "cnt"))
		exists = count > 0
	}

	if exists {
		_, err = exec.Exec(fmt.Sprintf("ALTER USER %s@%s IDENTIFIED BY %s",
			utils.QuoteSQLString(username), utils.QuoteSQLString(host), utils.QuoteSQLString(password)))
	} else {
		_, err = exec.Exec(fmt.Sprintf("CREATE USER %s@%s IDENTIFIED BY %s",
			utils.QuoteSQLString(username), utils.QuoteSQLString(host), utils.QuoteSQLString(password)))
	}
	if err != nil {
		return err
	}
	if _, err := exec.Exec(fmt.Sprintf("ALTER USER %s@%s ACCOUNT UNLOCK",
		utils.QuoteSQLString(username), utils.QuoteSQLString(host))); err != nil {
		return err
	}

	userRef := fmt.Sprintf("%s@%s", utils.QuoteSQLString(username), utils.QuoteSQLString(host))
	if _, err := exec.Exec("REVOKE ALL PRIVILEGES, GRANT OPTION FROM " + userRef); err != nil {
		if !strings.Contains(strings.ToLower(err.Error()), "no such grant") {
			return err
		}
	}
	if _, err := exec.Exec(utils.BuildGrantSQL(privileges, "", username, host, grantOption)); err != nil {
		return err
	}
	return nil
}

func (m *metaStore) AlterAccountPasswordAsAdmin(instanceID, username, host, password string) error {
	if err := utils.ValidateAccountUser(username); err != nil {
		return err
	}
	if err := utils.ValidateAccountHost(host); err != nil {
		return err
	}
	if err := utils.ValidatePassword(password); err != nil {
		return err
	}
	exec, err := openAdminExecutor(instanceID)
	if err != nil {
		return err
	}
	defer closeExecutor(exec)
	_, err = exec.Exec(fmt.Sprintf("ALTER USER %s@%s IDENTIFIED BY %s",
		utils.QuoteSQLString(username), utils.QuoteSQLString(host), utils.QuoteSQLString(password)))
	return err
}

func (m *metaStore) DropAccountAsAdmin(instanceID, username, host string) error {
	if err := utils.ValidateAccountUser(username); err != nil {
		return err
	}
	if err := utils.ValidateAccountHost(host); err != nil {
		return err
	}
	exec, err := openAdminExecutor(instanceID)
	if err != nil {
		return err
	}
	defer closeExecutor(exec)
	_, err = exec.Exec(fmt.Sprintf("DROP USER IF EXISTS %s@%s",
		utils.QuoteSQLString(username), utils.QuoteSQLString(host)))
	return err
}

func (m *metaStore) QueryAccountPrivilege(request model.AccountPrivilegeRequest) (*model.AccountPrivilege, error) {
	if err := utils.ValidateAccountUser(request.Username); err != nil {
		return nil, err
	}
	if err := utils.ValidateAccountHost(request.Host); err != nil {
		return nil, err
	}
	exec, err := openQueryExecutor(request.InstanceID)
	if err != nil {
		return nil, err
	}
	defer closeExecutor(exec)

	rows, err := exec.Query(fmt.Sprintf("SHOW GRANTS FOR %s@%s",
		utils.QuoteSQLString(request.Username), utils.QuoteSQLString(request.Host)))
	if err != nil {
		return nil, err
	}

	privileges := &model.AccountPrivilege{
		GlobalPrivileges: []string{},
		SchemaPrivileges: []string{},
	}
	for _, row := range rows {
		grant := rowString(row, "")
		if grant == "" && len(row.Values()) > 0 {
			grant = fmt.Sprint(row.Values()[0])
		}
		if grant == "" {
			continue
		}
		if strings.Contains(grant, " ON *.* ") {
			privileges.GlobalPrivileges = appendPrivileges(privileges.GlobalPrivileges, grant)
			continue
		}
		if request.SchemaName != "" && strings.Contains(grant, " ON `"+request.SchemaName+"`.* ") {
			privileges.SchemaPrivileges = appendPrivileges(privileges.SchemaPrivileges, grant)
		}
	}
	return privileges, nil
}

// appendPrivileges 把 SHOW GRANTS 的一条记录拆成前端可逐项勾选的权限。
// 例如 "GRANT SELECT, PROCESS ON *.* ... WITH GRANT OPTION" ->
// ["SELECT", "PROCESS", "GRANT OPTION"]。
func appendPrivileges(dst []string, grant string) []string {
	raw := extractPrivileges(grant)
	for _, item := range strings.Split(raw, ",") {
		item = strings.TrimSpace(item)
		if item != "" {
			dst = append(dst, item)
		}
	}
	if strings.Contains(strings.ToUpper(grant), "WITH GRANT OPTION") {
		dst = append(dst, "GRANT OPTION")
	}
	return dst
}

func extractPrivileges(grant string) string {
	start := strings.Index(grant, "GRANT ")
	if start == -1 {
		return ""
	}
	start += len("GRANT ")
	end := strings.Index(grant, " ON ")
	if end == -1 || end <= start {
		return ""
	}
	return grant[start:end]
}

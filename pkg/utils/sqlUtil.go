package utils

import (
	"fmt"
	"regexp"
	"strings"
)

var (
	schemaNamePattern  = regexp.MustCompile(`^[A-Za-z0-9_]{1,64}$`)
	accountUserPattern = regexp.MustCompile(`^[A-Za-z0-9_]{1,32}$`)
	accountHostPattern = regexp.MustCompile(`^[A-Za-z0-9_.:%-]{1,255}$`)
	charsetPattern     = regexp.MustCompile(`^[A-Za-z0-9_]{1,64}$`)
)

// 允许授予的权限白名单。GRANT OPTION 单独作为 WITH GRANT OPTION 处理。
var allowedPrivileges = map[string]struct{}{
	"SELECT": {}, "INSERT": {}, "UPDATE": {}, "DELETE": {},
	"CREATE": {}, "DROP": {}, "ALTER": {}, "INDEX": {},
	"CREATE VIEW": {}, "SHOW VIEW": {}, "CREATE ROUTINE": {},
	"ALTER ROUTINE": {}, "EXECUTE": {}, "EVENT": {}, "TRIGGER": {},
	"REFERENCES": {}, "LOCK TABLES": {}, "PROCESS": {},
	"RELOAD": {}, "SHOW DATABASES": {}, "REPLICATION CLIENT": {},
	"CREATE USER": {},
}

func ValidateSchemaName(name string) error {
	if !schemaNamePattern.MatchString(name) {
		return fmt.Errorf("非法的 Schema 名称: %q", name)
	}
	switch strings.ToLower(name) {
	case "mysql", "information_schema", "performance_schema", "sys", "__cdb_recycle_bin__":
		return fmt.Errorf("系统 Schema 不允许操作: %s", name)
	}
	return nil
}

func ValidateTableName(name string) error {
	if !schemaNamePattern.MatchString(name) {
		return fmt.Errorf("非法的表名: %q", name)
	}
	return nil
}

func ValidateCharset(charset string) error {
	if !charsetPattern.MatchString(charset) {
		return fmt.Errorf("非法的字符集/排序规则: %q", charset)
	}
	return nil
}

func ValidateAccountUser(user string) error {
	if !accountUserPattern.MatchString(user) {
		return fmt.Errorf("非法的账号名: %q", user)
	}
	return nil
}

func ValidateAccountHost(host string) error {
	if !accountHostPattern.MatchString(host) {
		return fmt.Errorf("非法的 Host: %q", host)
	}
	return nil
}

func ValidatePassword(password string) error {
	if len(password) < 8 || len(password) > 64 {
		return fmt.Errorf("密码长度必须为 8-64 个字符")
	}
	if strings.ContainsAny(password, "\x00\r\n") {
		return fmt.Errorf("密码包含非法控制字符")
	}
	return nil
}

// QuoteIDentifier 用反引号包裹 MySQL 标识符。
func QuoteIdentifier(name string) string {
	return "`" + strings.ReplaceAll(name, "`", "``") + "`"
}

// QuoteSQLString 转义 MySQL 字符串字面量，用于无法参数化的 DDL。
func QuoteSQLString(value string) string {
	value = strings.ReplaceAll(value, `\`, `\\`)
	value = strings.ReplaceAll(value, `'`, `\'`)
	return "'" + value + "'"
}

// NormalizePrivileges 去重、转大写并校验权限列表。
func NormalizePrivileges(privileges []string) ([]string, bool, error) {
	seen := make(map[string]struct{}, len(privileges))
	out := make([]string, 0, len(privileges))
	grantOption := false
	for _, item := range privileges {
		privilege := strings.ToUpper(strings.TrimSpace(item))
		if privilege == "" {
			continue
		}
		if privilege == "GRANT OPTION" {
			grantOption = true
			continue
		}
		if _, ok := allowedPrivileges[privilege]; !ok {
			return nil, false, fmt.Errorf("不支持的权限: %s", item)
		}
		if _, ok := seen[privilege]; ok {
			continue
		}
		seen[privilege] = struct{}{}
		out = append(out, privilege)
	}
	return out, grantOption, nil
}

// BuildGrantSQL 生成 GRANT 语句。
func BuildGrantSQL(privileges []string, schema, user, host string, withGrantOption bool) string {
	target := "*"
	if schema != "" {
		target = QuoteIdentifier(schema)
	}
	grantOption := ""
	if withGrantOption {
		grantOption = " WITH GRANT OPTION"
	}
	return fmt.Sprintf("GRANT %s ON %s.* TO %s@%s%s",
		strings.Join(privileges, ", "), target,
		QuoteSQLString(user), QuoteSQLString(host), grantOption)
}

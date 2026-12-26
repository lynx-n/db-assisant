package mysql

import (
	"fmt"
	"strings"

	"DBAssistant/internal/instance-service/engine"
	"DBAssistant/internal/instance-service/repository"
	"DBAssistant/pkg/constant"
	"DBAssistant/pkg/utils"
)

type accountPolicy struct {
	sysConfig repository.SysConfigRepository
}

func newAccountPolicy() *accountPolicy {
	return &accountPolicy{sysConfig: repository.NewSysConfigRepository()}
}

func (p *accountPolicy) DefaultPrivileges(accountType string, scope engine.PrivilegeScope) (engine.PrivilegeSet, error) {
	set, err := p.defaultPrivileges(accountType)
	if err != nil {
		return engine.PrivilegeSet{}, err
	}
	if scope == engine.PrivilegeScopeSchema {
		return engine.PrivilegeSet{Schema: set.Schema}, nil
	}
	return engine.PrivilegeSet{Global: set.Global}, nil
}

func (p *accountPolicy) defaultPrivileges(accountType string) (engine.PrivilegeSet, error) {
	switch accountType {
	case constant.ACCOUNT_BUSINESS_R_TYPE:
		return p.businessPrivileges(
			constant.SYS_BUSINESS_R_GLOBAL_PRIVILEGES,
			constant.SYS_BUSINESS_R_SCHEMA_PRIVILEGES,
			nil,
			[]string{"SELECT"},
		)
	case constant.ACCOUNT_BUSINESS_RW_TYPE:
		return p.businessPrivileges(
			constant.SYS_BUSINESS_RW_GLOBAL_PRIVILEGES,
			constant.SYS_BUSINESS_RW_SCHEMA_PRIVILEGES,
			nil,
			[]string{"SELECT", "INSERT", "UPDATE", "DELETE"},
		)
	case constant.ACCOUNT_QUERY_TYPE:
		return engine.PrivilegeSet{
			Global: []string{"SELECT", "PROCESS"},
			Schema: []string{"SELECT"},
		}, nil
	case constant.ACCOUNT_CHANGE_TYPE:
		return engine.PrivilegeSet{
			Global: []string{
				"SELECT", "INSERT", "UPDATE", "DELETE", "PROCESS",
				"CREATE", "DROP", "ALTER", "INDEX",
				"CREATE VIEW", "SHOW VIEW", "CREATE ROUTINE", "ALTER ROUTINE",
				"EVENT", "TRIGGER", "REFERENCES", "LOCK TABLES", "EXECUTE",
				"CREATE USER", "GRANT OPTION",
			},
		}, nil
	default:
		return engine.PrivilegeSet{}, constant.ErrNotSysConfig
	}
}

func (p *accountPolicy) businessPrivileges(
	globalCode, schemaCode string,
	defaultGlobal, defaultSchema []string,
) (engine.PrivilegeSet, error) {
	global, err := p.readPrivilegeConfig(globalCode)
	if err != nil {
		return engine.PrivilegeSet{}, err
	}
	if len(global) == 0 {
		global = defaultGlobal
	}
	schema, err := p.readPrivilegeConfig(schemaCode)
	if err != nil {
		return engine.PrivilegeSet{}, err
	}
	if len(schema) == 0 {
		schema = defaultSchema
	}
	return engine.PrivilegeSet{Global: global, Schema: schema}, nil
}

func (p *accountPolicy) readPrivilegeConfig(code string) ([]string, error) {
	config, err := p.sysConfig.GetSysConfigByConfigCode(code)
	if err != nil {
		return nil, err
	}
	if config == nil || strings.TrimSpace(config.ConfigValue) == "" {
		return nil, nil
	}
	parts := strings.Split(config.ConfigValue, ",")
	result := make([]string, 0, len(parts))
	for _, part := range parts {
		if value := strings.TrimSpace(part); value != "" {
			result = append(result, value)
		}
	}
	return result, nil
}

func (p *accountPolicy) NormalizePrivileges(accountType string, scope engine.PrivilegeScope, set engine.PrivilegeSet) engine.PrivilegeSet {
	values := set.Global
	allowed := map[string]struct{}{}
	if accountType == constant.ACCOUNT_BUSINESS_R_TYPE {
		if scope == engine.PrivilegeScopeSchema {
			values = set.Schema
			allowed = map[string]struct{}{"SELECT": {}, "SHOW VIEW": {}}
		} else {
			allowed = map[string]struct{}{"SELECT": {}, "PROCESS": {}}
		}
		filtered := filterPrivileges(values, allowed)
		if scope == engine.PrivilegeScopeSchema {
			return engine.PrivilegeSet{Schema: filtered}
		}
		return engine.PrivilegeSet{Global: filtered}
	}
	if accountType == constant.ACCOUNT_BUSINESS_RW_TYPE && scope == engine.PrivilegeScopeGlobal {
		return engine.PrivilegeSet{Global: mergePrivileges(set.Global, []string{"SELECT", "INSERT", "UPDATE", "DELETE", "PROCESS"})}
	}
	if scope == engine.PrivilegeScopeSchema {
		return engine.PrivilegeSet{Schema: mergePrivileges(values, nil)}
	}
	return engine.PrivilegeSet{Global: mergePrivileges(values, nil)}
}

func (p *accountPolicy) ValidatePrivileges(accountType string, scope engine.PrivilegeScope, set engine.PrivilegeSet) error {
	if accountType != constant.ACCOUNT_BUSINESS_R_TYPE {
		return nil
	}
	values := set.Global
	if scope == engine.PrivilegeScopeSchema {
		values = set.Schema
	}
	normalized, grantOption, err := utils.NormalizePrivileges(values)
	if err != nil {
		return err
	}
	if grantOption {
		return constant.ErrReadOnlyAccountPrivilege
	}
	allowed := map[string]struct{}{"SELECT": {}, "PROCESS": {}}
	if scope == engine.PrivilegeScopeSchema {
		allowed = map[string]struct{}{"SELECT": {}, "SHOW VIEW": {}}
	}
	for _, privilege := range normalized {
		if _, ok := allowed[privilege]; !ok {
			return fmt.Errorf("%w: %s", constant.ErrReadOnlyAccountPrivilege, privilege)
		}
	}
	return nil
}

func filterPrivileges(values []string, allowed map[string]struct{}) []string {
	result := make([]string, 0, len(values))
	for _, value := range values {
		value = strings.ToUpper(strings.TrimSpace(value))
		if _, ok := allowed[value]; ok {
			result = append(result, value)
		}
	}
	return result
}

func mergePrivileges(current, add []string) []string {
	seen := make(map[string]struct{}, len(current)+len(add))
	result := make([]string, 0, len(current)+len(add))
	for _, values := range [][]string{current, add} {
		for _, value := range values {
			value = strings.ToUpper(strings.TrimSpace(value))
			if value == "" {
				continue
			}
			if _, ok := seen[value]; ok {
				continue
			}
			seen[value] = struct{}{}
			result = append(result, value)
		}
	}
	return result
}

func (p *accountPolicy) SystemAccountDefinitions() []engine.SystemAccountDefinition {
	return []engine.SystemAccountDefinition{
		{AccountType: constant.ACCOUNT_QUERY_TYPE, Host: "%"},
		{AccountType: constant.ACCOUNT_CHANGE_TYPE, Host: "%"},
	}
}

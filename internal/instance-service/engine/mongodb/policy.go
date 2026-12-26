package mongodb

import (
	"fmt"
	"strings"

	"DBAssistant/internal/instance-service/engine"
	"DBAssistant/pkg/constant"
)

type accountPolicy struct{}

func (accountPolicy) DefaultPrivileges(accountType string, scope engine.PrivilegeScope) (engine.PrivilegeSet, error) {
	global := map[string][]string{
		constant.ACCOUNT_BUSINESS_R_TYPE:  {"readAnyDatabase", "clusterMonitor"},
		constant.ACCOUNT_BUSINESS_RW_TYPE: {"readWriteAnyDatabase", "clusterMonitor"},
		constant.ACCOUNT_QUERY_TYPE:       {"readAnyDatabase", "clusterMonitor"},
		constant.ACCOUNT_CHANGE_TYPE:      {"readWriteAnyDatabase", "dbAdminAnyDatabase", "clusterMonitor"},
		constant.ACCOUNT_ADMIN_TYPE:       {"root"},
	}
	schema := map[string][]string{
		constant.ACCOUNT_BUSINESS_R_TYPE:  {"read"},
		constant.ACCOUNT_BUSINESS_RW_TYPE: {"readWrite"},
		constant.ACCOUNT_QUERY_TYPE:       {"read"},
		constant.ACCOUNT_CHANGE_TYPE:      {"readWrite", "dbAdmin"},
	}
	if scope == engine.PrivilegeScopeSchema {
		roles, ok := schema[accountType]
		if !ok {
			return engine.PrivilegeSet{}, fmt.Errorf("%w: %s", constant.ErrNotSysConfig, accountType)
		}
		return engine.PrivilegeSet{Schema: roles}, nil
	}
	roles, ok := global[accountType]
	if !ok {
		return engine.PrivilegeSet{}, fmt.Errorf("%w: %s", constant.ErrNotSysConfig, accountType)
	}
	return engine.PrivilegeSet{Global: roles}, nil
}

func (accountPolicy) NormalizePrivileges(_ string, scope engine.PrivilegeScope, set engine.PrivilegeSet) engine.PrivilegeSet {
	values := set.Global
	if scope == engine.PrivilegeScopeSchema {
		values = set.Schema
	}
	seen := make(map[string]struct{}, len(values))
	result := make([]string, 0, len(values))
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value == "" {
			continue
		}
		if _, ok := seen[value]; ok {
			continue
		}
		seen[value] = struct{}{}
		result = append(result, value)
	}
	if scope == engine.PrivilegeScopeSchema {
		return engine.PrivilegeSet{Schema: result}
	}
	return engine.PrivilegeSet{Global: result}
}

func (accountPolicy) ValidatePrivileges(accountType string, scope engine.PrivilegeScope, set engine.PrivilegeSet) error {
	if accountType != constant.ACCOUNT_BUSINESS_R_TYPE {
		return nil
	}
	allowed := map[string]struct{}{"readAnyDatabase": {}, "clusterMonitor": {}, "read": {}}
	values := set.Global
	if scope == engine.PrivilegeScopeSchema {
		values = set.Schema
	}
	for _, role := range values {
		if _, ok := allowed[strings.TrimSpace(role)]; !ok {
			return fmt.Errorf("%w: %s", constant.ErrReadOnlyAccountPrivilege, role)
		}
	}
	return nil
}

func (accountPolicy) SystemAccountDefinitions() []engine.SystemAccountDefinition {
	return []engine.SystemAccountDefinition{
		{AccountType: constant.ACCOUNT_QUERY_TYPE, Host: "%"},
		{AccountType: constant.ACCOUNT_CHANGE_TYPE, Host: "%"},
	}
}

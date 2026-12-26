package mongodb

import (
	"errors"
	"testing"

	"DBAssistant/internal/instance-service/engine"
	"DBAssistant/pkg/constant"
)

func TestAccountPolicyReadOnlyAndSystemAccounts(t *testing.T) {
	t.Parallel()
	policy := accountPolicy{}
	set, err := policy.DefaultPrivileges(constant.ACCOUNT_BUSINESS_R_TYPE, engine.PrivilegeScopeGlobal)
	if err != nil || len(set.Global) == 0 {
		t.Fatalf("default read-only roles: %+v, %v", set, err)
	}
	if err := policy.ValidatePrivileges(constant.ACCOUNT_BUSINESS_R_TYPE, engine.PrivilegeScopeGlobal, engine.PrivilegeSet{Global: []string{"readWriteAnyDatabase"}}); !errors.Is(err, constant.ErrReadOnlyAccountPrivilege) {
		t.Fatalf("expected read-only rejection, got %v", err)
	}
	defs := policy.SystemAccountDefinitions()
	if len(defs) != 2 || defs[0].AccountType != constant.ACCOUNT_QUERY_TYPE {
		t.Fatalf("unexpected system definitions: %+v", defs)
	}
}

func TestBuildRoles(t *testing.T) {
	t.Parallel()
	roles := buildRoles("app", []string{"readAnyDatabase"}, []string{"read"})
	if len(roles) != 2 {
		t.Fatalf("unexpected roles: %+v", roles)
	}
	role, ok := roles[1].(mongoRole)
	if !ok || role.DB != "app" || role.Role != "read" {
		t.Fatalf("unexpected schema role: %+v", roles[1])
	}
}

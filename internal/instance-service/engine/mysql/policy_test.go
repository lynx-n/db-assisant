package mysql

import (
	"errors"
	"testing"

	"DBAssistant/internal/instance-service/engine"
	model "DBAssistant/internal/instance-service/models"
	"DBAssistant/pkg/constant"
)

type fakeSysConfigRepo struct{}

func (fakeSysConfigRepo) CreateSysConfig(*model.SysConfig) error { return nil }
func (fakeSysConfigRepo) UpdateSysConfig(*model.SysConfig) error { return nil }
func (fakeSysConfigRepo) DeleteSysConfigByID(string) error       { return nil }
func (fakeSysConfigRepo) GetSysConfigByConfigCode(string) (*model.SysConfig, error) {
	return nil, nil
}
func (fakeSysConfigRepo) ListSysConfigByModel(string) ([]model.SysConfig, error) {
	return nil, nil
}

func TestAccountPolicyReadOnly(t *testing.T) {
	t.Parallel()
	policy := &accountPolicy{sysConfig: fakeSysConfigRepo{}}
	global := engine.PrivilegeSet{Global: []string{"SELECT", "PROCESS", "INSERT"}}
	normalized := policy.NormalizePrivileges(constant.ACCOUNT_BUSINESS_R_TYPE, engine.PrivilegeScopeGlobal, global)
	if len(normalized.Global) != 2 {
		t.Fatalf("unexpected normalized global: %+v", normalized)
	}
	if err := policy.ValidatePrivileges(constant.ACCOUNT_BUSINESS_R_TYPE, engine.PrivilegeScopeGlobal, global); !errors.Is(err, constant.ErrReadOnlyAccountPrivilege) {
		t.Fatalf("expected read-only rejection, got %v", err)
	}
	schema := engine.PrivilegeSet{Schema: []string{"SELECT", "SHOW VIEW", "INSERT"}}
	normalizedSchema := policy.NormalizePrivileges(constant.ACCOUNT_BUSINESS_R_TYPE, engine.PrivilegeScopeSchema, schema)
	if len(normalizedSchema.Schema) != 2 {
		t.Fatalf("unexpected normalized schema: %+v", normalizedSchema)
	}
}

func TestAccountPolicySystemAccounts(t *testing.T) {
	t.Parallel()
	policy := &accountPolicy{sysConfig: fakeSysConfigRepo{}}
	definitions := policy.SystemAccountDefinitions()
	if len(definitions) != 2 || definitions[0].AccountType != constant.ACCOUNT_QUERY_TYPE {
		t.Fatalf("unexpected system account definitions: %+v", definitions)
	}
	set, err := policy.DefaultPrivileges(constant.ACCOUNT_QUERY_TYPE, engine.PrivilegeScopeGlobal)
	if err != nil {
		t.Fatalf("DefaultPrivileges: %v", err)
	}
	if len(set.Global) != 2 {
		t.Fatalf("unexpected db_query privileges: %+v", set)
	}
}

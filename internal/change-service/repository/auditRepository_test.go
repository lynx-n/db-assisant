package repository

import (
	"testing"

	"gorm.io/gorm"
	"gorm.io/gorm/schema"
)

func TestTableNameFollowsConfiguredPrefix(t *testing.T) {
	repo := &auditRepository{db: &gorm.DB{Config: &gorm.Config{
		NamingStrategy: schema.NamingStrategy{TablePrefix: "custom_", SingularTable: true},
	}}}
	if got := repo.tableName("audit_execution_task"); got != "custom_audit_execution_task" {
		t.Fatalf("tableName(audit_execution_task) = %q", got)
	}
	if got := repo.tableName("audit_task"); got != "custom_audit_task" {
		t.Fatalf("tableName(audit_task) = %q", got)
	}
}

package service

import (
	"testing"

	"DBAssistant/internal/instance-service/engine"
	"DBAssistant/pkg/constant"
)

func TestEngineRegistryHasMySQL(t *testing.T) {
	t.Parallel()
	registry := NewEngineRegistry()
	eng, err := registry.Get("MySQL")
	if err != nil {
		t.Fatalf("Get MySQL: %v", err)
	}
	if eng.Descriptor().Name != constant.DB_TYPE_MYSQL {
		t.Fatalf("unexpected engine name: %s", eng.Descriptor().Name)
	}
	caps := eng.Capabilities()
	for _, name := range []string{engine.CapabilityAccounts, engine.CapabilitySchemas, engine.CapabilitySystemAccounts, engine.CapabilityPasswordRotation, engine.CapabilityMeta, engine.CapabilityHealth} {
		if !caps.Supports(name) {
			t.Fatalf("mysql capability %s must be enabled: %+v", name, caps)
		}
	}
	if _, err := engine.Accounts(eng); err != nil {
		t.Fatalf("accounts capability: %v", err)
	}
	if _, err := engine.Schemas(eng); err != nil {
		t.Fatalf("schemas capability: %v", err)
	}
	if _, err := engine.SystemAccounts(eng); err != nil {
		t.Fatalf("system accounts capability: %v", err)
	}
	if _, err := engine.Passwords(eng); err != nil {
		t.Fatalf("passwords capability: %v", err)
	}
	mongo, err := registry.Get("MongoDB")
	if err != nil {
		t.Fatalf("Get MongoDB: %v", err)
	}
	if mongo.Descriptor().Name != constant.DB_TYPE_MONGODB || mongo.Descriptor().DefaultPort != 27017 {
		t.Fatalf("unexpected mongodb engine: %+v", mongo.Descriptor())
	}
	if _, err := engine.Meta(eng); err != nil {
		t.Fatalf("meta capability: %v", err)
	}
	if _, err := registry.Get("PostgreSQL"); err == nil {
		t.Fatal("unregistered engine should be rejected")
	}
}

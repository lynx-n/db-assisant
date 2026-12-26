package cloud

import (
	"testing"

	"DBAssistant/pkg/constant"
)

func TestRegistrySelectsProviderByDatabaseType(t *testing.T) {
	t.Parallel()
	registry := NewRegistry()
	mysqlProvider, ok := registry.Get(constant.CLOUD_PROVIDER_TENCENT, constant.DB_TYPE_MYSQL)
	if !ok {
		t.Fatal("tencent mysql provider not registered")
	}
	mongoProvider, ok := registry.Get(constant.CLOUD_PROVIDER_TENCENT, constant.DB_TYPE_MONGODB)
	if !ok {
		t.Fatal("tencent mongodb provider not registered")
	}
	if mysqlProvider == mongoProvider {
		t.Fatal("mysql and mongodb providers must be different")
	}
	if _, ok := registry.Get(constant.CLOUD_PROVIDER_TENCENT, "Redis"); ok {
		t.Fatal("unexpected provider for Redis")
	}
}

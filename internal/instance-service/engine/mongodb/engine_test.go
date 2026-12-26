package mongodb

import (
	"context"
	"errors"
	"strings"
	"testing"

	"go.mongodb.org/mongo-driver/mongo"

	"DBAssistant/internal/instance-service/engine"
	model "DBAssistant/internal/instance-service/models"
	"DBAssistant/pkg/constant"
)

func TestDescriptorAndCapabilities(t *testing.T) {
	t.Parallel()
	eng := NewEngine()
	desc := eng.Descriptor()
	if desc.Name != constant.DB_TYPE_MONGODB || desc.DefaultPort != 27017 {
		t.Fatalf("unexpected descriptor: %+v", desc)
	}
	caps := eng.Capabilities()
	for _, name := range []string{engine.CapabilityAccounts, engine.CapabilitySchemas, engine.CapabilitySystemAccounts, engine.CapabilityPasswordRotation, engine.CapabilityHealth} {
		if !caps.Supports(name) {
			t.Fatalf("mongodb capability %s must be enabled: %+v", name, caps)
		}
	}
	if caps.Supports(engine.CapabilityMeta) {
		t.Fatalf("mongodb meta capability is intentionally disabled: %+v", caps)
	}
}

func TestConnectBuildsAdminURI(t *testing.T) {
	t.Parallel()
	var captured string
	engine := &Engine{connectFactory: func(_ context.Context, uri string) (*mongo.Client, error) {
		captured = uri
		return nil, errors.New("stop")
	}}
	instance := &model.Instance{Host: "10.0.0.1", Port: 27017, AdminAccount: "mongouser", AdminPassword: "p@ss#word"}
	if _, err := engine.connect(context.Background(), instance); err == nil {
		t.Fatal("expected test error")
	}
	if !strings.Contains(captured, "authSource=admin") || !strings.Contains(captured, "mongouser") || !strings.Contains(captured, "10.0.0.1:27017") {
		t.Fatalf("unexpected URI: %s", captured)
	}
	if strings.Contains(captured, "p@ss#word") {
		t.Fatalf("password must be URL escaped: %s", captured)
	}
}

func TestMongoPasswordValidation(t *testing.T) {
	t.Parallel()
	if err := validateMongoPassword("Abc123!@#"); err != nil {
		t.Fatalf("valid password rejected: %v", err)
	}
	if err := validateMongoPassword("short"); err == nil {
		t.Fatal("short password should be rejected")
	}
	if err := validateMongoPassword("Abc123$%^"); err == nil {
		t.Fatal("unsupported special character should be rejected")
	}
}

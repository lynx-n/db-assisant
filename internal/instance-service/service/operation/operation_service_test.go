package operation

import (
	"testing"

	"DBAssistant/internal/instance-service/cloud"

	model "DBAssistant/internal/instance-service/models"
	"DBAssistant/internal/instance-service/provision"
)

func operationTestInstance() *model.Instance {
	return &model.Instance{
		InstanceID:      "inst-op",
		CloudInstanceID: "cdb-op",
		CloudProvider:   "tencentcloud",
		DBType:          "MySQL",
		Status:          model.InstanceStatusRunning,
		CPU:             2,
		Memory:          4,
		StorageGB:       100,
	}
}

func TestOperationValidateScale(t *testing.T) {
	t.Parallel()
	svc := &instanceOperationService{registry: cloud.NewRegistry()}
	instance := operationTestInstance()
	req := provision.OperationRequest{Type: provision.OperationScale, CPU: 4, MemoryMB: 8000, StorageGB: 200}
	if err := svc.validateOperation(instance, &req); err != nil {
		t.Fatalf("valid scale rejected: %v", err)
	}
	shrink := provision.OperationRequest{Type: provision.OperationScale, CPU: 4, MemoryMB: 8000, StorageGB: 50}
	if err := svc.validateOperation(instance, &shrink); err == nil {
		t.Fatal("disk shrink should be rejected")
	}
}

func TestOperationValidateState(t *testing.T) {
	t.Parallel()
	svc := &instanceOperationService{registry: cloud.NewRegistry()}
	instance := operationTestInstance()
	instance.Status = provision.RemoteStatusIsolated
	req := provision.OperationRequest{Type: provision.OperationRestart}
	if err := svc.validateOperation(instance, &req); err == nil {
		t.Fatal("restart on isolated instance should be rejected")
	}
	start := provision.OperationRequest{Type: provision.OperationStart}
	if err := svc.validateOperation(instance, &start); err != nil {
		t.Fatalf("start on isolated instance rejected: %v", err)
	}
}

func TestOperationValidateRootPassword(t *testing.T) {
	t.Parallel()
	svc := &instanceOperationService{registry: cloud.NewRegistry()}
	instance := operationTestInstance()
	weak := provision.OperationRequest{Type: provision.OperationResetRootPassword, Password: "123"}
	if err := svc.validateOperation(instance, &weak); err == nil {
		t.Fatal("weak root password should be rejected")
	}
	strong := provision.OperationRequest{Type: provision.OperationResetRootPassword, Password: "Root@12345678"}
	if err := svc.validateOperation(instance, &strong); err != nil {
		t.Fatalf("strong root password rejected: %v", err)
	}
}

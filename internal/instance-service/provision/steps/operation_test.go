package steps

import (
	"context"
	"testing"

	model "DBAssistant/internal/instance-service/models"
	"DBAssistant/internal/instance-service/provision"
)

type fakeOperator struct {
	executed bool
	waited   bool
	asyncID  string
}

func (f *fakeOperator) ExecuteOperation(context.Context, *provision.ResolvedConfig, string, provision.OperationRequest) (*provision.OperationResult, error) {
	f.executed = true
	return &provision.OperationResult{AsyncRequestID: f.asyncID, Message: "submitted"}, nil
}
func (f *fakeOperator) WaitOperation(context.Context, *provision.ResolvedConfig, string) error {
	f.waited = true
	return nil
}

type operationStore struct{ updated bool }

func (s *operationStore) Create(context.Context, *model.Instance) error { return nil }
func (s *operationStore) Update(context.Context, *model.Instance) error {
	s.updated = true
	return nil
}
func (s *operationStore) SaveNodes(context.Context, string, []model.InstanceNode) error { return nil }

type operationRecorder struct{}

func (operationRecorder) TaskRunning(string, string) error             { return nil }
func (operationRecorder) StepStarted(string, int) error                { return nil }
func (operationRecorder) StepSucceeded(string, int, string) error      { return nil }
func (operationRecorder) StepSkipped(string, int, string) error        { return nil }
func (operationRecorder) StepFailed(string, int, string, string) error { return nil }
func (operationRecorder) TaskSucceeded(string) error                   { return nil }
func (operationRecorder) TaskFailed(string, string, bool) error        { return nil }

func TestOperationWorkflowScale(t *testing.T) {
	t.Parallel()
	operator := &fakeOperator{asyncID: "async-1"}
	store := &operationStore{}
	instance := &model.Instance{InstanceID: "inst-1", CloudInstanceID: "cdb-1", CPU: 2, Memory: 4, StorageGB: 100}
	req := provision.OperationRequest{Type: provision.OperationScale, CPU: 4, MemoryMB: 8000, StorageGB: 200}
	synced := false
	state := &provision.RunState{
		TaskID:    "op-1",
		Kind:      provision.WorkflowKindOperation,
		Operation: &req,
		Instance:  instance,
		Config:    &provision.ResolvedConfig{},
		Artifacts: map[string]any{},
		Provider:  fakeProvider{},
		Store:     store,
		SyncInstance: func(context.Context, string) error {
			synced = true
			return nil
		},
	}
	workflow := OperationWorkflow(
		func(context.Context, *provision.RunState) error {
			operator.executed = true
			state.Artifacts[provision.ArtifactOperationResult] = &provision.OperationResult{AsyncRequestID: operator.asyncID}
			return nil
		},
		func(context.Context, *provision.RunState) error {
			operator.waited = true
			return nil
		},
	)
	if err := (&provision.Runner{Recorder: operationRecorder{}}).Run(context.Background(), workflow, state); err != nil {
		t.Fatalf("Run: %v", err)
	}
	if !operator.executed || !operator.waited || !store.updated || !synced {
		t.Fatalf("operation steps incomplete: operator=%+v store=%+v synced=%v", operator, store, synced)
	}
	if instance.CPU != 4 || instance.Memory != 8 || instance.StorageGB != 200 {
		t.Fatalf("instance not updated: %+v", instance)
	}
}

func TestOperationWorkflowBackupSkipsWaitAndSync(t *testing.T) {
	t.Parallel()
	operator := &fakeOperator{}
	req := provision.OperationRequest{Type: provision.OperationBackup}
	state := &provision.RunState{
		TaskID:    "op-2",
		Kind:      provision.WorkflowKindOperation,
		Operation: &req,
		Instance:  &model.Instance{InstanceID: "inst-1", CloudInstanceID: "cdb-1"},
		Config:    &provision.ResolvedConfig{},
		Artifacts: map[string]any{},
		Provider:  fakeProvider{},
		Store:     &operationStore{},
	}
	workflow := OperationWorkflow(
		func(context.Context, *provision.RunState) error {
			state.Artifacts[provision.ArtifactOperationResult] = &provision.OperationResult{AsyncRequestID: operator.asyncID}
			return nil
		},
		func(context.Context, *provision.RunState) error {
			operator.waited = true
			return nil
		},
	)
	if err := (&provision.Runner{Recorder: operationRecorder{}}).Run(context.Background(), workflow, state); err != nil {
		t.Fatalf("Run: %v", err)
	}
	if operator.waited {
		t.Fatal("backup with no async id must skip wait")
	}
}

package service

import (
	"context"
	"errors"
	"strings"
	"testing"

	"DBAssistant/internal/change-service/model"
	"DBAssistant/pkg/executor"
)

func newRecoveryTestService(store *fakeExecStore) *executionServiceImpl {
	return newExecutionServiceWithDeps(store,
		func(context.Context, string, string, string) (executor.Session, error) {
			return nil, errors.New("unused open session")
		},
		func(context.Context, string, string) error {
			return errors.New("unused kill session")
		},
	)
}

func TestRecoverStaleExecutionMarksRunningDetailsFailed(t *testing.T) {
	task, details := newExecutionFixture(model.AuditStatusApproved, 2)
	details[0].ExecutionStatus = model.ExecutionStatusCompleted
	details[1].ExecutionStatus = model.ExecutionStatusRunning
	store := newFakeExecStore(task, details)
	store.executions[99] = &model.AuditExecutionTask{
		ID: 99, AuditTaskId: task.ID, InstanceID: task.InstanceID, SchemaName: task.SchemaName,
		DBType: task.DBType, Status: model.ExecutionStatusRunning, SessionId: "123", TotalStatements: 2,
	}
	svc := newRecoveryTestService(store)
	svc.sessionExists = func(context.Context, string, string) (bool, error) { return false, nil }

	if err := svc.RecoverStaleExecutions(context.Background()); err != nil {
		t.Fatal(err)
	}
	got := store.getExecution(99)
	if got == nil || got.Status != model.ExecutionStatusFailed {
		t.Fatalf("recovered execution = %+v, want FAILED", got)
	}
	if got.SuccessStatements != 1 || got.FailedStatements != 1 || got.ExecutedStatements != 2 {
		t.Fatalf("recovered execution stats = %+v", got)
	}
	if details[1].ExecutionStatus != model.ExecutionStatusFailed || !strings.Contains(details[1].ExecutionResult, "服务重启") {
		t.Fatalf("running detail was not recovered: %+v", details[1])
	}
	if details[0].ExecutionStatus != model.ExecutionStatusCompleted {
		t.Fatalf("completed detail changed: %+v", details[0])
	}
}

func TestRecoverStaleExecutionKeepsLiveSession(t *testing.T) {
	task, details := newExecutionFixture(model.AuditStatusApproved, 1)
	details[0].ExecutionStatus = model.ExecutionStatusRunning
	store := newFakeExecStore(task, details)
	store.executions[99] = &model.AuditExecutionTask{
		ID: 99, AuditTaskId: task.ID, InstanceID: task.InstanceID, SchemaName: task.SchemaName,
		DBType: task.DBType, Status: model.ExecutionStatusRunning, SessionId: "123", TotalStatements: 1,
	}
	svc := newRecoveryTestService(store)
	svc.sessionExists = func(context.Context, string, string) (bool, error) { return true, nil }

	if err := svc.RecoverStaleExecutions(context.Background()); err != nil {
		t.Fatal(err)
	}
	got := store.getExecution(99)
	if got == nil || got.Status != model.ExecutionStatusRunning {
		t.Fatalf("live execution should stay RUNNING: %+v", got)
	}
	if details[0].ExecutionStatus != model.ExecutionStatusRunning {
		t.Fatalf("running detail should be unchanged: %+v", details[0])
	}
}

func TestRecoverStaleExecutionWithAllDetailsCompletedBecomesCompleted(t *testing.T) {
	task, details := newExecutionFixture(model.AuditStatusApproved, 2)
	for _, detail := range details {
		detail.ExecutionStatus = model.ExecutionStatusCompleted
	}
	store := newFakeExecStore(task, details)
	store.executions[99] = &model.AuditExecutionTask{
		ID: 99, AuditTaskId: task.ID, InstanceID: task.InstanceID, SchemaName: task.SchemaName,
		DBType: task.DBType, Status: model.ExecutionStatusRunning, SessionId: "123", TotalStatements: 2,
	}
	svc := newRecoveryTestService(store)
	svc.sessionExists = func(context.Context, string, string) (bool, error) { return false, nil }

	if err := svc.RecoverStaleExecutions(context.Background()); err != nil {
		t.Fatal(err)
	}
	got := store.getExecution(99)
	if got == nil || got.Status != model.ExecutionStatusCompleted {
		t.Fatalf("all-completed execution = %+v, want COMPLETED", got)
	}
	if got.SuccessStatements != 2 || got.ExecutedStatements != 2 {
		t.Fatalf("all-completed stats = %+v", got)
	}
}

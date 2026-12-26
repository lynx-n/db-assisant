package audit

import (
	"context"
	"testing"

	model "DBAssistant/internal/instance-service/models"
	"DBAssistant/internal/instance-service/repository"
)

type fakeAuditRepository struct {
	filter repository.AuditLogFilter
	calls  int
}

func (f *fakeAuditRepository) Create(*model.AuditLog) error { return nil }
func (f *fakeAuditRepository) List(filter repository.AuditLogFilter) ([]model.AuditLog, int, error) {
	f.filter = filter
	f.calls++
	return []model.AuditLog{}, 0, nil
}

func TestAuditLogServiceTenantScopeIsEnforced(t *testing.T) {
	t.Parallel()
	repo := &fakeAuditRepository{}
	svc := &auditLogService{repository: repo}
	_, _, err := svc.ListLogs(context.Background(), AuditLogQuery{Plane: "admin"}, AuditScope{
		ProjectIDs: []int64{2},
	})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if repo.filter.Plane != model.AuditPlaneTenant {
		t.Fatalf("tenant query must force tenant plane, got %q", repo.filter.Plane)
	}
	if len(repo.filter.ProjectIDs) != 1 || repo.filter.ProjectIDs[0] != 2 {
		t.Fatalf("unexpected project scope: %+v", repo.filter.ProjectIDs)
	}
}

func TestAuditLogServiceTenantWithoutProjectsIsEmpty(t *testing.T) {
	t.Parallel()
	repo := &fakeAuditRepository{}
	svc := &auditLogService{repository: repo}
	logs, total, err := svc.ListLogs(context.Background(), AuditLogQuery{}, AuditScope{})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(logs) != 0 || total != 0 || repo.calls != 0 {
		t.Fatalf("tenant without projects must not query: logs=%+v total=%d calls=%d", logs, total, repo.calls)
	}
}

func TestAuditLogServiceAdminSeesRequestedPlane(t *testing.T) {
	t.Parallel()
	repo := &fakeAuditRepository{}
	svc := &auditLogService{repository: repo}
	_, _, err := svc.ListLogs(context.Background(), AuditLogQuery{Plane: "admin"}, AuditScope{IsPlatformAdmin: true})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if repo.filter.Plane != "admin" {
		t.Fatalf("admin plane filter was not preserved: %q", repo.filter.Plane)
	}
}

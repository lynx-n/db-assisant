package scheduledjob

import (
	"testing"
	"time"
)

func TestNextScheduledRun(t *testing.T) {
	t.Parallel()
	after := time.Date(2026, 12, 13, 10, 3, 0, 0, time.UTC)
	next, err := nextScheduledRun("*/10 * * * *", "Asia/Shanghai", after)
	if err != nil {
		t.Fatalf("nextScheduledRun: %v", err)
	}
	if next.Minute()%10 != 0 {
		t.Fatalf("expected 10-minute boundary, got %s", next)
	}
	if !next.After(after) {
		t.Fatalf("next run must be in the future: %s", next)
	}
}

func TestNextScheduledRunRejectsInvalidCron(t *testing.T) {
	t.Parallel()
	if _, err := nextScheduledRun("not-a-cron", "Asia/Shanghai", time.Now()); err == nil {
		t.Fatal("expected invalid cron error")
	}
}

func TestJobRegistryHandlers(t *testing.T) {
	t.Parallel()
	registry := NewJobRegistry(nil)
	handlers := registry.RegisteredHandlers()
	if len(handlers) == 0 || handlers[0] != "system.account.rotation" {
		t.Fatalf("unexpected handlers: %+v", handlers)
	}
	if _, ok := registry.Get("system.account.rotation"); !ok {
		t.Fatal("system rotation handler should be registered")
	}
}

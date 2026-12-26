package audit

import (
	"context"
	"errors"
	"testing"
)

type testStore struct {
	rules []*Rule
	err   error
}

func (s *testStore) ListEnabledRules(_ context.Context, _ string) ([]*Rule, error) {
	if s.err != nil {
		return nil, s.err
	}
	return s.rules, nil
}

type testDialect struct {
	BaseDialect
	dbType     string
	statements []Statement
	parseErr   error
}

func (d *testDialect) DBType() string {
	return d.dbType
}

func (d *testDialect) Parse(_ context.Context, _ string) ([]Statement, error) {
	if d.parseErr != nil {
		return nil, d.parseErr
	}
	return d.statements, nil
}

func (d *testDialect) NewSession(_ context.Context, _ Request) (Session, error) {
	return struct{}{}, nil
}

func testEngine(t *testing.T, rules []*Rule, handlers map[string]Handler) (*Engine, *testDialect) {
	t.Helper()
	engine := NewEngine(&testStore{rules: rules})
	dialect := &testDialect{
		dbType:     "mysql",
		statements: []Statement{{Text: "select 1", Type: SQLTypeDQL}},
	}
	if err := engine.RegisterDialect(dialect); err != nil {
		t.Fatalf("RegisterDialect() error = %v", err)
	}
	if err := engine.RegisterHandlers("mysql", handlers); err != nil {
		t.Fatalf("RegisterHandlers() error = %v", err)
	}
	return engine, dialect
}

func TestEngineAuditUsesRulesFromStore(t *testing.T) {
	rules := []*Rule{{
		ID:         "r1",
		HandlerKey: "lookup_by_key",
		Name:       "测试规则",
		Message:    "命中 %v 条",
		Level:      RuleLevelWarn,
		Enabled:    true,
	}}
	engine, _ := testEngine(t, rules, map[string]Handler{
		"lookup_by_key": HandlerFunc(func(ctx *AuditContext) error {
			ctx.AddResult(2)
			return nil
		}),
	})

	report, err := engine.Audit(context.Background(), Request{DBType: "MySQL", SQL: "select 1"})
	if err != nil {
		t.Fatalf("Audit() error = %v", err)
	}
	if len(report.Results) != 1 {
		t.Fatalf("len(Results) = %d, want 1", len(report.Results))
	}
	result := report.Results[0]
	if result.RuleID != "r1" || result.Message != "命中 2 条" || result.RiskLevel != "MEDIUM" {
		t.Fatalf("unexpected result: %+v", result)
	}
	if result.Statement != "select 1" || result.StatementIndex != 0 {
		t.Fatalf("unexpected statement snapshot: %+v", result)
	}
}

func TestEngineAuditSkipsRulesNotAllowedOffline(t *testing.T) {
	rules := []*Rule{
		{ID: "online", HandlerKey: "online-key", Name: "online", Enabled: true},
		{ID: "offline", HandlerKey: "offline-key", Name: "offline", Enabled: true, AllowOffline: true},
	}
	called := map[string]int{}
	handlers := map[string]Handler{}
	for _, id := range []string{"online-key", "offline-key"} {
		id := id
		handlers[id] = HandlerFunc(func(ctx *AuditContext) error {
			called[id]++
			return nil
		})
	}
	engine, _ := testEngine(t, rules, handlers)

	if _, err := engine.Audit(context.Background(), Request{
		DBType: "MySQL", SQL: "select 1", Mode: ModeOffline,
	}); err != nil {
		t.Fatalf("Audit() error = %v", err)
	}
	if called["online-key"] != 0 || called["offline-key"] != 1 {
		t.Fatalf("handler calls = %v, want offline only", called)
	}
}

func TestEngineAuditRecordsHandlerErrorAndContinues(t *testing.T) {
	rules := []*Rule{
		{ID: "broken", HandlerKey: "broken-key", Name: "broken", Enabled: true},
		{ID: "ok", HandlerKey: "ok-key", Name: "ok", Enabled: true},
	}
	engine, _ := testEngine(t, rules, map[string]Handler{
		"broken-key": HandlerFunc(func(*AuditContext) error { return errors.New("boom") }),
		"ok-key": HandlerFunc(func(ctx *AuditContext) error {
			ctx.AddResult()
			return nil
		}),
	})

	report, err := engine.Audit(context.Background(), Request{DBType: "mysql", SQL: "select 1"})
	if err != nil {
		t.Fatalf("Audit() error = %v", err)
	}
	if len(report.Errors) != 1 || report.Errors[0].RuleID != "broken" {
		t.Fatalf("unexpected errors: %+v", report.Errors)
	}
	if len(report.Results) != 2 || report.Results[0].RuleID != "broken" || report.Results[1].RuleID != "ok" {
		t.Fatalf("unexpected results: %+v", report.Results)
	}
}

func TestEngineAuditTracksMissingHandlers(t *testing.T) {
	rules := []*Rule{
		{ID: "implemented", HandlerKey: "implemented-key", Name: "implemented", Enabled: true},
		{ID: "not_implemented", HandlerKey: "missing-key", Name: "not_implemented", Enabled: true},
	}
	engine, _ := testEngine(t, rules, map[string]Handler{
		"implemented-key": HandlerFunc(func(*AuditContext) error { return nil }),
	})

	report, err := engine.Audit(context.Background(), Request{DBType: "mysql", SQL: "select 1"})
	if err != nil {
		t.Fatalf("Audit() error = %v", err)
	}
	if len(report.MissingHandlers) != 1 || report.MissingHandlers[0] != "not_implemented" {
		t.Fatalf("unexpected missing handlers: %+v", report.MissingHandlers)
	}
}

func TestEngineAuditFailsClosedWithoutRules(t *testing.T) {
	engine, _ := testEngine(t, nil, map[string]Handler{
		"r1-key": HandlerFunc(func(*AuditContext) error { return nil }),
	})
	if _, err := engine.Audit(context.Background(), Request{DBType: "mysql", SQL: "select 1"}); !errors.Is(err, ErrNoRules) {
		t.Fatalf("Audit() error = %v, want ErrNoRules", err)
	}
}

func TestEngineAuditRejectsUnknownDBType(t *testing.T) {
	engine, _ := testEngine(t, []*Rule{{ID: "r1", HandlerKey: "r1-key", Enabled: true}}, map[string]Handler{
		"r1-key": HandlerFunc(func(*AuditContext) error { return nil }),
	})
	_, err := engine.Audit(context.Background(), Request{DBType: "postgresql", SQL: "select 1"})
	if !errors.Is(err, ErrUnsupportedDBType) {
		t.Fatalf("Audit() error = %v, want ErrUnsupportedDBType", err)
	}
}

type orderedDialect struct {
	testDialect
	order *[]string
}

func (d *orderedDialect) BeforeAudit(context.Context, Session, []Statement) error {
	*d.order = append(*d.order, "before_audit")
	return nil
}

func (d *orderedDialect) BeforeStatement(context.Context, Session, *Statement, int) error {
	*d.order = append(*d.order, "before_statement")
	return nil
}

func (d *orderedDialect) AfterStatement(context.Context, Session, *Statement, int, *Report) error {
	*d.order = append(*d.order, "after_statement")
	return nil
}

func (d *orderedDialect) AfterAudit(context.Context, Session, []Statement, *Report) error {
	*d.order = append(*d.order, "after_audit")
	return nil
}

func TestTemplateLifecycleOrder(t *testing.T) {
	order := make([]string, 0, 5)
	rules := []*Rule{{ID: "r1", HandlerKey: "r1-key", Name: "rule", Enabled: true}}
	engine := NewEngine(&testStore{rules: rules})
	dialect := &orderedDialect{
		testDialect: testDialect{dbType: "mysql", statements: []Statement{{Text: "select 1"}}},
		order:       &order,
	}
	if err := engine.RegisterDialect(dialect); err != nil {
		t.Fatal(err)
	}
	if err := engine.RegisterHandler("mysql", "r1-key", HandlerFunc(func(*AuditContext) error {
		order = append(order, "handler")
		return nil
	})); err != nil {
		t.Fatal(err)
	}

	if _, err := engine.Audit(context.Background(), Request{DBType: "mysql", SQL: "select 1"}); err != nil {
		t.Fatalf("Audit() error = %v", err)
	}
	want := []string{"before_audit", "before_statement", "handler", "after_statement", "after_audit"}
	if len(order) != len(want) {
		t.Fatalf("hook order = %v, want %v", order, want)
	}
	for i := range want {
		if order[i] != want[i] {
			t.Fatalf("hook order = %v, want %v", order, want)
		}
	}
}

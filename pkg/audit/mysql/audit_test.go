package mysql_test

import (
	"context"
	"database/sql/driver"
	"testing"

	"DBAssistant/pkg/audit"
	auditmysql "DBAssistant/pkg/audit/mysql"

	"github.com/emirpasic/gods/maps/linkedhashmap"
	"github.com/pingcap/parser/ast"
)

type ruleStore struct {
	rules []*audit.Rule
}

func (s ruleStore) ListEnabledRules(_ context.Context, _ string) ([]*audit.Rule, error) {
	return s.rules, nil
}

func newTestEngine(t *testing.T, rules ...*audit.Rule) *audit.Engine {
	t.Helper()
	engine := audit.NewEngine(ruleStore{rules: rules})
	if err := engine.RegisterDialect(auditmysql.NewDialect()); err != nil {
		t.Fatalf("RegisterDialect() error = %v", err)
	}
	if err := engine.RegisterHandlers(auditmysql.DBType, auditmysql.Handlers()); err != nil {
		t.Fatalf("RegisterHandlers() error = %v", err)
	}
	return engine
}

func TestOfflineAuditCreateTable(t *testing.T) {
	engine := newTestEngine(t,
		&audit.Rule{
			ID: "ddl_check_table_without_if_not_exists", HandlerKey: "checkIfNotExist", Name: "新建表建议加入 IF NOT EXISTS",
			Message: "新建表建议加入 IF NOT EXISTS", Level: audit.RuleLevelError, Enabled: true, AllowOffline: true,
		},
		&audit.Rule{
			ID: "ddl_check_table_without_comment", HandlerKey: "checkTableWithoutComment", Name: "表建议添加注释",
			Message: "表建议添加注释", Level: audit.RuleLevelNotice, Enabled: true, AllowOffline: true,
		},
		&audit.Rule{
			ID: "ddl_check_column_without_comment", HandlerKey: "checkColumnWithoutComment", Name: "列建议添加注释",
			Message: "列建议添加注释", Level: audit.RuleLevelNotice, Enabled: true, AllowOffline: true,
		},
	)

	report, err := engine.Audit(context.Background(), audit.Request{
		DBType: "MySQL",
		SQL:    "CREATE TABLE t (id INT)",
		Mode:   audit.ModeOffline,
	})
	if err != nil {
		t.Fatalf("Audit() error = %v", err)
	}

	got := map[string]int{}
	for _, result := range report.Results {
		got[result.RuleID]++
	}
	for _, id := range []string{
		"ddl_check_table_without_if_not_exists",
		"ddl_check_table_without_comment",
		"ddl_check_column_without_comment",
	} {
		if got[id] != 1 {
			t.Fatalf("result %s count = %d, want 1 (results: %+v)", id, got[id], report.Results)
		}
	}
}

func TestOfflineAuditDropTable(t *testing.T) {
	engine := newTestEngine(t, &audit.Rule{
		ID: "ddl_disable_drop_statement", HandlerKey: "disableDropStmt", Name: "禁止除索引外的DROP操作",
		Message: "禁止除索引外的DROP操作", Level: audit.RuleLevelError, Enabled: true, AllowOffline: true,
	})

	report, err := engine.Audit(context.Background(), audit.Request{
		DBType: "MySQL", SQL: "DROP TABLE t", Mode: audit.ModeOffline,
	})
	if err != nil {
		t.Fatalf("Audit() error = %v", err)
	}
	if len(report.Results) != 1 || report.Results[0].RuleID != "ddl_disable_drop_statement" {
		t.Fatalf("unexpected results: %+v", report.Results)
	}
}

type fakeExecutor struct {
	affected int
}

func (e *fakeExecutor) Close() {}

func (e *fakeExecutor) Ping() error { return nil }

func (e *fakeExecutor) Exec(string) (driver.Result, error) { return nil, nil }

func (e *fakeExecutor) Query(string) ([]linkedhashmap.Map, error) {
	row := linkedhashmap.New()
	row.Put("count(1)", e.affected)
	return []linkedhashmap.Map{*row}, nil
}

func (e *fakeExecutor) GetConnectionID() string { return "1" }

func TestAuditAffectedRows(t *testing.T) {
	engine := newTestEngine(t, &audit.Rule{
		ID:         "dml_check_affected_rows",
		HandlerKey: "checkAffectedRows",
		Name:       "UPDATE/DELETE 影响行数超阈值",
		Message:    "影响行数为 %v，超过设定阈值 %v",
		Level:      audit.RuleLevelWarn,
		Params:     audit.Params{{Key: "first_key", Value: "100", Type: audit.ParamTypeInt}},
		Enabled:    true,
	})

	session := &auditmysql.Session{
		Schema:   "test",
		Executor: &fakeExecutor{affected: 150},
	}
	report, err := engine.Audit(context.Background(), audit.Request{
		DBType:  "MySQL",
		SQL:     "UPDATE t SET a = 1",
		Session: session,
	})
	if err != nil {
		t.Fatalf("Audit() error = %v", err)
	}
	if len(report.Results) != 1 {
		t.Fatalf("len(Results) = %d, want 1 (errors: %+v)", len(report.Results), report.Errors)
	}
	if got := report.Results[0].Message; got != "影响行数为 150，超过设定阈值 100" {
		t.Fatalf("message = %q", got)
	}
}

func TestHandlerCoverage(t *testing.T) {
	if got := len(auditmysql.Handlers()); got != 262 {
		t.Fatalf("len(Handlers()) = %d, want 262", got)
	}
}

func TestClassicRule(t *testing.T) {
	engine := newTestEngine(t, &audit.Rule{
		ID:           "dml_disable_select_all_column",
		HandlerKey:   "checkSelectAll",
		Name:         "禁止使用SELECT *",
		Message:      "禁止使用SELECT *",
		Level:        audit.RuleLevelError,
		Enabled:      true,
		AllowOffline: true,
	})

	report, err := engine.Audit(context.Background(), audit.Request{
		DBType: "MySQL",
		SQL:    "SELECT * FROM t",
		Mode:   audit.ModeOffline,
	})
	if err != nil {
		t.Fatalf("Audit() error = %v", err)
	}
	if len(report.Results) != 1 || report.Results[0].RuleID != "dml_disable_select_all_column" {
		t.Fatalf("unexpected results: %+v (errors: %+v)", report.Results, report.Errors)
	}
}

func TestSupplementalRule(t *testing.T) {
	engine := newTestEngine(t, &audit.Rule{
		ID:           "dml_bind_variable_count_limit",
		HandlerKey:   "checkDMLBindVariableCountLimit",
		Name:         "绑定变量个数不建议超过阈值",
		Message:      "绑定变量个数不建议超过阈值",
		Level:        audit.RuleLevelWarn,
		Params:       audit.Params{{Key: "first_key", Value: "1", Type: audit.ParamTypeInt}},
		Enabled:      true,
		AllowOffline: true,
	})

	report, err := engine.Audit(context.Background(), audit.Request{
		DBType: "MySQL",
		SQL:    "SELECT a FROM t WHERE id IN (?, ?)",
		Mode:   audit.ModeOffline,
	})
	if err != nil {
		t.Fatalf("Audit() error = %v", err)
	}
	if len(report.Results) != 1 || report.Results[0].RuleID != "dml_bind_variable_count_limit" {
		t.Fatalf("unexpected results: %+v (errors: %+v)", report.Results, report.Errors)
	}
}

func TestStandardTemplateFlow(t *testing.T) {
	rules := []*audit.Rule{
		{ID: "ddl_check_table_without_if_not_exists", HandlerKey: "checkIfNotExist", Name: "新建表建议加入 IF NOT EXISTS", Message: "新建表建议加入 IF NOT EXISTS", Level: audit.RuleLevelError, Enabled: true, AllowOffline: true},
		{ID: "ddl_check_table_without_comment", HandlerKey: "checkTableWithoutComment", Name: "表建议添加注释", Message: "表建议添加注释", Level: audit.RuleLevelNotice, Enabled: true, AllowOffline: true},
		{ID: "ddl_check_column_without_comment", HandlerKey: "checkColumnWithoutComment", Name: "列建议添加注释", Message: "列建议添加注释", Level: audit.RuleLevelNotice, Enabled: true, AllowOffline: true},
	}
	handlers := auditmysql.Handlers()
	registry := audit.NewHandlerRegistry()
	for _, rule := range rules {
		handler, ok := handlers[rule.HandlerKey]
		if !ok {
			t.Fatalf("missing handler for %s", rule.HandlerKey)
		}
		if err := registry.Register(auditmysql.DBType, rule.HandlerKey, handler); err != nil {
			t.Fatal(err)
		}
	}

	template := audit.NewTemplate(auditmysql.NewDialect(), ruleStore{rules: rules}, registry)
	report, err := template.Audit(context.Background(), audit.Request{
		DBType: "MySQL",
		SQL:    "CREATE TABLE t (id INT)",
		Mode:   audit.ModeOffline,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(report.Results) != 3 {
		t.Fatalf("results = %d, want 3: %+v", len(report.Results), report.Results)
	}
}

func TestSupplementalJoinRuleSkipsSelectWithoutJoin(t *testing.T) {
	engine := newTestEngine(t, &audit.Rule{
		ID:           "dml_join_must_have_condition",
		HandlerKey:   "checkDMLJoinMustHaveCondition",
		Name:         "建议表连接时有连接条件",
		Message:      "建议表连接时有连接条件",
		Level:        audit.RuleLevelError,
		Enabled:      true,
		AllowOffline: true,
	})

	report, err := engine.Audit(context.Background(), audit.Request{
		DBType: "MySQL",
		SQL:    "SELECT 1",
		Mode:   audit.ModeOffline,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(report.Results) != 0 {
		t.Fatalf("SELECT 1 should not trigger join condition rule: %+v", report.Results)
	}
}

func TestDialectParseRejectsUnparsedStatement(t *testing.T) {
	if _, err := auditmysql.NewDialect().Parse(context.Background(), "SELEC invalid syntax"); err == nil {
		t.Fatal("invalid SQL should return a parse error")
	}
}

func TestDialectParseAcceptsStoredRoutinesForRuleEngine(t *testing.T) {
	tests := []struct {
		name string
		sql  string
	}{
		{
			name: "create procedure",
			sql:  "CREATE PROCEDURE p_probe()\nBEGIN\n  SELECT 1;\nEND;",
		},
		{
			name: "create function",
			sql:  "CREATE FUNCTION f_probe() RETURNS INT DETERMINISTIC RETURN 1;",
		},
		{
			name: "create trigger",
			sql:  "CREATE TRIGGER trg_probe BEFORE INSERT ON t_probe FOR EACH ROW BEGIN SET NEW.a = 1; END;",
		},
		{
			name: "alter procedure",
			sql:  "ALTER PROCEDURE p_probe COMMENT 'probe';",
		},
		{
			name: "delimiter procedure",
			sql:  "DELIMITER $$\nCREATE PROCEDURE p_probe()\nBEGIN\n  SELECT 1;\nEND$$\nDELIMITER ;",
		},
		{
			name: "drop procedure",
			sql:  "DROP PROCEDURE IF EXISTS p_probe;",
		},
		{
			name: "drop function",
			sql:  "DROP FUNCTION IF EXISTS f_probe;",
		},
		{
			name: "drop trigger",
			sql:  "DROP TRIGGER IF EXISTS trg_probe;",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			statements, err := auditmysql.NewDialect().Parse(context.Background(), tt.sql)
			if err != nil {
				t.Fatalf("Parse() error = %v", err)
			}
			if len(statements) == 0 {
				t.Fatal("Parse() returned no statements")
			}
			if statements[0].Type != audit.SQLType("DDL") {
				t.Fatalf("statement type = %q, want DDL", statements[0].Type)
			}
			if _, ok := statements[0].Node.(*ast.UnparsedStmt); !ok {
				t.Fatalf("node type = %T, want *ast.UnparsedStmt", statements[0].Node)
			}
		})
	}
}

func TestAuditRejectsStoredProcedure(t *testing.T) {
	engine := newTestEngine(t,
		&audit.Rule{
			ID: "ddl_check_create_procedure", HandlerKey: "checkCreateProcedure",
			Name: "禁止使用存储过程", Message: "禁止使用存储过程",
			Level: audit.RuleLevelError, Enabled: true, AllowOffline: true,
		},
		&audit.Rule{
			ID: "usage_prohibit_stored_procedure", HandlerKey: "checkUsageProhibitStoredProcedure",
			Name: "禁止使用存储过程", Message: "禁止使用存储过程",
			Level: audit.RuleLevelError, Enabled: true, AllowOffline: true,
		},
	)
	report, err := engine.Audit(context.Background(), audit.Request{
		DBType: "MySQL",
		SQL:    "CREATE PROCEDURE p_probe()\nBEGIN\n  SELECT 1;\nEND;",
		Mode:   audit.ModeOffline,
	})
	if err != nil {
		t.Fatalf("Audit() error = %v", err)
	}
	found := false
	for _, result := range report.Results {
		if result.RuleID == "ddl_check_create_procedure" || result.RuleID == "usage_prohibit_stored_procedure" {
			found = true
		}
	}
	if !found {
		t.Fatalf("stored procedure should be rejected by rules, results: %+v", report.Results)
	}
}

func TestDialectParseStillRejectsUnsupportedCall(t *testing.T) {
	if _, err := auditmysql.NewDialect().Parse(context.Background(), "CALL p_probe();"); err == nil {
		t.Fatal("CALL is not supported by the rule engine yet and should still be rejected at parse")
	}
}

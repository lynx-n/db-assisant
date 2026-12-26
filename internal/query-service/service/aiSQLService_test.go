package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"DBAssistant/internal/query-service/models"
)

type fakeSchemaLoader struct {
	tables []schemaTable
	err    error
}

func (f fakeSchemaLoader) Load(_ context.Context, _, _ string) ([]schemaTable, error) {
	return f.tables, f.err
}

type fakeChatClient struct {
	content      string
	err          error
	systemPrompt string
	userPrompt   string
}

func (f *fakeChatClient) Complete(_ context.Context, systemPrompt, userPrompt string) (string, error) {
	f.systemPrompt = systemPrompt
	f.userPrompt = userPrompt
	return f.content, f.err
}

func (f *fakeChatClient) Model() string { return "fake-model" }

func TestValidateGeneratedSQL(t *testing.T) {
	tests := []struct {
		name    string
		sql     string
		wantErr bool
	}{
		{name: "simple select", sql: "SELECT id, amount FROM orders LIMIT 10;"},
		{name: "union select", sql: "SELECT id FROM orders UNION SELECT id FROM archive_orders LIMIT 20"},
		{name: "cte select", sql: "WITH recent AS (SELECT id FROM orders LIMIT 10) SELECT id FROM recent"},
		{name: "update rejected", sql: "UPDATE orders SET status = 'done' WHERE id = 1", wantErr: true},
		{name: "show rejected", sql: "SHOW TABLES", wantErr: true},
		{name: "multiple statements rejected", sql: "SELECT 1; SELECT 2", wantErr: true},
		{name: "select into outfile rejected", sql: "SELECT id FROM orders INTO OUTFILE '/tmp/orders.txt'", wantErr: true},
		{name: "for update rejected", sql: "SELECT id FROM orders FOR UPDATE", wantErr: true},
		{name: "share lock rejected", sql: "SELECT id FROM orders LOCK IN SHARE MODE", wantErr: true},
		{name: "sleep rejected", sql: "SELECT SLEEP(10)", wantErr: true},
		{name: "benchmark rejected", sql: "SELECT BENCHMARK(1000000, MD5('x'))", wantErr: true},
		{name: "load_file rejected", sql: "SELECT LOAD_FILE('/etc/passwd')", wantErr: true},
		{name: "parse error rejected", sql: "SELECT FROM WHERE", wantErr: true},
		{name: "empty rejected", sql: "   ", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateGeneratedSQL(tt.sql)
			if tt.wantErr && err == nil {
				t.Fatalf("validateGeneratedSQL(%q) expected error, got nil", tt.sql)
			}
			if !tt.wantErr && err != nil {
				t.Fatalf("validateGeneratedSQL(%q) unexpected error: %v", tt.sql, err)
			}
		})
	}
}

func TestParseAIResponse(t *testing.T) {
	tests := []struct {
		name            string
		content         string
		wantSQL         string
		wantExplanation string
		wantTables      []string
		wantErr         bool
	}{
		{
			name:            "json object",
			content:         `{"sql":"SELECT id FROM orders LIMIT 10","explanation":"按订单 ID 查询","tables":["orders"]}`,
			wantSQL:         "SELECT id FROM orders LIMIT 10",
			wantExplanation: "按订单 ID 查询",
			wantTables:      []string{"orders"},
		},
		{
			name:            "fenced json",
			content:         "```json\n{\"sql\":\"SELECT 1\",\"explanation\":\"test\",\"tables\":[\"orders\"]}\n```",
			wantSQL:         "SELECT 1",
			wantExplanation: "test",
			wantTables:      []string{"orders"},
		},
		{
			name:    "fenced sql fallback",
			content: "```sql\nSELECT id FROM orders LIMIT 10;\n```",
			wantSQL: "SELECT id FROM orders LIMIT 10;",
		},
		{
			name:    "plain sql fallback",
			content: "SELECT id FROM orders;",
			wantSQL: "SELECT id FROM orders;",
		},
		{
			name:       "query alias and dedupe tables",
			content:    `{"query":"SELECT 1","tables":["orders","` + "`orders`" + `",""]}`,
			wantSQL:    "SELECT 1",
			wantTables: []string{"orders"},
		},
		{
			name:    "unparseable response",
			content: "抱歉，我无法完成这个请求。",
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := parseAIResponse(tt.content)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("parseAIResponse() expected error")
				}
				return
			}
			if err != nil {
				t.Fatalf("parseAIResponse() unexpected error: %v", err)
			}
			if result.SQL != tt.wantSQL {
				t.Fatalf("SQL = %q, want %q", result.SQL, tt.wantSQL)
			}
			if result.Explanation != tt.wantExplanation {
				t.Fatalf("Explanation = %q, want %q", result.Explanation, tt.wantExplanation)
			}
			if len(result.Tables) != len(tt.wantTables) {
				t.Fatalf("Tables = %v, want %v", result.Tables, tt.wantTables)
			}
			for i := range tt.wantTables {
				if result.Tables[i] != tt.wantTables[i] {
					t.Fatalf("Tables[%d] = %q, want %q", i, result.Tables[i], tt.wantTables[i])
				}
			}
		})
	}
}

func TestBuildSchemaPrompt(t *testing.T) {
	tables := []schemaTable{
		{
			Name:    "orders",
			Comment: "订单表",
			Columns: []schemaColumn{
				{Name: "id", Type: "bigint unsigned", Nullable: "NO", Key: "PRI"},
				{Name: "amount", Type: "decimal(18,2)", Nullable: "YES", Comment: "订单金额"},
				{Name: "status", Type: "varchar(16)", Nullable: "NO", Comment: "订单状态"},
			},
		},
		{
			Name:    "users",
			Comment: "用户表",
			Columns: []schemaColumn{
				{Name: "id", Type: "bigint unsigned", Nullable: "NO", Key: "PRI"},
				{Name: "name", Type: "varchar(64)", Nullable: "YES", Comment: "用户名"},
			},
		},
	}
	prompt, warning := buildSchemaPrompt("shop", "查询最近 7 天订单金额", "orders", tables)
	if warning != "" {
		t.Fatalf("unexpected warning: %q", warning)
	}
	for _, want := range []string{"数据库：shop", "orders（订单表）", "amount decimal(18,2) 订单金额", "status varchar(16) NOT NULL 订单状态", "用户当前选中的表：orders"} {
		if !strings.Contains(prompt, want) {
			t.Fatalf("prompt missing %q:\n%s", want, prompt)
		}
	}
	if strings.Index(prompt, "- orders") > strings.Index(prompt, "- users") {
		t.Fatalf("selected table should be ranked before other tables:\n%s", prompt)
	}

	prompt, warning = buildSchemaPrompt("shop", "查询 users 的姓名", "", tables)
	if warning != "" {
		t.Fatalf("unexpected warning: %q", warning)
	}
	if strings.Index(prompt, "- users") > strings.Index(prompt, "- orders") {
		t.Fatalf("relevant table should be ranked first:\n%s", prompt)
	}

	manyTables := make([]schemaTable, 0, maxAIDetailedTables+10)
	for i := 0; i < maxAIDetailedTables+10; i++ {
		manyTables = append(manyTables, schemaTable{
			Name:    fmt.Sprintf("table_%02d", i),
			Columns: []schemaColumn{{Name: "id", Type: "bigint", Nullable: "NO"}},
		})
	}
	prompt, warning = buildSchemaPrompt("shop", "查询 table_59", "table_59", manyTables)
	if warning == "" {
		t.Fatal("expected a warning when table details are truncated")
	}
	if !strings.Contains(prompt, "注意：本次上下文没有包含全部表或字段") {
		t.Fatalf("prompt should explain the truncation:\n%s", prompt)
	}
}

func TestGenerate(t *testing.T) {
	tables := []schemaTable{{
		Name:    "orders",
		Comment: "订单表",
		Columns: []schemaColumn{{Name: "id", Type: "bigint", Nullable: "NO", Key: "PRI"}},
	}}
	validContent := `{"sql":"SELECT id FROM orders LIMIT 10","explanation":"查询前 10 条订单","tables":["orders"]}`

	tests := []struct {
		name        string
		loader      fakeSchemaLoader
		client      *fakeChatClient
		req         *models.AISQLRequest
		wantErr     error
		wantMessage string
	}{
		{
			name:   "success",
			loader: fakeSchemaLoader{tables: tables},
			client: &fakeChatClient{content: validContent},
			req:    &models.AISQLRequest{InstanceID: "i-1", SchemaName: "shop", Question: "查前 10 条订单", TableName: "orders"},
		},
		{
			name:        "missing question",
			loader:      fakeSchemaLoader{tables: tables},
			client:      &fakeChatClient{content: validContent},
			req:         &models.AISQLRequest{InstanceID: "i-1", SchemaName: "shop", Question: "  "},
			wantMessage: "请描述你想查询的内容",
		},
		{
			name:        "no tables",
			loader:      fakeSchemaLoader{},
			client:      &fakeChatClient{content: validContent},
			req:         &models.AISQLRequest{InstanceID: "i-1", SchemaName: "shop", Question: "查订单"},
			wantMessage: "当前数据库没有可用的数据表",
		},
		{
			name:        "loader error",
			loader:      fakeSchemaLoader{err: errors.New("db down")},
			client:      &fakeChatClient{content: validContent},
			req:         &models.AISQLRequest{InstanceID: "i-1", SchemaName: "shop", Question: "查订单"},
			wantMessage: "读取库表结构失败",
		},
		{
			name:    "invalid generated sql",
			loader:  fakeSchemaLoader{tables: tables},
			client:  &fakeChatClient{content: `{"sql":"UPDATE orders SET id = 1"}`},
			req:     &models.AISQLRequest{InstanceID: "i-1", SchemaName: "shop", Question: "查订单"},
			wantErr: ErrAIInvalidSQL,
		},
		{
			name:        "client error",
			loader:      fakeSchemaLoader{tables: tables},
			client:      &fakeChatClient{err: errors.New("upstream down")},
			req:         &models.AISQLRequest{InstanceID: "i-1", SchemaName: "shop", Question: "查订单"},
			wantMessage: "upstream down",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := newAISQLServiceWithDeps(tt.loader, tt.client, "fake-model")
			result, err := svc.Generate(context.Background(), tt.req)
			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("Generate() error = %v, want %v", err, tt.wantErr)
				}
				return
			}
			if tt.wantMessage != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantMessage) {
					t.Fatalf("Generate() error = %v, want containing %q", err, tt.wantMessage)
				}
				return
			}
			if err != nil {
				t.Fatalf("Generate() unexpected error: %v", err)
			}
			if result == nil {
				t.Fatal("Generate() returned nil result")
			}
			if result.SQL == "" || result.Model != "fake-model" {
				t.Fatalf("unexpected result: %+v", result)
			}
			if !strings.Contains(tt.client.userPrompt, "orders") || !strings.Contains(tt.client.userPrompt, "查前 10 条订单") {
				t.Fatalf("prompt should contain schema and question: %s", tt.client.userPrompt)
			}
		})
	}
}

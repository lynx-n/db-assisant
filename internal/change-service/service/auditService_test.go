package service

import (
	"context"
	"strings"
	"testing"

	"DBAssistant/internal/change-service/model"
)

func TestParseAuditRuleLine(t *testing.T) {
	tests := []struct {
		name        string
		line        string
		wantLevel   string
		wantMessage string
	}{
		{name: "error", line: "[错误] 禁止 DROP TABLE", wantLevel: "ERROR", wantMessage: "禁止 DROP TABLE"},
		{name: "warning", line: "[警告] 不建议主键使用自增", wantLevel: "WARNING", wantMessage: "不建议主键使用自增"},
		{name: "notice", line: "[提示] 建议指定库名", wantLevel: "NOTICE", wantMessage: "建议指定库名"},
		{name: "without prefix", line: "普通规则消息", wantLevel: "INFO", wantMessage: "普通规则消息"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			level, message := parseAuditRuleLine(tt.line)
			if level != tt.wantLevel || message != tt.wantMessage {
				t.Fatalf("parseAuditRuleLine(%q) = (%q, %q), want (%q, %q)", tt.line, level, message, tt.wantLevel, tt.wantMessage)
			}
		})
	}
}

func TestAggregateAuditRuleHits(t *testing.T) {
	results := []string{
		"[错误] 规则B: 错误详情\n[警告] 规则A: 警告详情\n\n",
		"[警告] 规则A: 警告详情\n[提示] 规则C: 提示详情\n[错误] 规则B: 错误详情",
		"[警告] 规则A: 警告详情",
	}

	hits := aggregateAuditRuleHits(results)
	if len(hits) != 3 {
		t.Fatalf("hits len = %d, want 3: %+v", len(hits), hits)
	}
	want := []struct {
		level   string
		message string
		count   int
	}{
		{level: "ERROR", message: "规则B: 错误详情", count: 2},
		{level: "WARNING", message: "规则A: 警告详情", count: 3},
		{level: "NOTICE", message: "规则C: 提示详情", count: 1},
	}
	for i, w := range want {
		got := hits[i]
		if got.Level != w.level || got.Message != w.message || got.Count != w.count {
			t.Fatalf("hits[%d] = %+v, want level=%s message=%q count=%d", i, got, w.level, w.message, w.count)
		}
	}
}

func TestAggregateAuditRuleHitsSortsByCountWithinLevel(t *testing.T) {
	hits := aggregateAuditRuleHits([]string{
		"[警告] 低频规则\n[警告] 高频规则\n[警告] 高频规则",
	})
	if len(hits) != 2 {
		t.Fatalf("hits len = %d, want 2", len(hits))
	}
	if hits[0].Message != "高频规则" || hits[0].Count != 2 {
		t.Fatalf("first hit = %+v, want 高频规则 count 2", hits[0])
	}
}

func TestListAuditTaskRuleSQLsValidation(t *testing.T) {
	svc := &scriptServiceImpl{}
	tests := []struct {
		name      string
		params    *model.AuditRuleSQLQueryParams
		wantError string
	}{
		{name: "nil params", params: nil, wantError: "无效的审核任务ID"},
		{name: "invalid task id", params: &model.AuditRuleSQLQueryParams{AuditTaskId: 0, Message: "规则"}, wantError: "无效的审核任务ID"},
		{name: "empty message", params: &model.AuditRuleSQLQueryParams{AuditTaskId: 1, Message: "   "}, wantError: "规则消息不能为空"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, _, err := svc.ListAuditTaskRuleSQLs(context.Background(), tt.params)
			if err == nil {
				t.Fatal("expected validation error")
			}
			if !strings.Contains(err.Error(), tt.wantError) {
				t.Fatalf("error = %v, want contains %q", err, tt.wantError)
			}
		})
	}
}

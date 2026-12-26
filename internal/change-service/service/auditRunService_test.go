package service

import (
	"strings"
	"testing"

	"DBAssistant/internal/change-service/model"
	"DBAssistant/pkg/audit"
)

func TestHighestRisk(t *testing.T) {
	results := []*audit.AuditResult{
		{RiskLevel: string(model.RiskLevelLow)},
		{RiskLevel: string(model.RiskLevelHigh)},
		{RiskLevel: string(model.RiskLevelMedium)},
	}
	if got := highestRisk(results); got != model.RiskLevelHigh {
		t.Fatalf("highestRisk() = %s, want HIGH", got)
	}
	if got := highestRisk(nil); got != model.RiskLevelNone {
		t.Fatalf("highestRisk(nil) = %s, want NONE", got)
	}
}

func TestHasBlockingResult(t *testing.T) {
	if hasBlockingResult([]*audit.AuditResult{{Level: audit.RuleLevelWarn}}) {
		t.Fatal("warning should not block")
	}
	if !hasBlockingResult([]*audit.AuditResult{{Level: audit.RuleLevelError}}) {
		t.Fatal("error should block")
	}
}

func TestFormatAuditResults(t *testing.T) {
	if got := formatAuditResults(nil); got != "未命中审核规则" {
		t.Fatalf("formatAuditResults(nil) = %q", got)
	}
	got := formatAuditResults([]*audit.AuditResult{
		{RuleName: "规则A", Level: audit.RuleLevelError, Message: "错误信息"},
		{RuleName: "规则B", Level: audit.RuleLevelWarn, Message: "警告信息"},
	})
	if !strings.Contains(got, "[错误] 规则A: 错误信息") || !strings.Contains(got, "[警告] 规则B: 警告信息") {
		t.Fatalf("formatAuditResults() = %q", got)
	}
}

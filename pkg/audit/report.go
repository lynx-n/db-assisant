package audit

import (
	"fmt"
	"strings"
)

// AuditResult 是一条规则命中结果。规则元数据在命中时从数据库规格快照到结果里，
// 后续即使修改了规则，历史结果仍然可以还原。
type AuditResult struct {
	RuleID         string    `json:"ruleId"`
	RuleName       string    `json:"ruleName"`
	Category       string    `json:"category"`
	Description    string    `json:"description"`
	RuleImpact     string    `json:"ruleImpact"`
	Level          RuleLevel `json:"level"`
	RiskLevel      string    `json:"riskLevel"`
	Message        string    `json:"message"`
	Statement      string    `json:"statement"`
	StatementIndex int       `json:"statementIndex"`
}

// RuleError 表示规则 Handler 执行失败（不是规则命中）。
type RuleError struct {
	RuleID         string `json:"ruleId"`
	StatementIndex int    `json:"statementIndex"`
	Message        string `json:"message"`
}

// Report 是一次审核的完整输出。
type Report struct {
	DBType     string
	Statements []Statement
	Results    []*AuditResult
	// MissingHandlers 记录 handler_key 未在代码中注册的规则 ID（去重）。
	// 规则来自数据库，出现该字段说明数据库配置引用了不存在的实现。
	MissingHandlers []string
	Errors          []RuleError

	missing map[string]struct{}
}

// AddResult 根据规则和当前语句生成命中结果。args 用于填充规则 Message 模板。
func (r *Report) AddResult(rule *Rule, statement *Statement, index int, args ...any) *AuditResult {
	message := formatRuleMessage(rule, args)

	result := &AuditResult{
		RuleID:         rule.ID,
		RuleName:       rule.Name,
		Category:       rule.Category,
		Description:    rule.Description,
		RuleImpact:     rule.Impact,
		Level:          rule.Level,
		RiskLevel:      rule.Level.RiskLevel(),
		Message:        message,
		StatementIndex: index,
	}
	if statement != nil {
		result.Statement = statement.Text
	}
	r.Results = append(r.Results, result)
	return result
}

// AddRuleError records a rule execution failure as a finding at the rule's
// configured level. This mirrors the upstream rule behavior: an error evaluating a rule is
// visible in the audit result instead of being silently dropped.
func (r *Report) AddRuleError(rule *Rule, statement *Statement, index int, err error) *AuditResult {
	message := "规则执行失败: " + err.Error()
	result := &AuditResult{
		RuleID:         rule.ID,
		RuleName:       rule.Name,
		Category:       rule.Category,
		Description:    rule.Description,
		RuleImpact:     rule.Impact,
		Level:          rule.Level,
		RiskLevel:      rule.Level.RiskLevel(),
		Message:        message,
		StatementIndex: index,
	}
	if statement != nil {
		result.Statement = statement.Text
	}
	r.Results = append(r.Results, result)
	return result
}

func (r *Report) recordMissingHandler(ruleID string) {
	if r.missing == nil {
		r.missing = make(map[string]struct{})
	}
	if _, ok := r.missing[ruleID]; ok {
		return
	}
	r.missing[ruleID] = struct{}{}
	r.MissingHandlers = append(r.MissingHandlers, ruleID)
}

func formatRuleMessage(rule *Rule, args []any) string {
	template := strings.TrimSpace(rule.Message)
	if template == "" {
		template = strings.TrimSpace(rule.Description)
	}
	if template == "" {
		template = rule.Name
	}
	if len(args) == 0 {
		return template
	}
	return fmt.Sprintf(template, args...)
}

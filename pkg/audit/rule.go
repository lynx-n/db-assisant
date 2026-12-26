package audit

import (
	"context"
	"strconv"
)

// RuleLevel 是规则命中后的严重级别，取值与上游规则保持一致。
type RuleLevel string

const (
	RuleLevelNormal RuleLevel = "normal"
	RuleLevelNotice RuleLevel = "notice"
	RuleLevelWarn   RuleLevel = "warn"
	RuleLevelError  RuleLevel = "error"
)

// RiskLevel 将规则级别映射为变更单使用的风险等级。
func (l RuleLevel) RiskLevel() string {
	switch l {
	case RuleLevelError:
		return "HIGH"
	case RuleLevelWarn:
		return "MEDIUM"
	case RuleLevelNotice:
		return "LOW"
	case RuleLevelNormal:
		return "NONE"
	default:
		return "NOT_AUDIT"
	}
}

// ParamType 是规则参数的取值类型。
type ParamType string

const (
	ParamTypeInt     ParamType = "int"
	ParamTypeFloat64 ParamType = "float64"
	ParamTypeString  ParamType = "string"
	ParamTypeBool    ParamType = "bool"
)

// Param 是规则的一个可配置参数。规则的定义、默认值和说明全部存放在数据库，
// 代码里只保留规则行为（Handler）。
type Param struct {
	Key   string    `json:"key"`
	Value string    `json:"value"`
	Desc  string    `json:"desc"`
	Type  ParamType `json:"type"`
}

// Params 是规则参数列表。
type Params []Param

// Get 按 key 查询参数原始值。
func (p Params) Get(key string) (string, bool) {
	for _, param := range p {
		if param.Key == key {
			return param.Value, true
		}
	}
	return "", false
}

// Int 按 key 读取整型参数，缺失或非法时返回默认值。
func (p Params) Int(key string, defaultVal int) int {
	raw, ok := p.Get(key)
	if !ok {
		return defaultVal
	}
	value, err := strconv.Atoi(raw)
	if err != nil {
		return defaultVal
	}
	return value
}

// GetParam 返回参数指针，兼容规则实现里的 Params.GetParam(key) 用法。
func (p Params) GetParam(key string) *Param {
	for i := range p {
		if p[i].Key == key {
			return &p[i]
		}
	}
	return nil
}

// String 返回参数原始字符串。
func (p *Param) String() string {
	if p == nil {
		return ""
	}
	return p.Value
}

// Int 将参数解析为 int，非法或缺失时返回 0。
func (p *Param) Int() int {
	if p == nil {
		return 0
	}
	value, err := strconv.Atoi(p.Value)
	if err != nil {
		return 0
	}
	return value
}

// Float64 将参数解析为 float64，非法或缺失时返回 0。
func (p *Param) Float64() float64 {
	if p == nil {
		return 0
	}
	value, err := strconv.ParseFloat(p.Value, 64)
	if err != nil {
		return 0
	}
	return value
}

// Bool 将参数解析为 bool，非法或缺失时返回 false。
func (p *Param) Bool() bool {
	if p == nil {
		return false
	}
	value, err := strconv.ParseBool(p.Value)
	if err != nil {
		return false
	}
	return value
}

// Rule 是数据库中的一条审核规则。规则名称、分类、说明、级别、参数、离线可用性
// 等元数据全部来自 RuleStore（数据库），不在代码中硬编码。
type Rule struct {
	ID           string    `json:"id"`
	DBType       string    `json:"dbType"`
	HandlerKey   string    `json:"handlerKey"`
	Name         string    `json:"name"`
	Category     string    `json:"category"`
	Description  string    `json:"description"`
	Impact       string    `json:"impact"`
	Message      string    `json:"message"`
	Level        RuleLevel `json:"level"`
	Params       Params    `json:"params"`
	AllowOffline bool      `json:"allowOffline"`
	Enabled      bool      `json:"enabled"`
	Version      uint32    `json:"version"`
}

// ParamInt 读取规则整型参数。
func (r *Rule) ParamInt(key string, defaultVal int) int {
	if r == nil {
		return defaultVal
	}
	return r.Params.Int(key, defaultVal)
}

// RuleStore 提供已启用的审核规则。当前实现从 t_db_audit_rule 读取，
// 后续接入规则模板时可以替换为按模板过滤的实现。
type RuleStore interface {
	ListEnabledRules(ctx context.Context, dbType string) ([]*Rule, error)
}

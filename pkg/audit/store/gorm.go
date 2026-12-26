package store

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"DBAssistant/pkg/audit"

	"gorm.io/gorm"
)

// GormRuleStore 从数据库读取审核规则。
type GormRuleStore struct {
	db *gorm.DB
}

func NewGormRuleStore(db *gorm.DB) *GormRuleStore {
	return &GormRuleStore{db: db}
}

// ListEnabledRules 返回指定数据库类型下已启用的规则。
// 规则元数据、级别、参数均以数据库为准。
func (s *GormRuleStore) ListEnabledRules(ctx context.Context, dbType string) ([]*audit.Rule, error) {
	return s.ListRules(ctx, dbType, true)
}

// ListRules 返回规则列表。dbType 为空时返回所有数据库类型的规则；
// enabledOnly 为 true 时只返回启用规则。
func (s *GormRuleStore) ListRules(ctx context.Context, dbType string, enabledOnly bool) ([]*audit.Rule, error) {
	if s == nil || s.db == nil {
		return nil, fmt.Errorf("audit rule store: database is nil")
	}

	query := s.db.WithContext(ctx).Model(&AuditRule{})
	if dbType = strings.ToLower(strings.TrimSpace(dbType)); dbType != "" {
		query = query.Where("db_type = ?", dbType)
	}
	if enabledOnly {
		query = query.Where("enabled = ?", true)
	}

	var records []AuditRule
	if err := query.Order("db_type ASC, rule_id ASC").Find(&records).Error; err != nil {
		return nil, fmt.Errorf("audit rule store: query rules: %w", err)
	}

	rules := make([]*audit.Rule, 0, len(records))
	for _, record := range records {
		var params audit.Params
		if strings.TrimSpace(record.Params) != "" {
			if err := json.Unmarshal([]byte(record.Params), &params); err != nil {
				return nil, fmt.Errorf("audit rule store: decode params of %s/%s: %w", record.DBType, record.RuleID, err)
			}
		}
		rules = append(rules, &audit.Rule{
			ID:           record.RuleID,
			DBType:       record.DBType,
			HandlerKey:   record.HandlerKey,
			Name:         record.Name,
			Category:     record.Category,
			Description:  record.Description,
			Impact:       record.Impact,
			Message:      record.Message,
			Level:        audit.RuleLevel(record.Level),
			Params:       params,
			AllowOffline: record.AllowOffline,
			Enabled:      record.Enabled,
			Version:      record.Version,
		})
	}
	return rules, nil
}

package audit

import "errors"

var (
	ErrEmptySQL          = errors.New("audit: sql is empty")
	ErrNoRules           = errors.New("audit: no enabled rules")
	ErrNoHandlers        = errors.New("audit: no handlers registered for db type")
	ErrUnsupportedDBType = errors.New("audit: unsupported db type")
	ErrNilRuleStore      = errors.New("audit: rule store is nil")
)

package scheduledjob

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"

	"DBAssistant/internal/instance-service/service/account"
)

// JobHandler 是定时任务可执行能力的白名单。
// 前端只能选择已注册的 handler 和校验过的 payload，不能提交任意代码。
type JobHandler interface {
	Key() string
	Validate(payload json.RawMessage) error
	Run(ctx context.Context, payload json.RawMessage) (string, error)
}

type JobRegistry struct {
	handlers map[string]JobHandler
}

func NewJobRegistry(accounts account.AccountService) *JobRegistry {
	registry := &JobRegistry{handlers: make(map[string]JobHandler)}
	registry.register(&systemAccountRotationHandler{accounts: accounts})
	return registry
}

func (r *JobRegistry) register(handler JobHandler) {
	r.handlers[handler.Key()] = handler
}

func (r *JobRegistry) Get(key string) (JobHandler, bool) {
	handler, ok := r.handlers[key]
	return handler, ok
}

func (r *JobRegistry) RegisteredHandlers() []string {
	result := make([]string, 0, len(r.handlers))
	for key := range r.handlers {
		result = append(result, key)
	}
	sort.Strings(result)
	return result
}

type systemAccountRotationHandler struct {
	accounts account.AccountService
}

func (h *systemAccountRotationHandler) Key() string { return "system.account.rotation" }

func (h *systemAccountRotationHandler) Validate(payload json.RawMessage) error {
	if len(payload) == 0 {
		return nil
	}
	var value map[string]any
	if err := json.Unmarshal(payload, &value); err != nil {
		return fmt.Errorf("系统账号轮换 payload 不是合法 JSON: %w", err)
	}
	if len(value) != 0 {
		return fmt.Errorf("系统账号轮换不需要 payload")
	}
	return nil
}

func (h *systemAccountRotationHandler) Run(ctx context.Context, _ json.RawMessage) (string, error) {
	count, err := h.accounts.RotateDueSystemAccounts(ctx, 50)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("rotated=%d", count), nil
}

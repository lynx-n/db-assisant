package provision

import "context"

// createStepInvoker 把一个公共子步骤映射到 CreateStep 接口上的方法。
// Runner 只按 createStepSequence 的顺序执行，Provider 无法增删或重排。
type createStepInvoker struct {
	code StepCode
	run  func(ctx context.Context, s CreateStep, c *Context) error
}

var createStepSequence = []createStepInvoker{
	{StepValidate, func(ctx context.Context, s CreateStep, c *Context) error {
		return s.Validate(ctx, c)
	}},
	{StepResolveConfig, func(ctx context.Context, s CreateStep, c *Context) error {
		return s.ResolveConfig(ctx, c)
	}},
	{StepPrecheck, func(ctx context.Context, s CreateStep, c *Context) error {
		return s.Precheck(ctx, c)
	}},
	{StepCreateInstance, func(ctx context.Context, s CreateStep, c *Context) error {
		return s.Create(ctx, c)
	}},
	{StepWaitReady, func(ctx context.Context, s CreateStep, c *Context) error {
		return s.WaitReady(ctx, c)
	}},
	{StepInitAccount, func(ctx context.Context, s CreateStep, c *Context) error {
		return s.InitAccount(ctx, c)
	}},
	{StepInitWhitelist, func(ctx context.Context, s CreateStep, c *Context) error {
		return s.InitWhitelist(ctx, c)
	}},
	{StepInitSystemAccounts, func(ctx context.Context, s CreateStep, c *Context) error {
		return s.InitSystemAccounts(ctx, c)
	}},
	{StepPersistInstance, func(ctx context.Context, s CreateStep, c *Context) error {
		return s.Persist(ctx, c)
	}},
}

// CreateWorkflowCodes 是公共创建流程的唯一顺序，任务表/前端进度都从这里生成。
var CreateWorkflowCodes = func() []StepCode {
	codes := make([]StepCode, 0, len(createStepSequence))
	for _, invoker := range createStepSequence {
		codes = append(codes, invoker.code)
	}
	return codes
}()

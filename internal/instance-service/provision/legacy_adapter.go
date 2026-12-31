package provision

import (
	"context"
)

// LegacyWorkflowProvider 把旧的 CreateStep Provider 适配为声明式 Workflow Provider。
// 该适配器只用于迁移期；云 Provider 迁移完成后可以删除。
type LegacyWorkflowProvider struct {
	provider LegacyProvider
}

func AdaptLegacyProvider(provider LegacyProvider) *LegacyWorkflowProvider {
	return &LegacyWorkflowProvider{provider: provider}
}

func (p *LegacyWorkflowProvider) Name() string        { return p.provider.Name() }
func (p *LegacyWorkflowProvider) DisplayName() string { return p.provider.DisplayName() }
func (p *LegacyWorkflowProvider) Capabilities() ProviderCapabilities {
	return p.provider.Capabilities()
}
func (p *LegacyWorkflowProvider) OperationWorkflow(OperationType) (Workflow, bool) {
	return Workflow{}, false
}
func (p *LegacyWorkflowProvider) DescribeInstance(ctx context.Context, cfg *ResolvedConfig, cloudID string) (*RemoteInstance, error) {
	return p.provider.DescribeInstance(ctx, cfg, cloudID)
}
func (p *LegacyWorkflowProvider) DeleteInstance(ctx context.Context, cfg *ResolvedConfig, cloudID string) error {
	return p.provider.DeleteInstance(ctx, cfg, cloudID)
}

func (p *LegacyWorkflowProvider) CreateWorkflow() Workflow {
	step := p.provider.CreateStep()
	workflow := Workflow{Kind: WorkflowKindCreate}
	for _, invoker := range createStepSequence {
		code := invoker.code
		currentInvoker := invoker
		stepRun := func(ctx context.Context, state *RunState) error {
			legacy := legacyContext(state, p.provider, step)
			err := currentInvoker.run(ctx, step, legacy)
			syncLegacyState(state, legacy)
			return err
		}
		workflow.Append(Step{
			Code:     code,
			Title:    StepTitle(code),
			Optional: IsOptionalStep(code),
			Run:      stepRun,
			Compensate: func(ctx context.Context, state *RunState) error {
				if state.Artifacts == nil {
					state.Artifacts = map[string]any{}
				}
				if done, _ := state.Artifacts["legacyCompensated"].(bool); done {
					return nil
				}
				state.Artifacts["legacyCompensated"] = true
				legacy := legacyContext(state, p.provider, step)
				return step.Rollback(ctx, legacy, code)
			},
		})
	}
	return workflow
}

func legacyContext(state *RunState, provider LegacyProvider, step CreateStep) *Context {
	return &Context{
		TaskID:         state.TaskID,
		Request:        state.Request,
		Instance:       state.Instance,
		Config:         state.Config,
		Remote:         state.Remote,
		Artifacts:      state.Artifacts,
		Resolver:       state.Resolver,
		Provider:       provider,
		Store:          state.Store,
		SystemAccounts: state.SystemAccounts,
	}
}

func syncLegacyState(state *RunState, legacy *Context) {
	state.Config = legacy.Config
	state.Remote = legacy.Remote
	state.Artifacts = legacy.Artifacts
}

var _ Provider = (*LegacyWorkflowProvider)(nil)

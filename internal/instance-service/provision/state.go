package provision

import (
	"context"

	model "DBAssistant/internal/instance-service/models"
)

type WorkflowKind string

const (
	WorkflowKindCreate    WorkflowKind = "create"
	WorkflowKindOperation WorkflowKind = "operation"
)

// RunState 是创建和运维流程共享的执行状态。
// 步骤只读写这里，不依赖进程内全局变量。
type RunState struct {
	TaskID    string
	Kind      WorkflowKind
	Request   *model.CreateInstanceRequest
	Operation *OperationRequest
	Instance  *model.Instance
	Config    *ResolvedConfig
	Remote    *RemoteInstance
	Artifacts map[string]any

	Resolver       ConfigResolver
	Provider       Provider
	Store          InstanceStore
	SystemAccounts SystemAccountProvisioner
	Operator       InstanceOperator
	SyncInstance   func(ctx context.Context, instanceID string) error
}

// Provider 是多云、多数据库 Provider 的目标契约。
// 旧的 CreateStep/InstanceOperator Provider 在迁移期保留为 LegacyProvider。
type Provider interface {
	Name() string
	DisplayName() string
	Capabilities() ProviderCapabilities
	CreateWorkflow() Workflow
	OperationWorkflow(op OperationType) (Workflow, bool)
	DescribeInstance(ctx context.Context, cfg *ResolvedConfig, cloudInstanceID string) (*RemoteInstance, error)
	DeleteInstance(ctx context.Context, cfg *ResolvedConfig, cloudInstanceID string) error
}

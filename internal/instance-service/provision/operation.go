package provision

import "context"

// OperationType 是实例运维操作类型。前端只提交类型和参数，由 Provider 白名单执行。
type OperationType string

const (
	OperationRestart           OperationType = "restart"
	OperationScale             OperationType = "scale"
	OperationSwitchMasterSlave OperationType = "switch_master_slave"
	OperationResetRootPassword OperationType = "reset_root_password"
	OperationStop              OperationType = "stop"
	OperationStart             OperationType = "start"
	OperationBackup            OperationType = "backup"
	OperationRename            OperationType = "rename"
	OperationSecurityGroups    OperationType = "security_groups"
)

// OperationRequest 是实例操作的统一入参。
// Password 只用于执行，不写入操作历史。
type OperationRequest struct {
	Type             OperationType
	CPU              int
	MemoryMB         int
	StorageGB        int
	Password         string
	InstanceName     string
	SecurityGroupIDs []string
	DstSlave         string
	BackupMethod     string
	BackupName       string
	Options          map[string]any
}

type OperationResult struct {
	AsyncRequestID string
	BackupID       int64
	Message        string
}

// InstanceOperator 是云厂商提供的实例运维能力。
type InstanceOperator interface {
	ExecuteOperation(ctx context.Context, cfg *ResolvedConfig, cloudInstanceID string, req OperationRequest) (*OperationResult, error)
	WaitOperation(ctx context.Context, cfg *ResolvedConfig, asyncRequestID string) error
}

package steps

import (
	"context"
	"fmt"
	"log"
	"strings"
	"time"

	model "DBAssistant/internal/instance-service/models"
	"DBAssistant/internal/instance-service/provision"
)

// OperationWorkflow 是迁移期运维公共流程。
// 云专属 ExecuteOperation 仍通过 InstanceOperator 抽象完成，后续替换为云 API step。
func OperationWorkflow(operation provision.OperationType) provision.Workflow {
	return provision.Workflow{
		Kind: provision.WorkflowKindOperation,
		Steps: []provision.Step{
			validateOperation(),
			executeOperation(),
			waitOperation(),
			applyOperationResult(),
			syncOperationInstance(),
		},
	}
}

func validateOperation() provision.Step {
	return provision.Step{
		Code:  provision.StepValidateOperation,
		Title: provision.StepTitle(provision.StepValidateOperation),
		Run: func(_ context.Context, state *provision.RunState) error {
			if state.Operation == nil {
				return fmt.Errorf("运维请求为空")
			}
			if state.Operation.Type == "" {
				return fmt.Errorf("操作类型不能为空")
			}
			if state.Instance == nil || state.Config == nil {
				return provision.ErrContextMissing
			}
			if state.Operator == nil {
				return fmt.Errorf("云厂商未提供运维执行器")
			}
			return nil
		},
	}
}

func executeOperation() provision.Step {
	return provision.Step{
		Code:  provision.StepExecuteOperation,
		Title: provision.StepTitle(provision.StepExecuteOperation),
		Run: func(ctx context.Context, state *provision.RunState) error {
			result, err := state.Operator.ExecuteOperation(ctx, state.Config, state.Instance.CloudInstanceID, *state.Operation)
			if err != nil {
				return err
			}
			if state.Artifacts == nil {
				state.Artifacts = map[string]any{}
			}
			state.Artifacts[provision.ArtifactOperationResult] = result
			return nil
		},
	}
}

func waitOperation() provision.Step {
	return provision.Step{
		Code:     provision.StepWaitOperation,
		Title:    provision.StepTitle(provision.StepWaitOperation),
		Optional: true,
		Run: func(ctx context.Context, state *provision.RunState) error {
			result, _ := state.Artifacts[provision.ArtifactOperationResult].(*provision.OperationResult)
			if result == nil || result.AsyncRequestID == "" {
				return provision.SkipStep("无异步任务需要等待")
			}
			return state.Operator.WaitOperation(ctx, state.Config, result.AsyncRequestID)
		},
	}
}

func applyOperationResult() provision.Step {
	return provision.Step{
		Code:  provision.StepApplyResult,
		Title: provision.StepTitle(provision.StepApplyResult),
		Run: func(ctx context.Context, state *provision.RunState) error {
			if state.Operation == nil || state.Instance == nil {
				return provision.ErrContextMissing
			}
			req := *state.Operation
			inst := state.Instance
			switch req.Type {
			case provision.OperationResetRootPassword:
				inst.AdminPassword = req.Password
			case provision.OperationRename:
				inst.InstanceName = req.InstanceName
			case provision.OperationSecurityGroups:
				inst.SecurityGroupID = strings.Join(req.SecurityGroupIDs, ",")
			case provision.OperationScale:
				if req.CPU > 0 {
					inst.CPU = req.CPU
				}
				if req.MemoryMB > 0 {
					inst.Memory = (req.MemoryMB + 1023) / 1024
				}
				if req.StorageGB > 0 {
					inst.StorageGB = req.StorageGB
				}
				inst.Spec = fmt.Sprintf("%dC%dG", inst.CPU, inst.Memory)
			case provision.OperationStop:
				inst.Status = provision.RemoteStatusIsolated
			case provision.OperationStart:
				inst.Status = model.InstanceStatusRunning
			}
			inst.UpdatedTime = time.Now()
			if state.Store == nil {
				return provision.ErrContextMissing
			}
			if err := state.Store.Update(ctx, inst); err != nil {
				return fmt.Errorf(provision.MsgUpdateInstance, err)
			}
			return nil
		},
	}
}

func syncOperationInstance() provision.Step {
	return provision.Step{
		Code:     provision.StepSyncInstance,
		Title:    provision.StepTitle(provision.StepSyncInstance),
		Optional: true,
		Run: func(ctx context.Context, state *provision.RunState) error {
			if state.SyncInstance == nil || state.Operation == nil || state.Instance == nil {
				return provision.SkipStep("未配置实例同步器")
			}
			req := *state.Operation
			if req.Type == provision.OperationBackup ||
				req.Type == provision.OperationResetRootPassword ||
				req.Type == provision.OperationStop ||
				req.Type == provision.OperationStart {
				return provision.SkipStep("该操作无需额外同步")
			}
			if err := state.SyncInstance(ctx, state.Instance.InstanceID); err != nil {
				log.Printf("运维操作 %s 后同步实例 %s 失败: %v", req.Type, state.Instance.InstanceID, err)
			}
			return nil
		},
	}
}

package mysql

import (
	tencent "DBAssistant/internal/instance-service/cloud/tencent"
	"context"
	"fmt"
	"strings"
	"time"

	"DBAssistant/internal/instance-service/cloud/tencent/api"
	"DBAssistant/internal/instance-service/provision"
)

func (p *Provider) ExecuteOperation(ctx context.Context, cfg *provision.ResolvedConfig, cloudInstanceID string, op provision.OperationRequest) (*provision.OperationResult, error) {
	if cloudInstanceID == "" {
		return nil, fmt.Errorf("云实例 ID 为空")
	}
	client := p.client(cfg)
	switch op.Type {
	case provision.OperationRestart:
		resp, err := api.RestartDBInstances(ctx, client, api.RestartDBInstancesRequest{InstanceIDs: []string{cloudInstanceID}})
		if err != nil {
			return nil, err
		}
		return &provision.OperationResult{AsyncRequestID: resp.AsyncRequestID, Message: "操作已提交"}, nil
	case provision.OperationScale:
		if op.MemoryMB <= 0 || op.StorageGB <= 0 {
			return nil, fmt.Errorf("变配需要内存和磁盘规格")
		}
		resp, err := api.UpgradeDBInstance(ctx, client, api.UpgradeDBInstanceRequest{InstanceID: cloudInstanceID, Memory: op.MemoryMB, Volume: op.StorageGB, CPU: op.CPU})
		if err != nil {
			return nil, err
		}
		return &provision.OperationResult{AsyncRequestID: resp.AsyncRequestID, Message: "操作已提交"}, nil
	case provision.OperationSwitchMasterSlave:
		dst := op.DstSlave
		if dst == "" {
			dst = "first"
		}
		resp, err := api.SwitchDBInstanceMasterSlave(ctx, client, api.SwitchDBInstanceMasterSlaveRequest{InstanceID: cloudInstanceID, DstSlave: dst})
		if err != nil {
			return nil, err
		}
		return &provision.OperationResult{AsyncRequestID: resp.AsyncRequestID, Message: "操作已提交"}, nil
	case provision.OperationResetRootPassword:
		return resetRootPassword(ctx, client, cloudInstanceID, op.Password)
	case provision.OperationStop:
		resp, err := api.IsolateDBInstance(ctx, client, api.InstanceIDRequest{InstanceID: cloudInstanceID})
		if err != nil {
			return nil, err
		}
		return &provision.OperationResult{AsyncRequestID: resp.AsyncRequestID, Message: "实例已提交隔离"}, nil
	case provision.OperationStart:
		resp, err := api.ReleaseIsolatedDBInstances(ctx, client, api.ReleaseIsolatedInstancesRequest{InstanceIDs: []string{cloudInstanceID}})
		if err != nil {
			return nil, err
		}
		for _, item := range resp.Items {
			if item.InstanceID == cloudInstanceID && item.Code != 0 {
				return nil, fmt.Errorf("解隔离失败(%d): %s", item.Code, item.Message)
			}
		}
		return &provision.OperationResult{Message: "实例已提交解隔离"}, nil
	case provision.OperationBackup:
		method := op.BackupMethod
		if method == "" {
			method = "physical"
		}
		resp, err := api.CreateBackup(ctx, client, api.CreateBackupRequest{InstanceID: cloudInstanceID, BackupMethod: method, ManualBackupName: op.BackupName})
		if err != nil {
			return nil, err
		}
		return &provision.OperationResult{BackupID: resp.BackupID, Message: "备份任务已提交"}, nil
	case provision.OperationRename:
		if strings.TrimSpace(op.InstanceName) == "" {
			return nil, fmt.Errorf("实例名不能为空")
		}
		if err := api.ModifyDBInstanceName(ctx, client, api.ModifyDBInstanceNameRequest{InstanceID: cloudInstanceID, InstanceName: op.InstanceName}); err != nil {
			return nil, err
		}
		return &provision.OperationResult{Message: "实例名已修改"}, nil
	case provision.OperationSecurityGroups:
		groups := op.SecurityGroupIDs
		if groups == nil {
			groups = []string{}
		}
		if err := api.ModifyDBInstanceSecurityGroups(ctx, client, api.ModifyDBInstanceSecurityGroupsRequest{InstanceID: cloudInstanceID, SecurityGroupIDs: groups}); err != nil {
			return nil, err
		}
		return &provision.OperationResult{Message: "安全组已修改"}, nil
	default:
		return nil, fmt.Errorf("不支持的实例操作: %s", op.Type)
	}
}

func resetRootPassword(ctx context.Context, client *tencent.Client, cloudInstanceID, password string) (*provision.OperationResult, error) {
	if len(password) < 8 || len(password) > 64 {
		return nil, fmt.Errorf("root 密码长度必须为 8-64 位")
	}
	hosts := []string{"%", "localhost"}
	var lastErr error
	for _, host := range hosts {
		resp, err := api.ModifyAccountPassword(ctx, client, api.ModifyAccountPasswordRequest{
			InstanceID: cloudInstanceID, NewPassword: password,
			Accounts: []api.Account{{User: "root", Host: host}},
		})
		if err == nil {
			return &provision.OperationResult{AsyncRequestID: resp.AsyncRequestID, Message: "root 密码修改已提交"}, nil
		}
		lastErr = err
		if !strings.Contains(strings.ToLower(err.Error()), "notexist") && !strings.Contains(strings.ToLower(err.Error()), "not exist") {
			break
		}
	}
	return nil, fmt.Errorf("修改 root 密码失败: %w", lastErr)
}

func (p *Provider) WaitOperation(ctx context.Context, cfg *provision.ResolvedConfig, asyncRequestID string) error {
	if asyncRequestID == "" {
		return nil
	}
	deadline := time.Now().Add(30 * time.Minute)
	for {
		resp, err := api.DescribeAsyncRequestInfo(ctx, p.client(cfg), api.DescribeAsyncRequestInfoRequest{AsyncRequestID: asyncRequestID})
		if err == nil {
			switch strings.ToUpper(resp.Status) {
			case "SUCCESS":
				return nil
			case "FAILED", "KILLED", "REMOVED":
				return fmt.Errorf("云任务失败: %s", resp.Info)
			}
		} else if !isRetryableDeleteError(err) {
			return err
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("等待云任务超时: %s", asyncRequestID)
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(3 * time.Second):
		}
	}
}

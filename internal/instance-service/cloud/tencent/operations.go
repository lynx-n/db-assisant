package tencent

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"DBAssistant/internal/instance-service/provision"
)

const (
	actionRestartDBInstances             = "RestartDBInstances"
	actionUpgradeDBInstance              = "UpgradeDBInstance"
	actionSwitchDBInstanceMasterSlave    = "SwitchDBInstanceMasterSlave"
	actionModifyAccountPassword          = "ModifyAccountPassword"
	actionReleaseIsolatedDBInstances     = "ReleaseIsolatedDBInstances"
	actionCreateBackup                   = "CreateBackup"
	actionModifyDBInstanceName           = "ModifyDBInstanceName"
	actionModifyDBInstanceSecurityGroups = "ModifyDBInstanceSecurityGroups"
	actionDescribeAsyncRequestInfo       = "DescribeAsyncRequestInfo"
)

func (p *Provider) ExecuteOperation(ctx context.Context, cfg *provision.ResolvedConfig, cloudInstanceID string, op provision.OperationRequest) (*provision.OperationResult, error) {
	if cloudInstanceID == "" {
		return nil, fmt.Errorf("云实例 ID 为空")
	}
	client := p.client(cfg)
	switch op.Type {
	case provision.OperationRestart:
		return callAsync(client, ctx, actionRestartDBInstances, map[string]any{
			"InstanceIds": []string{cloudInstanceID},
		})
	case provision.OperationScale:
		memory := op.MemoryMB
		volume := op.StorageGB
		if memory <= 0 || volume <= 0 {
			return nil, fmt.Errorf("变配需要内存和磁盘规格")
		}
		payload := map[string]any{
			"InstanceId": cloudInstanceID,
			"Memory":     memory,
			"Volume":     volume,
		}
		if op.CPU > 0 {
			payload["Cpu"] = op.CPU
		}
		return callAsync(client, ctx, actionUpgradeDBInstance, payload)
	case provision.OperationSwitchMasterSlave:
		dstSlave := op.DstSlave
		if dstSlave == "" {
			dstSlave = "first"
		}
		return callAsync(client, ctx, actionSwitchDBInstanceMasterSlave, map[string]any{
			"InstanceId": cloudInstanceID,
			"DstSlave":   dstSlave,
		})
	case provision.OperationResetRootPassword:
		return resetRootPassword(client, ctx, cloudInstanceID, op.Password)
	case provision.OperationStop:
		return callAsync(client, ctx, actionIsolateDBInstance, map[string]any{
			"InstanceId": cloudInstanceID,
		})
	case provision.OperationStart:
		raw, err := client.Call(ctx, actionReleaseIsolatedDBInstances, cdbVersion, map[string]any{
			"InstanceIds": []string{cloudInstanceID},
		})
		if err != nil {
			return nil, err
		}
		var resp struct {
			Items []struct {
				InstanceID string `json:"InstanceId"`
				Code       int    `json:"Code"`
				Message    string `json:"Message"`
			} `json:"Items"`
		}
		if err := json.Unmarshal(raw, &resp); err != nil {
			return nil, fmt.Errorf("解析解隔离结果失败: %w", err)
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
		payload := map[string]any{
			"InstanceId":   cloudInstanceID,
			"BackupMethod": method,
		}
		if op.BackupName != "" {
			payload["ManualBackupName"] = op.BackupName
		}
		raw, err := client.Call(ctx, actionCreateBackup, cdbVersion, payload)
		if err != nil {
			return nil, err
		}
		var resp struct {
			BackupID int64 `json:"BackupId"`
		}
		if err := json.Unmarshal(raw, &resp); err != nil {
			return nil, fmt.Errorf("解析备份结果失败: %w", err)
		}
		return &provision.OperationResult{BackupID: resp.BackupID, Message: "备份任务已提交"}, nil
	case provision.OperationRename:
		if strings.TrimSpace(op.InstanceName) == "" {
			return nil, fmt.Errorf("实例名不能为空")
		}
		if _, err := client.Call(ctx, actionModifyDBInstanceName, cdbVersion, map[string]any{
			"InstanceId":   cloudInstanceID,
			"InstanceName": op.InstanceName,
		}); err != nil {
			return nil, err
		}
		return &provision.OperationResult{Message: "实例名已修改"}, nil
	case provision.OperationSecurityGroups:
		groups := op.SecurityGroupIDs
		if groups == nil {
			groups = []string{}
		}
		if _, err := client.Call(ctx, actionModifyDBInstanceSecurityGroups, cdbVersion, map[string]any{
			"InstanceId":       cloudInstanceID,
			"SecurityGroupIds": groups,
		}); err != nil {
			return nil, err
		}
		return &provision.OperationResult{Message: "安全组已修改"}, nil
	default:
		return nil, fmt.Errorf("不支持的实例操作: %s", op.Type)
	}
}

func callAsync(client *Client, ctx context.Context, action string, payload map[string]any) (*provision.OperationResult, error) {
	raw, err := client.Call(ctx, action, cdbVersion, payload)
	if err != nil {
		return nil, err
	}
	var resp struct {
		AsyncRequestID string `json:"AsyncRequestId"`
	}
	if err := json.Unmarshal(raw, &resp); err != nil {
		return nil, fmt.Errorf("解析异步任务失败: %w", err)
	}
	return &provision.OperationResult{AsyncRequestID: resp.AsyncRequestID, Message: "操作已提交"}, nil
}

func resetRootPassword(client *Client, ctx context.Context, cloudInstanceID, password string) (*provision.OperationResult, error) {
	if len(password) < 8 || len(password) > 64 {
		return nil, fmt.Errorf("root 密码长度必须为 8-64 位")
	}
	hosts := []string{"%", "localhost"}
	var lastErr error
	for _, host := range hosts {
		raw, err := client.Call(ctx, actionModifyAccountPassword, cdbVersion, map[string]any{
			"InstanceId":  cloudInstanceID,
			"NewPassword": password,
			"Accounts": []map[string]string{
				{"User": "root", "Host": host},
			},
		})
		if err == nil {
			var resp struct {
				AsyncRequestID string `json:"AsyncRequestId"`
			}
			_ = json.Unmarshal(raw, &resp)
			return &provision.OperationResult{AsyncRequestID: resp.AsyncRequestID, Message: "root 密码修改已提交"}, nil
		}
		lastErr = err
		if !strings.Contains(strings.ToLower(err.Error()), "notexist") &&
			!strings.Contains(strings.ToLower(err.Error()), "not exist") {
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
		raw, err := p.client(cfg).Call(ctx, actionDescribeAsyncRequestInfo, cdbVersion, map[string]any{
			"AsyncRequestId": asyncRequestID,
		})
		if err == nil {
			var resp struct {
				Status string `json:"Status"`
				Info   string `json:"Info"`
			}
			if err := json.Unmarshal(raw, &resp); err != nil {
				return fmt.Errorf("解析异步任务状态失败: %w", err)
			}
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

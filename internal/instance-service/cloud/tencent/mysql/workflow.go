package mysql

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"strings"
	"time"

	tencent "DBAssistant/internal/instance-service/cloud/tencent"
	model "DBAssistant/internal/instance-service/models"
	"DBAssistant/internal/instance-service/provision"
	"DBAssistant/internal/instance-service/provision/steps"
	"DBAssistant/pkg/constant"
)

// OperationWorkflow 返回该云/数据库支持的公共运维流程。
func (p *Provider) OperationWorkflow(op provision.OperationType) (provision.Workflow, bool) {
	if _, ok := p.Capabilities().Operations[op]; !ok {
		return provision.Workflow{}, false
	}
	return steps.OperationWorkflow(p.executeOperation, p.waitOperation), true
}

func (p *Provider) executeOperation(ctx context.Context, state *provision.RunState) error {
	result, err := p.ExecuteOperation(ctx, state.Config, state.Instance.CloudInstanceID, *state.Operation)
	if err != nil {
		return err
	}
	if state.Artifacts == nil {
		state.Artifacts = map[string]any{}
	}
	state.Artifacts[provision.ArtifactOperationResult] = result
	return nil
}

func (p *Provider) waitOperation(ctx context.Context, state *provision.RunState) error {
	result, _ := state.Artifacts[provision.ArtifactOperationResult].(*provision.OperationResult)
	if result == nil || result.AsyncRequestID == "" {
		return provision.SkipStep("无异步任务需要等待")
	}
	return p.WaitOperation(ctx, state.Config, result.AsyncRequestID)
}

// CreateWorkflow 组装腾讯云 CDB MySQL 的声明式创建流程。
func (p *Provider) CreateWorkflow() provision.Workflow {
	return provision.Workflow{
		Kind: provision.WorkflowKindCreate,
		Steps: []provision.Step{
			steps.Validate(),
			steps.ResolveConfig(),
			p.precheckStep(),
			p.createInstanceStep(),
			steps.WaitReady(),
			p.initAccountStep(),
			p.initWhitelistStep(),
			steps.InitSystemAccounts(),
			steps.Persist(),
		},
	}
}

func (p *Provider) precheckStep() provision.Step {
	return provision.Step{
		Code:     provision.StepPrecheck,
		Title:    provision.StepTitle(provision.StepPrecheck),
		Optional: true,
		Run: func(ctx context.Context, state *provision.RunState) error {
			payload, err := buildCreatePayloadFromState(state)
			if err != nil {
				return err
			}
			payload["DryRun"] = true
			delete(payload, "ClientToken")
			raw, err := p.client(state.Config).Call(ctx, actionCreateDBInstanceHour, cdbVersion, payload)
			if err != nil {
				return fmt.Errorf(msgPrecheckFailed, err)
			}
			log.Printf("[provision] task %s tencent precheck passed: %s", state.TaskID, tencent.Truncate(string(raw), 200))
			return nil
		},
	}
}

func (p *Provider) createInstanceStep() provision.Step {
	return provision.Step{
		Code:  provision.StepCreateInstance,
		Title: provision.StepTitle(provision.StepCreateInstance),
		Run: func(ctx context.Context, state *provision.RunState) error {
			payload, err := buildCreatePayloadFromState(state)
			if err != nil {
				return err
			}
			action := actionCreateDBInstanceHour
			if state.Instance.ChargeType == model.InstanceChargeTypePrepaid {
				action = actionCreateDBInstance
				months := 1
				if state.Request != nil && state.Request.PeriodMonths > 0 {
					months = state.Request.PeriodMonths
				}
				payload["Period"] = months
			}
			raw, err := p.client(state.Config).Call(ctx, action, cdbVersion, payload)
			if err != nil {
				return fmt.Errorf(msgCreateFailed, err)
			}
			var resp createDBInstanceHourResponse
			if err := json.Unmarshal(raw, &resp); err != nil {
				return fmt.Errorf(msgCreateDecodeFailed, err)
			}
			if len(resp.InstanceIDs) == 0 {
				return fmt.Errorf(msgCreateNoInstanceID, resp.DealIDs)
			}
			cloudID := resp.InstanceIDs[0]
			state.Instance.CloudInstanceID = cloudID
			state.Instance.UpdatedTime = time.Now()
			state.Remote = &provision.RemoteInstance{CloudInstanceID: cloudID, Status: provision.RemoteStatusCreating}
			if err := state.Store.Update(ctx, state.Instance); err != nil {
				return fmt.Errorf(msgCreateUpdateFailed, cloudID, err)
			}
			log.Printf("[provision] task %s created tencent cdb instance %s, deal=%v", state.TaskID, cloudID, resp.DealIDs)
			return nil
		},
		Compensate: func(ctx context.Context, state *provision.RunState) error {
			if state.Instance == nil || state.Config == nil {
				return nil
			}
			cloudID := state.Instance.CloudInstanceID
			if state.Remote != nil && state.Remote.CloudInstanceID != "" {
				cloudID = state.Remote.CloudInstanceID
			}
			if cloudID == "" || strings.HasPrefix(cloudID, provision.DraftCloudInstancePrefix) {
				return nil
			}
			return p.DeleteInstance(ctx, state.Config, cloudID)
		},
	}
}

func (p *Provider) initAccountStep() provision.Step {
	return provision.Step{
		Code:     provision.StepInitAccount,
		Title:    provision.StepTitle(provision.StepInitAccount),
		Optional: true,
		Run: func(ctx context.Context, state *provision.RunState) error {
			if state.Instance.CloudInstanceID == "" {
				return provision.ErrCloudIDMissing
			}
			deadline := time.Now().Add(2 * time.Minute)
			var lastErr error
			for {
				raw, err := p.client(state.Config).Call(ctx, actionDescribeAccounts, cdbVersion, map[string]any{
					"InstanceId": state.Instance.CloudInstanceID,
					"Limit":      100,
				})
				if err != nil {
					lastErr = fmt.Errorf(msgAccountQueryFailed, err)
					if !provision.IsRetryable(err) {
						return lastErr
					}
				} else {
					var resp describeAccountsResponse
					if err := json.Unmarshal(raw, &resp); err != nil {
						return fmt.Errorf(msgAccountDecodeFailed, err)
					}
					for _, item := range resp.Items {
						if item.User == state.Instance.AdminAccount {
							log.Printf("[provision] task %s admin account %s verified", state.TaskID, state.Instance.AdminAccount)
							return nil
						}
					}
					lastErr = fmt.Errorf(msgAdminAccountNotFound, state.Instance.AdminAccount)
				}
				if time.Now().After(deadline) {
					return lastErr
				}
				select {
				case <-ctx.Done():
					return ctx.Err()
				case <-time.After(5 * time.Second):
				}
			}
		},
	}
}

func (p *Provider) initWhitelistStep() provision.Step {
	return provision.Step{
		Code:     provision.StepInitWhitelist,
		Title:    provision.StepTitle(provision.StepInitWhitelist),
		Optional: true,
		Run: func(ctx context.Context, state *provision.RunState) error {
			return p.initWhitelist(ctx, state)
		},
	}
}

func (p *Provider) initWhitelist(ctx context.Context, state *provision.RunState) error {
	if state.Config == nil {
		return fmt.Errorf(msgConfigEmpty)
	}
	if state.Instance.CloudInstanceID == "" {
		return provision.ErrCloudIDMissing
	}
	bound := false
	if sg := state.Config.Network.SecurityGroupID; sg != "" {
		if _, err := p.client(state.Config).Call(ctx, actionAssociateSecurityGroups, cdbVersion, map[string]any{
			"SecurityGroupId": sg,
			"InstanceIds":     []string{state.Instance.CloudInstanceID},
		}); err != nil {
			return fmt.Errorf(msgWhitelistFailed, err)
		}
		state.Instance.SecurityGroupID = sg
		state.Instance.UpdatedTime = time.Now()
		if err := state.Store.Update(ctx, state.Instance); err != nil {
			return fmt.Errorf(provision.MsgUpdateInstance, err)
		}
		bound = true
		log.Printf("[provision] task %s bound security group %s to %s", state.TaskID, sg, state.Instance.CloudInstanceID)
	}
	if len(state.Config.Network.WhitelistCIDRs) > 0 {
		client := tencent.NewClient(state.Config.Credential.SecretID, state.Config.Credential.SecretKey, state.Config.Credential.Region, vpcService, "vpc.tencentcloudapi.com")
		port := state.Config.Port
		if port <= 0 {
			port = 3306
		}
		if err := tencent.EnsureSecurityGroupWhitelist(ctx, client, state.Config.Network.SecurityGroupID, port, state.Config.Network.WhitelistCIDRs, "DBAssistant provisioning whitelist"); err != nil {
			return err
		}
	}
	if state.Config.UsePublicEndpoint {
		return p.openPublicAccess(ctx, state)
	}
	if !bound {
		return provision.SkipStep(provision.SkipReasonNoSecurityGroup)
	}
	return nil
}

func (p *Provider) openPublicAccess(ctx context.Context, state *provision.RunState) error {
	var openErr error
	for attempt := 0; attempt < 30; attempt++ {
		openErr = p.OpenWanService(ctx, state.Config, state.Instance.CloudInstanceID)
		if openErr == nil {
			break
		}
		if !isRetryableOpenWanError(openErr) {
			return openErr
		}
		log.Printf("[provision] task %s OpenWanService retry %d: %v", state.TaskID, attempt+1, openErr)
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(10 * time.Second):
		}
	}
	if openErr != nil {
		return openErr
	}
	deadline := time.Now().Add(10 * time.Minute)
	for {
		remote, err := p.DescribeInstance(ctx, state.Config, state.Instance.CloudInstanceID)
		if err == nil && remote.PublicIP != "" && remote.PublicPort > 0 {
			state.Remote = remote
			state.Instance.IP = remote.PublicIP
			state.Instance.Host = remote.PublicIP
			state.Instance.Port = remote.PublicPort
			state.Instance.UpdatedTime = time.Now()
			if err := state.Store.Update(ctx, state.Instance); err != nil {
				return fmt.Errorf(provision.MsgUpdateEndpoint, err)
			}
			log.Printf("[provision] task %s public endpoint ready: %s:%d", state.TaskID, remote.PublicIP, remote.PublicPort)
			return nil
		}
		if time.Now().After(deadline) {
			return fmt.Errorf(msgPublicEndpointTimeout)
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(10 * time.Second):
		}
	}
}

func buildCreatePayloadFromState(state *provision.RunState) (map[string]any, error) {
	if state.Config == nil {
		return nil, fmt.Errorf(msgConfigEmpty)
	}
	if state.Config.Spec.MemoryMB <= 0 {
		return nil, fmt.Errorf(msgSpecMemoryMissing)
	}
	if state.Config.Spec.VolumeGB <= 0 {
		return nil, fmt.Errorf(msgSpecVolumeMissing)
	}
	engineVersion := state.Config.Spec.EngineVersion
	if engineVersion == "" {
		engineVersion = constant.DEFAULT_MYSQL_ENGINE_VERSION
	}
	clientToken := state.TaskID
	if clientToken == "" && state.Request != nil {
		clientToken = state.Request.ClientToken
	}
	if len(clientToken) > 64 {
		clientToken = clientToken[:64]
	}
	payload := map[string]any{
		"GoodsNum":      1,
		"Memory":        state.Config.Spec.MemoryMB,
		"Volume":        state.Config.Spec.VolumeGB,
		"EngineVersion": engineVersion,
		"InstanceRole":  model.InstanceNodeRoleMaster,
		"Port":          state.Config.Port,
		"Password":      state.Instance.AdminPassword,
		"InstanceName":  state.Request.InstanceName,
		"ClientToken":   clientToken,
		"ProjectId":     state.Config.ProjectID,
		"Cpu":           state.Config.Spec.CPU,
	}
	if state.Config.Network.Zone != "" {
		payload["Zone"] = state.Config.Network.Zone
	}
	if state.Config.Network.VpcID != "" {
		payload["UniqVpcId"] = state.Config.Network.VpcID
	}
	if state.Config.Network.SubnetID != "" {
		payload["UniqSubnetId"] = state.Config.Network.SubnetID
	}
	if state.Config.Spec.DeviceType != "" {
		payload["DeviceType"] = state.Config.Spec.DeviceType
	}
	return payload, nil
}

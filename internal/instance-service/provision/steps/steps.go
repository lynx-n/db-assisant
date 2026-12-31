// Package steps 提供云/数据库无关的公共 Workflow 步骤。
package steps

import (
	"context"
	"errors"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	model "DBAssistant/internal/instance-service/models"
	"DBAssistant/internal/instance-service/provision"
	"DBAssistant/pkg/constant"
	"DBAssistant/pkg/utils"
)

func Validate() provision.Step {
	return provision.Step{
		Code:  provision.StepValidate,
		Title: provision.StepTitle(provision.StepValidate),
		Run: func(_ context.Context, state *provision.RunState) error {
			if state.Request == nil || state.Instance == nil {
				return provision.ErrContextMissing
			}
			req := state.Request
			if strings.TrimSpace(req.DBType) == "" {
				return constant.ErrDBTypeNotSupport
			}
			if req.Count > 1 {
				return provision.ErrSingleInstanceOnly
			}
			if strings.TrimSpace(req.InstanceName) == "" {
				return constant.ErrInstanceNameEmpty
			}
			if req.ClientToken == "" {
				req.ClientToken = state.TaskID
			}
			if req.AdminPassword == "" {
				password, err := provision.GenerateDefaultPassword()
				if err != nil {
					return fmt.Errorf(provision.MsgGeneratePassword, err)
				}
				req.AdminPassword = password
			}

			now := time.Now()
			inst := state.Instance
			inst.DBType = req.DBType
			inst.Topology = req.Topology
			inst.DeploymentMode = req.Topology.Mode
			inst.InstanceName = strings.TrimSpace(req.InstanceName)
			inst.AdminAccount = req.AdminAccount
			if inst.AdminAccount == "" {
				inst.AdminAccount = constant.DEFAULT_INSTANCE_ADMIN_ACCOUNT
			}
			inst.AdminPassword = req.AdminPassword
			inst.Status = model.InstanceStatusCreating
			inst.Source = model.InstanceSourceProvisioned
			if req.ChargeType == model.InstanceChargeTypePrepaid {
				months := req.PeriodMonths
				if months <= 0 {
					months = 1
				}
				inst.ChargeType = model.InstanceChargeTypePrepaid
				expire := now.AddDate(0, months, 0)
				inst.ExpireTime = &expire
			} else {
				inst.ChargeType = model.InstanceChargeTypePostpaid
			}
			inst.CreatedTime = now
			inst.UpdatedTime = now
			if inst.ID == 0 {
				inst.ID = utils.MustGetUID()
			}
			if inst.InstanceID == "" {
				inst.InstanceID = strconv.FormatInt(inst.ID, 10)
			}
			return nil
		},
	}
}

func ResolveConfig() provision.Step {
	return provision.Step{
		Code:  provision.StepResolveConfig,
		Title: provision.StepTitle(provision.StepResolveConfig),
		Run: func(ctx context.Context, state *provision.RunState) error {
			if state.Resolver == nil {
				return provision.ErrResolverNotReady
			}
			cfg, err := state.Resolver.Resolve(ctx, state.Request)
			if err != nil {
				return err
			}
			state.Config = cfg
			inst := state.Instance
			inst.CloudProvider = cfg.Provider
			inst.CloudAccount = cfg.AccountName
			inst.Region = cfg.Network.Region
			inst.Zone = cfg.Network.Zone
			inst.VpcID = cfg.Network.VpcID
			inst.SubnetID = cfg.Network.SubnetID
			inst.SecurityGroupID = cfg.Network.SecurityGroupID
			inst.Spec = cfg.Spec.LogicalSpec
			inst.StorageGB = cfg.Spec.VolumeGB
			inst.CPU = cfg.Spec.CPU
			inst.Version = cfg.Spec.EngineVersion
			inst.Port = cfg.Port
			inst.UpdatedTime = time.Now()
			if inst.CloudInstanceID == "" {
				inst.CloudInstanceID = provision.DraftCloudInstancePrefix + inst.InstanceID
			}
			if state.Store == nil {
				return ErrStoreMissing
			}
			if err := state.Store.Create(ctx, inst); err != nil {
				return fmt.Errorf(provision.MsgSaveDraft, err)
			}
			if state.Artifacts == nil {
				state.Artifacts = make(map[string]any)
			}
			state.Artifacts[provision.ArtifactDraftPersisted] = true
			return nil
		},
	}
}

func Precheck() provision.Step {
	return provision.Step{
		Code:     provision.StepPrecheck,
		Title:    provision.StepTitle(provision.StepPrecheck),
		Optional: true,
		Run: func(context.Context, *provision.RunState) error {
			return provision.SkipStep(provision.SkipReasonPrecheck)
		},
	}
}

func WaitReady() provision.Step {
	return provision.Step{
		Code:  provision.StepWaitReady,
		Title: provision.StepTitle(provision.StepWaitReady),
		Run: func(ctx context.Context, state *provision.RunState) error {
			if state.Provider == nil || state.Config == nil {
				return provision.ErrWaitReadyMissing
			}
			if state.Instance == nil || state.Instance.CloudInstanceID == "" {
				return provision.ErrCloudIDMissing
			}
			policy := state.Config.WaitTimeout
			if policy <= 0 {
				policy = 30 * time.Minute
			}
			interval := state.Config.PollInterval
			if interval <= 0 {
				interval = 10 * time.Second
			}
			deadline := time.Now().Add(policy)
			lastStatus := ""
			for {
				remote, err := state.Provider.DescribeInstance(ctx, state.Config, state.Instance.CloudInstanceID)
				if err == nil {
					if remote.Failed {
						return fmt.Errorf(provision.MsgInstanceFailed, remote.Message)
					}
					if remote.Ready {
						state.Remote = remote
						if err := persistEndpoint(ctx, state, remote); err != nil {
							return err
						}
						return nil
					}
					if remote.Status != lastStatus {
						log.Printf("[provision] task %s instance %s status=%s", state.TaskID, state.Instance.CloudInstanceID, remote.Status)
						lastStatus = remote.Status
					}
				} else if !provision.IsRetryable(err) {
					return fmt.Errorf(provision.MsgDescribeFailed, err)
				}
				if time.Now().After(deadline) {
					return fmt.Errorf(provision.MsgWaitTimeout, policy, lastStatus)
				}
				select {
				case <-ctx.Done():
					return ctx.Err()
				case <-time.After(interval):
				}
			}
		},
	}
}

func InitAccount() provision.Step {
	return provision.Step{
		Code:     provision.StepInitAccount,
		Title:    provision.StepTitle(provision.StepInitAccount),
		Optional: true,
		Run: func(context.Context, *provision.RunState) error {
			return provision.SkipStep(provision.SkipReasonInitAccount)
		},
	}
}

func InitSystemAccounts() provision.Step {
	return provision.Step{
		Code:     provision.StepInitSystemAccounts,
		Title:    provision.StepTitle(provision.StepInitSystemAccounts),
		Optional: true,
		Run: func(ctx context.Context, state *provision.RunState) error {
			if state.SystemAccounts == nil || state.Instance == nil {
				return provision.SkipStep(provision.SkipReasonInitSystemAccounts)
			}
			return state.SystemAccounts.InitSystemAccounts(ctx, state.Instance)
		},
	}
}

func InitWhitelist() provision.Step {
	return provision.Step{
		Code:     provision.StepInitWhitelist,
		Title:    provision.StepTitle(provision.StepInitWhitelist),
		Optional: true,
		Run: func(context.Context, *provision.RunState) error {
			return provision.SkipStep(provision.SkipReasonInitWhitelist)
		},
	}
}

func Persist() provision.Step {
	return provision.Step{
		Code:  provision.StepPersistInstance,
		Title: provision.StepTitle(provision.StepPersistInstance),
		Run: func(ctx context.Context, state *provision.RunState) error {
			if state.Remote == nil {
				return provision.ErrRemoteEmpty
			}
			if state.Store == nil {
				return ErrStoreMissing
			}
			remote := state.Remote
			inst := state.Instance
			ip, port := endpointFor(state, remote)
			inst.CloudInstanceID = remote.CloudInstanceID
			inst.IP = ip
			inst.Host = ip
			inst.Port = port
			inst.Zone = remote.Zone
			if remote.Region != "" {
				inst.Region = remote.Region
			}
			if remote.EngineVersion != "" {
				inst.Version = remote.EngineVersion
			}
			inst.Memory = (remote.MemoryMB + 1023) / 1024
			if remote.VolumeGB > 0 {
				inst.StorageGB = remote.VolumeGB
			}
			inst.Status = model.InstanceStatusRunning
			inst.UpdatedTime = time.Now()
			if inst.Network == "" && inst.VpcID != "" {
				inst.Network = model.InstanceNetworkVPC
			}
			if err := state.Store.Update(ctx, inst); err != nil {
				return fmt.Errorf(provision.MsgUpdateInstance, err)
			}
			node := model.InstanceNode{
				InstanceID:  inst.InstanceID,
				NodeName:    inst.InstanceName + "-master",
				IP:          ip,
				Port:        port,
				Role:        model.InstanceNodeRoleMaster,
				Status:      model.InstanceNodeStatusNormal,
				Disk:        inst.StorageGB,
				Version:     inst.Version,
				CreatedTime: time.Now(),
				UpdatedTime: time.Now(),
			}
			if err := state.Store.SaveNodes(ctx, inst.InstanceID, []model.InstanceNode{node}); err != nil {
				return fmt.Errorf(provision.MsgSaveNodes, err)
			}
			return nil
		},
	}
}

var ErrStoreMissing = errors.New("实例存储未初始化")

func persistEndpoint(ctx context.Context, state *provision.RunState, remote *provision.RemoteInstance) error {
	if state.Store == nil {
		return nil
	}
	ip, port := endpointFor(state, remote)
	if ip != "" {
		state.Instance.IP = ip
		state.Instance.Host = ip
	}
	if port > 0 {
		state.Instance.Port = port
	}
	if remote.Zone != "" {
		state.Instance.Zone = remote.Zone
	}
	if remote.Region != "" {
		state.Instance.Region = remote.Region
	}
	if remote.MemoryMB > 0 {
		state.Instance.Memory = remote.MemoryMB
	}
	if remote.VolumeGB > 0 {
		state.Instance.StorageGB = remote.VolumeGB
	}
	if err := state.Store.Update(ctx, state.Instance); err != nil {
		return fmt.Errorf(provision.MsgUpdateEndpoint, err)
	}
	return nil
}

func endpointFor(state *provision.RunState, remote *provision.RemoteInstance) (string, int) {
	ip, port := remote.IP, remote.Port
	if state.Config != nil && state.Config.UsePublicEndpoint && remote.PublicIP != "" && remote.PublicPort > 0 {
		ip, port = remote.PublicIP, remote.PublicPort
	}
	return ip, port
}

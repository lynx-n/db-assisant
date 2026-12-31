package mongodb

import (
	"context"

	cdb "DBAssistant/internal/instance-service/cloud/tencent"
	"encoding/json"
	"fmt"
	"strings"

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

// CreateWorkflow 组装腾讯云 MongoDB 的声明式创建流程。
func (p *Provider) CreateWorkflow() provision.Workflow {
	return provision.Workflow{
		Kind: provision.WorkflowKindCreate,
		Steps: []provision.Step{
			p.validateStep(),
			steps.ResolveConfig(),
			steps.Precheck(),
			p.createInstanceStep(),
			steps.WaitReady(),
			steps.InitAccount(),
			p.initWhitelistStep(),
			steps.InitSystemAccounts(),
			steps.Persist(),
		},
	}
}

func (p *Provider) validateStep() provision.Step {
	common := steps.Validate()
	return provision.Step{
		Code:  provision.StepValidate,
		Title: provision.StepTitle(provision.StepValidate),
		Run: func(ctx context.Context, state *provision.RunState) error {
			if state.Request == nil {
				return provision.ErrContextMissing
			}
			req := state.Request
			mode, err := normalizeDeploymentMode(req.Topology.Mode)
			if err != nil {
				return err
			}
			topology, err := normalizeMongoTopology(req.Topology, mode)
			if err != nil {
				return err
			}
			req.Topology = topology
			if req.AdminPassword == "" {
				password, err := generateMongoPassword(20)
				if err != nil {
					return err
				}
				req.AdminPassword = password
			}
			if err := common.Run(ctx, state); err != nil {
				return err
			}
			state.Instance.AdminAccount = defaultUser
			state.Instance.Port = defaultPort
			state.Instance.DBType = constant.DB_TYPE_MONGODB
			state.Instance.Topology = req.Topology
			state.Instance.DeploymentMode = topology.Mode
			if req.Port == 0 {
				req.Port = defaultPort
			}
			if strings.TrimSpace(req.EngineVersion) == "" {
				req.EngineVersion = "MONGO_60_WT"
			}
			return nil
		},
	}
}

func (p *Provider) createInstanceStep() provision.Step {
	return provision.Step{
		Code:  provision.StepCreateInstance,
		Title: provision.StepTitle(provision.StepCreateInstance),
		Run: func(ctx context.Context, state *provision.RunState) error {
			return p.createInstance(ctx, state)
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

func (p *Provider) createInstance(ctx context.Context, state *provision.RunState) error {
	if state.Config == nil || state.Instance == nil {
		return provision.ErrContextMissing
	}
	cfg := state.Config
	memoryGB := (cfg.Spec.MemoryMB + 1023) / 1024
	if memoryGB <= 0 || cfg.Spec.VolumeGB <= 0 {
		return fmt.Errorf("MongoDB 创建需要内存和磁盘规格")
	}
	if strings.TrimSpace(cfg.Network.SecurityGroupID) == "" {
		return fmt.Errorf("腾讯云 MongoDB 创建必须配置安全组")
	}
	topology := state.Instance.Topology
	mode := topology.Mode
	if mode == "" {
		mode = constant.DEPLOYMENT_MODE_REPLSET
	}
	replicateSetNum := 1
	if mode == constant.DEPLOYMENT_MODE_SHARD {
		replicateSetNum = topology.Count("shard")
	}
	nodeNum := topology.Count("replica")
	if nodeNum <= 0 {
		nodeNum = defaultNodes
	}
	volumeGB := cfg.Spec.VolumeGB
	if state.Request != nil && state.Request.StorageGB > 0 {
		volumeGB = state.Request.StorageGB
	}
	options := state.Request.Options
	if len(options) == 0 {
		options = topology.Options
	}
	payload := map[string]any{
		"Memory":          memoryGB,
		"Volume":          volumeGB,
		"ReplicateSetNum": replicateSetNum,
		"NodeNum":         nodeNum,
		"MongoVersion":    mongoVersion(mongoEngineVersionFromState(state)),
		"MachineCode":     optionString(options, "machineCode", defaultMachine),
		"GoodsNum":        1,
		"ClusterType":     mode,
		"Zone":            cfg.Network.Zone,
		"InstanceName":    state.Instance.InstanceName,
		"Password":        state.Instance.AdminPassword,
	}
	if mode == constant.DEPLOYMENT_MODE_SHARD {
		payload["MongosNum"] = topology.Count("mongos")
		payload["MongosCpu"] = optionInt(options, "mongosCpu", 2)
		payload["MongosMemory"] = optionInt(options, "mongosMemory", 4)
		payload["ConfigServerCpu"] = optionInt(options, "configServerCpu", 1)
		payload["ConfigServerMemory"] = optionInt(options, "configServerMemory", 2)
		payload["ConfigServerVolume"] = optionInt(options, "configServerVolume", 20)
	}
	if cfg.Network.VpcID != "" {
		payload["VpcId"] = cfg.Network.VpcID
		payload["SubnetId"] = cfg.Network.SubnetID
	}
	if cfg.Network.SecurityGroupID != "" {
		payload["SecurityGroup"] = []string{cfg.Network.SecurityGroupID}
	}
	if cfg.Spec.CPU > 0 {
		payload["CpuCore"] = cfg.Spec.CPU
	}
	action := "CreateDBInstanceHour"
	if state.Instance.ChargeType == model.InstanceChargeTypePrepaid {
		action = "CreateDBInstance"
		months := 1
		if state.Request != nil && state.Request.PeriodMonths > 0 {
			months = state.Request.PeriodMonths
		}
		payload["Period"] = months
	}
	raw, err := p.client(cfg).Call(ctx, action, apiVersion, payload)
	if err != nil {
		return err
	}
	var resp struct {
		InstanceIDs []string `json:"InstanceIds"`
	}
	if err := json.Unmarshal(raw, &resp); err != nil {
		return fmt.Errorf("解析 MongoDB 创建结果失败: %w", err)
	}
	if len(resp.InstanceIDs) == 0 {
		return fmt.Errorf("MongoDB 创建未返回实例 ID")
	}
	state.Instance.CloudInstanceID = resp.InstanceIDs[0]
	state.Remote = &provision.RemoteInstance{CloudInstanceID: state.Instance.CloudInstanceID, Status: provision.RemoteStatusCreating}
	if err := state.Store.Update(ctx, state.Instance); err != nil {
		return err
	}
	return nil
}

func (p *Provider) initWhitelistStep() provision.Step {
	return provision.Step{
		Code:     provision.StepInitWhitelist,
		Title:    provision.StepTitle(provision.StepInitWhitelist),
		Optional: true,
		Run: func(ctx context.Context, state *provision.RunState) error {
			if state.Config == nil {
				return provision.ErrContextMissing
			}
			if len(state.Config.Network.WhitelistCIDRs) == 0 {
				return provision.SkipStep(provision.SkipReasonNoSecurityGroup)
			}
			port := state.Config.Port
			if port <= 0 {
				port = defaultPort
			}
			client := cdb.NewClient(state.Config.Credential.SecretID, state.Config.Credential.SecretKey, state.Config.Credential.Region, "vpc", "vpc.tencentcloudapi.com")
			return cdb.EnsureSecurityGroupWhitelist(ctx, client, state.Config.Network.SecurityGroupID, port, state.Config.Network.WhitelistCIDRs, "DBAssistant MongoDB provisioning whitelist")
		},
	}
}

func mongoEngineVersionFromState(state *provision.RunState) string {
	if state.Request != nil {
		return state.Request.EngineVersion
	}
	return ""
}

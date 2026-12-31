package mysql

import (
	tencent "DBAssistant/internal/instance-service/cloud/tencent"
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"DBAssistant/internal/instance-service/provision"
	"DBAssistant/internal/instance-service/provision/steps"
	"DBAssistant/pkg/constant"
)

// Provider 是腾讯云 CDB MySQL 适配器。所有调用都走腾讯云 HTTP API，不依赖 SDK。
type Provider struct {
	// clientFactory 允许测试注入 mock HTTP client；生产环境使用默认实现。
	clientFactory func(cfg *provision.ResolvedConfig) *tencent.Client
}

var _ provision.Provider = (*Provider)(nil)

func New() *Provider { return &Provider{clientFactory: defaultClient} }

func defaultClient(cfg *provision.ResolvedConfig) *tencent.Client {
	return tencent.NewClient(
		cfg.Credential.SecretID,
		cfg.Credential.SecretKey,
		cfg.Credential.Region,
		cdbService,
		cfg.Endpoint,
	)
}

func (p *Provider) Name() string        { return constant.CLOUD_PROVIDER_TENCENT }
func (p *Provider) DisplayName() string { return "腾讯云" }

func (p *Provider) Capabilities() provision.ProviderCapabilities {
	return provision.ProviderCapabilities{
		DBTypes: map[string]provision.DatabaseTypeCapability{
			constant.DB_TYPE_MYSQL: {DisplayName: "MySQL", Default: true},
		},
		Operations: map[provision.OperationType]provision.OperationCapability{
			provision.OperationRestart:           {DisplayName: "重启实例", Async: true},
			provision.OperationScale:             {DisplayName: "变配/扩容", Async: true},
			provision.OperationSwitchMasterSlave: {DisplayName: "主从倒换", Async: true},
			provision.OperationResetRootPassword: {DisplayName: "更新 root 密码", Async: true},
			provision.OperationStop:              {DisplayName: "停止实例", Async: true},
			provision.OperationStart:             {DisplayName: "启动实例", Async: true},
			provision.OperationBackup:            {DisplayName: "手动备份", Async: false},
			provision.OperationRename:            {DisplayName: "修改实例名", Async: false},
			provision.OperationSecurityGroups:    {DisplayName: "调整安全组", Async: true},
		},
	}
}

// CreateStep 返回腾讯云对公共 CreateStep 接口的实现。
// 步骤顺序由公共 Runner 固定，Provider 不能增删或重排。
// CreateWorkflow 把旧的 CreateStep 实现适配为声明式 Workflow，迁移期使用。
func (p *Provider) CreateWorkflow() provision.Workflow {
	return provision.AdaptLegacyProvider(p).CreateWorkflow()
}

// OperationWorkflow 返回该云/数据库支持的公共运维流程。
func (p *Provider) OperationWorkflow(op provision.OperationType) (provision.Workflow, bool) {
	if _, ok := p.Capabilities().Operations[op]; !ok {
		return provision.Workflow{}, false
	}
	return steps.OperationWorkflow(op), true
}

func (p *Provider) CreateStep() provision.CreateStep {
	return &createStep{provider: p}
}

func (p *Provider) client(cfg *provision.ResolvedConfig) *tencent.Client {
	if p.clientFactory != nil {
		return p.clientFactory(cfg)
	}
	return defaultClient(cfg)
}

// DescribeInstance 查询单个 CDB 实例并映射成统一状态。
func (p *Provider) DescribeInstance(ctx context.Context, cfg *provision.ResolvedConfig, cloudInstanceID string) (*provision.RemoteInstance, error) {
	raw, err := p.client(cfg).Call(ctx, actionDescribeDBInstances, cdbVersion, map[string]any{
		"InstanceIds": []string{cloudInstanceID},
	})
	if err != nil {
		return nil, err
	}

	var resp describeDBInstancesResponse
	if err := json.Unmarshal(raw, &resp); err != nil {
		return nil, fmt.Errorf(msgDescribeDecodeFailed, err)
	}
	if len(resp.Items) == 0 {
		return nil, &tencent.APIError{
			Code:          "InvalidParameter.InstanceNotFound",
			Message:       "实例尚未出现在列表中",
			RetryableFlag: true,
		}
	}
	item := resp.Items[0]
	nodes := []provision.RemoteNode{{
		Name:    item.InstanceID + "-master",
		IP:      item.Vip,
		Port:    item.Vport,
		Role:    "master",
		Status:  "running",
		Zone:    item.Zone,
		Version: item.EngineVersion,
		DiskGB:  item.Volume,
	}}
	for name, slave := range map[string]*slaveInfo{"first": item.SlaveInfo.First, "second": item.SlaveInfo.Second} {
		if slave == nil || slave.Vip == "" {
			continue
		}
		port := slave.Vport
		if port == 0 {
			port = item.Vport
		}
		nodes = append(nodes, provision.RemoteNode{
			Name:    item.InstanceID + "-" + name,
			IP:      slave.Vip,
			Port:    port,
			Role:    "slave",
			Status:  "running",
			Zone:    slave.Zone,
			Version: item.EngineVersion,
			DiskGB:  item.Volume,
		})
	}
	remote := &provision.RemoteInstance{
		CloudInstanceID: item.InstanceID,
		InstanceName:    item.InstanceName,
		Status:          statusText(item.Status, item.TaskStatus),
		IP:              item.Vip,
		Port:            item.Vport,
		Zone:            item.Zone,
		Region:          item.Region,
		EngineVersion:   item.EngineVersion,
		MemoryMB:        item.Memory,
		VolumeGB:        item.Volume,
		PublicIP:        publicIP(item),
		PublicPort:      publicPort(item),
		Ready:           item.Status == 1 && item.TaskStatus == 0,
		Failed:          item.Status == 5,
		Nodes:           nodes,
	}
	if remote.Failed {
		remote.Message = "实例处于隔离状态"
	}
	return remote, nil
}

// OpenWanService 开通实例外网访问。仅当配置显式开启 publicAccess 时使用。
func (p *Provider) OpenWanService(ctx context.Context, cfg *provision.ResolvedConfig, cloudInstanceID string) error {
	_, err := p.client(cfg).Call(ctx, actionOpenWanService, cdbVersion, map[string]any{
		"InstanceId": cloudInstanceID,
	})
	if err != nil {
		return fmt.Errorf(msgOpenWanFailed, err)
	}
	return nil
}

func publicIP(item instanceInfo) string {
	if item.WanStatus == 1 {
		return item.WanDomain
	}
	return ""
}

func publicPort(item instanceInfo) int {
	if item.WanStatus == 1 {
		return item.WanPort
	}
	return 0
}

// DeleteInstance 先隔离再下线，尽量保证创建失败后不继续计费。
func (p *Provider) DeleteInstance(ctx context.Context, cfg *provision.ResolvedConfig, cloudInstanceID string) error {
	if cloudInstanceID == "" {
		return nil
	}
	client := p.client(cfg)

	var isolateErr error
	for attempt := 0; attempt < 12; attempt++ {
		_, isolateErr = client.Call(ctx, actionIsolateDBInstance, cdbVersion, map[string]any{
			"InstanceId": cloudInstanceID,
		})
		if isolateErr == nil {
			break
		}
		if !isRetryableDeleteError(isolateErr) {
			return fmt.Errorf(msgIsolateFailed, isolateErr)
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(5 * time.Second):
		}
	}
	if isolateErr != nil {
		return fmt.Errorf(msgIsolateFailed, isolateErr)
	}

	// 等待实例进入隔离状态后再下线，腾讯云要求 Status=5。
	deadline := time.Now().Add(2 * time.Minute)
	for {
		remote, err := p.DescribeInstance(ctx, cfg, cloudInstanceID)
		if err == nil && remote.Status == provision.RemoteStatusIsolated {
			break
		}
		if time.Now().After(deadline) {
			return fmt.Errorf(msgIsolateTimeout, cloudInstanceID)
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(5 * time.Second):
		}
	}

	if _, err := client.Call(ctx, actionOfflineIsolatedInstances, cdbVersion, map[string]any{
		"InstanceIds": []string{cloudInstanceID},
	}); err != nil {
		// 已经不存在视为成功。
		if strings.Contains(strings.ToLower(err.Error()), "not found") {
			return nil
		}
		return fmt.Errorf(msgOfflineFailed, err)
	}
	return nil
}

func isRetryableDeleteError(err error) bool {
	apiErr, ok := err.(*tencent.APIError)
	if !ok {
		return false
	}
	if apiErr.Retryable() {
		return true
	}
	code := strings.ToLower(apiErr.Code)
	return strings.Contains(code, "statusconflict") || strings.Contains(code, "operating")
}

func statusText(status, taskStatus int) string {
	if status == 1 && taskStatus != 0 {
		return provision.RemoteStatusTaskRunning
	}
	switch status {
	case 0:
		return provision.RemoteStatusCreating
	case 1:
		return provision.RemoteStatusRunning
	case 4:
		return provision.RemoteStatusIsolating
	case 5:
		return provision.RemoteStatusIsolated
	default:
		return fmt.Sprintf(msgUnknownStatus, status)
	}
}

type describeDBInstancesResponse struct {
	TotalCount int            `json:"TotalCount"`
	Items      []instanceInfo `json:"Items"`
}

type instanceInfo struct {
	InstanceID    string     `json:"InstanceId"`
	InstanceName  string     `json:"InstanceName"`
	Status        int        `json:"Status"`
	TaskStatus    int        `json:"TaskStatus"`
	Vip           string     `json:"Vip"`
	Vport         int        `json:"Vport"`
	Zone          string     `json:"Zone"`
	Region        string     `json:"Region"`
	Memory        int        `json:"Memory"`
	Volume        int        `json:"Volume"`
	EngineVersion string     `json:"EngineVersion"`
	UniqVpcID     string     `json:"UniqVpcId"`
	UniqSubnetID  string     `json:"UniqSubnetId"`
	WanStatus     int        `json:"WanStatus"`
	WanDomain     string     `json:"WanDomain"`
	WanPort       int        `json:"WanPort"`
	PayType       int        `json:"PayType"`
	CreateTime    string     `json:"CreateTime"`
	SlaveInfo     slaveInfos `json:"SlaveInfo"`
}

type slaveInfos struct {
	First  *slaveInfo `json:"First"`
	Second *slaveInfo `json:"Second"`
}

type slaveInfo struct {
	Vip    string `json:"Vip"`
	Vport  int    `json:"Vport"`
	Zone   string `json:"Zone"`
	Region string `json:"Region"`
}

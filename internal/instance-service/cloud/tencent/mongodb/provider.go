package mongodb

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"math/big"
	"net"
	"strconv"
	"strings"

	cdb "DBAssistant/internal/instance-service/cloud/tencent"
	model "DBAssistant/internal/instance-service/models"
	"DBAssistant/internal/instance-service/provision"
	"DBAssistant/internal/instance-service/provision/steps"
	"DBAssistant/pkg/constant"
)

const (
	serviceName    = "mongodb"
	apiVersion     = "2019-07-25"
	endpoint       = "mongodb.tencentcloudapi.com"
	defaultUser    = "mongouser"
	defaultPort    = 27017
	defaultNodes   = 3
	defaultMachine = "GE.LD.T2"
)

type Provider struct {
	clientFactory func(*provision.ResolvedConfig) *cdb.Client
}

func New() *Provider { return &Provider{} }

func (p *Provider) Name() string        { return constant.CLOUD_PROVIDER_TENCENT }
func (p *Provider) DisplayName() string { return "腾讯云 MongoDB" }

func (p *Provider) Capabilities() provision.ProviderCapabilities {
	return provision.ProviderCapabilities{
		DBTypes: map[string]provision.DatabaseTypeCapability{
			constant.DB_TYPE_MONGODB: {DisplayName: "MongoDB", Default: true},
		},
		DeploymentModes: map[string]provision.DeploymentModeCapability{
			constant.DEPLOYMENT_MODE_REPLSET: {
				DisplayName:    "副本集",
				Description:    "三节点起的高可用副本集",
				Default:        true,
				RequiredGroups: []string{"replica"},
			},
			constant.DEPLOYMENT_MODE_SHARD: {
				DisplayName:    "分片集",
				Description:    "分片 + 副本集 + Mongos + ConfigServer",
				RequiredGroups: []string{"shard", "replica", "mongos", "config"},
			},
		},
		EngineVersions: map[string]provision.EngineVersionCapability{
			"6.0": {DisplayName: "MongoDB 6.0", Default: true},
			"5.0": {DisplayName: "MongoDB 5.0"},
			"4.4": {DisplayName: "MongoDB 4.4"},
			"7.0": {DisplayName: "MongoDB 7.0"},
			"8.0": {DisplayName: "MongoDB 8.0"},
		},
		OptionKeys: map[string]provision.OptionSpec{
			"machineCode":        {Type: provision.OptionTypeString, Default: defaultMachine},
			"mongosCpu":          {Type: provision.OptionTypeInt, Default: int64(2), Min: int64Ptr(1), Max: int64Ptr(64)},
			"mongosMemory":       {Type: provision.OptionTypeInt, Default: int64(4), Min: int64Ptr(1), Max: int64Ptr(256)},
			"configServerCpu":    {Type: provision.OptionTypeInt, Default: int64(1), Min: int64Ptr(1), Max: int64Ptr(32)},
			"configServerMemory": {Type: provision.OptionTypeInt, Default: int64(2), Min: int64Ptr(1), Max: int64Ptr(64)},
			"configServerVolume": {Type: provision.OptionTypeInt, Default: int64(20), Min: int64Ptr(20), Max: int64Ptr(1000)},
		},
		Operations: map[provision.OperationType]provision.OperationCapability{
			provision.OperationRestart:           {DisplayName: "重启节点", Async: true},
			provision.OperationScale:             {DisplayName: "变配", Async: true},
			provision.OperationResetRootPassword: {DisplayName: "重置管理员密码", Async: true},
			provision.OperationRename:            {DisplayName: "修改实例名", Async: false},
		},
	}
}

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

func (p *Provider) CreateStep() provision.CreateStep { return &createStep{provider: p} }

func (p *Provider) client(cfg *provision.ResolvedConfig) *cdb.Client {
	if p.clientFactory != nil {
		return p.clientFactory(cfg)
	}
	return cdb.NewClient(cfg.Credential.SecretID, cfg.Credential.SecretKey, cfg.Credential.Region, serviceName, endpoint)
}

func (p *Provider) DescribeInstance(ctx context.Context, cfg *provision.ResolvedConfig, cloudInstanceID string) (*provision.RemoteInstance, error) {
	raw, err := p.client(cfg).Call(ctx, "DescribeDBInstances", apiVersion, map[string]any{
		"InstanceIds": []string{cloudInstanceID},
	})
	if err != nil {
		return nil, err
	}
	var resp struct {
		Items []instanceInfo `json:"InstanceDetails"`
		List  []instanceInfo `json:"InstanceList"`
	}
	if err := json.Unmarshal(raw, &resp); err != nil {
		return nil, fmt.Errorf("解析 MongoDB 实例失败: %w", err)
	}
	if len(resp.Items) == 0 {
		resp.Items = resp.List
	}
	if len(resp.Items) == 0 {
		return &provision.RemoteInstance{Status: "not_found"}, nil
	}
	item := resp.Items[0]
	ip := firstIP(item.Vip)
	status := mapStatus(item.Status)
	remote := &provision.RemoteInstance{
		CloudInstanceID: item.InstanceID,
		InstanceName:    item.InstanceName,
		Status:          status,
		IP:              ip,
		Port:            item.Vport,
		PublicIP:        item.WanDomain,
		PublicPort:      item.WanPort,
		Zone:            item.Zone,
		Region:          item.Region,
		EngineVersion:   item.MongoVersion,
		Topology:        topologyFromItem(item),
		MemoryMB:        item.Memory,
		VolumeGB:        item.Volume / 1024,
		Ready:           item.Status == 2,
		Failed:          item.Status == -2 || item.Status == -3,
	}
	if remote.Ready {
		if nodes, nodeErr := p.nodes(ctx, cfg, cloudInstanceID); nodeErr == nil {
			remote.Nodes = nodes
		}
	}
	return remote, nil
}

func (p *Provider) DeleteInstance(ctx context.Context, cfg *provision.ResolvedConfig, cloudInstanceID string) error {
	if cloudInstanceID == "" {
		return nil
	}
	_, err := p.client(cfg).Call(ctx, "IsolateDBInstance", apiVersion, map[string]any{"InstanceId": cloudInstanceID})
	if err != nil {
		return fmt.Errorf("隔离 MongoDB 实例失败: %w", err)
	}
	// 与 CDB 行为保持一致：隔离进入回收站，由云侧保留策略最终删除。
	return nil
}

type createStep struct {
	provision.BaseCreateStep
	provider *Provider
}

func (s *createStep) Validate(ctx context.Context, c *provision.Context) error {
	if c.Request == nil {
		return provision.ErrContextMissing
	}
	mode, err := normalizeDeploymentMode(c.Request.Topology.Mode)
	if err != nil {
		return err
	}
	topology, err := normalizeMongoTopology(c.Request.Topology, mode)
	if err != nil {
		return err
	}
	c.Request.Topology = topology
	mode = topology.Mode
	generated := false
	if c.Request != nil && c.Request.AdminPassword == "" {
		password, err := generateMongoPassword(20)
		if err != nil {
			return err
		}
		c.Request.AdminPassword = password
		generated = true
	}
	if err := s.BaseCreateStep.Validate(ctx, c); err != nil {
		return err
	}
	if generated {
		c.Instance.AdminPassword = c.Request.AdminPassword
	}
	c.Instance.AdminAccount = defaultUser
	c.Instance.Port = defaultPort
	c.Instance.DBType = constant.DB_TYPE_MONGODB
	c.Instance.Topology = c.Request.Topology
	c.Instance.DeploymentMode = mode
	if c.Request.Port == 0 {
		c.Request.Port = defaultPort
	}
	if strings.TrimSpace(c.Request.EngineVersion) == "" {
		c.Request.EngineVersion = "MONGO_60_WT"
	}
	return nil
}

func (s *createStep) InitWhitelist(ctx context.Context, c *provision.Context) error {
	if c == nil || c.Config == nil {
		return provision.ErrContextMissing
	}
	if len(c.Config.Network.WhitelistCIDRs) == 0 {
		return provision.SkipStep(provision.SkipReasonNoSecurityGroup)
	}
	port := c.Config.Port
	if port <= 0 {
		port = defaultPort
	}
	client := cdb.NewClient(c.Config.Credential.SecretID, c.Config.Credential.SecretKey, c.Config.Credential.Region, "vpc", "vpc.tencentcloudapi.com")
	return cdb.EnsureSecurityGroupWhitelist(ctx, client, c.Config.Network.SecurityGroupID, port, c.Config.Network.WhitelistCIDRs, "DBAssistant MongoDB provisioning whitelist")
}

func (s *createStep) Create(ctx context.Context, c *provision.Context) error {
	if c.Config == nil || c.Instance == nil {
		return provision.ErrContextMissing
	}
	memoryGB := (c.Config.Spec.MemoryMB + 1023) / 1024
	if memoryGB <= 0 || c.Config.Spec.VolumeGB <= 0 {
		return fmt.Errorf("MongoDB 创建需要内存和磁盘规格")
	}
	if strings.TrimSpace(c.Config.Network.SecurityGroupID) == "" {
		return fmt.Errorf("腾讯云 MongoDB 创建必须配置安全组")
	}
	topology := c.Instance.Topology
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
	volumeGB := c.Config.Spec.VolumeGB
	if c.Request != nil && c.Request.StorageGB > 0 {
		volumeGB = c.Request.StorageGB
	}
	options := c.Request.Options
	if len(options) == 0 {
		options = topology.Options
	}
	payload := map[string]any{
		"Memory":          memoryGB,
		"Volume":          volumeGB,
		"ReplicateSetNum": replicateSetNum,
		"NodeNum":         nodeNum,
		"MongoVersion":    mongoVersion(mongoEngineVersion(c)),
		"MachineCode":     optionString(options, "machineCode", defaultMachine),
		"GoodsNum":        1,
		"ClusterType":     mode,
		"Zone":            c.Config.Network.Zone,
		"InstanceName":    c.Instance.InstanceName,
		"Password":        c.Instance.AdminPassword,
	}
	if mode == constant.DEPLOYMENT_MODE_SHARD {
		payload["MongosNum"] = topology.Count("mongos")
		payload["MongosCpu"] = optionInt(options, "mongosCpu", 2)
		payload["MongosMemory"] = optionInt(options, "mongosMemory", 4)
		payload["ConfigServerCpu"] = optionInt(options, "configServerCpu", 1)
		payload["ConfigServerMemory"] = optionInt(options, "configServerMemory", 2)
		payload["ConfigServerVolume"] = optionInt(options, "configServerVolume", 20)
	}
	if c.Config.Network.VpcID != "" {
		payload["VpcId"] = c.Config.Network.VpcID
		payload["SubnetId"] = c.Config.Network.SubnetID
	}
	if c.Config.Network.SecurityGroupID != "" {
		payload["SecurityGroup"] = []string{c.Config.Network.SecurityGroupID}
	}
	if c.Config.Spec.CPU > 0 {
		payload["CpuCore"] = c.Config.Spec.CPU
	}
	action := "CreateDBInstanceHour"
	if c.Instance.ChargeType == model.InstanceChargeTypePrepaid {
		action = "CreateDBInstance"
		months := 1
		if c.Request != nil && c.Request.PeriodMonths > 0 {
			months = c.Request.PeriodMonths
		}
		payload["Period"] = months
	}
	raw, err := s.provider.client(c.Config).Call(ctx, action, apiVersion, payload)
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
	c.Instance.CloudInstanceID = resp.InstanceIDs[0]
	c.Remote = &provision.RemoteInstance{CloudInstanceID: c.Instance.CloudInstanceID, Status: provision.RemoteStatusCreating}
	if err := c.Store.Update(ctx, c.Instance); err != nil {
		return err
	}
	return nil
}

type instanceInfo struct {
	InstanceID        string `json:"InstanceId"`
	InstanceName      string `json:"InstanceName"`
	Status            int    `json:"Status"`
	MongoVersion      string `json:"MongoVersion"`
	ClusterType       int    `json:"ClusterType"`
	ReplicateSetNum   int    `json:"ReplicateSetNum"`
	ReplicationSetNum int    `json:"ReplicationSetNum"`
	NodeNum           int    `json:"NodeNum"`
	MongosNum         int    `json:"MongosNum"`
	MongosNodeNum     int    `json:"MongosNodeNum"`
	ReplicaSets       []struct {
		SecondaryNum int `json:"SecondaryNum"`
	} `json:"ReplicaSets"`
	Vip       string `json:"Vip"`
	Vport     int    `json:"Vport"`
	WanDomain string `json:"WanDomain"`
	WanPort   int    `json:"WanPort"`
	Memory    int    `json:"Memory"`
	Volume    int    `json:"Volume"`
	Zone      string `json:"Zone"`
	Region    string `json:"Region"`
}

func firstNonZero(values ...int) int {
	for _, value := range values {
		if value != 0 {
			return value
		}
	}
	return 0
}

func int64Ptr(value int64) *int64 { return &value }

func optionString(options map[string]any, key, fallback string) string {
	if value, ok := options[key].(string); ok && strings.TrimSpace(value) != "" {
		return value
	}
	return fallback
}

func optionInt(options map[string]any, key string, fallback int) int {
	switch value := options[key].(type) {
	case int:
		return value
	case int64:
		return int(value)
	case float64:
		return int(value)
	default:
		return fallback
	}
}

func nodeCount(item instanceInfo) int {
	if item.NodeNum > 0 {
		return item.NodeNum
	}
	if len(item.ReplicaSets) > 0 && item.ReplicaSets[0].SecondaryNum > 0 {
		return item.ReplicaSets[0].SecondaryNum + 1
	}
	return 0
}

func normalizeMongoTopology(topology model.Topology, mode string) (model.Topology, error) {
	if topology.Groups == nil {
		topology.Groups = map[string]model.NodeGroup{}
	}
	topology.Mode = mode
	if mode == constant.DEPLOYMENT_MODE_REPLSET {
		replica := topology.Group("replica")
		if replica.Count <= 0 {
			replica.Count = defaultNodes
		}
		if replica.Count < 3 {
			return model.Topology{}, fmt.Errorf("MongoDB 副本集至少需要 3 个节点")
		}
		topology.Groups = map[string]model.NodeGroup{"replica": replica}
		return topology, nil
	}
	replica := topology.Group("replica")
	if replica.Count <= 0 {
		replica.Count = defaultNodes
	}
	if replica.Count < 3 {
		return model.Topology{}, fmt.Errorf("MongoDB 每分片副本集至少需要 3 个节点")
	}
	shard := topology.Group("shard")
	if shard.Count <= 0 {
		shard.Count = 2
	}
	mongos := topology.Group("mongos")
	if mongos.Count <= 0 {
		mongos.Count = 3
	}
	if mongos.Count < 3 {
		return model.Topology{}, fmt.Errorf("MongoDB Mongos 至少需要 3 个")
	}
	config := topology.Group("config")
	if config.Count <= 0 {
		config.Count = 3
	}
	topology.Groups["shard"] = shard
	topology.Groups["replica"] = replica
	topology.Groups["mongos"] = mongos
	topology.Groups["config"] = config
	return topology, nil
}

func topologyFromItem(item instanceInfo) model.Topology {
	mode := deploymentMode(item.ClusterType)
	groups := map[string]model.NodeGroup{"replica": {Count: nodeCount(item)}}
	if mode == constant.DEPLOYMENT_MODE_SHARD {
		groups["shard"] = model.NodeGroup{Count: firstNonZero(item.ReplicationSetNum, item.ReplicateSetNum)}
		groups["mongos"] = model.NodeGroup{Count: firstNonZero(item.MongosNodeNum, item.MongosNum)}
		groups["config"] = model.NodeGroup{Count: 3}
	}
	return model.Topology{Mode: mode, Groups: groups}
}

func normalizeDeploymentMode(mode string) (string, error) {
	mode = strings.ToUpper(strings.TrimSpace(mode))
	if mode == "" {
		return constant.DEPLOYMENT_MODE_REPLSET, nil
	}
	switch mode {
	case constant.DEPLOYMENT_MODE_REPLSET, constant.DEPLOYMENT_MODE_SHARD:
		return mode, nil
	default:
		return "", fmt.Errorf("不支持的 MongoDB 部署形态: %s", mode)
	}
}

func deploymentMode(clusterType int) string {
	if clusterType == 1 {
		return constant.DEPLOYMENT_MODE_SHARD
	}
	return constant.DEPLOYMENT_MODE_REPLSET
}

func firstIP(vip string) string {
	if index := strings.Index(vip, ";"); index >= 0 {
		return vip[:index]
	}
	return vip
}

func mapStatus(status int) string {
	switch status {
	case 0:
		return provision.RemoteStatusCreating
	case 1:
		return provision.RemoteStatusTaskRunning
	case 2:
		return provision.RemoteStatusRunning
	case -2, -3:
		return provision.RemoteStatusIsolated
	default:
		return fmt.Sprintf("unknown(%d)", status)
	}
}

func mongoEngineVersion(c *provision.Context) string {
	if c.Request != nil && strings.TrimSpace(c.Request.EngineVersion) != "" {
		return c.Request.EngineVersion
	}
	return c.Config.Spec.EngineVersion
}

func mongoVersion(version string) string {
	version = strings.TrimSpace(version)
	if strings.HasPrefix(strings.ToUpper(version), "MONGO_") {
		return version
	}
	switch version {
	case "8.0":
		return "MONGO_80_WT"
	case "7.0":
		return "MONGO_70_WT"
	case "6.0":
		return "MONGO_60_WT"
	case "5.0":
		return "MONGO_50_WT"
	case "4.4":
		return "MONGO_44_WT"
	case "4.2":
		return "MONGO_42_WT"
	case "4.0":
		return "MONGO_40_WT"
	default:
		return "MONGO_60_WT"
	}
}

func generateMongoPassword(length int) (string, error) {
	const alphabet = "abcdefghijkmnopqrstuvwxyzABCDEFGHJKLMNPQRSTUVWXYZ23456789_#!"
	const special = "_#!"
	if length < 8 {
		length = 8
	}
	var b strings.Builder
	// 保证至少包含大写、小写、数字和特殊字符中的三类。
	classes := []string{
		"abcdefghijkmnopqrstuvwxyz",
		"ABCDEFGHJKLMNPQRSTUVWXYZ",
		"23456789",
		special,
	}
	for _, class := range classes {
		n, err := rand.Int(rand.Reader, big.NewInt(int64(len(class))))
		if err != nil {
			return "", err
		}
		b.WriteByte(class[n.Int64()])
	}
	for i := b.Len(); i < length; i++ {
		n, err := rand.Int(rand.Reader, big.NewInt(int64(len(alphabet))))
		if err != nil {
			return "", err
		}
		b.WriteByte(alphabet[n.Int64()])
	}
	return b.String(), nil
}

func (p *Provider) ExecuteOperation(ctx context.Context, cfg *provision.ResolvedConfig, cloudInstanceID string, req provision.OperationRequest) (*provision.OperationResult, error) {
	client := p.client(cfg)
	switch req.Type {
	case provision.OperationRename:
		if strings.TrimSpace(req.InstanceName) == "" {
			return nil, fmt.Errorf("实例名不能为空")
		}
		_, err := client.Call(ctx, "RenameInstance", apiVersion, map[string]any{
			"InstanceId": cloudInstanceID,
			"NewName":    req.InstanceName,
		})
		return &provision.OperationResult{Message: "实例名已修改"}, err
	case provision.OperationResetRootPassword:
		if req.Password == "" {
			return nil, fmt.Errorf("新密码不能为空")
		}
		_, err := client.Call(ctx, "ResetDBInstancePassword", apiVersion, map[string]any{
			"InstanceId": cloudInstanceID,
			"UserName":   defaultUser,
			"Password":   req.Password,
		})
		return &provision.OperationResult{Message: "密码已重置"}, err
	case provision.OperationScale:
		payload := map[string]any{"InstanceId": cloudInstanceID}
		if req.MemoryMB > 0 {
			payload["Memory"] = (req.MemoryMB + 1023) / 1024
		}
		if req.StorageGB > 0 {
			payload["Volume"] = req.StorageGB
		}
		if req.CPU > 0 {
			payload["Cpu"] = req.CPU
		}
		raw, err := client.Call(ctx, "ModifyDBInstanceSpec", apiVersion, payload)
		if err != nil {
			return nil, err
		}
		return &provision.OperationResult{AsyncRequestID: flowID(raw), Message: "变配已提交"}, nil
	case provision.OperationRestart:
		nodeIDs, err := p.nodeIDs(ctx, cfg, cloudInstanceID)
		if err != nil {
			return nil, err
		}
		if len(nodeIDs) == 0 {
			return nil, fmt.Errorf("没有可重启的 MongoDB 节点")
		}
		raw, err := client.Call(ctx, "RestartNodes", apiVersion, map[string]any{
			"InstanceId": cloudInstanceID,
			"NodeIds":    nodeIDs,
		})
		if err != nil {
			return nil, err
		}
		return &provision.OperationResult{AsyncRequestID: flowID(raw), Message: "重启已提交"}, nil
	default:
		return nil, fmt.Errorf("MongoDB 不支持该操作: %s", req.Type)
	}
}

func (p *Provider) WaitOperation(context.Context, *provision.ResolvedConfig, string) error {
	// MongoDB 的变配/重启是云侧异步任务，当前由实例状态同步确认最终状态。
	return nil
}

type nodeProperty struct {
	Address  string `json:"Address"`
	NodeName string `json:"NodeName"`
	Role     string `json:"Role"`
	Status   string `json:"Status"`
	Zone     string `json:"Zone"`
}

func (p *Provider) nodes(ctx context.Context, cfg *provision.ResolvedConfig, cloudInstanceID string) ([]provision.RemoteNode, error) {
	raw, err := p.client(cfg).Call(ctx, "DescribeDBInstanceNodeProperty", apiVersion, map[string]any{"InstanceId": cloudInstanceID})
	if err != nil {
		return nil, err
	}
	var resp struct {
		ReplicateSets []struct {
			Nodes []nodeProperty `json:"Nodes"`
		} `json:"ReplicateSets"`
		Mongos []nodeProperty `json:"Mongos"`
	}
	if err := json.Unmarshal(raw, &resp); err != nil {
		return nil, err
	}
	result := make([]provision.RemoteNode, 0)
	appendNode := func(node nodeProperty) {
		if node.NodeName == "" && node.Address == "" {
			return
		}
		host, port := splitAddress(node.Address)
		result = append(result, provision.RemoteNode{
			Name: node.NodeName, IP: host, Port: port,
			Role: node.Role, Status: node.Status, Zone: node.Zone,
		})
	}
	for _, set := range resp.ReplicateSets {
		for _, node := range set.Nodes {
			appendNode(node)
		}
	}
	for _, node := range resp.Mongos {
		appendNode(node)
	}
	return result, nil
}

func (p *Provider) nodeIDs(ctx context.Context, cfg *provision.ResolvedConfig, cloudInstanceID string) ([]string, error) {
	nodes, err := p.nodes(ctx, cfg, cloudInstanceID)
	if err != nil {
		return nil, err
	}
	result := make([]string, 0, len(nodes))
	for _, node := range nodes {
		if node.Name != "" {
			result = append(result, node.Name)
		}
	}
	return result, nil
}

func splitAddress(address string) (string, int) {
	if address == "" {
		return "", 0
	}
	host, portText, err := net.SplitHostPort(address)
	if err != nil {
		return address, 0
	}
	port, _ := strconv.Atoi(portText)
	return host, port
}

func flowID(raw json.RawMessage) string {
	var resp struct {
		FlowID int64 `json:"FlowId"`
	}
	_ = json.Unmarshal(raw, &resp)
	if resp.FlowID == 0 {
		return ""
	}
	return fmt.Sprintf("%d", resp.FlowID)
}

var (
	_ provision.Provider         = (*Provider)(nil)
	_ provision.InstanceOperator = (*Provider)(nil)
)

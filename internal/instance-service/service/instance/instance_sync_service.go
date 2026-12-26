package instance

import (
	"context"
	"errors"
	"fmt"
	"time"

	cloudconfig "DBAssistant/internal/instance-service/config"
	model "DBAssistant/internal/instance-service/models"
	"DBAssistant/internal/instance-service/provision"
	"DBAssistant/internal/instance-service/repository"
	"DBAssistant/pkg/constant"
)

var ErrSyncRemoteEmpty = errors.New("云上实例查询结果为空")

// ProviderConfigLoader 是同步功能对配置解析的最小依赖。
// cloudconfig.Resolver 实现它；测试可注入 fake。
type ProviderConfigLoader interface {
	Load(ctx context.Context, provider string) (*provision.ResolvedConfig, error)
}

// SyncService 把云控制台上的变更同步回平台元数据。
// 所有云共用 Provider.DescribeInstance，不写死腾讯云。
type SyncService interface {
	SyncInstance(ctx context.Context, instanceID string) (*model.Instance, error)
}

type instanceSyncService struct {
	instances repository.InstanceRepository
	registry  *provision.Registry
	loader    ProviderConfigLoader
}

func NewSyncService(
	registry *provision.Registry,
	loader ProviderConfigLoader,
	instances repository.InstanceRepository,
) SyncService {
	return &instanceSyncService{
		instances: instances,
		registry:  registry,
		loader:    loader,
	}
}

func (s *instanceSyncService) SyncInstance(ctx context.Context, instanceID string) (*model.Instance, error) {
	inst, err := s.instances.GetInstanceByInstanceID(instanceID)
	if err != nil {
		return nil, err
	}
	if inst == nil {
		return nil, constant.ErrInstanceNotFound
	}
	if inst.CloudInstanceID == "" {
		return nil, fmt.Errorf("%w: %s 没有云上 ID", constant.ErrInstanceCloudSyncUnsupported, instanceID)
	}
	providerName := cloudconfig.NormalizeProvider(inst.CloudProvider)
	if providerName == "" || providerName == "local" {
		return nil, fmt.Errorf("%w: %s", constant.ErrInstanceCloudSyncUnsupported, instanceID)
	}
	provider, ok := s.registry.Get(providerName, inst.DBType)
	if !ok {
		return nil, fmt.Errorf("%w: %s", constant.ErrCloudProviderSyncUnsupported, inst.CloudProvider)
	}
	cfg, err := s.loader.Load(ctx, providerName)
	if err != nil {
		return nil, err
	}
	remote, err := provider.DescribeInstance(ctx, cfg, inst.CloudInstanceID)
	if err != nil {
		return nil, err
	}
	if remote == nil {
		return nil, fmt.Errorf("%w: %s", ErrSyncRemoteEmpty, inst.CloudInstanceID)
	}
	if remote.CloudInstanceID != "" {
		inst.CloudInstanceID = remote.CloudInstanceID
	}

	endpointIP, endpointPort := remote.IP, remote.Port
	if cfg.UsePublicEndpoint && remote.PublicIP != "" && remote.PublicPort > 0 {
		endpointIP, endpointPort = remote.PublicIP, remote.PublicPort
	}
	if remote.Status != "" {
		inst.Status = remote.Status
	}
	if endpointIP != "" {
		inst.IP = endpointIP
		inst.Host = endpointIP
	}
	if endpointPort > 0 {
		inst.Port = endpointPort
	}
	if remote.Zone != "" {
		inst.Zone = remote.Zone
	}
	if remote.Region != "" {
		inst.Region = remote.Region
	}
	if remote.EngineVersion != "" {
		inst.Version = remote.EngineVersion
	}
	if remote.Topology.Mode != "" {
		inst.Topology = remote.Topology
		inst.DeploymentMode = remote.Topology.Mode
	}
	if remote.MemoryMB > 0 {
		inst.Memory = (remote.MemoryMB + 1023) / 1024
	}
	if remote.VolumeGB > 0 {
		inst.StorageGB = remote.VolumeGB
	}
	inst.UpdatedTime = time.Now()
	if err := s.instances.UpdateInstance(inst); err != nil {
		return nil, err
	}

	if len(remote.Nodes) > 0 {
		nodes := make([]model.InstanceNode, 0, len(remote.Nodes))
		for _, node := range remote.Nodes {
			nodes = append(nodes, model.InstanceNode{
				InstanceID:  instanceID,
				NodeName:    node.Name,
				IP:          node.IP,
				Port:        node.Port,
				Role:        node.Role,
				Status:      node.Status,
				Disk:        node.DiskGB,
				Version:     node.Version,
				UpdatedTime: time.Now(),
			})
		}
		if err := s.instances.SaveNodes(instanceID, nodes); err != nil {
			return nil, err
		}
		return inst, nil
	}

	nodes, err := s.instances.GetInstanceNodes(instanceID)
	if err != nil {
		return nil, err
	}
	if len(nodes) == 0 {
		nodes = []model.InstanceNode{{
			InstanceID: instanceID,
			NodeName:   inst.InstanceName + "-master",
			Role:       model.InstanceNodeRoleMaster,
		}}
	}
	updated := false
	for i := range nodes {
		if nodes[i].Role != model.InstanceNodeRoleMaster && i != 0 {
			continue
		}
		if endpointIP != "" {
			nodes[i].IP = endpointIP
		}
		if endpointPort > 0 {
			nodes[i].Port = endpointPort
		}
		nodes[i].Status = model.InstanceNodeStatusNormal
		nodes[i].UpdatedTime = time.Now()
		updated = true
		break
	}
	if !updated && len(nodes) > 0 {
		if endpointIP != "" {
			nodes[0].IP = endpointIP
		}
		if endpointPort > 0 {
			nodes[0].Port = endpointPort
		}
		nodes[0].UpdatedTime = time.Now()
	}
	if err := s.instances.SaveNodes(instanceID, nodes); err != nil {
		return nil, err
	}
	return inst, nil
}

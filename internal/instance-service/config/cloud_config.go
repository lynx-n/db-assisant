package config

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"sort"
	"strings"
	"time"

	model "DBAssistant/internal/instance-service/models"
	"DBAssistant/internal/instance-service/provision"
	"DBAssistant/internal/instance-service/repository"
	"DBAssistant/pkg/constant"
)

// Resolver 从 t_db_sys_config 读取云厂商配置。
// 一个 provider 一条 config_model=cloud_provider 的记录，config_code=cloud_provider_<provider>。
type Resolver struct {
	repo repository.SysConfigRepository
}

func NewResolver() *Resolver {
	return &Resolver{repo: repository.NewSysConfigRepository()}
}

func NewResolverWithRepository(repo repository.SysConfigRepository) *Resolver {
	return &Resolver{repo: repo}
}

// NormalizeProvider 兼容页面/调用方传入的简称。
func NormalizeProvider(name string) string {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "":
		return ""
	case "tencent", constant.CLOUD_PROVIDER_TENCENT, "qcloud", "腾讯云":
		return constant.CLOUD_PROVIDER_TENCENT
	case constant.CLOUD_PROVIDER_ALIYUN, "ali", "alibabacloud", "阿里云":
		return constant.CLOUD_PROVIDER_ALIYUN
	case constant.CLOUD_PROVIDER_VOLCENGINE, "volc", "火山云", "火山引擎":
		return constant.CLOUD_PROVIDER_VOLCENGINE
	case constant.CLOUD_PROVIDER_AWS, "amazon", "亚马逊云":
		return constant.CLOUD_PROVIDER_AWS
	default:
		return strings.ToLower(strings.TrimSpace(name))
	}
}

func (r *Resolver) Resolve(_ context.Context, req *model.CreateInstanceRequest) (*provision.ResolvedConfig, error) {
	provider := NormalizeProvider(req.CloudProvider)
	if provider == "" {
		return nil, constant.ErrCloudProviderNotSupport
	}

	cfg, err := r.load(provider)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(cfg.SecretID) == "" || strings.TrimSpace(cfg.SecretKey) == "" {
		return nil, fmt.Errorf(msgAKSKMissing, provider)
	}

	region := firstNonEmpty(req.Region, cfg.Region)
	zone := firstNonEmpty(req.Zone, cfg.Zone)
	vpcID := cfg.VpcID
	subnetID := cfg.SubnetID
	if req.NetworkID != "" {
		// 高级覆盖：当前约定 networkID 即子网 ID，VPC 仍从配置管理取。
		subnetID = req.NetworkID
	}
	if (vpcID == "") != (subnetID == "") {
		return nil, fmt.Errorf(msgNetworkIncomplete, vpcID, subnetID)
	}

	spec, err := resolveSpec(cfg, req.Spec)
	if err != nil {
		return nil, err
	}
	engineVersion := firstNonEmpty(req.EngineVersion, spec.EngineVersion, cfg.DefaultEngineVersion, constant.DEFAULT_MYSQL_ENGINE_VERSION)
	volumeGB := spec.VolumeGB
	if req.StorageGB > 0 {
		volumeGB = req.StorageGB
	}
	if volumeGB <= 0 {
		volumeGB = 100
	}
	port := req.Port
	if port == 0 {
		port = cfg.Port
	}
	if port == 0 {
		port = constant.DEFAULT_MYSQL_PORT
	}
	waitTimeout := time.Duration(cfg.WaitTimeoutSeconds) * time.Second
	if waitTimeout <= 0 {
		waitTimeout = 30 * time.Minute
	}
	pollInterval := time.Duration(cfg.PollIntervalSeconds) * time.Second
	if pollInterval < 3*time.Second {
		pollInterval = 10 * time.Second
	}
	endpoint := cfg.Endpoint

	return &provision.ResolvedConfig{
		Provider:    provider,
		DisplayName: firstNonEmpty(cfg.DisplayName, provider),
		AccountName: firstNonEmpty(cfg.AccountName, provider),
		Credential: provision.Credential{
			Provider:  provider,
			SecretID:  cfg.SecretID,
			SecretKey: cfg.SecretKey,
			Region:    region,
		},
		Network: provision.Network{
			Region:          region,
			Zone:            zone,
			VpcID:           vpcID,
			SubnetID:        subnetID,
			SecurityGroupID: cfg.SecurityGroupID,
			WhitelistCIDRs:  cfg.ClientCIDRs,
		},
		ProjectID:         cfg.ProjectID,
		Port:              port,
		Endpoint:          endpoint,
		WaitTimeout:       waitTimeout,
		PollInterval:      pollInterval,
		UsePublicEndpoint: cfg.PublicAccess,
		Spec: provision.Spec{
			LogicalSpec:   spec.LogicalSpec,
			DisplayName:   firstNonEmpty(spec.DisplayName, spec.LogicalSpec),
			MemoryMB:      spec.MemoryMB,
			CPU:           spec.CPU,
			VolumeGB:      volumeGB,
			DeviceType:    spec.DeviceType,
			EngineVersion: engineVersion,
		},
	}, nil
}

func (r *Resolver) Options(context.Context) ([]provision.ProviderOption, error) {
	configs, err := r.repo.ListSysConfigByModel(constant.SYS_CONFIG_MODEL_CLOUD_PROVIDER)
	if err != nil {
		return nil, err
	}

	options := make([]provision.ProviderOption, 0, len(configs))
	for _, row := range configs {
		if row.IsDeleted != 0 {
			continue
		}
		var cfg model.CloudProviderConfig
		if err := json.Unmarshal([]byte(row.ConfigValue), &cfg); err != nil {
			log.Printf("[cloud-config] skip invalid config %s: %v", row.ConfigCode, err)
			continue
		}
		provider := NormalizeProvider(firstNonEmpty(cfg.Provider, strings.TrimPrefix(row.ConfigCode, constant.CLOUD_PROVIDER_CONFIG_PREFIX)))
		if provider == "" || cfg.SecretID == "" || cfg.SecretKey == "" {
			continue
		}

		specs := make([]provision.SpecOption, 0, len(cfg.Specs))
		engineSet := make(map[string]struct{})
		for _, sp := range cfg.Specs {
			specs = append(specs, provision.SpecOption{
				Key:           sp.LogicalSpec,
				DisplayName:   firstNonEmpty(sp.DisplayName, sp.LogicalSpec),
				MemoryMB:      sp.MemoryMB,
				CPU:           sp.CPU,
				VolumeGB:      sp.VolumeGB,
				EngineVersion: firstNonEmpty(sp.EngineVersion, cfg.DefaultEngineVersion),
			})
			if v := firstNonEmpty(sp.EngineVersion, cfg.DefaultEngineVersion); v != "" {
				engineSet[v] = struct{}{}
			}
		}
		defaultEngineVersion := cfg.DefaultEngineVersion
		if defaultEngineVersion == "" && len(cfg.Specs) > 0 {
			defaultEngineVersion = cfg.Specs[0].EngineVersion
		}
		engineVersions := make(map[string]provision.EngineVersionCapability, len(engineSet))
		for v := range engineSet {
			engineVersions[v] = provision.EngineVersionCapability{
				DisplayName: v,
				Default:     v == defaultEngineVersion,
			}
		}

		regions := []string{}
		if cfg.Region != "" {
			regions = append(regions, cfg.Region)
		}
		defaultSpec := cfg.DefaultSpec
		if defaultSpec == "" && len(cfg.Specs) > 0 {
			defaultSpec = cfg.Specs[0].LogicalSpec
		}
		options = append(options, provision.ProviderOption{
			Provider:             provider,
			DisplayName:          firstNonEmpty(cfg.DisplayName, provider),
			Regions:              regions,
			DefaultRegion:        cfg.Region,
			DefaultZone:          cfg.Zone,
			DefaultSpec:          defaultSpec,
			DefaultEngineVersion: defaultEngineVersion,
			EngineVersions:       engineVersions,
			DeploymentModes:      map[string]provision.DeploymentModeCapability{},
			Specs:                specs,
			Network: provision.NetworkOption{
				Region:          cfg.Region,
				Zone:            cfg.Zone,
				VpcID:           cfg.VpcID,
				SubnetID:        cfg.SubnetID,
				SecurityGroupID: cfg.SecurityGroupID,
				WhitelistCIDRs:  cfg.ClientCIDRs,
			},
		})
	}
	sort.Slice(options, func(i, j int) bool { return options[i].Provider < options[j].Provider })
	return options, nil
}

// Load 按 provider 读取云配置，用于不创建实例的云 API 操作（例如信息同步）。
// 只解析凭证和网络信息，不依赖规格/售卖参数。
func (r *Resolver) Load(ctx context.Context, provider string) (*provision.ResolvedConfig, error) {
	provider = NormalizeProvider(provider)
	cfg, err := r.load(provider)
	if err != nil {
		return nil, err
	}
	region := cfg.Region
	return &provision.ResolvedConfig{
		Provider:    provider,
		DisplayName: cfg.DisplayName,
		AccountName: cfg.AccountName,
		Credential: provision.Credential{
			Provider:  provider,
			SecretID:  cfg.SecretID,
			SecretKey: cfg.SecretKey,
			Region:    region,
		},
		Network: provision.Network{
			Region:          region,
			Zone:            cfg.Zone,
			VpcID:           cfg.VpcID,
			SubnetID:        cfg.SubnetID,
			SecurityGroupID: cfg.SecurityGroupID,
			WhitelistCIDRs:  cfg.ClientCIDRs,
		},
		ProjectID:         cfg.ProjectID,
		Port:              cfg.Port,
		Endpoint:          cfg.Endpoint,
		UsePublicEndpoint: cfg.PublicAccess,
	}, nil
}

func (r *Resolver) load(provider string) (*model.CloudProviderConfig, error) {
	code := constant.CLOUD_PROVIDER_CONFIG_PREFIX + provider
	row, err := r.repo.GetSysConfigByConfigCode(code)
	if err != nil {
		return nil, err
	}
	if row == nil || row.IsDeleted != 0 {
		return nil, fmt.Errorf(msgConfigNotFound, constant.ErrCloudConfigNotFound, code)
	}
	var cfg model.CloudProviderConfig
	if err := json.Unmarshal([]byte(row.ConfigValue), &cfg); err != nil {
		return nil, fmt.Errorf(msgConfigParseFailed, code, err)
	}
	if cfg.Provider == "" {
		cfg.Provider = provider
	}
	return &cfg, nil
}

func resolveSpec(cfg *model.CloudProviderConfig, wanted string) (*model.CloudSpecConfig, error) {
	if len(cfg.Specs) == 0 {
		return nil, fmt.Errorf(msgNoSpecs, constant.ErrCloudSpecNotSupport, cfg.Provider)
	}
	key := strings.TrimSpace(wanted)
	if key == "" {
		key = cfg.DefaultSpec
	}
	if key == "" && len(cfg.Specs) == 1 {
		return &cfg.Specs[0], nil
	}
	if key == "" {
		return nil, fmt.Errorf(msgNoDefaultSpec, constant.ErrCloudSpecNotSupport)
	}
	for i := range cfg.Specs {
		if strings.EqualFold(cfg.Specs[i].LogicalSpec, key) || strings.EqualFold(cfg.Specs[i].DisplayName, key) {
			return &cfg.Specs[i], nil
		}
	}
	return nil, fmt.Errorf(msgSpecNotSupport, constant.ErrCloudSpecNotSupport, key)
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v)
		}
	}
	return ""
}

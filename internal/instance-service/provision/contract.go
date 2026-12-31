package provision

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	model "DBAssistant/internal/instance-service/models"
)

// Credential 是调用云 API 所需的凭证。配置管理里按 provider 存放，业务代码不感知。
type Credential struct {
	Provider  string
	SecretID  string
	SecretKey string
	Region    string
}

// Spec 是逻辑规格解析后的云厂商售卖参数。
type Spec struct {
	LogicalSpec   string
	DisplayName   string
	MemoryMB      int
	CPU           int
	VolumeGB      int
	DeviceType    string
	EngineVersion string
}

// Network 是配置管理里解析出的默认网络配置。
type Network struct {
	Region          string
	Zone            string
	VpcID           string
	SubnetID        string
	SecurityGroupID string
	WhitelistCIDRs  []string
}

// ResolvedConfig 是一次创建所需的全部底层配置，由配置管理解析得到。
type ResolvedConfig struct {
	Provider          string
	DisplayName       string
	AccountName       string
	Credential        Credential
	Network           Network
	ProjectID         int
	Port              int
	Spec              Spec
	Endpoint          string
	WaitTimeout       time.Duration
	PollInterval      time.Duration
	UsePublicEndpoint bool
}

// RemoteInstance 是云上实例的统一视图，屏蔽各云厂商响应差异。
type RemoteNode struct {
	Name    string
	IP      string
	Port    int
	Role    string
	Status  string
	Zone    string
	Version string
	DiskGB  int
}

type RemoteInstance struct {
	CloudInstanceID string
	InstanceName    string
	Status          string
	IP              string
	Port            int
	PublicIP        string
	PublicPort      int
	Zone            string
	Region          string
	EngineVersion   string
	Topology        model.Topology
	MemoryMB        int
	VolumeGB        int
	Ready           bool
	Failed          bool
	Message         string
	Nodes           []RemoteNode
	Raw             map[string]any
}

// ArtifactDraftPersisted 标记实例草稿已落库。
const ArtifactDraftPersisted = "draftPersisted"

// ArtifactOperationResult 保存云运维接口返回的异步任务/备份信息。
const ArtifactOperationResult = "operationResult"

// DraftCloudInstancePrefix 是草稿实例的占位云上 ID 前缀。
// 真实的云上 ID 要等创建接口返回后再覆盖。
const DraftCloudInstancePrefix = "draft-"

// 云上实例状态映射到统一状态值。
const (
	RemoteStatusCreating    = "creating"
	RemoteStatusRunning     = "running"
	RemoteStatusTaskRunning = "task_running"
	RemoteStatusIsolating   = "isolating"
	RemoteStatusIsolated    = "isolated"
)

// Context 在一条创建流水线内传递状态，避免 step 之间靠全局变量通信。
type Context struct {
	TaskID         string
	Request        *model.CreateInstanceRequest
	Instance       *model.Instance
	Config         *ResolvedConfig
	Remote         *RemoteInstance
	Artifacts      map[string]any
	Resolver       ConfigResolver
	Provider       LegacyProvider
	Store          InstanceStore
	SystemAccounts SystemAccountProvisioner
}

// SystemAccountProvisioner 是数据库引擎对公共 InitSystemAccounts 步骤的实现。
// 云厂商不感知具体数据库账号；新增数据库类型只实现该接口。
type SystemAccountProvisioner interface {
	InitSystemAccounts(ctx context.Context, instance *model.Instance) error
}

// StepCode 是公共创建流程中固定步骤的编码。
// 任何云都必须按 CreateWorkflowCodes 的顺序走同一套步骤，不能增删或重排。
type StepCode string

const (
	StepValidate           StepCode = "Validate"
	StepResolveConfig      StepCode = "ResolveConfig"
	StepPrecheck           StepCode = "Precheck"
	StepCreateInstance     StepCode = "CreateInstance"
	StepWaitReady          StepCode = "WaitReady"
	StepInitAccount        StepCode = "InitAccount"
	StepInitSystemAccounts StepCode = "InitSystemAccounts"
	StepInitWhitelist      StepCode = "InitWhitelist"
	StepPersistInstance    StepCode = "PersistInstance"

	StepValidateOperation StepCode = "ValidateOperation"
	StepExecuteOperation  StepCode = "ExecuteOperation"
	StepWaitOperation     StepCode = "WaitOperation"
	StepApplyResult       StepCode = "ApplyResult"
	StepSyncInstance      StepCode = "SyncInstance"
)

var stepTitles = map[StepCode]string{
	StepValidate:           "校验参数",
	StepResolveConfig:      "解析云配置",
	StepPrecheck:           "创建前预检",
	StepCreateInstance:     "创建云实例",
	StepWaitReady:          "等待实例就绪",
	StepInitAccount:        "初始化管理员账号",
	StepInitSystemAccounts: "初始化系统账号",
	StepInitWhitelist:      "配置访问白名单",
	StepPersistInstance:    "保存实例信息",
	StepValidateOperation:  "校验运维请求",
	StepExecuteOperation:   "提交运维操作",
	StepWaitOperation:      "等待运维完成",
	StepApplyResult:        "应用运维结果",
	StepSyncInstance:       "同步实例信息",
}

func StepTitle(code StepCode) string {
	if title, ok := stepTitles[code]; ok {
		return title
	}
	return string(code)
}

// IsOptionalStep 标记允许“跳过但保留在流程中”的步骤。
func IsOptionalStep(code StepCode) bool {
	switch code {
	case StepPrecheck, StepInitAccount, StepInitSystemAccounts, StepInitWhitelist:
		return true
	default:
		return false
	}
}

// CreateStep 是一个云厂商完整的创建步骤实现。
// 公共 Runner 按固定顺序调用这些方法，每个方法在任务里对应一个可见子步骤。
// 云厂商通常嵌入 BaseCreateStep，只覆盖自己需要的方法。
type CreateStep interface {
	Validate(ctx context.Context, c *Context) error
	ResolveConfig(ctx context.Context, c *Context) error
	Precheck(ctx context.Context, c *Context) error
	Create(ctx context.Context, c *Context) error
	WaitReady(ctx context.Context, c *Context) error
	InitAccount(ctx context.Context, c *Context) error
	InitSystemAccounts(ctx context.Context, c *Context) error
	InitWhitelist(ctx context.Context, c *Context) error
	Persist(ctx context.Context, c *Context) error

	// Rollback 在任意子步骤失败后调用，failedStep 告诉云厂商失败位置。
	Rollback(ctx context.Context, c *Context, failedStep StepCode) error
}

// Provider 是云厂商适配器。新增一朵云 = 实现一个 Provider + 一个 CreateStep。
type DatabaseTypeCapability struct {
	DisplayName string `json:"displayName,omitempty"`
	Default     bool   `json:"default,omitempty"`
}

type DeploymentModeCapability struct {
	DisplayName    string         `json:"displayName,omitempty"`
	Description    string         `json:"description,omitempty"`
	Default        bool           `json:"default,omitempty"`
	RequiredGroups []string       `json:"requiredGroups,omitempty"`
	Metadata       map[string]any `json:"metadata,omitempty"`
}

type OperationCapability struct {
	DisplayName string `json:"displayName,omitempty"`
	Async       bool   `json:"async,omitempty"`
}

type EngineVersionCapability struct {
	DisplayName string `json:"displayName,omitempty"`
	Default     bool   `json:"default,omitempty"`
}

type ProviderCapabilities struct {
	DBTypes         map[string]DatabaseTypeCapability     `json:"dbTypes,omitempty"`
	DeploymentModes map[string]DeploymentModeCapability   `json:"deploymentModes,omitempty"`
	Operations      map[OperationType]OperationCapability `json:"operations,omitempty"`
	EngineVersions  map[string]EngineVersionCapability    `json:"engineVersions,omitempty"`
	OptionKeys      map[string]OptionSpec                 `json:"optionKeys,omitempty"`
	ValidateOptions OptionValidator                       `json:"-"`
}

type LegacyProvider interface {
	Name() string
	DisplayName() string
	Capabilities() ProviderCapabilities
	CreateStep() CreateStep
	DescribeInstance(ctx context.Context, cfg *ResolvedConfig, cloudInstanceID string) (*RemoteInstance, error)
	DeleteInstance(ctx context.Context, cfg *ResolvedConfig, cloudInstanceID string) error
}

// ConfigResolver 负责把“云 + 规格”解析成 AK/SK、VPC、子网、安全组等底层配置。
type ConfigResolver interface {
	Resolve(ctx context.Context, req *model.CreateInstanceRequest) (*ResolvedConfig, error)
	Options(ctx context.Context) ([]ProviderOption, error)
}

// InstanceStore 把实例草稿/结果落库，CreateStep 不直接依赖 repository。
type InstanceStore interface {
	Create(ctx context.Context, instance *model.Instance) error
	Update(ctx context.Context, instance *model.Instance) error
	SaveNodes(ctx context.Context, instanceID string, nodes []model.InstanceNode) error
}

// TaskRecorder 记录任务和步骤状态，由 repository 实现。
type TaskRecorder interface {
	TaskRunning(taskID, stepName string) error
	StepStarted(taskID string, seq int) error
	StepSucceeded(taskID string, seq int, output string) error
	StepSkipped(taskID string, seq int, reason string) error
	StepFailed(taskID string, seq int, output, errMsg string) error
	TaskSucceeded(taskID string) error
	TaskFailed(taskID, errMsg string, rollbackFailed bool) error
}

// SpecOption / NetworkOption / ProviderOption 用于前端元数据接口。
type SpecOption struct {
	Key           string `json:"key"`
	DisplayName   string `json:"displayName"`
	MemoryMB      int    `json:"memoryMB"`
	CPU           int    `json:"cpu"`
	VolumeGB      int    `json:"volumeGB"`
	EngineVersion string `json:"engineVersion"`
}

type NetworkOption struct {
	Region          string   `json:"region"`
	Zone            string   `json:"zone"`
	VpcID           string   `json:"vpcId"`
	SubnetID        string   `json:"subnetId"`
	SecurityGroupID string   `json:"securityGroupId"`
	WhitelistCIDRs  []string `json:"whitelistCidrs,omitempty"`
}

type ProviderOption struct {
	Provider             string                              `json:"provider"`
	DBType               string                              `json:"dbType"`
	DisplayName          string                              `json:"displayName"`
	Regions              []string                            `json:"regions"`
	DefaultRegion        string                              `json:"defaultRegion"`
	DefaultZone          string                              `json:"defaultZone"`
	DefaultSpec          string                              `json:"defaultSpec"`
	DefaultEngineVersion string                              `json:"defaultEngineVersion"`
	EngineVersions       map[string]EngineVersionCapability  `json:"engineVersions"`
	Specs                []SpecOption                        `json:"specs"`
	DeploymentModes      map[string]DeploymentModeCapability `json:"deploymentModes"`
	Network              NetworkOption                       `json:"network"`
}

// RetryableError 让云厂商实现可以声明某个错误是否值得重试（如限流、创建中）。
type RetryableError interface {
	error
	Retryable() bool
}

// IsRetryable 未实现该接口的错误默认重试，避免各云厂商遗漏。
func IsRetryable(err error) bool {
	if err == nil {
		return false
	}
	var re RetryableError
	if errors.As(err, &re) {
		return re.Retryable()
	}
	return true
}

// Registry 是 Provider 工厂注册表。同一个云厂商可以按数据库类型注册多个 Provider。
type Registry struct {
	mu        sync.RWMutex
	providers map[string][]Provider
}

func NewRegistry() *Registry {
	return &Registry{providers: make(map[string][]Provider)}
}

func (r *Registry) Register(candidate any) error {
	if candidate == nil {
		return ErrProviderNil
	}
	var p Provider
	switch value := candidate.(type) {
	case Provider:
		p = value
	case LegacyProvider:
		p = AdaptLegacyProvider(value)
	default:
		return ErrProviderNil
	}
	if p == nil || p.Name() == "" {
		return ErrProviderNil
	}
	dbTypes := p.Capabilities().DBTypes
	if len(dbTypes) == 0 {
		return fmt.Errorf("云厂商 %s 未声明支持的数据库类型", p.Name())
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, existing := range r.providers[p.Name()] {
		for dbType := range dbTypes {
			if _, ok := existing.Capabilities().DBTypes[dbType]; ok {
				return fmt.Errorf(MsgProviderRegistered, p.Name()+" / "+dbType)
			}
		}
	}
	r.providers[p.Name()] = append(r.providers[p.Name()], p)
	return nil
}

func (r *Registry) MustRegister(p any) {
	if err := r.Register(p); err != nil {
		panic(err)
	}
}

// Get 按云厂商 + 数据库类型选择 Provider。
func (r *Registry) Get(name, dbType string) (Provider, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	for _, p := range r.providers[name] {
		if _, ok := p.Capabilities().DBTypes[dbType]; ok {
			return p, true
		}
	}
	return nil, false
}

// GetDefault 只在云厂商仅注册一个 Provider 时使用。
func (r *Registry) GetDefault(name string) (Provider, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	providers := r.providers[name]
	if len(providers) != 1 {
		return nil, false
	}
	return providers[0], true
}

// Has 判断云厂商是否有任意 Provider。
func (r *Registry) Has(name string) bool {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return len(r.providers[name]) > 0
}

func (r *Registry) Providers(name string) []Provider {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return append([]Provider(nil), r.providers[name]...)
}

func (r *Registry) List() []Provider {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]Provider, 0)
	for _, providers := range r.providers {
		out = append(out, providers...)
	}
	return out
}

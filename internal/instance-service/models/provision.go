package model

import "time"

// 创建任务状态
const (
	ProvisionStatusPending        = "PENDING"
	ProvisionStatusRunning        = "RUNNING"
	ProvisionStatusSucceeded      = "SUCCEEDED"
	ProvisionStatusFailed         = "FAILED"
	ProvisionStatusRollbackFailed = "ROLLBACK_FAILED"
	ProvisionStatusInterrupted    = "INTERRUPTED"
)

// 创建步骤状态
const (
	StepStatusPending   = "PENDING"
	StepStatusRunning   = "RUNNING"
	StepStatusSucceeded = "SUCCEEDED"
	StepStatusFailed    = "FAILED"
	StepStatusSkipped   = "SKIPPED"
)

// InstanceSourceProvisioned 表示实例由平台创建，InstanceSourceImported 表示纳管已有实例。
const (
	InstanceSourceProvisioned = "provisioned"
	InstanceSourceImported    = "imported"
)

// 实例状态值
const (
	InstanceStatusCreating = "creating"
	InstanceStatusRunning  = "running"
	InstanceStatusFailed   = "failed"
)

// 实例/节点落库的固定展示值
const (
	InstanceChargeTypePostpaid = "按量付费"
	InstanceChargeTypePrepaid  = "包年包月"
	InstanceNetworkVPC         = "VPC"
	InstanceNodeRoleMaster     = "master"
	InstanceNodeStatusNormal   = "正常"
)

// CreateInstanceRequest 是页面发起创建实例时唯一需要关心的参数。
// region / zone / networkID 是高级覆盖项，普通用户不填，全部从配置管理解析。
type CreateInstanceRequest struct {
	CloudProvider string         `json:"cloudProvider" binding:"required"` // 云厂商，如 tencentcloud
	DBType        string         `json:"dbType" binding:"required"`        // 数据库类型，首版仅 MySQL
	EngineVersion string         `json:"engineVersion"`                    // 引擎版本，如 8.0
	Spec          string         `json:"spec"`                             // 逻辑规格，如 2C8G
	StorageGB     int            `json:"storageGB"`                        // 存储大小，0 表示用规格默认值
	ChargeType    string         `json:"chargeType"`                       // 计费方式：按量付费 / 包年包月
	PeriodMonths  int            `json:"periodMonths"`                     // 包年包月时长（月）
	InstanceName  string         `json:"instanceName" binding:"required"`  // 实例名称
	Region        string         `json:"region"`                           // 高级覆盖：地域
	Zone          string         `json:"zone"`                             // 高级覆盖：可用区
	NetworkID     string         `json:"networkId"`                        // 高级覆盖：网络配置 ID
	Count         int            `json:"count"`                            // 首版只支持 1
	ClientToken   string         `json:"clientToken"`                      // 幂等键
	AdminPassword string         `json:"adminPassword"`                    // 留空则由服务端生成
	AdminAccount  string         `json:"adminAccount"`                     // 留空则由数据库类型决定
	Port          int            `json:"port"`                             // 留空则由配置管理给默认值
	Topology      Topology       `json:"topology"`                         // 部署拓扑，由数据库 Provider 解释
	Options       map[string]any `json:"options,omitempty"`                // 云/数据库专属售卖参数
	ProjectID     int64          `json:"-"`                                // 由鉴权上下文注入，不接受客户端伪造
}

const (
	tableProvisionTask     = "t_db_provision_task"
	tableProvisionTaskStep = "t_db_provision_task_step"
)

// ProvisionTask 创建任务，t_db_provision_task
type ProvisionTask struct {
	ID            int64      `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	TaskID        string     `gorm:"column:task_id" json:"taskId"`
	InstanceID    string     `gorm:"column:instance_id" json:"instanceId"`
	ProjectID     int64      `gorm:"column:project_id" json:"projectId"`
	CloudProvider string     `gorm:"column:cloud_provider" json:"cloudProvider"`
	DBType        string     `gorm:"column:db_type" json:"dbType"`
	Spec          string     `gorm:"column:spec" json:"spec"`
	RequestJSON   string     `gorm:"column:request_json" json:"-"`
	Status        string     `gorm:"column:status" json:"status"`
	CurrentStep   string     `gorm:"column:current_step" json:"currentStep"`
	ErrorMessage  string     `gorm:"column:error_message" json:"error"`
	ClientToken   string     `gorm:"column:client_token" json:"-"`
	CreatedAt     time.Time  `gorm:"column:created_at" json:"createdAt"`
	UpdatedAt     time.Time  `gorm:"column:updated_at" json:"updatedAt"`
	FinishedAt    *time.Time `gorm:"column:finished_at" json:"finishedAt,omitempty"`
}

func (ProvisionTask) TableName() string { return tableProvisionTask }

// ProvisionTaskStep 创建任务的步骤流水，t_db_provision_task_step
type ProvisionTaskStep struct {
	ID           int64      `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	TaskID       string     `gorm:"column:task_id" json:"taskId"`
	Seq          int        `gorm:"column:seq" json:"seq"`
	StepName     string     `gorm:"column:step_name" json:"name"`
	Title        string     `gorm:"column:title" json:"title"`
	Status       string     `gorm:"column:status" json:"status"`
	OutputJSON   string     `gorm:"column:output_json" json:"-"`
	ErrorMessage string     `gorm:"column:error_message" json:"error,omitempty"`
	StartedAt    *time.Time `gorm:"column:started_at" json:"startedAt,omitempty"`
	FinishedAt   *time.Time `gorm:"column:finished_at" json:"finishedAt,omitempty"`
}

func (ProvisionTaskStep) TableName() string { return tableProvisionTaskStep }

// ProvisionStepView 是返回给前端的步骤视图
type ProvisionStepView struct {
	Seq        int        `json:"seq"`
	Name       string     `json:"name"`
	Title      string     `json:"title"`
	Status     string     `json:"status"`
	Error      string     `json:"error,omitempty"`
	Reason     string     `json:"reason,omitempty"`
	StartedAt  *time.Time `json:"startedAt,omitempty"`
	FinishedAt *time.Time `json:"finishedAt,omitempty"`
}

// ProvisionTaskView 是返回给前端的创建任务视图
type ProvisionTaskView struct {
	TaskID        string              `json:"taskId"`
	InstanceID    string              `json:"instanceId"`
	CloudProvider string              `json:"cloudProvider"`
	DBType        string              `json:"dbType"`
	Spec          string              `json:"spec"`
	Status        string              `json:"status"`
	CurrentStep   string              `json:"currentStep"`
	Error         string              `json:"error,omitempty"`
	Steps         []ProvisionStepView `json:"steps"`
	CreatedAt     time.Time           `json:"createdAt"`
	FinishedAt    *time.Time          `json:"finishedAt,omitempty"`
}

// ProvisionTaskSummary 是任务列表轻量视图，不含步骤明细。
type ProvisionTaskSummary struct {
	TaskID        string     `json:"taskId"`
	InstanceID    string     `json:"instanceId"`
	CloudProvider string     `json:"cloudProvider"`
	DBType        string     `json:"dbType"`
	Spec          string     `json:"spec"`
	Status        string     `json:"status"`
	CurrentStep   string     `json:"currentStep"`
	Error         string     `json:"error,omitempty"`
	CreatedAt     time.Time  `json:"createdAt"`
	FinishedAt    *time.Time `json:"finishedAt,omitempty"`
}

// CloudProviderConfig 是存在 t_db_sys_config.config_value 里的腾讯云配置。
// 一个 provider 一条记录，config_code = cloud_provider_<provider>。
type CloudProviderConfig struct {
	Provider             string            `json:"provider"`
	DisplayName          string            `json:"displayName"`
	AccountName          string            `json:"accountName"`
	SecretID             string            `json:"secretId"`
	SecretKey            string            `json:"secretKey"`
	Region               string            `json:"region"`
	Zone                 string            `json:"zone"`
	VpcID                string            `json:"vpcId"`
	SubnetID             string            `json:"subnetId"`
	SecurityGroupID      string            `json:"securityGroupId"`
	PublicAccess         bool              `json:"publicAccess"`
	ClientCIDRs          []string          `json:"clientCIDRs"` // 允许访问数据库的管理端 CIDR；私网/公网均可显式配置
	ProjectID            int               `json:"projectId"`
	Port                 int               `json:"port"`
	DefaultEngineVersion string            `json:"defaultEngineVersion"`
	DefaultSpec          string            `json:"defaultSpec"`
	Endpoint             string            `json:"endpoint"`
	WaitTimeoutSeconds   int               `json:"waitTimeoutSeconds"`
	PollIntervalSeconds  int               `json:"pollIntervalSeconds"`
	Specs                []CloudSpecConfig `json:"specs"`
}

// CloudSpecConfig 是逻辑规格到云厂商售卖规格的映射。
type CloudSpecConfig struct {
	LogicalSpec   string `json:"logicalSpec"`
	DisplayName   string `json:"displayName"`
	MemoryMB      int    `json:"memoryMB"`
	CPU           int    `json:"cpu"`
	VolumeGB      int    `json:"volumeGB"`
	DeviceType    string `json:"deviceType"`
	EngineVersion string `json:"engineVersion"`
}

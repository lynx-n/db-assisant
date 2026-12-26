package model

import (
	"time"

	"gorm.io/gorm"
)

type InstanceDetail struct {
	Instance      *Instance      `json:"instance"`
	InstanceNodes []InstanceNode `json:"instanceNodes"`
}

type Instance struct {
	ID              int64  `gorm:"column:id" json:"id"`                             // 自增/雪花主键
	InstanceID      string `gorm:"column:instance_id" json:"instanceId"`            // 平台实例ID
	CloudInstanceID string `gorm:"column:cloud_instance_id" json:"cloudInstanceId"` // 云上实例ID
	CloudAccount    string `gorm:"column:cloud_account" json:"cloudAccount"`        // 云账号标识
	ProjectID       int64  `gorm:"column:project_id" json:"projectId"`              // IAM 项目作用域
	Source          string `gorm:"column:source" json:"source"`                     // provisioned / imported
	ProvisionTaskId string `gorm:"column:provision_task_id" json:"provisionTaskId"` // 最近一次创建任务
	Region          string `gorm:"column:region" json:"region"`                     // 地域
	VpcID           string `gorm:"column:vpc_id" json:"vpcId"`                      // VPC
	SubnetID        string `gorm:"column:subnet_id" json:"subnetId"`                // 子网
	SecurityGroupID string `gorm:"column:security_group_id" json:"securityGroupId"` // 安全组
	StorageGB       int    `gorm:"column:storage_gb" json:"storageGb"`              // 存储大小(GB)
	CPU             int    `gorm:"column:cpu" json:"cpu"`                           // CPU 核数

	DBType         string     `gorm:"column:db_type" json:"dbType"`                   // 数据库类型
	DeploymentMode string     `gorm:"column:deployment_mode" json:"deploymentMode"`   // 部署形态：REPLSET / SHARD
	Topology       Topology   `gorm:"-" json:"topology"`                              // 通用部署拓扑
	TopologyJSON   string     `gorm:"column:topology_json" json:"-"`                  // 拓扑持久化 JSON
	IP             string     `gorm:"column:ip" json:"ip"`                            // IP地址
	Port           int        `gorm:"column:port" json:"port"`                        // 端口
	Version        string     `gorm:"column:version" json:"version"`                  // 数据库版本
	InstanceName   string     `gorm:"column:instance_name" json:"instanceName"`       // 实例名称
	Status         string     `gorm:"column:status" json:"status"`                    // 实例状态
	CreatedTime    time.Time  `gorm:"column:created_time" json:"createdTime"`         // 创建时间
	UpdatedTime    time.Time  `gorm:"column:updated_time" json:"updatedTime"`         // 更新时间
	Spec           string     `gorm:"column:spec" json:"spec"`                        // 实例规格
	Memory         int        `gorm:"column:memory" json:"memory"`                    // 实例内存(GB)
	Host           string     `gorm:"column:host" json:"host"`                        // 实例地址
	Zone           string     `gorm:"column:zone" json:"zone"`                        // 可用区
	Network        string     `gorm:"column:network" json:"network"`                  // 网络类型
	Charset        string     `gorm:"column:charset" json:"charset"`                  // 数据库字符集
	StorageType    string     `gorm:"column:storage_type" json:"storageType"`         // 存储类型
	ChargeType     string     `gorm:"column:charge_type" json:"chargeType"`           // 付费类型
	ExpireTime     *time.Time `gorm:"column:expire_time" json:"expireTime,omitempty"` // 到期时间
	AdminAccount   string     `gorm:"column:admin_account" json:"adminAccount"`       // 管理员账号
	AdminPassword  string     `gorm:"column:admin_password" json:"adminPassword"`     // 管理员密码
	CloudProvider  string     `gorm:"column:cloud_provider" json:"cloudProvider"`     // 云厂商
	Description    string     `gorm:"column:description" json:"description"`          // 实例描述
}

func (i *Instance) BeforeSave(*gorm.DB) error {
	if i == nil {
		return nil
	}
	i.TopologyJSON = MarshalTopology(i.Topology)
	if i.Topology.Mode != "" {
		i.DeploymentMode = i.Topology.Mode
	}
	return nil
}

func (i *Instance) AfterFind(*gorm.DB) error {
	if i == nil || i.TopologyJSON == "" {
		return nil
	}
	i.Topology = UnmarshalTopology(i.TopologyJSON)
	return nil
}

// InstanceNode 数据库节点信息
type InstanceNode struct {
	ID          int       `gorm:"column:id" json:"id"`                    // 节点ID
	InstanceID  string    `gorm:"column:instance_id" json:"instanceId"`   // 关联的实例ID
	NodeName    string    `gorm:"column:node_name" json:"nodeName"`       // 节点名称
	IP          string    `gorm:"column:ip" json:"ip"`                    // 节点IP
	Port        int       `gorm:"column:port" json:"port"`                // 节点端口
	Role        string    `gorm:"column:role" json:"role"`                // 节点角色（主节点、从节点、哈希节点等）
	Status      string    `gorm:"column:status" json:"status"`            // 节点状态（正常、异常、离线等）
	Disk        int       `gorm:"column:disk" json:"disk"`                // 磁盘大小（GB）
	Version     string    `gorm:"column:version" json:"version"`          // 节点版本
	CreatedTime time.Time `gorm:"column:created_time" json:"createdTime"` // 创建时间
	UpdatedTime time.Time `gorm:"column:updated_time" json:"updatedTime"` // 更新时间
}

type Result struct {
	Columns []string        // 字段名
	Rows    [][]interface{} // 查询的数据
}

package api

import "context"

const mongoVersion = "2019-07-25"

const (
	actionMongoCreateInstanceHour = "CreateDBInstanceHour"
	actionMongoCreateInstance     = "CreateDBInstance"
	actionMongoDescribeInstances  = "DescribeDBInstances"
	actionMongoIsolateInstance    = "IsolateDBInstance"
	actionMongoRestartNodes       = "RestartNodes"
	actionMongoModifySpec         = "ModifyDBInstanceSpec"
	actionMongoResetPassword      = "ResetDBInstancePassword"
	actionMongoRenameInstance     = "RenameInstance"
	actionMongoNodeProperty       = "DescribeDBInstanceNodeProperty"
)

type CreateMongoInstanceRequest struct {
	Memory             int      `json:"Memory"`
	Volume             int      `json:"Volume"`
	ReplicateSetNum    int      `json:"ReplicateSetNum"`
	NodeNum            int      `json:"NodeNum"`
	MongoVersion       string   `json:"MongoVersion"`
	MachineCode        string   `json:"MachineCode"`
	GoodsNum           int      `json:"GoodsNum"`
	ClusterType        string   `json:"ClusterType"`
	Zone               string   `json:"Zone"`
	InstanceName       string   `json:"InstanceName"`
	Password           string   `json:"Password"`
	MongosNum          int      `json:"MongosNum,omitempty"`
	MongosCpu          int      `json:"MongosCpu,omitempty"`
	MongosMemory       int      `json:"MongosMemory,omitempty"`
	ConfigServerCpu    int      `json:"ConfigServerCpu,omitempty"`
	ConfigServerMemory int      `json:"ConfigServerMemory,omitempty"`
	ConfigServerVolume int      `json:"ConfigServerVolume,omitempty"`
	VpcID              string   `json:"VpcId,omitempty"`
	SubnetID           string   `json:"SubnetId,omitempty"`
	SecurityGroup      []string `json:"SecurityGroup,omitempty"`
	CPUCore            int      `json:"CpuCore,omitempty"`
	Period             int      `json:"Period,omitempty"`
}

type CreateMongoInstanceResponse struct {
	InstanceIDs []string `json:"InstanceIds"`
}

type MongoInstance struct {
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

type DescribeMongoInstancesRequest struct {
	InstanceIDs []string `json:"InstanceIds,omitempty"`
}

type DescribeMongoInstancesResponse struct {
	InstanceDetails []MongoInstance `json:"InstanceDetails"`
	InstanceList    []MongoInstance `json:"InstanceList"`
}

type IsolateMongoInstanceRequest struct {
	InstanceID string `json:"InstanceId"`
}

type RestartMongoNodesRequest struct {
	InstanceID string   `json:"InstanceId"`
	NodeIDs    []string `json:"NodeIds"`
}

type ModifyMongoInstanceSpecRequest struct {
	InstanceID string `json:"InstanceId"`
	Memory     int    `json:"Memory,omitempty"`
	Volume     int    `json:"Volume,omitempty"`
	CPU        int    `json:"Cpu,omitempty"`
}

type ResetMongoPasswordRequest struct {
	InstanceID string `json:"InstanceId"`
	UserName   string `json:"UserName"`
	Password   string `json:"Password"`
}

type RenameMongoInstanceRequest struct {
	InstanceID string `json:"InstanceId"`
	NewName    string `json:"NewName"`
}

type DescribeMongoNodePropertyRequest struct {
	InstanceID string `json:"InstanceId"`
}

type MongoNodeProperty struct {
	Address  string `json:"Address"`
	NodeName string `json:"NodeName"`
	Role     string `json:"Role"`
	Status   string `json:"Status"`
	Zone     string `json:"Zone"`
}

type MongoReplicaSet struct {
	Nodes []MongoNodeProperty `json:"Nodes"`
}

type DescribeMongoNodePropertyResponse struct {
	ReplicaSets []MongoReplicaSet   `json:"ReplicateSets"`
	Mongos      []MongoNodeProperty `json:"Mongos"`
}

type MongoFlowResponse struct {
	FlowID int64 `json:"FlowId"`
}

func CreateMongoInstanceHour(ctx context.Context, client Caller, req CreateMongoInstanceRequest) (CreateMongoInstanceResponse, error) {
	var resp CreateMongoInstanceResponse
	return resp, invoke(ctx, client, actionMongoCreateInstanceHour, mongoVersion, req, &resp)
}

func CreateMongoInstance(ctx context.Context, client Caller, req CreateMongoInstanceRequest) (CreateMongoInstanceResponse, error) {
	var resp CreateMongoInstanceResponse
	return resp, invoke(ctx, client, actionMongoCreateInstance, mongoVersion, req, &resp)
}

func DescribeMongoInstances(ctx context.Context, client Caller, req DescribeMongoInstancesRequest) (DescribeMongoInstancesResponse, error) {
	var resp DescribeMongoInstancesResponse
	return resp, invoke(ctx, client, actionMongoDescribeInstances, mongoVersion, req, &resp)
}

func IsolateMongoInstance(ctx context.Context, client Caller, req IsolateMongoInstanceRequest) error {
	return invoke(ctx, client, actionMongoIsolateInstance, mongoVersion, req, nil)
}

func RestartMongoNodes(ctx context.Context, client Caller, req RestartMongoNodesRequest) (MongoFlowResponse, error) {
	var resp MongoFlowResponse
	return resp, invoke(ctx, client, actionMongoRestartNodes, mongoVersion, req, &resp)
}

func ModifyMongoInstanceSpec(ctx context.Context, client Caller, req ModifyMongoInstanceSpecRequest) (MongoFlowResponse, error) {
	var resp MongoFlowResponse
	return resp, invoke(ctx, client, actionMongoModifySpec, mongoVersion, req, &resp)
}

func ResetMongoDBInstancePassword(ctx context.Context, client Caller, req ResetMongoPasswordRequest) error {
	return invoke(ctx, client, actionMongoResetPassword, mongoVersion, req, nil)
}

func RenameMongoInstance(ctx context.Context, client Caller, req RenameMongoInstanceRequest) error {
	return invoke(ctx, client, actionMongoRenameInstance, mongoVersion, req, nil)
}

func DescribeMongoNodeProperty(ctx context.Context, client Caller, req DescribeMongoNodePropertyRequest) (DescribeMongoNodePropertyResponse, error) {
	var resp DescribeMongoNodePropertyResponse
	return resp, invoke(ctx, client, actionMongoNodeProperty, mongoVersion, req, &resp)
}

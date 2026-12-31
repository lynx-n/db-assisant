package api

import "context"

const cdbVersion = "2017-03-20"

const (
	actionCreateDBInstanceHour     = "CreateDBInstanceHour"
	actionCreateDBInstance         = "CreateDBInstance"
	actionDescribeDBInstances      = "DescribeDBInstances"
	actionIsolateDBInstance        = "IsolateDBInstance"
	actionOfflineIsolatedInstances = "OfflineIsolatedInstances"
	actionAssociateSecurityGroups  = "AssociateSecurityGroups"
	actionOpenWanService           = "OpenWanService"
	actionDescribeAccounts         = "DescribeAccounts"
	actionRestartDBInstances       = "RestartDBInstances"
	actionUpgradeDBInstance        = "UpgradeDBInstance"
	actionSwitchDBInstanceMaster   = "SwitchDBInstanceMasterSlave"
	actionModifyAccountPassword    = "ModifyAccountPassword"
	actionReleaseIsolatedInstances = "ReleaseIsolatedDBInstances"
	actionCreateBackup             = "CreateBackup"
	actionModifyDBInstanceName     = "ModifyDBInstanceName"
	actionModifyDBInstanceSG       = "ModifyDBInstanceSecurityGroups"
	actionDescribeAsyncRequestInfo = "DescribeAsyncRequestInfo"
)

type CreateCDBInstanceRequest struct {
	GoodsNum      int    `json:"GoodsNum"`
	Memory        int    `json:"Memory"`
	Volume        int    `json:"Volume"`
	EngineVersion string `json:"EngineVersion"`
	InstanceRole  string `json:"InstanceRole"`
	Port          int    `json:"Port"`
	Password      string `json:"Password"`
	InstanceName  string `json:"InstanceName"`
	ClientToken   string `json:"ClientToken,omitempty"`
	ProjectID     int64  `json:"ProjectId,omitempty"`
	CPU           int    `json:"Cpu,omitempty"`
	Zone          string `json:"Zone,omitempty"`
	UniqVpcID     string `json:"UniqVpcId,omitempty"`
	UniqSubnetID  string `json:"UniqSubnetId,omitempty"`
	DeviceType    string `json:"DeviceType,omitempty"`
	Period        int    `json:"Period,omitempty"`
	DryRun        bool   `json:"DryRun,omitempty"`
}

type CreateCDBInstanceResponse struct {
	DealIDs     []string `json:"DealIds"`
	InstanceIDs []string `json:"InstanceIds"`
}

type CDBInstance struct {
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
	SlaveInfo     SlaveInfos `json:"SlaveInfo"`
}

type SlaveInfos struct {
	First  *SlaveInfo `json:"First"`
	Second *SlaveInfo `json:"Second"`
}

type SlaveInfo struct {
	Vip    string `json:"Vip"`
	Vport  int    `json:"Vport"`
	Zone   string `json:"Zone"`
	Region string `json:"Region"`
}

type DescribeDBInstancesRequest struct {
	InstanceIDs []string `json:"InstanceIds,omitempty"`
	Limit       int      `json:"Limit,omitempty"`
	Offset      int      `json:"Offset,omitempty"`
}

type DescribeDBInstancesResponse struct {
	TotalCount int           `json:"TotalCount"`
	Items      []CDBInstance `json:"Items"`
}

type DescribeAccountsRequest struct {
	InstanceID string `json:"InstanceId"`
	Limit      int    `json:"Limit,omitempty"`
}

type Account struct {
	User string `json:"User"`
	Host string `json:"Host"`
}

type DescribeAccountsResponse struct {
	Items []Account `json:"Items"`
}

type AssociateSecurityGroupsRequest struct {
	SecurityGroupID string   `json:"SecurityGroupId"`
	InstanceIDs     []string `json:"InstanceIds"`
}

type OpenWanServiceRequest struct {
	InstanceID string `json:"InstanceId"`
}

type RestartDBInstancesRequest struct {
	InstanceIDs []string `json:"InstanceIds"`
}

type UpgradeDBInstanceRequest struct {
	InstanceID string `json:"InstanceId"`
	Memory     int    `json:"Memory"`
	Volume     int    `json:"Volume"`
	CPU        int    `json:"Cpu,omitempty"`
}

type SwitchDBInstanceMasterSlaveRequest struct {
	InstanceID string `json:"InstanceId"`
	DstSlave   string `json:"DstSlave"`
}

type ModifyAccountPasswordRequest struct {
	InstanceID  string    `json:"InstanceId"`
	NewPassword string    `json:"NewPassword"`
	Accounts    []Account `json:"Accounts"`
}

type ReleaseIsolatedInstancesRequest struct {
	InstanceIDs []string `json:"InstanceIds"`
}

type ReleaseResultItem struct {
	InstanceID string `json:"InstanceId"`
	Code       int    `json:"Code"`
	Message    string `json:"Message"`
}

type ReleaseIsolatedInstancesResponse struct {
	Items []ReleaseResultItem `json:"Items"`
}

type CreateBackupRequest struct {
	InstanceID       string `json:"InstanceId"`
	BackupMethod     string `json:"BackupMethod"`
	ManualBackupName string `json:"ManualBackupName,omitempty"`
}

type CreateBackupResponse struct {
	BackupID int64 `json:"BackupId"`
}

type ModifyDBInstanceNameRequest struct {
	InstanceID   string `json:"InstanceId"`
	InstanceName string `json:"InstanceName"`
}

type ModifyDBInstanceSecurityGroupsRequest struct {
	InstanceID       string   `json:"InstanceId"`
	SecurityGroupIDs []string `json:"SecurityGroupIds"`
}

type DescribeAsyncRequestInfoRequest struct {
	AsyncRequestID string `json:"AsyncRequestId"`
}

type DescribeAsyncRequestInfoResponse struct {
	Status string `json:"Status"`
	Info   string `json:"Info"`
}

func CreateDBInstanceHour(ctx context.Context, client Caller, req CreateCDBInstanceRequest) (CreateCDBInstanceResponse, error) {
	var resp CreateCDBInstanceResponse
	return resp, invoke(ctx, client, actionCreateDBInstanceHour, cdbVersion, req, &resp)
}

func CreateDBInstance(ctx context.Context, client Caller, req CreateCDBInstanceRequest) (CreateCDBInstanceResponse, error) {
	var resp CreateCDBInstanceResponse
	return resp, invoke(ctx, client, actionCreateDBInstance, cdbVersion, req, &resp)
}

func DescribeDBInstances(ctx context.Context, client Caller, req DescribeDBInstancesRequest) (DescribeDBInstancesResponse, error) {
	var resp DescribeDBInstancesResponse
	return resp, invoke(ctx, client, actionDescribeDBInstances, cdbVersion, req, &resp)
}

func DescribeAccounts(ctx context.Context, client Caller, req DescribeAccountsRequest) (DescribeAccountsResponse, error) {
	var resp DescribeAccountsResponse
	return resp, invoke(ctx, client, actionDescribeAccounts, cdbVersion, req, &resp)
}

func AssociateSecurityGroups(ctx context.Context, client Caller, req AssociateSecurityGroupsRequest) error {
	return invoke(ctx, client, actionAssociateSecurityGroups, cdbVersion, req, nil)
}

func OpenWanService(ctx context.Context, client Caller, req OpenWanServiceRequest) error {
	return invoke(ctx, client, actionOpenWanService, cdbVersion, req, nil)
}

func IsolateDBInstance(ctx context.Context, client Caller, req InstanceIDRequest) (AsyncResponse, error) {
	var resp AsyncResponse
	return resp, invoke(ctx, client, actionIsolateDBInstance, cdbVersion, req, &resp)
}

func OfflineIsolatedInstances(ctx context.Context, client Caller, req InstanceIDsRequest) error {
	return invoke(ctx, client, actionOfflineIsolatedInstances, cdbVersion, req, nil)
}

func RestartDBInstances(ctx context.Context, client Caller, req RestartDBInstancesRequest) (AsyncResponse, error) {
	var resp AsyncResponse
	return resp, invoke(ctx, client, actionRestartDBInstances, cdbVersion, req, &resp)
}

func UpgradeDBInstance(ctx context.Context, client Caller, req UpgradeDBInstanceRequest) (AsyncResponse, error) {
	var resp AsyncResponse
	return resp, invoke(ctx, client, actionUpgradeDBInstance, cdbVersion, req, &resp)
}

func SwitchDBInstanceMasterSlave(ctx context.Context, client Caller, req SwitchDBInstanceMasterSlaveRequest) (AsyncResponse, error) {
	var resp AsyncResponse
	return resp, invoke(ctx, client, actionSwitchDBInstanceMaster, cdbVersion, req, &resp)
}

func ModifyAccountPassword(ctx context.Context, client Caller, req ModifyAccountPasswordRequest) (AsyncResponse, error) {
	var resp AsyncResponse
	return resp, invoke(ctx, client, actionModifyAccountPassword, cdbVersion, req, &resp)
}

func ReleaseIsolatedDBInstances(ctx context.Context, client Caller, req ReleaseIsolatedInstancesRequest) (ReleaseIsolatedInstancesResponse, error) {
	var resp ReleaseIsolatedInstancesResponse
	return resp, invoke(ctx, client, actionReleaseIsolatedInstances, cdbVersion, req, &resp)
}

func CreateBackup(ctx context.Context, client Caller, req CreateBackupRequest) (CreateBackupResponse, error) {
	var resp CreateBackupResponse
	return resp, invoke(ctx, client, actionCreateBackup, cdbVersion, req, &resp)
}

func ModifyDBInstanceName(ctx context.Context, client Caller, req ModifyDBInstanceNameRequest) error {
	return invoke(ctx, client, actionModifyDBInstanceName, cdbVersion, req, nil)
}

func ModifyDBInstanceSecurityGroups(ctx context.Context, client Caller, req ModifyDBInstanceSecurityGroupsRequest) error {
	return invoke(ctx, client, actionModifyDBInstanceSG, cdbVersion, req, nil)
}

func DescribeAsyncRequestInfo(ctx context.Context, client Caller, req DescribeAsyncRequestInfoRequest) (DescribeAsyncRequestInfoResponse, error) {
	var resp DescribeAsyncRequestInfoResponse
	return resp, invoke(ctx, client, actionDescribeAsyncRequestInfo, cdbVersion, req, &resp)
}

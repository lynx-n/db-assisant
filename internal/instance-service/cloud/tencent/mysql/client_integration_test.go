//go:build integration

package mysql

import (
	tencent "DBAssistant/internal/instance-service/cloud/tencent"
	"DBAssistant/internal/instance-service/cloud/tencent/api"
	"context"
	"encoding/json"
	"os"
	"strconv"
	"testing"
	"time"

	model "DBAssistant/internal/instance-service/models"
	"DBAssistant/internal/instance-service/provision"
	"DBAssistant/pkg/constant"
)

// TestLiveReadOnlyProbe 是可选的线上只读探针，用于验证 AK/SK、签名和网络连通性。
// 运行方式：
//
//	TENCENT_SECRET_ID=xxx TENCENT_SECRET_KEY=xxx TENCENT_REGION=ap-guangzhou \
//	go test ./internal/instance-service/cloud/tencent -run TestLiveReadOnlyProbe -v
func TestLiveReadOnlyProbe(t *testing.T) {
	secretID := os.Getenv("TENCENT_SECRET_ID")
	secretKey := os.Getenv("TENCENT_SECRET_KEY")
	region := os.Getenv("TENCENT_REGION")
	if region == "" {
		region = "ap-guangzhou"
	}
	if secretID == "" || secretKey == "" {
		t.Skip("TENCENT_SECRET_ID / TENCENT_SECRET_KEY not set")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 40*time.Second)
	defer cancel()

	cdbClient := tencent.NewClient(secretID, secretKey, region, cdbService, "")
	raw, err := cdbClient.Call(ctx, "DescribeCdbZoneConfig", cdbVersion, map[string]any{})
	if err != nil {
		t.Fatalf("DescribeCdbZoneConfig: %v", err)
	}
	var zoneResp cdbZoneResp
	if err := json.Unmarshal(raw, &zoneResp); err != nil {
		t.Fatalf("decode zone config: %v", err)
	}
	for _, r := range zoneResp.DataResult.Regions {
		if r.Region != region {
			continue
		}
		for _, z := range r.RegionConfig {
			t.Logf("cdb zone: %s (%s) status=%d", z.Zone, z.ZoneName, z.Status)
		}
	}
	for i, c := range zoneResp.DataResult.Configs {
		if i >= 12 {
			break
		}
		t.Logf("cdb spec: memory=%dMB cpu=%d device=%s engine=%s volume=%d-%d/%d",
			c.Memory, c.Cpu, c.DeviceType, c.EngineType, c.VolumeMin, c.VolumeMax, c.VolumeStep)
	}

	vpcClient := tencent.NewClient(secretID, secretKey, region, vpcService, "")
	rawVpc, err := vpcClient.Call(ctx, "DescribeVpcs", "2017-03-12", map[string]any{"Limit": "20"})
	if err != nil {
		t.Fatalf("DescribeVpcs: %v", err)
	}
	var vpcs vpcResp
	if err := json.Unmarshal(rawVpc, &vpcs); err != nil {
		t.Fatalf("decode vpcs: %v", err)
	}
	for _, v := range vpcs.VpcSet {
		t.Logf("vpc: id=%s name=%s cidr=%s default=%v", v.VpcID, v.VpcName, v.CidrBlock, v.IsDefault)
	}

	rawSubnet, err := vpcClient.Call(ctx, "DescribeSubnets", "2017-03-12", map[string]any{"Limit": "50"})
	if err != nil {
		t.Fatalf("DescribeSubnets: %v", err)
	}
	var subnets subnetResp
	if err := json.Unmarshal(rawSubnet, &subnets); err != nil {
		t.Fatalf("decode subnets: %v", err)
	}
	for _, s := range subnets.SubnetSet {
		t.Logf("subnet: id=%s name=%s vpc=%s zone=%s cidr=%s default=%v", s.SubnetID, s.SubnetName, s.VpcID, s.Zone, s.CidrBlock, s.IsDefault)
	}

	rawSG, err := vpcClient.Call(ctx, "DescribeSecurityGroups", "2017-03-12", map[string]any{"Limit": "50"})
	if err != nil {
		t.Fatalf("DescribeSecurityGroups: %v", err)
	}
	var sgs sgResp
	if err := json.Unmarshal(rawSG, &sgs); err != nil {
		t.Fatalf("decode security groups: %v", err)
	}
	for _, sg := range sgs.SecurityGroupSet {
		t.Logf("security group: id=%s name=%s", sg.SecurityGroupID, sg.SecurityGroupName)
	}
}

type cdbZoneResp struct {
	DataResult struct {
		Configs []struct {
			Cpu        int    `json:"Cpu"`
			Memory     int    `json:"Memory"`
			DeviceType string `json:"DeviceType"`
			EngineType string `json:"EngineType"`
			VolumeMin  int    `json:"VolumeMin"`
			VolumeMax  int    `json:"VolumeMax"`
			VolumeStep int    `json:"VolumeStep"`
		} `json:"Configs"`
		Regions []struct {
			Region       string `json:"Region"`
			RegionConfig []struct {
				Zone     string `json:"Zone"`
				ZoneID   int    `json:"ZoneId"`
				ZoneName string `json:"ZoneName"`
				Status   int    `json:"Status"`
			} `json:"RegionConfig"`
		} `json:"Regions"`
	} `json:"DataResult"`
}

type vpcResp struct {
	VpcSet []struct {
		VpcID     string `json:"VpcId"`
		VpcName   string `json:"VpcName"`
		CidrBlock string `json:"CidrBlock"`
		IsDefault bool   `json:"IsDefault"`
	} `json:"VpcSet"`
}

type subnetResp struct {
	SubnetSet []struct {
		SubnetID   string `json:"SubnetId"`
		SubnetName string `json:"SubnetName"`
		VpcID      string `json:"VpcId"`
		Zone       string `json:"Zone"`
		CidrBlock  string `json:"CidrBlock"`
		IsDefault  bool   `json:"IsDefault"`
	} `json:"SubnetSet"`
}

type sgResp struct {
	SecurityGroupSet []struct {
		SecurityGroupID   string `json:"SecurityGroupId"`
		SecurityGroupName string `json:"SecurityGroupName"`
	} `json:"SecurityGroupSet"`
}

// TestLiveCreateDryRun 使用腾讯云的 DryRun 预检创建参数，不会真正创建实例、不会产生费用。
func TestLiveCreateDryRun(t *testing.T) {
	secretID := os.Getenv("TENCENT_SECRET_ID")
	secretKey := os.Getenv("TENCENT_SECRET_KEY")
	region := os.Getenv("TENCENT_REGION")
	vpcID := os.Getenv("TENCENT_VPC_ID")
	subnetID := os.Getenv("TENCENT_SUBNET_ID")
	securityGroupID := os.Getenv("TENCENT_SECURITY_GROUP_ID")
	zone := os.Getenv("TENCENT_ZONE")
	if secretID == "" || secretKey == "" || vpcID == "" || subnetID == "" || securityGroupID == "" {
		t.Skip("TENCENT_SECRET_ID / TENCENT_SECRET_KEY / TENCENT_VPC_ID / TENCENT_SUBNET_ID / TENCENT_SECURITY_GROUP_ID not set")
	}
	if region == "" {
		region = "ap-guangzhou"
	}
	if zone == "" {
		zone = region + "-6"
	}
	memoryMB := envInt("TENCENT_DRYRUN_MEMORY_MB", 4000)
	cpu := envInt("TENCENT_DRYRUN_CPU", 2)
	volumeGB := envInt("TENCENT_DRYRUN_VOLUME_GB", 100)

	ctx, cancel := context.WithTimeout(context.Background(), 40*time.Second)
	defer cancel()
	client := tencent.NewClient(secretID, secretKey, region, cdbService, "")

	// 直接复用生产代码的 payload 构造，确保 DryRun 校验的就是真实创建参数。
	payload, err := buildCreatePayloadFromState(&provision.RunState{
		TaskID: "dryrun-" + time.Now().Format("20060102150405"),
		Request: &model.CreateInstanceRequest{
			InstanceName: "dbassistant-dryrun",
		},
		Instance: &model.Instance{AdminPassword: "Dba1!Test123456"},
		Config: &provision.ResolvedConfig{
			Network: provision.Network{
				Region:          region,
				Zone:            zone,
				VpcID:           vpcID,
				SubnetID:        subnetID,
				SecurityGroupID: securityGroupID,
			},
			Spec: provision.Spec{
				LogicalSpec:   "dryrun",
				MemoryMB:      memoryMB,
				CPU:           cpu,
				VolumeGB:      volumeGB,
				EngineVersion: "8.0",
			},
			Port:      3306,
			ProjectID: 0,
		},
	})
	if err != nil {
		t.Fatalf("buildCreatePayloadFromState: %v", err)
	}
	payload.DryRun = true
	resp, err := api.CreateDBInstanceHour(ctx, client, *payload)
	if err != nil {
		t.Fatalf("CreateDBInstanceHour DryRun: %v", err)
	}
	t.Logf("CreateDBInstanceHour DryRun ok (memory=%dMB cpu=%d volume=%dGB): %+v", memoryMB, cpu, volumeGB, resp)
}

func envInt(key string, fallback int) int {
	if v := os.Getenv(key); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return fallback
}

// TestLiveDeleteInstance 是清理工具：按实例 ID 隔离并下线腾讯云 CDB 实例。
// 仅在 TENCENT_INSTANCE_ID 存在时执行，避免误删。
func TestLiveDeleteInstance(t *testing.T) {
	secretID := os.Getenv("TENCENT_SECRET_ID")
	secretKey := os.Getenv("TENCENT_SECRET_KEY")
	region := os.Getenv("TENCENT_REGION")
	instanceID := os.Getenv("TENCENT_INSTANCE_ID")
	if secretID == "" || secretKey == "" || instanceID == "" {
		t.Skip("TENCENT_SECRET_ID / TENCENT_SECRET_KEY / TENCENT_INSTANCE_ID not set")
	}
	if region == "" {
		region = "ap-guangzhou"
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()
	provider := New()
	cfg := &provision.ResolvedConfig{
		Credential: provision.Credential{
			Provider:  constant.CLOUD_PROVIDER_TENCENT,
			SecretID:  secretID,
			SecretKey: secretKey,
			Region:    region,
		},
	}
	if err := provider.DeleteInstance(ctx, cfg, instanceID); err != nil {
		t.Fatalf("delete instance %s: %v", instanceID, err)
	}
	t.Logf("instance %s deleted", instanceID)
}

// TestLiveAccountBalance 查询腾讯云账户余额，用于区分“鉴权失败”和“余额不足”。
func TestLiveAccountBalance(t *testing.T) {
	secretID := os.Getenv("TENCENT_SECRET_ID")
	secretKey := os.Getenv("TENCENT_SECRET_KEY")
	if secretID == "" || secretKey == "" {
		t.Skip("TENCENT_SECRET_ID / TENCENT_SECRET_KEY not set")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	client := tencent.NewClient(secretID, secretKey, "", "billing", "billing.tencentcloudapi.com")
	raw, err := client.Call(ctx, "DescribeAccountBalance", "2018-07-09", map[string]any{})
	if err != nil {
		t.Fatalf("DescribeAccountBalance: %v", err)
	}
	t.Logf("account balance: %s", string(raw))
}

// TestLiveDescribeInstance 只读查询单实例原始信息，用于排查网络/公网访问配置。
func TestLiveDescribeInstance(t *testing.T) {
	secretID := os.Getenv("TENCENT_SECRET_ID")
	secretKey := os.Getenv("TENCENT_SECRET_KEY")
	region := os.Getenv("TENCENT_REGION")
	instanceID := os.Getenv("TENCENT_INSTANCE_ID")
	if secretID == "" || secretKey == "" || instanceID == "" {
		t.Skip("TENCENT_SECRET_ID / TENCENT_SECRET_KEY / TENCENT_INSTANCE_ID not set")
	}
	if region == "" {
		region = "ap-guangzhou"
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	client := tencent.NewClient(secretID, secretKey, region, cdbService, "")
	raw, err := client.Call(ctx, actionDescribeDBInstances, cdbVersion, map[string]any{
		"InstanceIds": []string{instanceID},
	})
	if err != nil {
		t.Fatalf("DescribeDBInstances: %v", err)
	}
	t.Logf("instance info: %s", string(raw))
}

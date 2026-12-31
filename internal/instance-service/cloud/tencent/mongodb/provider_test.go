package mongodb

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"

	cdb "DBAssistant/internal/instance-service/cloud/tencent"
	model "DBAssistant/internal/instance-service/models"
	"DBAssistant/internal/instance-service/provision"
	"DBAssistant/pkg/constant"
)

type mockTransport struct {
	actions []string
	payload map[string]any
	respond func(action string) string
}

func (m *mockTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	body, _ := io.ReadAll(req.Body)
	_ = json.Unmarshal(body, &m.payload)
	action := req.Header.Get("X-TC-Action")
	m.actions = append(m.actions, action)
	return &http.Response{
		StatusCode: http.StatusOK,
		Status:     "200 OK",
		Header:     make(http.Header),
		Body:       io.NopCloser(strings.NewReader(m.respond(action))),
	}, nil
}

func newTestProvider(mock *mockTransport) *Provider {
	return &Provider{clientFactory: func(cfg *provision.ResolvedConfig) *cdb.Client {
		client := cdb.NewClient("ak", "sk", cfg.Credential.Region, serviceName, endpoint)
		client.HTTP = &http.Client{Transport: mock}
		return client
	}}
}

func TestMongoProviderCapabilities(t *testing.T) {
	t.Parallel()
	provider := New()
	caps := provider.Capabilities()
	if _, ok := caps.DBTypes[constant.DB_TYPE_MONGODB]; !ok || len(caps.DBTypes) != 1 {
		t.Fatalf("unexpected capabilities: %+v", caps)
	}
}

func TestMongoCreateAndDescribe(t *testing.T) {
	t.Parallel()
	mock := &mockTransport{respond: func(action string) string {
		switch action {
		case "CreateDBInstanceHour":
			return `{"Response":{"InstanceIds":["cmgo-test"]}}`
		case "DescribeDBInstances":
			return `{"Response":{"InstanceList":[{"InstanceId":"cmgo-test","InstanceName":"mongo","Status":2,"Vip":"10.0.0.1","Vport":27017,"Memory":4096,"Volume":102400,"MongoVersion":"MONGO_60_WT","Zone":"ap-guangzhou-3","Region":"ap-guangzhou"}]}}`
		case "IsolateDBInstance", "OfflineIsolatedDBInstance":
			return `{"Response":{"AsyncRequestId":"1"}}`
		default:
			return `{"Response":{}}`
		}
	}}
	provider := newTestProvider(mock)
	cfg := &provision.ResolvedConfig{
		Credential: provision.Credential{Region: "ap-guangzhou"},
		Network:    provision.Network{Zone: "ap-guangzhou-3", VpcID: "vpc-1", SubnetID: "subnet-1", SecurityGroupID: "sg-test"},
		Spec:       provision.Spec{MemoryMB: 4096, VolumeGB: 100, CPU: 2, EngineVersion: "6.0"},
	}
	instance := &model.Instance{InstanceID: "inst-1", InstanceName: "mongo", AdminPassword: "Pass@12345"}
	state := &provision.RunState{TaskID: "task-1", Request: &model.CreateInstanceRequest{DBType: constant.DB_TYPE_MONGODB, InstanceName: "mongo"}, Instance: instance}
	if err := provider.validateStep().Run(context.Background(), state); err != nil {
		t.Fatalf("Validate: %v", err)
	}
	state.Config = cfg
	state.Store = &noopStore{}
	if err := provider.createInstanceStep().Run(context.Background(), state); err != nil {
		t.Fatalf("Create: %v", err)
	}
	if instance.CloudInstanceID != "cmgo-test" || instance.AdminAccount != defaultUser || instance.Port != defaultPort {
		t.Fatalf("unexpected instance: %+v", instance)
	}
	if mock.payload["MongoVersion"] != "MONGO_60_WT" || mock.payload["Memory"] != float64(4) {
		t.Fatalf("unexpected create payload: %+v", mock.payload)
	}
	remote, err := provider.DescribeInstance(context.Background(), cfg, "cmgo-test")
	if err != nil {
		t.Fatalf("Describe: %v", err)
	}
	if remote.Status != provision.RemoteStatusRunning || remote.IP != "10.0.0.1" || remote.Port != 27017 {
		t.Fatalf("unexpected remote: %+v", remote)
	}
}

type noopStore struct{}

func (noopStore) Create(context.Context, *model.Instance) error                 { return nil }
func (noopStore) Update(context.Context, *model.Instance) error                 { return nil }
func (noopStore) SaveNodes(context.Context, string, []model.InstanceNode) error { return nil }

func TestMongoShardedCreatePayload(t *testing.T) {
	t.Parallel()
	mock := &mockTransport{respond: func(action string) string {
		switch action {
		case "CreateDBInstanceHour":
			return `{"Response":{"InstanceIds":["cmgo-shard"]}}`
		case "DescribeDBInstances":
			return `{"Response":{"InstanceList":[{"InstanceId":"cmgo-shard","Status":2,"ClusterType":1,"ReplicateSetNum":2,"NodeNum":3,"MongosNum":3,"Vip":"10.0.0.2","Vport":27017}]}}`
		default:
			return `{"Response":{}}`
		}
	}}
	provider := newTestProvider(mock)
	cfg := &provision.ResolvedConfig{
		Credential: provision.Credential{Region: "ap-guangzhou"},
		Network:    provision.Network{Zone: "ap-guangzhou-3", VpcID: "vpc-1", SubnetID: "subnet-1", SecurityGroupID: "sg-test"},
		Spec:       provision.Spec{MemoryMB: 4096, VolumeGB: 100, EngineVersion: "6.0"},
	}
	instance := &model.Instance{InstanceID: "inst-shard", InstanceName: "mongo-shard", AdminPassword: "Pass@12345"}
	state := &provision.RunState{
		TaskID:   "task-shard",
		Request:  &model.CreateInstanceRequest{DBType: constant.DB_TYPE_MONGODB, InstanceName: "mongo-shard", Topology: model.Topology{Mode: constant.DEPLOYMENT_MODE_SHARD, Groups: map[string]model.NodeGroup{"shard": {Count: 2}, "replica": {Count: 3}, "mongos": {Count: 3}}}},
		Instance: instance,
	}
	if err := provider.validateStep().Run(context.Background(), state); err != nil {
		t.Fatalf("Validate: %v", err)
	}
	state.Config = cfg
	state.Store = &noopStore{}
	if err := provider.createInstanceStep().Run(context.Background(), state); err != nil {
		t.Fatalf("Create: %v", err)
	}
	if instance.DeploymentMode != constant.DEPLOYMENT_MODE_SHARD {
		t.Fatalf("unexpected instance mode: %+v", instance)
	}
	if mock.payload["ClusterType"] != "SHARD" || mock.payload["ReplicateSetNum"] != float64(2) || mock.payload["MongosNum"] != float64(3) {
		t.Fatalf("unexpected sharded payload: %+v", mock.payload)
	}
	remote, err := provider.DescribeInstance(context.Background(), cfg, "cmgo-shard")
	if err != nil {
		t.Fatalf("Describe: %v", err)
	}
	if remote.Topology.Mode != constant.DEPLOYMENT_MODE_SHARD || remote.Topology.Count("shard") != 2 || remote.Topology.Count("mongos") != 3 {
		t.Fatalf("unexpected sharded remote: %+v", remote)
	}
}

func TestMongoDeploymentModeValidation(t *testing.T) {
	t.Parallel()
	if _, err := normalizeDeploymentMode("bad"); err == nil {
		t.Fatal("invalid deployment mode should be rejected")
	}
	if mode, err := normalizeDeploymentMode(""); err != nil || mode != constant.DEPLOYMENT_MODE_REPLSET {
		t.Fatalf("default mode: %s, %v", mode, err)
	}
}

func TestMongoDescribeInstanceDetailsShape(t *testing.T) {
	t.Parallel()
	mock := &mockTransport{respond: func(action string) string {
		switch action {
		case "DescribeDBInstances":
			return `{"Response":{"InstanceDetails":[{"InstanceId":"cmgo-real","InstanceName":"m","Status":2,"ClusterType":0,"ReplicationSetNum":1,"MongosNodeNum":0,"MongoVersion":"MONGO_50_WT","Vip":"10.88.1.4;10.88.1.3","Vport":27017,"Memory":4096,"Volume":102400,"Zone":"ap-guangzhou-6","Region":"ap-guangzhou","ReplicaSets":[{"SecondaryNum":2}]}]}}`
		case "DescribeDBInstanceNodeProperty":
			return `{"Response":{"ReplicateSets":[{"Nodes":[{"NodeName":"cmgo-real_0-node-primary","Address":"10.88.1.4:27017","Role":"PRIMARY","Status":"NORMAL","Zone":"ap-guangzhou-6"}]}]}}`
		default:
			return `{"Response":{}}`
		}
	}}
	provider := newTestProvider(mock)
	cfg := &provision.ResolvedConfig{Credential: provision.Credential{Region: "ap-guangzhou"}}
	remote, err := provider.DescribeInstance(context.Background(), cfg, "cmgo-real")
	if err != nil {
		t.Fatalf("Describe: %v", err)
	}
	if remote.Status != provision.RemoteStatusRunning || remote.IP != "10.88.1.4" || remote.Port != 27017 || !remote.Ready {
		t.Fatalf("unexpected remote: %+v", remote)
	}
	if remote.Topology.Mode != constant.DEPLOYMENT_MODE_REPLSET || remote.Topology.Count("replica") != 3 {
		t.Fatalf("unexpected topology: %+v", remote)
	}
	if len(remote.Nodes) != 1 || remote.Nodes[0].Role != "PRIMARY" {
		t.Fatalf("unexpected nodes: %+v", remote.Nodes)
	}
}

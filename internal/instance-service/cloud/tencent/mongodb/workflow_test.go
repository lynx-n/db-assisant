package mongodb

import (
	"context"
	"net/http"
	"testing"
	"time"

	cdb "DBAssistant/internal/instance-service/cloud/tencent"
	model "DBAssistant/internal/instance-service/models"
	"DBAssistant/internal/instance-service/provision"
	"DBAssistant/pkg/constant"
)

type fullWorkflowStore struct {
	created bool
	updated *model.Instance
	nodes   bool
}

func (s *fullWorkflowStore) Create(context.Context, *model.Instance) error {
	s.created = true
	return nil
}
func (s *fullWorkflowStore) Update(_ context.Context, instance *model.Instance) error {
	s.updated = instance
	return nil
}
func (s *fullWorkflowStore) SaveNodes(context.Context, string, []model.InstanceNode) error {
	s.nodes = true
	return nil
}

type fullWorkflowResolver struct{ cfg *provision.ResolvedConfig }

func (r fullWorkflowResolver) Resolve(context.Context, *model.CreateInstanceRequest) (*provision.ResolvedConfig, error) {
	return r.cfg, nil
}
func (fullWorkflowResolver) Options(context.Context) ([]provision.ProviderOption, error) {
	return nil, nil
}

type fullWorkflowRecorder struct{}

func (fullWorkflowRecorder) TaskRunning(string, string) error             { return nil }
func (fullWorkflowRecorder) StepStarted(string, int) error                { return nil }
func (fullWorkflowRecorder) StepSucceeded(string, int, string) error      { return nil }
func (fullWorkflowRecorder) StepSkipped(string, int, string) error        { return nil }
func (fullWorkflowRecorder) StepFailed(string, int, string, string) error { return nil }
func (fullWorkflowRecorder) TaskSucceeded(string) error                   { return nil }
func (fullWorkflowRecorder) TaskFailed(string, string, bool) error        { return nil }

func TestMongoCreateWorkflow(t *testing.T) {
	t.Parallel()
	mock := &mockTransport{respond: func(action string) string {
		switch action {
		case "CreateDBInstanceHour":
			return `{"Response":{"InstanceIds":["cmgo-it"]}}`
		case "DescribeDBInstances":
			return `{"Response":{"InstanceDetails":[{"InstanceId":"cmgo-it","InstanceName":"mongo-it","Status":2,"ClusterType":0,"ReplicationSetNum":1,"NodeNum":3,"Vip":"10.0.0.2","Vport":27017,"Memory":4096,"Volume":102400,"MongoVersion":"MONGO_60_WT","Zone":"ap-guangzhou-3","Region":"ap-guangzhou","ReplicaSets":[{"SecondaryNum":2}]}]}}`
		case "DescribeDBInstanceNodeProperty":
			return `{"Response":{"ReplicateSets":[{"Nodes":[{"NodeName":"cmgo-it_0-node-primary","Address":"10.0.0.2:27017","Role":"PRIMARY","Status":"NORMAL","Zone":"ap-guangzhou-3"}]}]}}`
		default:
			return `{"Response":{}}`
		}
	}}
	provider := &Provider{clientFactory: func(cfg *provision.ResolvedConfig) *cdb.Client {
		client := cdb.NewClient("ak", "sk", cfg.Credential.Region, serviceName, endpoint)
		client.HTTP = &http.Client{Transport: mock}
		return client
	}}
	store := &fullWorkflowStore{}
	cfg := &provision.ResolvedConfig{
		Credential: provision.Credential{Region: "ap-guangzhou"},
		Network:    provision.Network{Region: "ap-guangzhou", Zone: "ap-guangzhou-3", VpcID: "vpc-1", SubnetID: "subnet-1", SecurityGroupID: "sg-test"},
		Spec:       provision.Spec{MemoryMB: 4096, VolumeGB: 100, CPU: 2, EngineVersion: "6.0"},
		Port:       27017, WaitTimeout: time.Second, PollInterval: time.Millisecond,
	}
	state := &provision.RunState{
		TaskID: "task-it", Kind: provision.WorkflowKindCreate,
		Request:   &model.CreateInstanceRequest{DBType: constant.DB_TYPE_MONGODB, InstanceName: "mongo-it", Count: 1},
		Instance:  &model.Instance{InstanceID: "inst-it", InstanceName: "mongo-it"},
		Resolver:  fullWorkflowResolver{cfg: cfg},
		Provider:  provider,
		Store:     store,
		Artifacts: map[string]any{},
	}
	if err := (&provision.Runner{Recorder: fullWorkflowRecorder{}}).Run(context.Background(), provider.CreateWorkflow(), state); err != nil {
		t.Fatalf("Run: %v", err)
	}
	if !store.created || store.updated == nil || !store.nodes {
		t.Fatalf("store incomplete: created=%v updated=%v nodes=%v", store.created, store.updated, store.nodes)
	}
	if store.updated.CloudInstanceID != "cmgo-it" || store.updated.AdminAccount != defaultUser || store.updated.Port != defaultPort {
		t.Fatalf("unexpected instance: %+v", store.updated)
	}
}

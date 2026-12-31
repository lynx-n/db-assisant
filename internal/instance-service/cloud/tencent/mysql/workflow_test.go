package mysql

import (
	"context"
	"net/http"
	"testing"
	"time"

	tencent "DBAssistant/internal/instance-service/cloud/tencent"
	model "DBAssistant/internal/instance-service/models"
	"DBAssistant/internal/instance-service/provision"
	"DBAssistant/pkg/constant"
)

type workflowStore struct {
	created bool
	updated *model.Instance
	nodes   bool
}

func (s *workflowStore) Create(context.Context, *model.Instance) error { s.created = true; return nil }
func (s *workflowStore) Update(_ context.Context, instance *model.Instance) error {
	s.updated = instance
	return nil
}
func (s *workflowStore) SaveNodes(context.Context, string, []model.InstanceNode) error {
	s.nodes = true
	return nil
}

type workflowResolver struct{ cfg *provision.ResolvedConfig }

func (r workflowResolver) Resolve(context.Context, *model.CreateInstanceRequest) (*provision.ResolvedConfig, error) {
	return r.cfg, nil
}
func (workflowResolver) Options(context.Context) ([]provision.ProviderOption, error) { return nil, nil }

type workflowRecorder struct{}

func (workflowRecorder) TaskRunning(string, string) error             { return nil }
func (workflowRecorder) StepStarted(string, int) error                { return nil }
func (workflowRecorder) StepSucceeded(string, int, string) error      { return nil }
func (workflowRecorder) StepSkipped(string, int, string) error        { return nil }
func (workflowRecorder) StepFailed(string, int, string, string) error { return nil }
func (workflowRecorder) TaskSucceeded(string) error                   { return nil }
func (workflowRecorder) TaskFailed(string, string, bool) error        { return nil }

func TestMySQLCreateWorkflow(t *testing.T) {
	t.Parallel()
	mock := &mockTransport{respond: func(action string, _ map[string]any) string {
		switch action {
		case "CreateDBInstanceHour", "CreateDBInstance":
			return `{"Response":{"InstanceIds":["cdb-1"],"DealIds":["deal-1"]}}`
		case "DescribeDBInstances":
			return `{"Response":{"TotalCount":1,"Items":[{"InstanceId":"cdb-1","InstanceName":"mysql-it","Status":1,"TaskStatus":0,"Vip":"10.0.0.1","Vport":3306,"Zone":"ap-guangzhou-3","Region":"ap-guangzhou","Memory":4096,"Volume":100,"EngineVersion":"8.0"}]}}`
		case "DescribeAccounts":
			return `{"Response":{"Items":[{"User":"root","Host":"%"}]}}`
		default:
			return `{"Response":{}}`
		}
	}}
	provider := &Provider{clientFactory: func(cfg *provision.ResolvedConfig) *tencent.Client {
		client := tencent.NewClient("ak", "sk", cfg.Credential.Region, cdbService, "cdb.tencentcloudapi.com")
		client.HTTP = &http.Client{Transport: mock}
		return client
	}}
	store := &workflowStore{}
	cfg := &provision.ResolvedConfig{
		Credential: provision.Credential{Region: "ap-guangzhou"},
		Network:    provision.Network{Region: "ap-guangzhou", Zone: "ap-guangzhou-3", VpcID: "vpc-1", SubnetID: "subnet-1"},
		Spec:       provision.Spec{MemoryMB: 4096, VolumeGB: 100, CPU: 2, EngineVersion: "8.0"},
		Port:       3306, WaitTimeout: time.Second, PollInterval: time.Millisecond,
	}
	state := &provision.RunState{
		TaskID: "task-it", Kind: provision.WorkflowKindCreate,
		Request:   &model.CreateInstanceRequest{DBType: constant.DB_TYPE_MYSQL, InstanceName: "mysql-it", Count: 1},
		Instance:  &model.Instance{InstanceID: "inst-it", InstanceName: "mysql-it"},
		Resolver:  workflowResolver{cfg: cfg},
		Provider:  provider,
		Store:     store,
		Artifacts: map[string]any{},
	}
	if err := (&provision.Runner{Recorder: workflowRecorder{}}).Run(context.Background(), provider.CreateWorkflow(), state); err != nil {
		t.Fatalf("Run: %v", err)
	}
	if !store.created || store.updated == nil || !store.nodes {
		t.Fatalf("store incomplete: created=%v updated=%v nodes=%v", store.created, store.updated, store.nodes)
	}
	if store.updated.CloudInstanceID != "cdb-1" || store.updated.Status != model.InstanceStatusRunning {
		t.Fatalf("unexpected instance: %+v", store.updated)
	}
}

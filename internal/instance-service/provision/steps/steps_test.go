package steps

import (
	"context"
	"testing"

	model "DBAssistant/internal/instance-service/models"
	"DBAssistant/internal/instance-service/provision"
	"DBAssistant/pkg/constant"
)

type fakeStore struct {
	created bool
	updated bool
	nodes   bool
}

func (f *fakeStore) Create(context.Context, *model.Instance) error { f.created = true; return nil }
func (f *fakeStore) Update(context.Context, *model.Instance) error { f.updated = true; return nil }
func (f *fakeStore) SaveNodes(context.Context, string, []model.InstanceNode) error {
	f.nodes = true
	return nil
}

type fakeResolver struct{}

func (fakeResolver) Resolve(context.Context, *model.CreateInstanceRequest) (*provision.ResolvedConfig, error) {
	return &provision.ResolvedConfig{
		Provider: "tencentcloud", AccountName: "test",
		Network: provision.Network{Region: "ap-guangzhou", Zone: "ap-guangzhou-3", VpcID: "vpc-1", SubnetID: "subnet-1"},
		Spec:    provision.Spec{LogicalSpec: "1C1G", MemoryMB: 1024, CPU: 1, VolumeGB: 100, EngineVersion: "8.0"},
		Port:    3306, WaitTimeout: 1, PollInterval: 1,
	}, nil
}
func (fakeResolver) Options(context.Context) ([]provision.ProviderOption, error) { return nil, nil }

type fakeProvider struct{ ready bool }

func (f fakeProvider) Name() string        { return "tencentcloud" }
func (f fakeProvider) DisplayName() string { return "Tencent" }
func (f fakeProvider) Capabilities() provision.ProviderCapabilities {
	return provision.ProviderCapabilities{}
}
func (f fakeProvider) CreateWorkflow() provision.Workflow { return provision.Workflow{} }
func (f fakeProvider) OperationWorkflow(provision.OperationType) (provision.Workflow, bool) {
	return provision.Workflow{}, false
}
func (f fakeProvider) DescribeInstance(context.Context, *provision.ResolvedConfig, string) (*provision.RemoteInstance, error) {
	return &provision.RemoteInstance{CloudInstanceID: "cloud-1", Status: provision.RemoteStatusRunning, IP: "10.0.0.1", Port: 3306, MemoryMB: 1024, VolumeGB: 100, Ready: f.ready}, nil
}
func (f fakeProvider) DeleteInstance(context.Context, *provision.ResolvedConfig, string) error {
	return nil
}

type fakeSystemAccounts struct{ called bool }

func (f *fakeSystemAccounts) InitSystemAccounts(context.Context, *model.Instance) error {
	f.called = true
	return nil
}

func newTestState() (*provision.RunState, *fakeStore) {
	store := &fakeStore{}
	state := &provision.RunState{
		TaskID: "task-1",
		Request: &model.CreateInstanceRequest{
			DBType: constant.DB_TYPE_MYSQL, InstanceName: "mysql-test", Count: 1,
		},
		Instance: &model.Instance{},
		Resolver: fakeResolver{},
		Store:    store,
		Provider: fakeProvider{ready: true},
	}
	return state, store
}

func TestCommonCreateSteps(t *testing.T) {
	t.Parallel()
	state, store := newTestState()
	if err := Validate().Run(context.Background(), state); err != nil {
		t.Fatalf("Validate: %v", err)
	}
	if state.Instance.InstanceID == "" || state.Instance.AdminPassword == "" {
		t.Fatalf("instance not initialized: %+v", state.Instance)
	}
	if err := ResolveConfig().Run(context.Background(), state); err != nil {
		t.Fatalf("ResolveConfig: %v", err)
	}
	if !store.created || state.Config == nil || state.Artifacts[provision.ArtifactDraftPersisted] != true {
		t.Fatalf("resolve result invalid: store=%+v config=%+v", store, state.Config)
	}
	if err := WaitReady().Run(context.Background(), state); err != nil {
		t.Fatalf("WaitReady: %v", err)
	}
	if state.Remote == nil || !store.updated {
		t.Fatalf("wait result invalid: remote=%+v store=%+v", state.Remote, store)
	}
	if err := Persist().Run(context.Background(), state); err != nil {
		t.Fatalf("Persist: %v", err)
	}
	if !store.nodes {
		t.Fatal("nodes were not persisted")
	}
}

func TestInitSystemAccountsStep(t *testing.T) {
	t.Parallel()
	state, _ := newTestState()
	accounts := &fakeSystemAccounts{}
	state.SystemAccounts = accounts
	if err := InitSystemAccounts().Run(context.Background(), state); err != nil {
		t.Fatalf("InitSystemAccounts: %v", err)
	}
	if !accounts.called {
		t.Fatal("system account provisioner was not called")
	}
	if err := InitSystemAccounts().Run(context.Background(), &provision.RunState{}); err == nil {
		t.Fatal("missing system accounts should skip, not succeed")
	}
}

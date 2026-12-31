package instance

import (
	"context"
	"errors"
	"testing"

	model "DBAssistant/internal/instance-service/models"
	"DBAssistant/internal/instance-service/provision"
	"DBAssistant/internal/instance-service/repository"
	"DBAssistant/pkg/constant"
)

type fakeSyncInstanceRepository struct {
	instance *model.Instance
	existing []model.Instance
	nodes    []model.InstanceNode
	updated  *model.Instance
	saved    []model.InstanceNode
}

func (f *fakeSyncInstanceRepository) ImportInstance(*model.Instance) error { return nil }
func (f *fakeSyncInstanceRepository) CreateInstance(*model.Instance) error { return nil }
func (f *fakeSyncInstanceRepository) GetInstanceByInstanceID(string) (*model.Instance, error) {
	return f.instance, nil
}
func (f *fakeSyncInstanceRepository) GetInstanceNodes(string) ([]model.InstanceNode, error) {
	return f.nodes, nil
}
func (f *fakeSyncInstanceRepository) ListInstances(model.InstanceRequest) ([]model.Instance, int, error) {
	return f.existing, len(f.existing), nil
}
func (f *fakeSyncInstanceRepository) UpdateInstance(instance *model.Instance) error {
	f.updated = instance
	return nil
}
func (f *fakeSyncInstanceRepository) DeleteInstance(string) error { return nil }
func (f *fakeSyncInstanceRepository) SaveNodes(_ string, nodes []model.InstanceNode) error {
	f.saved = nodes
	return nil
}

var _ repository.InstanceRepository = (*fakeSyncInstanceRepository)(nil)

type fakeSyncProvider struct {
	remote *provision.RemoteInstance
}

func (f *fakeSyncProvider) Name() string        { return "fakecloud" }
func (f *fakeSyncProvider) DisplayName() string { return "Fake Cloud" }
func (f *fakeSyncProvider) Capabilities() provision.ProviderCapabilities {
	return provision.ProviderCapabilities{DBTypes: map[string]provision.DatabaseTypeCapability{"MySQL": {}}}
}
func (f *fakeSyncProvider) CreateWorkflow() provision.Workflow { return provision.Workflow{} }
func (f *fakeSyncProvider) OperationWorkflow(provision.OperationType) (provision.Workflow, bool) {
	return provision.Workflow{}, false
}
func (f *fakeSyncProvider) DescribeInstance(context.Context, *provision.ResolvedConfig, string) (*provision.RemoteInstance, error) {
	return f.remote, nil
}
func (f *fakeSyncProvider) DeleteInstance(context.Context, *provision.ResolvedConfig, string) error {
	return nil
}

type fakeSyncLoader struct {
	cfg *provision.ResolvedConfig
}

func (f fakeSyncLoader) Load(context.Context, string) (*provision.ResolvedConfig, error) {
	return f.cfg, nil
}

func TestInstanceSyncUsesProviderAndPublicEndpoint(t *testing.T) {
	t.Parallel()
	repo := &fakeSyncInstanceRepository{
		instance: &model.Instance{
			InstanceID:      "inst-1",
			CloudProvider:   "fakecloud",
			DBType:          "MySQL",
			CloudInstanceID: "cloud-1",
			Status:          "creating",
			IP:              "10.0.0.1",
			Host:            "10.0.0.1",
			Port:            3306,
			InstanceName:    "sync-test",
		},
		nodes: []model.InstanceNode{{InstanceID: "inst-1", Role: model.InstanceNodeRoleMaster, IP: "10.0.0.1", Port: 3306}},
	}
	provider := &fakeSyncProvider{remote: &provision.RemoteInstance{
		CloudInstanceID: "cloud-1",
		Status:          "running",
		IP:              "10.0.0.1",
		Port:            3306,
		PublicIP:        "db.example.com",
		PublicPort:      13306,
		Zone:            "zone-a",
		Region:          "region-a",
		EngineVersion:   "8.0",
		MemoryMB:        2000,
		VolumeGB:        100,
		Ready:           true,
	}}
	registry := provision.NewRegistry()
	registry.MustRegister(provider)
	svc := NewSyncService(registry, fakeSyncLoader{cfg: &provision.ResolvedConfig{
		UsePublicEndpoint: true,
	}}, repo)

	got, err := svc.SyncInstance(context.Background(), "inst-1")
	if err != nil {
		t.Fatalf("Sync: %v", err)
	}
	if got.IP != "db.example.com" || got.Host != "db.example.com" || got.Port != 13306 {
		t.Fatalf("unexpected endpoint: %+v", got)
	}
	if got.Status != "running" || got.Version != "8.0" || got.Memory != 2 || got.StorageGB != 100 {
		t.Fatalf("unexpected metadata: %+v", got)
	}
	if len(repo.saved) != 1 || repo.saved[0].IP != "db.example.com" || repo.saved[0].Port != 13306 {
		t.Fatalf("unexpected node sync: %+v", repo.saved)
	}
}

func TestInstanceSyncRejectsLocalInstance(t *testing.T) {
	t.Parallel()
	repo := &fakeSyncInstanceRepository{instance: &model.Instance{
		InstanceID:    "local-1",
		CloudProvider: "local",
	}}
	registry := provision.NewRegistry()
	svc := NewSyncService(registry, fakeSyncLoader{cfg: &provision.ResolvedConfig{}}, repo)
	_, err := svc.SyncInstance(context.Background(), "local-1")
	if !errors.Is(err, constant.ErrInstanceCloudSyncUnsupported) {
		t.Fatalf("expected ErrInstanceCloudSyncUnsupported, got %v", err)
	}
}

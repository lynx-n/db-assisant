//go:build integration

package provisionapp

import (
	"context"
	"fmt"
	"testing"
	"time"

	cloudconfig "DBAssistant/internal/instance-service/config"
	model "DBAssistant/internal/instance-service/models"
	"DBAssistant/internal/instance-service/provision"
	"DBAssistant/internal/instance-service/repository"
	"DBAssistant/pkg/constant"
	"DBAssistant/pkg/middlerware/db"
	"DBAssistant/pkg/utils"
)

// TestProvisionFlowWithFakeProvider 用真实配置管理 + 真实 MySQL，跑完整的 CreateStep 流水线。
// 不调用腾讯云创建接口，避免产生费用；腾讯云的创建参数由 live_probe_test.go 的 DryRun 覆盖。
func TestProvisionFlowWithFakeProvider(t *testing.T) {
	cfg, err := utils.LoadConfig("../../../cmd/instance-service/config-dev.yml")
	if err != nil {
		t.Skipf("load config: %v", err)
	}
	if err := db.InitDBFromConfig(db.ConfigFromDB(cfg.DBConfig)); err != nil {
		t.Skipf("connect mysql: %v", err)
	}
	if err := utils.InitSnowflake(1); err != nil {
		t.Fatalf("init snowflake: %v", err)
	}

	registry := provision.NewRegistry()
	fake := &fakeProvider{}
	registry.MustRegister(fake)
	svc := NewProvisionServiceWith(
		registry,
		nil,
		cloudconfig.NewResolver(),
		repository.NewProvisionTaskRepository(),
		repository.NewInstanceRepository(),
		nil,
	)

	suffix := time.Now().Format("150405.000")
	req := &model.CreateInstanceRequest{
		CloudProvider: "tencent",
		DBType:        constant.DB_TYPE_MYSQL,
		Spec:          "2C4G",
		StorageGB:     100,
		InstanceName:  "it-provision-" + suffix,
		ClientToken:   "it-token-" + suffix,
	}
	view, err := svc.SubmitCreateTask(req)
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	t.Cleanup(func() {
		_ = db.DB.Exec("DELETE FROM t_db_provision_task_step WHERE task_id = ?", view.TaskID).Error
		_ = db.DB.Exec("DELETE FROM t_db_provision_task WHERE task_id = ?", view.TaskID).Error
		_ = db.DB.Exec("DELETE FROM t_db_instance_node WHERE instance_id = ?", view.InstanceID).Error
		_ = db.DB.Exec("DELETE FROM t_db_instance WHERE instance_id = ?", view.InstanceID).Error
	})

	var final *model.ProvisionTaskView
	for i := 0; i < 100; i++ {
		final, err = svc.GetCreateTask(view.TaskID)
		if err != nil {
			t.Fatalf("get task: %v", err)
		}
		if final.Status == model.ProvisionStatusSucceeded || final.Status == model.ProvisionStatusFailed || final.Status == model.ProvisionStatusRollbackFailed {
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	if final == nil || final.Status != model.ProvisionStatusSucceeded {
		t.Fatalf("task not succeeded: %+v", final)
	}
	if len(final.Steps) != len(provision.CreateWorkflowCodes) {
		t.Fatalf("expected %d steps, got %d", len(provision.CreateWorkflowCodes), len(final.Steps))
	}
	for i, step := range final.Steps {
		if step.Name != string(provision.CreateWorkflowCodes[i]) {
			t.Fatalf("step %d expected %s, got %s", i+1, provision.CreateWorkflowCodes[i], step.Name)
		}
		if provision.IsOptionalStep(provision.CreateWorkflowCodes[i]) {
			if step.Status != model.StepStatusSkipped || step.Reason == "" {
				t.Fatalf("optional step %s should be skipped with reason, got status=%s reason=%q", step.Name, step.Status, step.Reason)
			}
			continue
		}
		if step.Status != model.StepStatusSucceeded {
			t.Fatalf("step %s status=%s err=%s", step.Name, step.Status, step.Error)
		}
	}

	inst, err := repository.NewInstanceRepository().GetInstanceByInstanceID(final.InstanceID)
	if err != nil {
		t.Fatalf("get instance: %v", err)
	}
	if inst == nil {
		t.Fatal("instance not found")
	}
	if inst.CloudInstanceID == "" || inst.Status != "running" {
		t.Fatalf("unexpected instance: cloudId=%q status=%q", inst.CloudInstanceID, inst.Status)
	}
	if inst.CloudProvider != "tencentcloud" {
		t.Fatalf("unexpected provider: %s", inst.CloudProvider)
	}
	nodes, err := repository.NewInstanceRepository().GetInstanceNodes(final.InstanceID)
	if err != nil {
		t.Fatalf("get nodes: %v", err)
	}
	if len(nodes) != 1 || nodes[0].IP != "10.0.0.10" {
		t.Fatalf("unexpected nodes: %+v", nodes)
	}

	options, err := svc.ListCreateOptions(context.Background())
	if err != nil {
		t.Fatalf("options: %v", err)
	}
	var tencentOption *provision.ProviderOption
	for i := range options {
		if options[i].Provider == "tencentcloud" {
			tencentOption = &options[i]
		}
	}
	if tencentOption == nil || len(tencentOption.Specs) < 6 {
		t.Fatalf("unexpected options: %+v", options)
	}
}

// TestProvisionRollbackOnWaitFailure 验证“云上已创建但等待失败”会触发逆序补偿并删除云实例。
func TestProvisionRollbackOnWaitFailure(t *testing.T) {
	cfg, err := utils.LoadConfig("../../../cmd/instance-service/config-dev.yml")
	if err != nil {
		t.Skipf("load config: %v", err)
	}
	if err := db.InitDBFromConfig(db.ConfigFromDB(cfg.DBConfig)); err != nil {
		t.Skipf("connect mysql: %v", err)
	}
	if err := utils.InitSnowflake(1); err != nil {
		t.Fatalf("init snowflake: %v", err)
	}

	registry := provision.NewRegistry()
	fake := &fakeProvider{describeFailed: true}
	registry.MustRegister(fake)
	svc := NewProvisionServiceWith(
		registry,
		nil,
		cloudconfig.NewResolver(),
		repository.NewProvisionTaskRepository(),
		repository.NewInstanceRepository(),
		nil,
	)

	suffix := time.Now().Format("150405.000")
	view, err := svc.SubmitCreateTask(&model.CreateInstanceRequest{
		CloudProvider: "tencentcloud",
		DBType:        constant.DB_TYPE_MYSQL,
		Spec:          "2C4G",
		InstanceName:  "it-rollback-" + suffix,
		ClientToken:   "it-rollback-token-" + suffix,
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	t.Cleanup(func() {
		_ = db.DB.Exec("DELETE FROM t_db_provision_task_step WHERE task_id = ?", view.TaskID).Error
		_ = db.DB.Exec("DELETE FROM t_db_provision_task WHERE task_id = ?", view.TaskID).Error
		_ = db.DB.Exec("DELETE FROM t_db_instance_node WHERE instance_id = ?", view.InstanceID).Error
		_ = db.DB.Exec("DELETE FROM t_db_instance WHERE instance_id = ?", view.InstanceID).Error
	})

	var final *model.ProvisionTaskView
	for i := 0; i < 100; i++ {
		final, err = svc.GetCreateTask(view.TaskID)
		if err != nil {
			t.Fatalf("get task: %v", err)
		}
		if final.Status == model.ProvisionStatusSucceeded || final.Status == model.ProvisionStatusFailed || final.Status == model.ProvisionStatusRollbackFailed {
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	if final == nil || final.Status != model.ProvisionStatusFailed {
		t.Fatalf("expected failed task, got %+v", final)
	}
	if len(fake.deleted) != 1 {
		t.Fatalf("expected cloud instance to be deleted, got %+v", fake.deleted)
	}
	inst, err := repository.NewInstanceRepository().GetInstanceByInstanceID(final.InstanceID)
	if err != nil {
		t.Fatalf("get instance: %v", err)
	}
	if inst == nil || inst.Status != "failed" {
		t.Fatalf("expected failed instance, got %+v", inst)
	}
}

type fakeProvider struct {
	deleted        []string
	describeFailed bool
}

func (p *fakeProvider) Name() string        { return "tencentcloud" }
func (p *fakeProvider) DisplayName() string { return "腾讯云（测试替身）" }

func (p *fakeProvider) Capabilities() provision.ProviderCapabilities {
	return provision.ProviderCapabilities{DBTypes: map[string]provision.DatabaseTypeCapability{constant.DB_TYPE_MYSQL: {}}}
}

func (p *fakeProvider) CreateStep() provision.CreateStep {
	return &fakeCreateStep{}
}

func (p *fakeProvider) DescribeInstance(_ context.Context, cfg *provision.ResolvedConfig, cloudInstanceID string) (*provision.RemoteInstance, error) {
	if p.describeFailed {
		return &provision.RemoteInstance{
			CloudInstanceID: cloudInstanceID,
			Status:          "isolated",
			Failed:          true,
			Message:         "模拟创建失败",
		}, nil
	}
	return &provision.RemoteInstance{
		CloudInstanceID: cloudInstanceID,
		Status:          "running",
		IP:              "10.0.0.10",
		Port:            3306,
		Zone:            cfg.Network.Zone,
		Region:          cfg.Network.Region,
		EngineVersion:   "8.0",
		MemoryMB:        cfg.Spec.MemoryMB,
		VolumeGB:        cfg.Spec.VolumeGB,
		Ready:           true,
	}, nil
}

func (p *fakeProvider) DeleteInstance(_ context.Context, _ *provision.ResolvedConfig, cloudInstanceID string) error {
	p.deleted = append(p.deleted, cloudInstanceID)
	return nil
}

type fakeCreateStep struct {
	provision.BaseCreateStep
}

func (s *fakeCreateStep) Create(ctx context.Context, c *provision.Context) error {
	c.Instance.CloudInstanceID = "cdb-fake-" + c.TaskID
	c.Instance.UpdatedTime = time.Now()
	if err := c.Store.Update(ctx, c.Instance); err != nil {
		return fmt.Errorf("update instance: %w", err)
	}
	c.Remote = &provision.RemoteInstance{CloudInstanceID: c.Instance.CloudInstanceID, Status: "creating"}
	return nil
}

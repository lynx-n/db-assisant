package instance

import (
	"testing"

	model "DBAssistant/internal/instance-service/models"
	"DBAssistant/pkg/constant"
)

func TestInstanceServiceImportInstanceAndCRUD(t *testing.T) {
	t.Parallel()
	repo := &fakeSyncInstanceRepository{}
	svc := &instanceService{instanceRepository: repo}
	instance := &model.Instance{
		InstanceID:    "inst-crud",
		DBType:        constant.DB_TYPE_MYSQL,
		IP:            "127.0.0.1",
		CloudProvider: "local",
	}
	if err := svc.ImportInstance(instance); err != nil {
		t.Fatalf("ImportInstance: %v", err)
	}
	if instance.ID == 0 || instance.CreatedTime.IsZero() {
		t.Fatalf("instance was not initialized: %+v", instance)
	}

	repo.existing = []model.Instance{{InstanceID: "inst-crud"}}
	if err := svc.ImportInstance(instance); err != constant.ErrInstanceAlreadyExists {
		t.Fatalf("expected ErrInstanceAlreadyExists, got %v", err)
	}

	instance.InstanceName = "updated"
	if err := svc.UpdateInstance(instance); err != nil {
		t.Fatalf("UpdateInstance: %v", err)
	}
	if repo.updated == nil || repo.updated.InstanceName != "updated" || repo.updated.UpdatedTime.IsZero() {
		t.Fatalf("instance not updated: %+v", repo.updated)
	}
	if err := svc.DeleteInstance("inst-crud"); err != nil {
		t.Fatalf("DeleteInstance: %v", err)
	}
}

func TestInstanceServiceRejectsEmptyFields(t *testing.T) {
	t.Parallel()
	svc := &instanceService{instanceRepository: &fakeSyncInstanceRepository{}}
	if err := svc.ImportInstance(&model.Instance{}); err != constant.ErrInstanceFieldEmpty {
		t.Fatalf("expected ErrInstanceFieldEmpty, got %v", err)
	}
	if err := svc.UpdateInstance(nil); err != constant.ErrInstanceIdEmpty {
		t.Fatalf("expected ErrInstanceIdEmpty, got %v", err)
	}
	if err := svc.DeleteInstance(" "); err != constant.ErrInstanceIdEmpty {
		t.Fatalf("expected ErrInstanceIdEmpty, got %v", err)
	}
}

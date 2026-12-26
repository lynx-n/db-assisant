package instance

import (
	"log"
	"strings"
	"time"

	model "DBAssistant/internal/instance-service/models"
	"DBAssistant/internal/instance-service/repository"
	"DBAssistant/pkg/constant"
	"DBAssistant/pkg/utils"
)

type InstanceService interface {
	ImportInstance(instance *model.Instance) error
	GetInstanceByInstanceID(instanceID string) (*model.Instance, error)
	GetInstanceNodes(instanceID string) ([]model.InstanceNode, error)               // 根据实例ID查询节点信息
	ListInstances(queryParams model.InstanceRequest) ([]model.Instance, int, error) // 带总数的查询
	UpdateInstance(instance *model.Instance) error
	DeleteInstance(instanceID string) error
}

type instanceService struct {
	instanceRepository repository.InstanceRepository
}

func NewInstanceService() InstanceService {
	return &instanceService{
		instanceRepository: repository.NewInstanceRepository(),
	}
}

func (i *instanceService) ImportInstance(instance *model.Instance) error {
	if instance == nil || strings.TrimSpace(instance.InstanceID) == "" ||
		strings.TrimSpace(instance.DBType) == "" || strings.TrimSpace(instance.IP) == "" {
		return constant.ErrInstanceFieldEmpty
	}

	instances, _, err := i.instanceRepository.ListInstances(model.InstanceRequest{
		InstanceIDs: []string{instance.InstanceID},
	})
	if err != nil {
		log.Printf("Query instance failed: %v", err)
		return err
	}
	if len(instances) > 0 {
		return constant.ErrInstanceAlreadyExists
	}

	instance.CreatedTime = time.Now()
	instance.UpdatedTime = time.Now()
	instance.ID = utils.MustGetUID()
	return i.instanceRepository.ImportInstance(instance)
}

func (i *instanceService) GetInstanceByInstanceID(instanceID string) (*model.Instance, error) {
	if instanceID == "" {
		log.Printf("Empty instance Id provided: %v", constant.ErrInstanceIdEmpty)
		return nil, constant.ErrInstanceIdEmpty
	}
	return i.instanceRepository.GetInstanceByInstanceID(instanceID)
}

func (i instanceService) GetInstanceNodes(instanceID string) ([]model.InstanceNode, error) {
	log.Printf("Get instance nodes by instance Id: %v", instanceID)
	return i.instanceRepository.GetInstanceNodes(instanceID)
}

func (i *instanceService) ListInstances(queryParams model.InstanceRequest) ([]model.Instance, int, error) {
	return i.instanceRepository.ListInstances(queryParams)
}

func (i *instanceService) UpdateInstance(instance *model.Instance) error {
	if instance == nil || strings.TrimSpace(instance.InstanceID) == "" {
		return constant.ErrInstanceIdEmpty
	}
	instance.UpdatedTime = time.Now()
	return i.instanceRepository.UpdateInstance(instance)
}

func (i *instanceService) DeleteInstance(instanceID string) error {
	if strings.TrimSpace(instanceID) == "" {
		return constant.ErrInstanceIdEmpty
	}
	return i.instanceRepository.DeleteInstance(instanceID)
}

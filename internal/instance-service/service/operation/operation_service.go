package operation

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/google/uuid"

	cloudconfig "DBAssistant/internal/instance-service/config"
	model "DBAssistant/internal/instance-service/models"
	"DBAssistant/internal/instance-service/provision"
	"DBAssistant/internal/instance-service/repository"
	"DBAssistant/internal/instance-service/service/instance"
	"DBAssistant/pkg/utils"
)

var (
	ErrOperationRunning      = errors.New("实例已有运维操作正在执行")
	ErrOperationUnsupported  = errors.New("云厂商不支持该操作")
	ErrOperationInvalidState = errors.New("当前实例状态不允许该操作")
	ErrOperationNotFound     = errors.New("运维操作不存在")
)

type Option struct {
	Type        string `json:"type"`
	Label       string `json:"label"`
	Description string `json:"description"`
	Dangerous   bool   `json:"dangerous"`
}

var operationOptions = []Option{
	{Type: string(provision.OperationRestart), Label: "重启实例", Description: "重启数据库实例，期间连接会短暂中断"},
	{Type: string(provision.OperationScale), Label: "变配/扩容", Description: "调整 CPU、内存和磁盘规格，可能触发迁移或重启"},
	{Type: string(provision.OperationSwitchMasterSlave), Label: "主从倒换", Description: "主动切换主备角色，连接地址不变"},
	{Type: string(provision.OperationResetRootPassword), Label: "更新 root 密码", Description: "重置实例 root 账号密码，仅限管理员操作", Dangerous: true},
	{Type: string(provision.OperationStop), Label: "停止实例", Description: "隔离实例，隔离后无法通过 IP/端口访问", Dangerous: true},
	{Type: string(provision.OperationStart), Label: "启动实例", Description: "解隔离按量计费实例；包年包月实例请使用续费恢复", Dangerous: true},
	{Type: string(provision.OperationBackup), Label: "手动备份", Description: "创建一次逻辑/物理/快照备份"},
	{Type: string(provision.OperationRename), Label: "修改实例名", Description: "修改云上实例名称"},
	{Type: string(provision.OperationSecurityGroups), Label: "调整安全组", Description: "全量替换实例绑定的安全组", Dangerous: true},
}

type OperationService interface {
	SubmitOperation(ctx context.Context, instance *model.Instance, req provision.OperationRequest, actor string) (*model.InstanceOperation, error)
	ListOperations(instanceID string, page, pageSize int) ([]model.InstanceOperation, int, error)
	GetOperation(operationID string) (*model.InstanceOperation, error)
	ListOperationOptions() []Option
}

type instanceOperationService struct {
	repository repository.InstanceOperationRepository
	instances  repository.InstanceRepository
	registry   *provision.Registry
	resolver   *cloudconfig.Resolver
	sync       instance.SyncService
}

func NewOperationService(registry *provision.Registry, syncService instance.SyncService) OperationService {
	return &instanceOperationService{
		repository: repository.NewInstanceOperationRepository(),
		instances:  repository.NewInstanceRepository(),
		registry:   registry,
		resolver:   cloudconfig.NewResolver(),
		sync:       syncService,
	}
}

func (s *instanceOperationService) ListOperationOptions() []Option {
	return operationOptions
}

func (s *instanceOperationService) SubmitOperation(ctx context.Context, instance *model.Instance, req provision.OperationRequest, actor string) (*model.InstanceOperation, error) {
	if instance == nil {
		return nil, ErrOperationNotFound
	}
	if err := s.validateOperation(instance, &req); err != nil {
		return nil, err
	}
	running, err := s.repository.HasRunning(instance.InstanceID)
	if err != nil {
		return nil, err
	}
	if running {
		return nil, ErrOperationRunning
	}
	operation := &model.InstanceOperation{
		OperationID:   uuid.NewString(),
		InstanceID:    instance.InstanceID,
		ProjectID:     instance.ProjectID,
		OperationType: string(req.Type),
		Status:        model.OperationStatusPending,
		ParamsJSON:    operationParams(req),
		Operator:      actor,
		CreatedAt:     time.Now(),
	}
	if err := s.repository.Create(operation); err != nil {
		return nil, err
	}
	snapshot := *operation
	go s.run(instance, req, operation)
	return &snapshot, nil
}

func (s *instanceOperationService) ListOperations(instanceID string, page, pageSize int) ([]model.InstanceOperation, int, error) {
	return s.repository.ListByInstance(instanceID, page, pageSize)
}

func (s *instanceOperationService) GetOperation(operationID string) (*model.InstanceOperation, error) {
	operation, err := s.repository.GetByOperationID(operationID)
	if err != nil {
		return nil, err
	}
	if operation == nil {
		return nil, ErrOperationNotFound
	}
	return operation, nil
}

func (s *instanceOperationService) run(instance *model.Instance, req provision.OperationRequest, operation *model.InstanceOperation) {
	started := time.Now()
	operation.Status = model.OperationStatusRunning
	operation.StartedAt = &started
	_ = s.repository.Update(operation)

	providerName := cloudconfig.NormalizeProvider(instance.CloudProvider)
	provider, ok := s.registry.Get(providerName, instance.DBType)
	if !ok {
		s.failOperation(operation, fmt.Errorf("%w: %s", ErrOperationUnsupported, providerName))
		return
	}
	operator, ok := provider.(provision.InstanceOperator)
	if !ok {
		s.failOperation(operation, fmt.Errorf("%w: %s", ErrOperationUnsupported, providerName))
		return
	}
	cfg, err := s.resolver.Load(context.Background(), providerName)
	if err != nil {
		s.failOperation(operation, err)
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Minute)
	defer cancel()
	result, err := operator.ExecuteOperation(ctx, cfg, instance.CloudInstanceID, req)
	if err != nil {
		s.failOperation(operation, err)
		return
	}
	operation.AsyncRequestID = result.AsyncRequestID
	operation.BackupID = result.BackupID
	operation.Message = result.Message
	_ = s.repository.Update(operation)

	if err := operator.WaitOperation(ctx, cfg, result.AsyncRequestID); err != nil {
		s.failOperation(operation, err)
		return
	}
	if err := s.applyOperationResult(ctx, instance, req, result); err != nil {
		s.failOperation(operation, err)
		return
	}
	finish := time.Now()
	operation.Status = model.OperationStatusSucceeded
	operation.FinishedAt = &finish
	operation.Message = "操作成功"
	if operation.BackupID > 0 {
		operation.Message = fmt.Sprintf("备份任务已提交，BackupId=%d", operation.BackupID)
	}
	_ = s.repository.Update(operation)
}

func (s *instanceOperationService) applyOperationResult(ctx context.Context, instance *model.Instance, req provision.OperationRequest, result *provision.OperationResult) error {
	switch req.Type {
	case provision.OperationResetRootPassword:
		instance.AdminPassword = req.Password
	case provision.OperationRename:
		instance.InstanceName = req.InstanceName
	case provision.OperationSecurityGroups:
		instance.SecurityGroupID = strings.Join(req.SecurityGroupIDs, ",")
	case provision.OperationScale:
		if req.CPU > 0 {
			instance.CPU = req.CPU
		}
		if req.MemoryMB > 0 {
			instance.Memory = (req.MemoryMB + 1023) / 1024
		}
		if req.StorageGB > 0 {
			instance.StorageGB = req.StorageGB
		}
		instance.Spec = fmt.Sprintf("%dC%dG", instance.CPU, instance.Memory)
	case provision.OperationStop:
		instance.Status = provision.RemoteStatusIsolated
	case provision.OperationStart:
		instance.Status = model.InstanceStatusRunning
	}
	instance.UpdatedTime = time.Now()
	if err := s.instances.UpdateInstance(instance); err != nil {
		return err
	}
	if req.Type == provision.OperationBackup ||
		req.Type == provision.OperationResetRootPassword ||
		req.Type == provision.OperationStop ||
		req.Type == provision.OperationStart {
		return nil
	}
	// 云上操作成功后同步一次，避免本地状态/节点信息滞后；同步失败不影响操作成功。
	if _, err := s.sync.SyncInstance(ctx, instance.InstanceID); err != nil {
		log.Printf("运维操作 %s 后同步实例 %s 失败: %v", req.Type, instance.InstanceID, err)
	}
	return nil
}

func (s *instanceOperationService) failOperation(operation *model.InstanceOperation, err error) {
	finish := time.Now()
	operation.Status = model.OperationStatusFailed
	operation.Error = truncateText(err.Error(), 2000)
	operation.FinishedAt = &finish
	_ = s.repository.Update(operation)
	log.Printf("运维操作 %s 实例 %s 失败: %v", operation.OperationType, operation.InstanceID, err)
}

func supportsOperation(provider provision.Provider, operation provision.OperationType) bool {
	_, ok := provider.Capabilities().Operations[operation]
	return ok
}

func (s *instanceOperationService) validateOperation(instance *model.Instance, req *provision.OperationRequest) error {
	if instance.CloudInstanceID == "" || strings.EqualFold(instance.CloudProvider, "local") {
		return fmt.Errorf("本地/未上云实例不支持云运维操作")
	}
	providerName := cloudconfig.NormalizeProvider(instance.CloudProvider)
	provider, ok := s.registry.Get(providerName, instance.DBType)
	if !ok {
		return fmt.Errorf("%w: %s", ErrOperationUnsupported, providerName)
	}
	if _, ok := provider.(provision.InstanceOperator); !ok {
		return fmt.Errorf("%w: %s", ErrOperationUnsupported, providerName)
	}
	if req.Type == "" {
		return errors.New("操作类型不能为空")
	}
	switch req.Type {
	case provision.OperationRestart, provision.OperationScale, provision.OperationSwitchMasterSlave, provision.OperationResetRootPassword:
		if instance.Status != model.InstanceStatusRunning {
			return fmt.Errorf("%w: 实例当前状态为 %s", ErrOperationInvalidState, instance.Status)
		}
	case provision.OperationStop:
		if instance.Status != model.InstanceStatusRunning {
			return fmt.Errorf("%w: 只有运行中的实例可以停止", ErrOperationInvalidState)
		}
	case provision.OperationStart:
		if instance.Status != provision.RemoteStatusIsolated {
			return fmt.Errorf("%w: 只有已隔离实例可以启动", ErrOperationInvalidState)
		}
	case provision.OperationBackup, provision.OperationRename, provision.OperationSecurityGroups:
		// 云上会校验状态。
	default:
		return fmt.Errorf("%w: %s", ErrOperationUnsupported, req.Type)
	}

	switch req.Type {
	case provision.OperationScale:
		if req.CPU <= 0 {
			req.CPU = instance.CPU
		}
		if req.MemoryMB <= 0 {
			req.MemoryMB = instance.Memory * 1024
		}
		if req.StorageGB <= 0 {
			req.StorageGB = instance.StorageGB
		}
		if req.MemoryMB <= 0 || req.StorageGB <= 0 {
			return errors.New("变配需要内存和磁盘规格")
		}
		if instance.StorageGB > 0 && req.StorageGB < instance.StorageGB {
			return errors.New("磁盘不支持缩容")
		}
	case provision.OperationResetRootPassword:
		if err := utils.ValidatePassword(req.Password); err != nil {
			return fmt.Errorf("root 密码不合法: %w", err)
		}
	case provision.OperationSwitchMasterSlave:
		if req.DstSlave == "" {
			req.DstSlave = "first"
		}
		switch req.DstSlave {
		case "first", "second", "third":
		default:
			return errors.New("目标备机必须是 first/second/third")
		}
	case provision.OperationBackup:
		if req.BackupMethod == "" {
			req.BackupMethod = "physical"
		}
		switch req.BackupMethod {
		case "logical", "physical", "snapshot":
		default:
			return errors.New("备份方式必须是 logical/physical/snapshot")
		}
	case provision.OperationRename:
		req.InstanceName = strings.TrimSpace(req.InstanceName)
		if req.InstanceName == "" || len([]rune(req.InstanceName)) > 60 {
			return errors.New("实例名长度必须在 1-60 个字符")
		}
	case provision.OperationSecurityGroups:
		for i, id := range req.SecurityGroupIDs {
			req.SecurityGroupIDs[i] = strings.TrimSpace(id)
			if id != "" && !strings.HasPrefix(id, "sg-") {
				return fmt.Errorf("安全组 ID 不合法: %s", id)
			}
		}
	}
	return nil
}

func operationParams(req provision.OperationRequest) string {
	payload := map[string]any{
		"type":             req.Type,
		"cpu":              req.CPU,
		"memoryMB":         req.MemoryMB,
		"storageGB":        req.StorageGB,
		"instanceName":     req.InstanceName,
		"securityGroupIds": req.SecurityGroupIDs,
		"dstSlave":         req.DstSlave,
		"backupMethod":     req.BackupMethod,
	}
	data, _ := json.Marshal(payload)
	return string(data)
}

func truncateText(value string, max int) string {
	if len(value) <= max {
		return value
	}
	return value[:max]
}

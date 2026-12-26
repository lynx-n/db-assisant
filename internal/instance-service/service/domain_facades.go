package service

import (
	"context"
	"time"

	cloudconfig "DBAssistant/internal/instance-service/config"
	"DBAssistant/internal/instance-service/provision"
	"DBAssistant/internal/instance-service/repository"
	"DBAssistant/internal/instance-service/service/account"
	"DBAssistant/internal/instance-service/service/audit"
	"DBAssistant/internal/instance-service/service/instance"
	"DBAssistant/internal/instance-service/service/operation"
	provisionapp "DBAssistant/internal/instance-service/service/provision"
	"DBAssistant/internal/instance-service/service/scheduledjob"
	"DBAssistant/internal/instance-service/service/schema"
)

// 这些别名让 controller/上层保持稳定依赖，实际实现位于 service/<domain>。
type AccountService = account.AccountService
type AccountServiceOptions = account.Options
type SchemaService = schema.SchemaService
type InstanceService = instance.InstanceService
type InstanceSyncService = instance.SyncService
type AuditLogService = audit.AuditLogService
type AuditLogQuery = audit.AuditLogQuery
type AuditScope = audit.AuditScope
type InstanceOperationService = operation.OperationService
type OperationOption = operation.Option
type ScheduledJobService = scheduledjob.ScheduledJobService
type ScheduledJobInput = scheduledjob.ScheduledJobInput
type ScheduledJobView = scheduledjob.ScheduledJobView
type ProvisionService = provisionapp.ProvisionService

var (
	ErrOperationRunning          = operation.ErrOperationRunning
	ErrOperationUnsupported      = operation.ErrOperationUnsupported
	ErrOperationInvalidState     = operation.ErrOperationInvalidState
	ErrOperationNotFound         = operation.ErrOperationNotFound
	ErrAccountRequestEmpty       = account.ErrAccountRequestEmpty
	ErrAccountUpdateNoChanges    = account.ErrAccountUpdateNoChanges
	ErrAccountGrantRequestEmpty  = account.ErrAccountGrantRequestEmpty
	ErrSystemAccountNoPrivileges = account.ErrSystemAccountNoPrivileges
	ErrAccountCategoryInvalid    = account.ErrAccountCategoryInvalid
	ErrAccountTypeInvalid        = account.ErrAccountTypeInvalid
	ErrAccountLifecycleInvalid   = account.ErrAccountLifecycleInvalid
	ErrJobNotFound               = scheduledjob.ErrJobNotFound
)

func NewAccountService() AccountService {
	return NewAccountServiceWithOptions(AccountServiceOptions{})
}

func NewAccountServiceWithOptions(options AccountServiceOptions) AccountService {
	return account.NewAccountService(NewEngineRegistry(), options)
}

func NewSchemaService() SchemaService {
	return schema.NewSchemaService(NewEngineRegistry())
}

func NewInstanceService() InstanceService {
	return instance.NewInstanceService()
}

func NewInstanceSyncService() InstanceSyncService {
	return instance.NewSyncService(newProviderRegistry(), cloudconfig.NewResolver(), repository.NewInstanceRepository())
}

func NewProvisionService() ProvisionService {
	return provisionapp.NewProvisionServiceWith(
		newProviderRegistry(),
		NewEngineRegistry(),
		cloudconfig.NewResolver(),
		repository.NewProvisionTaskRepository(),
		repository.NewInstanceRepository(),
		NewAccountService(),
	)
}

func NewProvisionServiceWith(
	registry *provision.Registry,
	resolver provision.ConfigResolver,
	tasks repository.ProvisionTaskRepository,
	instances repository.InstanceRepository,
) ProvisionService {
	return provisionapp.NewProvisionServiceWith(registry, NewEngineRegistry(), resolver, tasks, instances, NewAccountService())
}

func NewScheduledJobService() ScheduledJobService {
	return scheduledjob.NewScheduledJobService(NewAccountService())
}

func StartScheduledJobLoop(ctx context.Context, interval time.Duration, jobs ScheduledJobService) {
	scheduledjob.StartScheduledJobLoop(ctx, interval, jobs)
}

func NewInstanceOperationService() InstanceOperationService {
	return operation.NewOperationService(newProviderRegistry(), NewInstanceSyncService())
}

func NewAuditLogService() AuditLogService {
	return audit.NewAuditLogService()
}

func NewInstanceSyncServiceWith(
	registry *provision.Registry,
	loader instance.ProviderConfigLoader,
	instances repository.InstanceRepository,
) InstanceSyncService {
	return instance.NewSyncService(registry, loader, instances)
}

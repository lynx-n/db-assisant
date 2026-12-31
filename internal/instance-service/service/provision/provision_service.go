package provisionapp

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"sort"
	"strconv"
	"strings"
	"time"

	cloudconfig "DBAssistant/internal/instance-service/config"
	"DBAssistant/internal/instance-service/engine"
	model "DBAssistant/internal/instance-service/models"
	"DBAssistant/internal/instance-service/provision"
	"DBAssistant/internal/instance-service/repository"
	"DBAssistant/pkg/constant"
	"DBAssistant/pkg/utils"
)

// Service 负责创建任务的编排：调用云厂商 CreateStep、异步执行。
type ProvisionService interface {
	SubmitCreateTask(req *model.CreateInstanceRequest) (*model.ProvisionTaskView, error)
	GetCreateTask(taskID string) (*model.ProvisionTaskView, error)
	ListCreateTasks(status string, limit int, projectID int64) ([]model.ProvisionTaskSummary, error)
	ListCreateOptions(ctx context.Context) ([]provision.ProviderOption, error)
}

type provisionService struct {
	registry       *provision.Registry
	engines        *engine.Registry
	resolver       provision.ConfigResolver
	tasks          repository.ProvisionTaskRepository
	instances      repository.InstanceRepository
	store          provision.InstanceStore
	systemAccounts provision.SystemAccountProvisioner
	timeout        time.Duration
}

// NewProvisionServiceWith 由组合根注入云注册表、数据库引擎、配置解析器、仓储和系统账号能力。
func NewProvisionServiceWith(
	registry *provision.Registry,
	engines *engine.Registry,
	resolver provision.ConfigResolver,
	tasks repository.ProvisionTaskRepository,
	instances repository.InstanceRepository,
	systemAccounts provision.SystemAccountProvisioner,
) ProvisionService {
	return &provisionService{
		registry:       registry,
		engines:        engines,
		resolver:       resolver,
		tasks:          tasks,
		instances:      instances,
		store:          &instanceStore{repo: instances},
		systemAccounts: systemAccounts,
		timeout:        45 * time.Minute,
	}
}
func supportsDeploymentMode(provider provision.Provider, mode string) bool {
	_, ok := provider.Capabilities().DeploymentModes[strings.ToUpper(strings.TrimSpace(mode))]
	return ok
}

func (s *provisionService) SubmitCreateTask(req *model.CreateInstanceRequest) (*model.ProvisionTaskView, error) {
	if req == nil {
		return nil, provision.ErrRequestEmpty
	}
	normalizeRequest(req)
	providerName := cloudconfig.NormalizeProvider(req.CloudProvider)
	if providerName == "" {
		return nil, constant.ErrCloudProviderNotSupport
	}
	req.CloudProvider = providerName

	provider, ok := s.registry.Get(providerName, req.DBType)
	if !ok && req.DBType == "" {
		var defaultProvider provision.Provider
		defaultProvider, ok = s.registry.GetDefault(providerName)
		if ok {
			dbTypes := defaultProvider.Capabilities().DBTypes
			if len(dbTypes) == 1 {
				for dbType := range dbTypes {
					req.DBType = dbType
				}
				provider = defaultProvider
			} else {
				ok = false
			}
		}
	}
	if !ok {
		return nil, fmt.Errorf("%w: 云厂商 %s 不支持数据库类型 %s", constant.ErrCloudProviderNotSupport, providerName, req.DBType)
	}
	if mode := strings.TrimSpace(req.Topology.Mode); mode != "" && !supportsDeploymentMode(provider, mode) {
		return nil, fmt.Errorf("%w: 云厂商 %s 不支持部署形态 %s", constant.ErrCloudProviderNotSupport, providerName, mode)
	}
	if err := s.applyEngineDefaults(req); err != nil {
		return nil, err
	}

	// 幂等：同一个 clientToken 直接返回已有任务。
	if req.ClientToken != "" {
		if task, err := s.tasks.FindByClientToken(req.ClientToken); err != nil {
			return nil, err
		} else if task != nil {
			return s.taskView(task)
		}
	}

	if err := mergeLegacyTopologyOptions(req); err != nil {
		return nil, err
	}
	caps := provider.Capabilities()
	options, err := provision.ValidateOptions(caps, req.Options)
	if err != nil {
		return nil, err
	}
	if caps.ValidateOptions != nil {
		if err := caps.ValidateOptions(options, req); err != nil {
			return nil, err
		}
	}
	req.Options = options

	taskID := "pt-" + utils.MustGetUIDString()
	if req.ClientToken == "" {
		req.ClientToken = taskID
	}
	id := utils.MustGetUID()

	draft := &model.Instance{
		ID:            id,
		InstanceID:    strconv.FormatInt(id, 10),
		InstanceName:  req.InstanceName,
		DBType:        req.DBType,
		Status:        model.InstanceStatusCreating,
		CloudProvider: providerName,
		Source:        model.InstanceSourceProvisioned,
		ProjectID:     req.ProjectID,
	}
	c := &provision.Context{
		TaskID:         taskID,
		Request:        req,
		Instance:       draft,
		Artifacts:      make(map[string]any),
		Resolver:       s.resolver,
		Provider:       provider,
		Store:          s.store,
		SystemAccounts: s.systemAccounts,
	}

	// 每朵云实现一个完整的 CreateStep；公共流程固定 8 步，顺序由 Runner 控制。
	createStep := provider.CreateStep()
	if createStep == nil {
		return nil, fmt.Errorf(provision.MsgProviderCreateStep, providerName)
	}
	workflowProvider := provision.AdaptLegacyProvider(provider)
	workflow := workflowProvider.CreateWorkflow()

	requestJSON, _ := json.Marshal(redactRequest(req))
	now := time.Now()
	task := &model.ProvisionTask{
		TaskID:        taskID,
		InstanceID:    draft.InstanceID,
		ProjectID:     req.ProjectID,
		CloudProvider: providerName,
		DBType:        req.DBType,
		Spec:          req.Spec,
		RequestJSON:   string(requestJSON),
		Status:        model.ProvisionStatusPending,
		ClientToken:   req.ClientToken,
		CreatedAt:     now,
		UpdatedAt:     now,
	}
	stepRows := make([]model.ProvisionTaskStep, 0, len(workflow.Steps))
	for i, step := range workflow.Steps {
		title := step.Title
		if title == "" {
			title = provision.StepTitle(step.Code)
		}
		stepRows = append(stepRows, model.ProvisionTaskStep{
			TaskID:   taskID,
			Seq:      i + 1,
			StepName: string(step.Code),
			Title:    title,
			Status:   model.StepStatusPending,
		})
	}
	if err := s.tasks.CreateTask(task, stepRows); err != nil {
		// 并发下可能撞 client_token 唯一键，回查一次。
		if existing, findErr := s.tasks.FindByClientToken(req.ClientToken); findErr == nil && existing != nil {
			return s.taskView(existing)
		}
		return nil, fmt.Errorf(provision.MsgCreateTaskFailed, err)
	}

	go s.run(c, workflowProvider, workflow)
	return buildTaskView(task, stepRows), nil
}

func (s *provisionService) run(c *provision.Context, provider provision.WorkflowProvider, workflow provision.Workflow) {
	defer func() {
		if r := recover(); r != nil {
			msg := fmt.Sprintf(provision.MsgCreateTaskPanic, r)
			log.Printf("[provision] task %s %s", c.TaskID, msg)
			_ = s.tasks.TaskFailed(c.TaskID, msg, false)
			s.markInstanceFailed(c, msg)
		}
	}()

	ctx, cancel := context.WithTimeout(context.Background(), s.timeout)
	defer cancel()

	if c.Artifacts == nil {
		c.Artifacts = map[string]any{}
	}
	state := &provision.RunState{
		TaskID:         c.TaskID,
		Kind:           provision.WorkflowKindCreate,
		Request:        c.Request,
		Instance:       c.Instance,
		Config:         c.Config,
		Remote:         c.Remote,
		Artifacts:      c.Artifacts,
		Resolver:       c.Resolver,
		Provider:       provider,
		Store:          c.Store,
		SystemAccounts: c.SystemAccounts,
	}
	runner := &provision.Runner{Recorder: s.tasks}
	if err := runner.Run(ctx, workflow, state); err != nil {
		log.Printf("[provision] task %s failed: %v", c.TaskID, err)
		s.markInstanceFailed(c, err.Error())
	}
}

func (s *provisionService) markInstanceFailed(c *provision.Context, reason string) {
	if c == nil || c.Instance == nil {
		return
	}
	if persisted, _ := c.Artifacts["draftPersisted"].(bool); !persisted {
		return
	}
	c.Instance.Status = model.InstanceStatusFailed
	c.Instance.Description = truncate(reason, 500)
	c.Instance.UpdatedTime = time.Now()
	if err := s.instances.UpdateInstance(c.Instance); err != nil {
		log.Printf("[provision] task %s mark instance failed: %v", c.TaskID, err)
	}
}

func (s *provisionService) GetCreateTask(taskID string) (*model.ProvisionTaskView, error) {
	if strings.TrimSpace(taskID) == "" {
		return nil, constant.ErrProvisionTaskNotFound
	}
	task, err := s.tasks.GetTask(taskID)
	if err != nil {
		return nil, err
	}
	if task == nil {
		return nil, constant.ErrProvisionTaskNotFound
	}
	return s.taskView(task)
}

func (s *provisionService) ListCreateTasks(status string, limit int, projectID int64) ([]model.ProvisionTaskSummary, error) {
	statuses, err := provisionTaskStatuses(status)
	if err != nil {
		return nil, err
	}
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	tasks, err := s.tasks.ListTasks(statuses, limit, projectID)
	if err != nil {
		return nil, err
	}
	result := make([]model.ProvisionTaskSummary, 0, len(tasks))
	for _, task := range tasks {
		result = append(result, model.ProvisionTaskSummary{
			TaskID:        task.TaskID,
			InstanceID:    task.InstanceID,
			CloudProvider: task.CloudProvider,
			DBType:        task.DBType,
			Spec:          task.Spec,
			Status:        task.Status,
			CurrentStep:   task.CurrentStep,
			Error:         task.ErrorMessage,
			CreatedAt:     task.CreatedAt,
			FinishedAt:    task.FinishedAt,
		})
	}
	return result, nil
}

func provisionTaskStatuses(status string) ([]string, error) {
	switch strings.ToLower(strings.TrimSpace(status)) {
	case "", "all":
		return nil, nil
	case "active":
		return []string{model.ProvisionStatusPending, model.ProvisionStatusRunning}, nil
	case "failed":
		return []string{model.ProvisionStatusFailed, model.ProvisionStatusRollbackFailed, model.ProvisionStatusInterrupted}, nil
	case "succeeded":
		return []string{model.ProvisionStatusSucceeded}, nil
	default:
		return nil, fmt.Errorf("不支持的任务状态: %s", status)
	}
}

func (s *provisionService) taskView(task *model.ProvisionTask) (*model.ProvisionTaskView, error) {
	steps, err := s.tasks.GetTaskSteps(task.TaskID)
	if err != nil {
		return nil, err
	}
	return buildTaskView(task, steps), nil
}

func (s *provisionService) ListCreateOptions(ctx context.Context) ([]provision.ProviderOption, error) {
	options, err := s.resolver.Options(ctx)
	if err != nil {
		return nil, err
	}
	expanded := make([]provision.ProviderOption, 0, len(options))
	for _, opt := range options {
		providers := s.registry.Providers(opt.Provider)
		if len(providers) == 0 {
			continue
		}
		for _, provider := range providers {
			caps := provider.Capabilities()
			for dbType := range caps.DBTypes {
				item := opt
				item.DBType = dbType
				if len(caps.DeploymentModes) > 0 {
					item.DeploymentModes = cloneDeploymentModes(caps.DeploymentModes)
				} else {
					item.DeploymentModes = map[string]provision.DeploymentModeCapability{}
				}
				if len(caps.EngineVersions) > 0 {
					item.EngineVersions = cloneEngineVersions(caps.EngineVersions)
					item.DefaultEngineVersion = defaultEngineVersion(caps.EngineVersions)
				}
				expanded = append(expanded, item)
			}
		}
	}
	sort.Slice(expanded, func(i, j int) bool {
		if expanded[i].Provider != expanded[j].Provider {
			return expanded[i].Provider < expanded[j].Provider
		}
		return expanded[i].DBType < expanded[j].DBType
	})
	return expanded, nil
}

func (s *provisionService) applyEngineDefaults(req *model.CreateInstanceRequest) error {
	if s.engines == nil || req == nil {
		return nil
	}
	eng, err := s.engines.Get(req.DBType)
	if err != nil {
		return err
	}
	desc := eng.Descriptor()
	if req.Port == 0 {
		req.Port = desc.DefaultPort
	}
	if strings.TrimSpace(req.EngineVersion) == "" {
		req.EngineVersion = desc.DefaultEngineVersion
	}
	if strings.TrimSpace(req.AdminAccount) == "" {
		req.AdminAccount = desc.DefaultAdminAccount
	}
	return nil
}

func mergeLegacyTopologyOptions(req *model.CreateInstanceRequest) error {
	if req == nil || len(req.Topology.Options) == 0 {
		return nil
	}
	if req.Options == nil {
		req.Options = make(map[string]any, len(req.Topology.Options))
	}
	for key, value := range req.Topology.Options {
		if _, exists := req.Options[key]; !exists {
			req.Options[key] = value
		}
	}
	return nil
}

func cloneDeploymentModes(source map[string]provision.DeploymentModeCapability) map[string]provision.DeploymentModeCapability {
	result := make(map[string]provision.DeploymentModeCapability, len(source))
	for key, value := range source {
		result[key] = value
	}
	return result
}

func cloneEngineVersions(source map[string]provision.EngineVersionCapability) map[string]provision.EngineVersionCapability {
	result := make(map[string]provision.EngineVersionCapability, len(source))
	for key, value := range source {
		result[key] = value
	}
	return result
}

func defaultEngineVersion(source map[string]provision.EngineVersionCapability) string {
	for version, capability := range source {
		if capability.Default {
			return version
		}
	}
	return ""
}

func buildTaskView(task *model.ProvisionTask, steps []model.ProvisionTaskStep) *model.ProvisionTaskView {
	views := make([]model.ProvisionStepView, 0, len(steps))
	for _, step := range steps {
		errorMessage := step.ErrorMessage
		reason := ""
		if step.Status == model.StepStatusSkipped {
			reason = step.ErrorMessage
			errorMessage = ""
		}
		views = append(views, model.ProvisionStepView{
			Seq:        step.Seq,
			Name:       step.StepName,
			Title:      step.Title,
			Status:     step.Status,
			Error:      errorMessage,
			Reason:     reason,
			StartedAt:  step.StartedAt,
			FinishedAt: step.FinishedAt,
		})
	}
	return &model.ProvisionTaskView{
		TaskID:        task.TaskID,
		InstanceID:    task.InstanceID,
		CloudProvider: task.CloudProvider,
		DBType:        task.DBType,
		Spec:          task.Spec,
		Status:        task.Status,
		CurrentStep:   task.CurrentStep,
		Error:         task.ErrorMessage,
		Steps:         views,
		CreatedAt:     task.CreatedAt,
		FinishedAt:    task.FinishedAt,
	}
}

func normalizeRequest(req *model.CreateInstanceRequest) {
	req.CloudProvider = strings.TrimSpace(req.CloudProvider)
	req.DBType = strings.TrimSpace(req.DBType)
	req.Spec = strings.TrimSpace(req.Spec)
	req.InstanceName = strings.TrimSpace(req.InstanceName)
	req.ClientToken = strings.TrimSpace(req.ClientToken)
	if req.Count == 0 {
		req.Count = 1
	}
}

func redactRequest(req *model.CreateInstanceRequest) *model.CreateInstanceRequest {
	clone := *req
	clone.AdminPassword = ""
	return &clone
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "..."
}

// instanceStore 是 provision.InstanceStore 的 repository 适配器。
type instanceStore struct {
	repo repository.InstanceRepository
}

func (s *instanceStore) Create(_ context.Context, instance *model.Instance) error {
	return s.repo.CreateInstance(instance)
}

func (s *instanceStore) Update(_ context.Context, instance *model.Instance) error {
	return s.repo.UpdateInstance(instance)
}

func (s *instanceStore) SaveNodes(_ context.Context, instanceID string, nodes []model.InstanceNode) error {
	return s.repo.SaveNodes(instanceID, nodes)
}

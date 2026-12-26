package scheduledjob

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/robfig/cron/v3"

	model "DBAssistant/internal/instance-service/models"
	"DBAssistant/internal/instance-service/repository"
	"DBAssistant/internal/instance-service/service/account"
)

var ErrJobNotFound = errors.New("定时任务不存在")

var scheduledCronParser = cron.NewParser(
	cron.Minute | cron.Hour | cron.Dom | cron.Month | cron.Dow | cron.Descriptor,
)

type ScheduledJobInput struct {
	Name              string          `json:"name"`
	HandlerKey        string          `json:"handlerKey"`
	CronExpr          string          `json:"cronExpr"`
	Timezone          string          `json:"timezone"`
	Payload           json.RawMessage `json:"payload"`
	Enabled           bool            `json:"enabled"`
	TimeoutSeconds    int             `json:"timeoutSeconds"`
	MaxRetries        int             `json:"maxRetries"`
	ConcurrencyPolicy string          `json:"concurrencyPolicy"`
}

type ScheduledJobView struct {
	ID                int64           `json:"id"`
	Name              string          `json:"name"`
	HandlerKey        string          `json:"handlerKey"`
	CronExpr          string          `json:"cronExpr"`
	Timezone          string          `json:"timezone"`
	Payload           json.RawMessage `json:"payload"`
	Enabled           bool            `json:"enabled"`
	TimeoutSeconds    int             `json:"timeoutSeconds"`
	MaxRetries        int             `json:"maxRetries"`
	ConcurrencyPolicy string          `json:"concurrencyPolicy"`
	NextRunAt         *time.Time      `json:"nextRunAt,omitempty"`
	LastRunAt         *time.Time      `json:"lastRunAt,omitempty"`
	LastStatus        string          `json:"lastStatus"`
	LastError         string          `json:"lastError,omitempty"`
	CreatedBy         string          `json:"createdBy"`
	CreatedAt         time.Time       `json:"createdAt"`
	UpdatedAt         time.Time       `json:"updatedAt"`
}

type ScheduledJobService interface {
	ListJobs(page, pageSize int) ([]ScheduledJobView, int, error)
	CreateJob(input ScheduledJobInput, actor string) (*ScheduledJobView, error)
	UpdateJob(id int64, input ScheduledJobInput) (*ScheduledJobView, error)
	DeleteJob(id int64) error
	RunJobNow(ctx context.Context, id int64) (*model.ScheduledJobRun, error)
	ListJobRuns(jobID int64, page, pageSize int) ([]model.ScheduledJobRun, int, error)
	EnsureBuiltinJobs(ctx context.Context) error
	RunDueJobs(ctx context.Context) error
	RegisteredHandlers() []string
}

type scheduledJobService struct {
	repository repository.ScheduledJobRepository
	handlers   *JobRegistry
}

func NewScheduledJobService(accounts account.AccountService) ScheduledJobService {
	return NewScheduledJobServiceWith(
		repository.NewScheduledJobRepository(),
		NewJobRegistry(accounts),
	)
}

func NewScheduledJobServiceWith(
	jobRepository repository.ScheduledJobRepository,
	handlers *JobRegistry,
) ScheduledJobService {
	return &scheduledJobService{repository: jobRepository, handlers: handlers}
}

func (s *scheduledJobService) RegisteredHandlers() []string {
	return s.handlers.RegisteredHandlers()
}

func (s *scheduledJobService) ListJobs(page, pageSize int) ([]ScheduledJobView, int, error) {
	jobs, total, err := s.repository.ListJobs(page, pageSize)
	if err != nil {
		return nil, 0, err
	}
	result := make([]ScheduledJobView, 0, len(jobs))
	for i := range jobs {
		result = append(result, toScheduledJobView(&jobs[i]))
	}
	return result, total, nil
}

func (s *scheduledJobService) CreateJob(input ScheduledJobInput, actor string) (*ScheduledJobView, error) {
	normalized, next, err := s.prepareInput(input, time.Now())
	if err != nil {
		return nil, err
	}
	if existing, err := s.repository.GetJobByHandler(normalized.HandlerKey); err != nil {
		return nil, err
	} else if existing != nil {
		return nil, fmt.Errorf("handler %s 的任务已存在", normalized.HandlerKey)
	}
	now := time.Now()
	job := &model.ScheduledJob{
		Name:              normalized.Name,
		HandlerKey:        normalized.HandlerKey,
		CronExpr:          normalized.CronExpr,
		Timezone:          normalized.Timezone,
		PayloadJSON:       string(handlerPayload(normalized.Payload)),
		Enabled:           normalized.Enabled,
		TimeoutSeconds:    normalized.TimeoutSeconds,
		MaxRetries:        normalized.MaxRetries,
		ConcurrencyPolicy: normalized.ConcurrencyPolicy,
		NextRunAt:         &next,
		LastStatus:        model.ScheduledJobStatusPending,
		CreatedBy:         actor,
		CreatedAt:         now,
		UpdatedAt:         now,
	}
	if err := s.repository.CreateJob(job); err != nil {
		return nil, err
	}
	view := toScheduledJobView(job)
	return &view, nil
}

func (s *scheduledJobService) UpdateJob(id int64, input ScheduledJobInput) (*ScheduledJobView, error) {
	job, err := s.repository.GetJob(id)
	if err != nil {
		return nil, err
	}
	if job == nil {
		return nil, ErrJobNotFound
	}
	normalized, next, err := s.prepareInput(input, time.Now())
	if err != nil {
		return nil, err
	}
	job.Name = normalized.Name
	job.HandlerKey = normalized.HandlerKey
	job.CronExpr = normalized.CronExpr
	job.Timezone = normalized.Timezone
	job.PayloadJSON = string(handlerPayload(normalized.Payload))
	job.Enabled = normalized.Enabled
	job.TimeoutSeconds = normalized.TimeoutSeconds
	job.MaxRetries = normalized.MaxRetries
	job.ConcurrencyPolicy = normalized.ConcurrencyPolicy
	job.NextRunAt = &next
	job.UpdatedAt = time.Now()
	if err := s.repository.UpdateJob(job); err != nil {
		return nil, err
	}
	view := toScheduledJobView(job)
	return &view, nil
}

func (s *scheduledJobService) DeleteJob(id int64) error {
	return s.repository.DeleteJob(id)
}

func (s *scheduledJobService) RunJobNow(ctx context.Context, id int64) (*model.ScheduledJobRun, error) {
	job, err := s.repository.GetJob(id)
	if err != nil {
		return nil, err
	}
	if job == nil {
		return nil, ErrJobNotFound
	}
	timeout := job.TimeoutSeconds
	if timeout <= 0 {
		timeout = 300
	}
	run := &model.ScheduledJobRun{
		JobID:       job.ID,
		TriggerType: model.ScheduledRunTriggerManual,
		Status:      model.ScheduledJobStatusRunning,
		StartedAt:   time.Now(),
		TraceID:     uuid.NewString(),
	}
	if err := s.repository.CreateRun(run); err != nil {
		return nil, err
	}
	_ = ctx
	// 返回快照，避免 goroutine 更新 run 时与 JSON 序列化发生数据竞争。
	snapshot := *run
	go s.executeRun(context.Background(), job, run, timeout)
	_ = s.repository.FinishJob(job.ID, model.ScheduledJobStatusRunning, "", run.StartedAt)
	return &snapshot, nil
}

func (s *scheduledJobService) ListJobRuns(jobID int64, page, pageSize int) ([]model.ScheduledJobRun, int, error) {
	return s.repository.ListJobRuns(jobID, page, pageSize)
}

func (s *scheduledJobService) EnsureBuiltinJobs(_ context.Context) error {
	existing, err := s.repository.GetJobByHandler("system.account.rotation")
	if err != nil {
		return err
	}
	if existing != nil {
		return nil
	}
	input := ScheduledJobInput{
		Name:              "系统账号密码轮换",
		HandlerKey:        "system.account.rotation",
		CronExpr:          "*/10 * * * *",
		Timezone:          "Asia/Shanghai",
		Payload:           json.RawMessage(`{}`),
		Enabled:           true,
		TimeoutSeconds:    300,
		MaxRetries:        1,
		ConcurrencyPolicy: model.ScheduledConcurrencySkip,
	}
	_, err = s.CreateJob(input, "system")
	return err
}

func (s *scheduledJobService) prepareInput(input ScheduledJobInput, now time.Time) (ScheduledJobInput, time.Time, error) {
	input.Name = strings.TrimSpace(input.Name)
	input.HandlerKey = strings.TrimSpace(input.HandlerKey)
	input.CronExpr = strings.TrimSpace(input.CronExpr)
	input.Timezone = strings.TrimSpace(input.Timezone)
	if input.Name == "" || input.HandlerKey == "" || input.CronExpr == "" {
		return input, time.Time{}, errors.New("任务名称、处理器和 cron 不能为空")
	}
	handler, ok := s.handlers.Get(input.HandlerKey)
	if !ok {
		return input, time.Time{}, fmt.Errorf("未注册的任务处理器: %s", input.HandlerKey)
	}
	if err := handler.Validate(input.Payload); err != nil {
		return input, time.Time{}, err
	}
	if input.Timezone == "" {
		input.Timezone = "Asia/Shanghai"
	}
	if input.TimeoutSeconds <= 0 || input.TimeoutSeconds > 3600 {
		input.TimeoutSeconds = 300
	}
	if input.MaxRetries < 0 || input.MaxRetries > 10 {
		input.MaxRetries = 0
	}
	if input.ConcurrencyPolicy != model.ScheduledConcurrencySkip {
		return input, time.Time{}, errors.New("当前仅支持 skip 并发策略")
	}
	next, err := nextScheduledRun(input.CronExpr, input.Timezone, now)
	if err != nil {
		return input, time.Time{}, err
	}
	return input, next, nil
}

func nextScheduledRun(expr, timezone string, after time.Time) (time.Time, error) {
	location, err := time.LoadLocation(timezone)
	if err != nil {
		return time.Time{}, fmt.Errorf("时区不合法: %s", timezone)
	}
	schedule, err := scheduledCronParser.Parse(expr)
	if err != nil {
		return time.Time{}, fmt.Errorf("cron 表达式不合法: %w", err)
	}
	return schedule.Next(after.In(location)).UTC(), nil
}

func toScheduledJobView(job *model.ScheduledJob) ScheduledJobView {
	return ScheduledJobView{
		ID:                job.ID,
		Name:              job.Name,
		HandlerKey:        job.HandlerKey,
		CronExpr:          job.CronExpr,
		Timezone:          job.Timezone,
		Payload:           job.Payload(),
		Enabled:           job.Enabled,
		TimeoutSeconds:    job.TimeoutSeconds,
		MaxRetries:        job.MaxRetries,
		ConcurrencyPolicy: job.ConcurrencyPolicy,
		NextRunAt:         job.NextRunAt,
		LastRunAt:         job.LastRunAt,
		LastStatus:        job.LastStatus,
		LastError:         job.LastError,
		CreatedBy:         job.CreatedBy,
		CreatedAt:         job.CreatedAt,
		UpdatedAt:         job.UpdatedAt,
	}
}

func handlerPayload(payload json.RawMessage) []byte {
	if len(payload) == 0 {
		return []byte(`{}`)
	}
	return payload
}

func truncateText(value string, max int) string {
	if len(value) <= max {
		return value
	}
	return value[:max]
}

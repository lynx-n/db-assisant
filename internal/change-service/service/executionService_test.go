package service

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"DBAssistant/internal/change-service/model"
	"DBAssistant/internal/change-service/repository"
	"DBAssistant/pkg/executor"
)

type fakeExecStore struct {
	mu             sync.Mutex
	task           *model.AuditTask
	details        []*model.AuditTaskDetail
	executions     map[int64]*model.AuditExecutionTask
	done           chan struct{}
	doneOnce       sync.Once
	updateCalls    int
	failUpdateFrom int
}

func newFakeExecStore(task *model.AuditTask, details []*model.AuditTaskDetail) *fakeExecStore {
	return &fakeExecStore{
		task:       task,
		details:    details,
		executions: map[int64]*model.AuditExecutionTask{},
		done:       make(chan struct{}),
	}
}

func (s *fakeExecStore) GetAuditTaskById(id int64) (*model.AuditTask, error) {
	if s.task == nil || s.task.ID != id {
		return nil, nil
	}
	copyTask := *s.task
	return &copyTask, nil
}

func (s *fakeExecStore) ListAuditTaskDetail(params *model.AuditTaskDetailQueryParams) ([]*model.AuditTaskDetail, int64, error) {
	return s.details, int64(len(s.details)), nil
}

func (s *fakeExecStore) Update(*model.AuditTaskDetail) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.updateCalls++
	if s.failUpdateFrom > 0 && s.updateCalls >= s.failUpdateFrom {
		return errors.New("forced update failure")
	}
	return nil
}

func (s *fakeExecStore) ListAuditTaskRuleResults(ctx context.Context, auditTaskId int64) ([]string, error) {
	return nil, nil
}

func (s *fakeExecStore) CreateExecutionTask(ctx context.Context, task *model.AuditExecutionTask) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, existing := range s.executions {
		if existing.AuditTaskId == task.AuditTaskId &&
			(existing.Status == model.ExecutionStatusPending || existing.Status == model.ExecutionStatusRunning) {
			return repository.ErrExecutionTaskActive
		}
	}
	copyTask := *task
	s.executions[task.ID] = &copyTask
	return nil
}

func (s *fakeExecStore) GetExecutionTaskById(ctx context.Context, id int64) (*model.AuditExecutionTask, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	task := s.executions[id]
	if task == nil {
		return nil, nil
	}
	copyTask := *task
	return &copyTask, nil
}

func (s *fakeExecStore) ListExecutionTasks(ctx context.Context, auditTaskId int64) ([]*model.AuditExecutionTask, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var result []*model.AuditExecutionTask
	for _, task := range s.executions {
		if task.AuditTaskId == auditTaskId {
			copyTask := *task
			result = append(result, &copyTask)
		}
	}
	return result, nil
}

func (s *fakeExecStore) ListActiveExecutionTasks(ctx context.Context) ([]*model.AuditExecutionTask, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var result []*model.AuditExecutionTask
	for _, task := range s.executions {
		if task.Status == model.ExecutionStatusPending || task.Status == model.ExecutionStatusRunning {
			copyTask := *task
			result = append(result, &copyTask)
		}
	}
	return result, nil
}

func (s *fakeExecStore) HasActiveExecutionTask(ctx context.Context, auditTaskId int64) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, existing := range s.executions {
		if existing.AuditTaskId == auditTaskId &&
			(existing.Status == model.ExecutionStatusPending || existing.Status == model.ExecutionStatusRunning) {
			return true, nil
		}
	}
	return false, nil
}

func (s *fakeExecStore) MarkExecutionCancelRequested(ctx context.Context, id int64, killedBy string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	task := s.executions[id]
	if task == nil || task.Status != model.ExecutionStatusRunning {
		return repository.ErrExecutionTaskNotRunning
	}
	task.CancelRequested = true
	task.CancelRequestedBy = killedBy
	now := time.Now()
	task.CancelRequestedAt = &now
	return nil
}

func (s *fakeExecStore) IsExecutionCancelRequested(ctx context.Context, id int64) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	task := s.executions[id]
	if task == nil {
		return false, nil
	}
	return task.CancelRequested, nil
}

func (s *fakeExecStore) UpdateExecutionTaskProgress(ctx context.Context, id int64, executed, success, failed, cancelled int) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if task := s.executions[id]; task != nil {
		task.ExecutedStatements = executed
		task.SuccessStatements = success
		task.FailedStatements = failed
		task.CancelledStatements = cancelled
	}
	return nil
}

func (s *fakeExecStore) FinishExecutionTask(ctx context.Context, id int64, status model.ExecutionStatus, executed, success, failed, cancelled int, errorMessage string, finishedAt time.Time) error {
	s.mu.Lock()
	if task := s.executions[id]; task != nil {
		task.Status = status
		task.ExecutedStatements = executed
		task.SuccessStatements = success
		task.FailedStatements = failed
		task.CancelledStatements = cancelled
		task.ErrorMessage = errorMessage
		task.FinishedAt = &finishedAt
	}
	s.mu.Unlock()
	s.doneOnce.Do(func() { close(s.done) })
	return nil
}

func (s *fakeExecStore) getExecution(id int64) *model.AuditExecutionTask {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.executions[id]
}

type fakeSQLResult struct {
	affected int64
}

func (r fakeSQLResult) LastInsertId() (int64, error) { return 0, nil }
func (r fakeSQLResult) RowsAffected() (int64, error) { return r.affected, nil }

type fakeExecutionSession struct {
	id       string
	mu       sync.Mutex
	calls    int
	errorAt  int
	killed   chan struct{}
	block    chan struct{}
	started  chan struct{}
	closed   chan struct{}
	closeOne sync.Once
}

func newFakeSession() *fakeExecutionSession {
	return &fakeExecutionSession{
		id:     "mysql-session-42",
		closed: make(chan struct{}),
	}
}

func (s *fakeExecutionSession) ID() string { return s.id }

func (s *fakeExecutionSession) Exec(ctx context.Context, query string) (sql.Result, error) {
	s.mu.Lock()
	s.calls++
	call := s.calls
	s.mu.Unlock()
	if s.block != nil {
		if s.started != nil {
			s.started <- struct{}{}
		}
		select {
		case <-s.killed:
			return nil, errors.New("session killed")
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
	if s.killed != nil {
		select {
		case <-s.killed:
			return nil, errors.New("session killed")
		default:
		}
	}
	if s.errorAt > 0 && call == s.errorAt {
		return nil, errors.New("execution failed")
	}
	return fakeSQLResult{affected: 1}, nil
}

func (s *fakeExecutionSession) Close() error {
	s.closeOne.Do(func() { close(s.closed) })
	return nil
}

func (s *fakeExecutionSession) callCount() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.calls
}

func newExecutionFixture(status model.AuditStatus, count int) (*model.AuditTask, []*model.AuditTaskDetail) {
	task := &model.AuditTask{
		ID:           1,
		Title:        "test",
		InstanceID:   "instance-1",
		InstanceName: "test-instance",
		SchemaName:   "db_test",
		DBType:       "MySQL",
		AuditStatus:  status,
	}
	details := make([]*model.AuditTaskDetail, 0, count)
	for i := 0; i < count; i++ {
		details = append(details, &model.AuditTaskDetail{
			ID:              int64(i + 1),
			AuditTaskId:     1,
			Statement:       "SELECT 1",
			AuditStatus:     model.AuditStatusApproved,
			ExecutionStatus: model.ExecutionStatusPending,
		})
	}
	return task, details
}

func TestExecuteAuditTaskSuccess(t *testing.T) {
	task, details := newExecutionFixture(model.AuditStatusApproved, 3)
	store := newFakeExecStore(task, details)
	session := newFakeSession()

	svc := newExecutionServiceWithDeps(store,
		func(context.Context, string, string, string) (executor.Session, error) { return session, nil },
		func(context.Context, string, string) error { return nil },
	)
	execution, err := svc.ExecuteAuditTask(context.Background(), task.ID, "tester")
	if err != nil {
		t.Fatal(err)
	}
	if execution.Status != model.ExecutionStatusRunning || execution.SessionId != session.ID() {
		t.Fatalf("unexpected execution start: %+v", execution)
	}
	select {
	case <-store.done:
	case <-time.After(2 * time.Second):
		t.Fatal("execution did not finish")
	}
	<-session.closed

	got := store.getExecution(execution.ID)
	if got == nil {
		t.Fatal("execution record missing")
	}
	if got.Status != model.ExecutionStatusCompleted || got.SuccessStatements != 3 || got.ExecutedStatements != 3 {
		t.Fatalf("unexpected execution result: %+v", got)
	}
	for _, detail := range details {
		if detail.ExecutionStatus != model.ExecutionStatusCompleted {
			t.Fatalf("detail %d status = %s", detail.ID, detail.ExecutionStatus)
		}
		if detail.ExecutionTaskId != execution.ID {
			t.Fatalf("detail %d execution task = %d, want %d", detail.ID, detail.ExecutionTaskId, execution.ID)
		}
		if !strings.Contains(detail.ExecutionResult, "影响行数") {
			t.Fatalf("detail %d result = %q", detail.ID, detail.ExecutionResult)
		}
	}
	if session.callCount() != 3 {
		t.Fatalf("session calls = %d, want 3", session.callCount())
	}
}

func TestExecuteAuditTaskStopsOnFailure(t *testing.T) {
	task, details := newExecutionFixture(model.AuditStatusApproved, 3)
	store := newFakeExecStore(task, details)
	session := newFakeSession()
	session.errorAt = 2

	svc := newExecutionServiceWithDeps(store,
		func(context.Context, string, string, string) (executor.Session, error) { return session, nil },
		func(context.Context, string, string) error { return nil },
	)
	execution, err := svc.ExecuteAuditTask(context.Background(), task.ID, "tester")
	if err != nil {
		t.Fatal(err)
	}
	select {
	case <-store.done:
	case <-time.After(2 * time.Second):
		t.Fatal("execution did not finish")
	}
	<-session.closed
	got := store.getExecution(execution.ID)
	if got == nil || got.Status != model.ExecutionStatusFailed {
		t.Fatalf("unexpected execution: %+v", got)
	}
	if got.SuccessStatements != 1 || got.FailedStatements != 1 || got.ExecutedStatements != 2 {
		t.Fatalf("unexpected counters: %+v", got)
	}
	if !strings.Contains(got.ErrorMessage, "第 2 条 SQL") {
		t.Fatalf("error message = %q", got.ErrorMessage)
	}
	if details[0].ExecutionStatus != model.ExecutionStatusCompleted ||
		details[1].ExecutionStatus != model.ExecutionStatusFailed ||
		details[2].ExecutionStatus != model.ExecutionStatusPending {
		t.Fatalf("unexpected detail statuses: %s %s %s", details[0].ExecutionStatus, details[1].ExecutionStatus, details[2].ExecutionStatus)
	}
	if session.callCount() != 2 {
		t.Fatalf("session calls = %d, want 2", session.callCount())
	}
}

func TestKillExecutionTaskCancelsSession(t *testing.T) {
	task, details := newExecutionFixture(model.AuditStatusApproved, 2)
	store := newFakeExecStore(task, details)
	session := newFakeSession()
	session.killed = make(chan struct{})
	session.block = make(chan struct{}, 1)
	started := make(chan struct{})
	session.started = started
	doneKill := make(chan struct{})
	killOnce := sync.Once{}

	svc := newExecutionServiceWithDeps(store,
		func(context.Context, string, string, string) (executor.Session, error) { return session, nil },
		func(context.Context, string, string) error {
			killOnce.Do(func() {
				close(session.killed)
				close(doneKill)
			})
			return nil
		},
	)
	execution, err := svc.ExecuteAuditTask(context.Background(), task.ID, "tester")
	if err != nil {
		t.Fatal(err)
	}
	<-started
	got, err := svc.KillExecutionTask(context.Background(), execution.ID, "operator")
	if err != nil {
		t.Fatal(err)
	}
	if got == nil || !got.CancelRequested || got.CancelRequestedBy != "operator" {
		t.Fatalf("cancel request not recorded: %+v", got)
	}
	select {
	case <-doneKill:
	case <-time.After(2 * time.Second):
		t.Fatal("kill was not invoked")
	}
	select {
	case <-store.done:
	case <-time.After(2 * time.Second):
		t.Fatal("execution did not finish")
	}
	<-session.closed
	final := store.getExecution(execution.ID)
	if final == nil || final.Status != model.ExecutionStatusCancelled {
		t.Fatalf("unexpected final execution: %+v", final)
	}
	if final.CancelledStatements != 1 || final.ExecutedStatements != 1 {
		t.Fatalf("unexpected counters: %+v", final)
	}
	if details[0].ExecutionStatus != model.ExecutionStatusCancelled || details[1].ExecutionStatus != model.ExecutionStatusPending {
		t.Fatalf("unexpected detail statuses: %s %s", details[0].ExecutionStatus, details[1].ExecutionStatus)
	}
}

func TestExecuteAuditTaskRejectsNotApproved(t *testing.T) {
	task, details := newExecutionFixture(model.AuditStatusRejected, 1)
	store := newFakeExecStore(task, details)
	svc := newExecutionServiceWithDeps(store,
		func(context.Context, string, string, string) (executor.Session, error) {
			return nil, errors.New("should not open")
		},
		func(context.Context, string, string) error { return nil },
	)
	if _, err := svc.ExecuteAuditTask(context.Background(), task.ID, "tester"); !errors.Is(err, ErrAuditNotApproved) {
		t.Fatalf("error = %v, want ErrAuditNotApproved", err)
	}
}

func TestExecuteAuditTaskRejectsCompletedStatements(t *testing.T) {
	task, details := newExecutionFixture(model.AuditStatusApproved, 1)
	details[0].ExecutionStatus = model.ExecutionStatusCompleted
	store := newFakeExecStore(task, details)
	svc := newExecutionServiceWithDeps(store,
		func(context.Context, string, string, string) (executor.Session, error) {
			return nil, errors.New("should not open")
		},
		func(context.Context, string, string) error { return nil },
	)
	if _, err := svc.ExecuteAuditTask(context.Background(), task.ID, "tester"); !errors.Is(err, ErrNoExecutableStatements) {
		t.Fatalf("error = %v, want ErrNoExecutableStatements", err)
	}
}

func TestExecuteAuditTaskRejectsActiveExecution(t *testing.T) {
	task, details := newExecutionFixture(model.AuditStatusApproved, 1)
	store := newFakeExecStore(task, details)
	store.executions[99] = &model.AuditExecutionTask{
		ID:          99,
		AuditTaskId: task.ID,
		Status:      model.ExecutionStatusRunning,
	}
	svc := newExecutionServiceWithDeps(store,
		func(context.Context, string, string, string) (executor.Session, error) {
			return nil, errors.New("should not open")
		},
		func(context.Context, string, string) error { return nil },
	)
	if _, err := svc.ExecuteAuditTask(context.Background(), task.ID, "tester"); !errors.Is(err, ErrExecutionTaskActive) {
		t.Fatalf("error = %v, want ErrExecutionTaskActive", err)
	}
}

func TestExecuteAuditTaskFailsWhenPersistingSuccessFails(t *testing.T) {
	task, details := newExecutionFixture(model.AuditStatusApproved, 1)
	store := newFakeExecStore(task, details)
	store.failUpdateFrom = 2
	session := newFakeSession()
	svc := newExecutionServiceWithDeps(store,
		func(context.Context, string, string, string) (executor.Session, error) { return session, nil },
		func(context.Context, string, string) error { return nil },
	)
	execution, err := svc.ExecuteAuditTask(context.Background(), task.ID, "tester")
	if err != nil {
		t.Fatal(err)
	}
	select {
	case <-store.done:
	case <-time.After(2 * time.Second):
		t.Fatal("execution did not finish")
	}
	<-session.closed
	got := store.getExecution(execution.ID)
	if got == nil || got.Status != model.ExecutionStatusFailed {
		t.Fatalf("execution should be FAILED when result persistence fails: %+v", got)
	}
	if !strings.Contains(got.ErrorMessage, "保存执行结果失败") {
		t.Fatalf("error message = %q", got.ErrorMessage)
	}
}

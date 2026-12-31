package provision

import (
	"context"
	"errors"
	"strings"
	"testing"
)

type workflowRecorder struct {
	events []string
	failed bool
}

func (r *workflowRecorder) TaskRunning(string, string) error { return nil }
func (r *workflowRecorder) StepStarted(string, int) error    { return nil }
func (r *workflowRecorder) StepSucceeded(string, int, string) error {
	r.events = append(r.events, "succeeded")
	return nil
}
func (r *workflowRecorder) StepSkipped(_ string, _ int, reason string) error {
	r.events = append(r.events, "skipped:"+reason)
	return nil
}
func (r *workflowRecorder) StepFailed(string, int, string, string) error {
	r.events = append(r.events, "failed")
	return nil
}
func (r *workflowRecorder) TaskSucceeded(string) error { return nil }
func (r *workflowRecorder) TaskFailed(_ string, _ string, rollbackFailed bool) error {
	r.failed = rollbackFailed
	return nil
}

func TestWorkflowRunnerSuccessAndCompensation(t *testing.T) {
	t.Parallel()
	recorder := &workflowRecorder{}
	var compensated []StepCode
	workflow := Workflow{Kind: WorkflowKindCreate, Steps: []Step{
		{Code: StepValidate, Run: func(context.Context, *RunState) error { return nil }},
		{Code: StepCreateInstance, Run: func(context.Context, *RunState) error { return errors.New("boom") },
			Compensate: func(context.Context, *RunState) error {
				compensated = append(compensated, StepCreateInstance)
				return nil
			}},
		{Code: StepPersistInstance, Run: func(context.Context, *RunState) error { return nil },
			Compensate: func(context.Context, *RunState) error {
				compensated = append(compensated, StepPersistInstance)
				return nil
			}},
	}}
	runner := &Runner{Recorder: recorder}
	err := runner.Run(context.Background(), workflow, &RunState{TaskID: "task-1"})
	if err == nil || !strings.Contains(err.Error(), "boom") {
		t.Fatalf("expected step failure, got %v", err)
	}
	if len(compensated) != 1 || compensated[0] != StepCreateInstance {
		t.Fatalf("expected failed step compensation, got %+v", compensated)
	}
	if recorder.failed {
		t.Fatal("compensation was not marked failed")
	}
}

func TestWorkflowRunnerWhenAndSkip(t *testing.T) {
	t.Parallel()
	recorder := &workflowRecorder{}
	workflow := Workflow{Steps: []Step{
		{Code: StepPrecheck, Optional: true, When: func(*RunState) bool { return false },
			Run: func(context.Context, *RunState) error { t.Fatal("must not run"); return nil }},
		{Code: StepInitAccount, Optional: true,
			Run: func(context.Context, *RunState) error { return SkipStep("not needed") }},
		{Code: StepPersistInstance, Run: func(context.Context, *RunState) error { return nil }},
	}}
	if err := (&Runner{Recorder: recorder}).Run(context.Background(), workflow, &RunState{TaskID: "task-2"}); err != nil {
		t.Fatalf("Run: %v", err)
	}
	if len(recorder.events) != 3 {
		t.Fatalf("unexpected events: %+v", recorder.events)
	}
	if !strings.Contains(recorder.events[0], "条件不满足") || !strings.Contains(recorder.events[1], "not needed") {
		t.Fatalf("unexpected skip events: %+v", recorder.events)
	}
}

func TestWorkflowRunnerRequiredSkipFails(t *testing.T) {
	t.Parallel()
	recorder := &workflowRecorder{}
	workflow := Workflow{Steps: []Step{
		{Code: StepCreateInstance, Run: func(context.Context, *RunState) error { return SkipStep("blocked") }},
	}}
	if err := (&Runner{Recorder: recorder}).Run(context.Background(), workflow, &RunState{TaskID: "task-3"}); err == nil {
		t.Fatal("required skip must fail")
	}
}

func TestWorkflowMutations(t *testing.T) {
	t.Parallel()
	workflow := Workflow{Steps: []Step{{Code: StepValidate}, {Code: StepPersistInstance}}}
	if !workflow.InsertBefore(StepPersistInstance, Step{Code: StepCreateInstance}) {
		t.Fatal("InsertBefore failed")
	}
	if workflow.Codes()[1] != StepCreateInstance {
		t.Fatalf("unexpected order: %+v", workflow.Codes())
	}
	if !workflow.Replace(StepValidate, Step{Code: StepWaitReady}) || !workflow.Remove(StepCreateInstance) {
		t.Fatal("workflow mutation failed")
	}
	if workflow.Has(StepCreateInstance) {
		t.Fatal("removed step still present")
	}
}

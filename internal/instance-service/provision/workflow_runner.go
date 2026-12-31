package provision

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"
)

// Runner 执行声明式 Workflow：顺序执行步骤，失败时逆序补偿。
type Runner struct {
	Recorder        TaskRecorder
	RollbackTimeout time.Duration
}

func (r *Runner) Run(ctx context.Context, wf Workflow, state *RunState) error {
	if r.Recorder == nil {
		return ErrRecorderNil
	}
	if state == nil {
		return ErrContextMissing
	}
	executed := make([]Step, 0, len(wf.Steps))
	var failedStep Step
	var runErr error

	for i, step := range wf.Steps {
		seq := i + 1
		if err := ctx.Err(); err != nil {
			runErr = fmt.Errorf(MsgTaskCanceled, err)
			break
		}
		if step.Code == "" || step.Run == nil {
			runErr = fmt.Errorf(MsgStepInvalid, step.Code)
			break
		}
		if step.When != nil && !step.When(state) {
			_ = r.Recorder.StepSkipped(state.TaskID, seq, "条件不满足")
			continue
		}

		_ = r.Recorder.TaskRunning(state.TaskID, string(step.Code))
		_ = r.Recorder.StepStarted(state.TaskID, seq)
		start := time.Now()
		execErr := safeStepRun(ctx, step, state)
		if execErr != nil {
			if skipped, reason := IsSkipStep(execErr); skipped {
				if !step.Optional && !IsOptionalStep(step.Code) {
					failedStep = step
					runErr = fmt.Errorf(MsgRequiredStepSkip, stepTitle(step), reason)
					_ = r.Recorder.StepFailed(state.TaskID, seq, workflowOutputOf(state), runErr.Error())
					break
				}
				_ = r.Recorder.StepSkipped(state.TaskID, seq, reason)
				continue
			}
			failedStep = step
			runErr = fmt.Errorf(MsgStepFailed, stepTitle(step), execErr)
			_ = r.Recorder.StepFailed(state.TaskID, seq, workflowOutputOf(state), runErr.Error())
			log.Printf("[provision] task %s step %s failed after %s: %v", state.TaskID, step.Code, time.Since(start), execErr)
			break
		}

		executed = append(executed, step)
		_ = r.Recorder.StepSucceeded(state.TaskID, seq, workflowOutputOf(state))
		log.Printf("[provision] task %s step %s succeeded in %s", state.TaskID, step.Code, time.Since(start))
	}
	if runErr == nil {
		return r.Recorder.TaskSucceeded(state.TaskID)
	}

	compensationSteps := append([]Step(nil), executed...)
	if failedStep.Compensate != nil {
		compensationSteps = append(compensationSteps, failedStep)
	}
	rollbackFailed := r.compensate(state, compensationSteps)
	_ = r.Recorder.TaskFailed(state.TaskID, runErr.Error(), rollbackFailed)
	return runErr
}

func (r *Runner) compensate(state *RunState, steps []Step) (failed bool) {
	timeout := r.RollbackTimeout
	if timeout <= 0 {
		timeout = 5 * time.Minute
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	for i := len(steps) - 1; i >= 0; i-- {
		step := steps[i]
		if step.Compensate == nil {
			continue
		}
		if err := safeStepCompensate(ctx, step, state); err != nil {
			log.Printf("[provision] task %s compensate %s failed: %v", state.TaskID, step.Code, err)
			failed = true
		}
	}
	return failed
}

func safeStepRun(ctx context.Context, step Step, state *RunState) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf(MsgStepPanic, step.Code, r)
		}
	}()
	return step.Run(ctx, state)
}

func safeStepCompensate(ctx context.Context, step Step, state *RunState) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf(MsgRollbackPanic, r)
		}
	}()
	return step.Compensate(ctx, state)
}

func stepTitle(step Step) string {
	if step.Title != "" {
		return step.Title
	}
	return StepTitle(step.Code)
}

func workflowOutputOf(state *RunState) string {
	out := map[string]any{}
	if state.Instance != nil {
		out["instanceId"] = state.Instance.InstanceID
		out["cloudInstanceId"] = state.Instance.CloudInstanceID
	}
	if state.Remote != nil {
		out["remoteInstanceId"] = state.Remote.CloudInstanceID
		out["remoteStatus"] = state.Remote.Status
	}
	if len(out) == 0 {
		return ""
	}
	raw, err := json.Marshal(out)
	if err != nil {
		return ""
	}
	return string(raw)
}

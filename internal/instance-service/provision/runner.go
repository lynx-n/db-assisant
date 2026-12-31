package provision

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"
)

// LegacyRunner 按旧的固定流程调用 CreateStep 子步骤，失败时调用 Rollback。
type LegacyRunner struct {
	Recorder TaskRecorder
	// RollbackTimeout 是补偿超时，避免主流程超时后回滚也被立刻取消。
	RollbackTimeout time.Duration
}

func (r *LegacyRunner) Run(ctx context.Context, c *Context, step CreateStep) error {
	if r.Recorder == nil {
		return ErrRecorderNil
	}
	if step == nil {
		return ErrCreateStepNil
	}

	var failedStep StepCode
	var runErr error

	for i, invoker := range createStepSequence {
		code := invoker.code
		title := StepTitle(code)
		seq := i + 1

		if err := ctx.Err(); err != nil {
			failedStep = code
			runErr = fmt.Errorf(MsgTaskCanceled, err)
			break
		}

		if err := r.Recorder.TaskRunning(c.TaskID, string(code)); err != nil {
			log.Printf("[provision] task %s mark running failed: %v", c.TaskID, err)
		}
		if err := r.Recorder.StepStarted(c.TaskID, seq); err != nil {
			log.Printf("[provision] task %s step %d start failed: %v", c.TaskID, seq, err)
		}

		start := time.Now()
		execErr := safeInvoke(ctx, invoker, step, c)
		if execErr != nil {
			if skipped, reason := IsSkipStep(execErr); skipped {
				if !IsOptionalStep(code) {
					failedStep = code
					runErr = fmt.Errorf(MsgRequiredStepSkip, title, reason)
					_ = r.Recorder.StepFailed(c.TaskID, seq, outputOf(c), runErr.Error())
					log.Printf("[provision] task %s required step %s cannot be skipped: %s", c.TaskID, code, reason)
					break
				}
				if err := r.Recorder.StepSkipped(c.TaskID, seq, reason); err != nil {
					log.Printf("[provision] task %s step %d skip record failed: %v", c.TaskID, seq, err)
				}
				log.Printf("[provision] task %s step %s skipped: %s", c.TaskID, code, reason)
				continue
			}

			failedStep = code
			runErr = fmt.Errorf(MsgStepFailed, title, execErr)
			_ = r.Recorder.StepFailed(c.TaskID, seq, outputOf(c), runErr.Error())
			log.Printf("[provision] task %s step %s failed after %s: %v", c.TaskID, code, time.Since(start), execErr)
			break
		}

		if err := r.Recorder.StepSucceeded(c.TaskID, seq, outputOf(c)); err != nil {
			log.Printf("[provision] task %s step %d success record failed: %v", c.TaskID, seq, err)
		}
		log.Printf("[provision] task %s step %s succeeded in %s", c.TaskID, code, time.Since(start))
	}

	if runErr == nil {
		return r.Recorder.TaskSucceeded(c.TaskID)
	}

	rollbackFailed := r.rollback(c, step, failedStep)
	if err := r.Recorder.TaskFailed(c.TaskID, runErr.Error(), rollbackFailed); err != nil {
		log.Printf("[provision] task %s mark failed error: %v", c.TaskID, err)
	}
	return runErr
}

func safeInvoke(ctx context.Context, invoker createStepInvoker, step CreateStep, c *Context) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf(MsgStepPanic, invoker.code, r)
		}
	}()
	return invoker.run(ctx, step, c)
}

func (r *LegacyRunner) rollback(c *Context, step CreateStep, failedStep StepCode) (failed bool) {
	timeout := r.RollbackTimeout
	if timeout <= 0 {
		timeout = 5 * time.Minute
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	if err := safeRollback(ctx, step, c, failedStep); err != nil {
		log.Printf("[provision] task %s rollback from step %s failed: %v", c.TaskID, failedStep, err)
		return true
	}
	log.Printf("[provision] task %s rollback from step %s succeeded", c.TaskID, failedStep)
	return false
}

func safeRollback(ctx context.Context, step CreateStep, c *Context, failedStep StepCode) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf(MsgRollbackPanic, r)
		}
	}()
	return step.Rollback(ctx, c, failedStep)
}

// outputOf 把当前上下文中的关键标识写入步骤流水，崩溃后可以据此找回云上资源。
func outputOf(c *Context) string {
	out := map[string]any{}
	if c.Instance != nil {
		out["instanceId"] = c.Instance.InstanceID
		out["cloudInstanceId"] = c.Instance.CloudInstanceID
	}
	if c.Remote != nil {
		out["remoteInstanceId"] = c.Remote.CloudInstanceID
		out["remoteStatus"] = c.Remote.Status
	}
	if len(out) == 0 {
		return ""
	}
	b, err := json.Marshal(out)
	if err != nil {
		return ""
	}
	return string(b)
}

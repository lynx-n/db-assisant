package scheduledjob

import (
	"context"
	"log"
	"time"

	"github.com/google/uuid"

	model "DBAssistant/internal/instance-service/models"
)

func (s *scheduledJobService) RunDueJobs(ctx context.Context) error {
	now := time.Now()
	jobs, err := s.repository.ListDueJobs(now, 20)
	if err != nil {
		return err
	}
	for i := range jobs {
		job := &jobs[i]
		next, err := nextScheduledRun(job.CronExpr, job.Timezone, now)
		if err != nil {
			_ = s.repository.SkipJob(job.ID, now.Add(time.Hour), err.Error())
			continue
		}
		if job.ConcurrencyPolicy == model.ScheduledConcurrencySkip {
			running, err := s.repository.HasRunningRun(job.ID)
			if err != nil {
				continue
			}
			if running {
				_ = s.repository.SkipJob(job.ID, next, "上一次执行尚未结束")
				continue
			}
		}
		claimed, err := s.repository.ClaimJob(job.ID, now, next)
		if err != nil || !claimed {
			continue
		}
		timeout := job.TimeoutSeconds
		if timeout <= 0 {
			timeout = 300
		}
		run := &model.ScheduledJobRun{
			JobID:       job.ID,
			TriggerType: model.ScheduledRunTriggerCron,
			Status:      model.ScheduledJobStatusRunning,
			StartedAt:   now,
			TraceID:     uuid.NewString(),
		}
		if err := s.repository.CreateRun(run); err != nil {
			continue
		}
		go s.executeRun(ctx, job, run, timeout)
	}
	return nil
}

func (s *scheduledJobService) executeRun(ctx context.Context, job *model.ScheduledJob, run *model.ScheduledJobRun, timeoutSeconds int) {
	handler, ok := s.handlers.Get(job.HandlerKey)
	if !ok {
		s.finishRun(run, model.ScheduledJobStatusFailed, "", "未注册的任务处理器", time.Since(run.StartedAt))
		s.finishJob(job, model.ScheduledJobStatusFailed, "未注册的任务处理器")
		return
	}
	started := time.Now()
	attempts := job.MaxRetries + 1
	if attempts < 1 {
		attempts = 1
	}
	var output string
	var runErr error
	for attempt := 1; attempt <= attempts; attempt++ {
		attemptCtx, cancel := context.WithTimeout(ctx, time.Duration(timeoutSeconds)*time.Second)
		output, runErr = handler.Run(attemptCtx, job.Payload())
		cancel()
		if runErr == nil {
			break
		}
	}
	status := model.ScheduledJobStatusSucceeded
	message := ""
	if runErr != nil {
		status = model.ScheduledJobStatusFailed
		message = runErr.Error()
	}
	s.finishRun(run, status, output, message, time.Since(started))
	s.finishJob(job, status, message)
}

func (s *scheduledJobService) finishRun(run *model.ScheduledJobRun, status, output, message string, duration time.Duration) {
	now := time.Now()
	run.Status = status
	run.Output = truncateText(output, 4000)
	run.Error = truncateText(message, 2000)
	run.FinishedAt = &now
	run.DurationMS = duration.Milliseconds()
	if err := s.repository.UpdateRun(run); err != nil {
		log.Printf("更新定时任务执行记录失败: %v", err)
	}
}

func (s *scheduledJobService) finishJob(job *model.ScheduledJob, status, message string) {
	if err := s.repository.FinishJob(job.ID, status, truncateText(message, 1000), time.Now()); err != nil {
		log.Printf("更新定时任务状态失败: %v", err)
	}
}

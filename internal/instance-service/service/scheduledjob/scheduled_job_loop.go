package scheduledjob

import (
	"context"
	"log"
	"time"
)

// StartScheduledJobLoop 启动 DB 驱动的定时任务扫描。
// 多副本通过 ClaimJob 的条件更新抢占，同一任务只会被一个副本执行。
func StartScheduledJobLoop(ctx context.Context, interval time.Duration, jobs ScheduledJobService) {
	if jobs == nil {
		return
	}
	if interval <= 0 {
		interval = 30 * time.Second
	}
	go func() {
		select {
		case <-ctx.Done():
			return
		case <-time.After(10 * time.Second):
		}
		run := func() {
			if err := jobs.RunDueJobs(ctx); err != nil {
				log.Printf("定时任务扫描失败: %v", err)
			}
		}
		run()
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				run()
			}
		}
	}()
}

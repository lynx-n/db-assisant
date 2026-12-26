# 定时任务（管理面）

## 定位

- 仅平台管理员可创建、编辑、启停、查看和执行
- 租户不可见，前端路由/侧边栏和后端 `RequirePlatformAdmin` 双重限制
- 后端不执行任意脚本：只允许注册过的 `JobHandler`

## 调度模型

```text
前端 → API → t_db_scheduled_job
                     │
             每 30 秒扫描到期任务
                     │
        ClaimJob 条件更新（多副本安全）
                     │
             t_db_scheduled_job_run
                     │
              JobHandler.Run(ctx)
```

- cron 解析：`github.com/robfig/cron/v3`，5 段表达式
- 时区：任务级 IANA 时区，默认 `Asia/Shanghai`
- 多副本：`ClaimJob` 用 `next_run_at <= now` 条件更新抢占，同一任务只会执行一次
- 并发策略：当前支持 `skip`（上次未结束则跳过）
- 超时、重试次数：任务级配置
- 执行历史：`t_db_scheduled_job_run`，记录触发方式、状态、耗时、输出、错误、traceId

## 内置任务

`system.account.rotation`

- 替代原先硬编码的 10 分钟轮换循环
- 默认 cron：`*/10 * * * *`
- 调用 `AccountService.RotateDueSystemAccounts`
- 管理员可停用/改 cron/立即执行

## API

```text
GET    /tenant/api/v1/system/jobs
POST   /tenant/api/v1/system/jobs
PUT    /tenant/api/v1/system/jobs/:id
DELETE /tenant/api/v1/system/jobs/:id
GET    /tenant/api/v1/system/jobs/handlers
POST   /tenant/api/v1/system/jobs/:id/run
GET    /tenant/api/v1/system/jobs/:id/runs
```

全部接口要求平台管理员；前端 `/system/jobs`。

## 表

见 `docs/sql/2026-12-13-scheduled-jobs.sql`。

## 扩展新任务

1. 实现 `service.JobHandler`
2. 在 `NewJobRegistry` 注册
3. 前端 handler 下拉自动出现

不允许前端提交 handler 代码、SQL 或 shell。

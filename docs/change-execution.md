# SQL 变更执行流程

SQL 变更业务按“上传解析 → 审核 → 人工确认 → 任务级执行”闭环实现。

## 业务流程

1. 业务上传 `.sql` 文件，并选择目标实例与目标数据库（Schema）。
2. 服务端用对应数据库方言解析文件，把 SQL 明细写入 `t_db_audit_task_detail`。
3. 规则引擎执行审核，展示每条 SQL 的审核结果和风险级别。
4. 审核通过（`audit_status = APPROVED`）后，从任务详情页启动执行。
5. 执行以审核任务为粒度，一次执行生成一条 `t_db_audit_execution_task` 记录，并固定一条数据库连接。
6. 执行任务记录数据库真实会话 ID（MySQL 为 `CONNECTION_ID()`），可通过接口终止该会话。

上传和审核使用 `db_query` 系统账号，执行和终止会话使用 `db_change` 系统账号。历史实例如果缺少系统账号，可调用实例服务的 `/tenant/api/v1/account/system/ensure` 补齐 `db_query` 与 `db_change`。

## 执行规则

- 只有审核状态为 `APPROVED` 的任务可以执行。
- 同一审核任务同一时间只允许一条 `PENDING/RUNNING` 执行记录。
- 执行对象是审核任务中尚未完成（`PENDING/FAILED/CANCELLED`）的 SQL，已完成的 SQL 不重复执行。
- SQL 按明细顺序在同一个连接上执行；遇到失败立即停止，后续 SQL 保持待执行。
- 执行失败或终止后可以再次启动执行，只继续执行未完成 SQL。
- MySQL DDL 可能隐式提交，任务级执行不保证事务原子性；执行前需要确认变更内容。
- 终止会话会调用 `KILL <session_id>`，正在执行的 SQL 会返回错误，执行任务最终状态记为 `CANCELLED`。
- 同一审核任务的审核与执行启动通过任务级数据库命名锁串行化：审核进行中启动执行返回 409；执行创建期间再次审核也会被拒绝，避免“先执行再审核”或并发重审的竞态。
- 执行完成后仍允许重新审核，执行记录和明细执行状态保持不变；如果后续要求执行后禁止重审，需要同时调整接口和页面操作。
- 服务启动及后台每 5 分钟核对 RUNNING 执行：如果记录的目标数据库会话仍存在，说明其他实例仍在执行，保持不动；如果会话已不存在，则将执行任务和 RUNNING 明细转为失败，允许后续继续执行。
- 执行结果或执行任务状态写库失败会重试；重试仍失败时按执行失败收尾，不再静默继续并标记完成。

## 数据表

迁移文件：`docs/sql/2026-12-19-audit-execution.sql`

### t_db_audit_execution_task

| 字段 | 说明 |
| --- | --- |
| id | 执行任务 ID |
| audit_task_id | 审核任务 ID |
| instance_id / schema_name / db_type | 执行目标 |
| status | PENDING / RUNNING / COMPLETED / FAILED / CANCELLED |
| session_id | 数据库真实连接 ID，用于 KILL 会话 |
| cancel_requested | 是否已请求终止 |
| cancel_requested_by / cancel_requested_at | 终止请求记录 |
| total_statements | 审核任务 SQL 总数 |
| executed_statements | 本次执行尝试的语句数 |
| success_statements / failed_statements / cancelled_statements | 本次执行结果统计 |
| executed_by | 执行人 |
| started_at / finished_at | 开始/结束时间 |
| error_message | 最后失败或终止原因 |

`t_db_audit_task_detail` 新增 `execution_task_id`，记录该 SQL 最近一次执行所属的执行任务。

## API

| 方法 | 路径 | 说明 |
| --- | --- | --- |
| POST | `/tenant/api/v1/change/audit/task/execute` | 启动任务级执行，返回执行任务与会话 ID |
| GET | `/tenant/api/v1/change/audit/task/executions?auditTaskId=` | 查询某审核任务的执行记录 |
| GET | `/tenant/api/v1/change/audit/execution?executionTaskId=` | 查询单条执行任务 |
| POST | `/tenant/api/v1/change/audit/execution/kill` | 终止执行任务对应的数据库会话 |

上传、触发审核、启动执行和终止会话需要 `change:write` 权限。

## 多数据库扩展点

### 解析与审核

- 解析使用 `audit.Engine.Parse`，由 `audit.Dialect.Parse` 实现。
- 上传解析、规则审核共用同一套方言，避免为每个数据库重复写解析逻辑。
- 新增数据库时实现 `audit.Dialect`，并在 change-service 构建审核引擎的位置注册。

### 执行会话与终止

- 执行使用 `pkg/executor` 的通用接口：
  - `executor.Session`：`ID()`、`Exec(ctx, sql)`、`Close()`；
  - `executor.SessionOpener`：由数据库执行器实现，负责固定底层连接；
  - `executor.SessionKiller`：由数据库执行器实现，按数据库机制终止会话。
- `executor.OpenSession` 和 `executor.KillSession` 负责打开连接、记录 session ID 和调用数据库实现。
- MySQL 实现位于 `pkg/executor/mySQLSession.go`：固定 `*sql.Conn`，用 `SELECT CONNECTION_ID()` 获取真实会话 ID，用 `KILL <id>` 终止。
- 其他数据库需要：
  1. 实现该数据库的底层 `Executor`；
  2. 实现 `SessionOpener` 和 `SessionKiller`；
  3. 实例服务提供该数据库的账号类型与系统账号策略；
  4. 审核/执行共用任务、明细和执行任务表，无需改业务表结构。

数据库选择使用实例服务的 Schema 列表，后续新增数据库沿用同一接口。

## 测试脚本

仓库提供了一组可直接上传的测试脚本和预期结果说明：[testdata/sql-change/README.md](../testdata/sql-change/README.md)。

建议在测试实例、测试数据库中按编号顺序执行；`07_long_running_kill.sql` 用于验证终止会话，`08_partial_failure.sql` 用于验证任务级遇错停止，`09_audit_rejected.sql` 用于验证审核拒绝门禁。

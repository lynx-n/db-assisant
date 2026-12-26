# 审计日志

## 两类日志

- **审计/操作日志**：入库，供日志中心查询
- **运行日志**：不写 MySQL，stdout 结构化输出后交给 Loki / ELK / CLS

## 平面

- `tenant`：租户面业务操作，按项目作用域过滤
- `admin`：管理面操作（系统设置、定时任务、跨租户操作）

管理面接口：`GET /tenant/api/v1/system/logs`，仅平台管理员。
租户面接口：`GET /tenant/api/v1/logs`，按 IAM `Scopes` + `X-Project-Id` 过滤。

## 写入

`internal/instance-service/middleware/audit.go` 对所有有副作用的请求自动记录：

- 不记录 GET/OPTIONS
- 跳过 `/list`、`/query`、`/meta`、`/options` 等只读 POST
- 不记录请求体，避免密码、AK/SK、连接串落库
- 记录 actor、project、action、resource、method、path、结果、状态码、耗时、IP、requestId/traceId

## 表

见 `docs/sql/2026-12-13-audit-log.sql`。

## 查询

- 管理面：全部平面，可按 plane/actor/action/result/keyword 过滤
- 租户面：强制 `plane=tenant`，且只查 IAM 项目作用域内的 `project_id`
- 无项目作用域返回空，不降级为全量查询

## 当前限制

- `tenant_id` 字段已预留，但当前 IAM 用户/资源没有强租户归属，实际隔离按 `project_id`
- 审计日志保留策略/月分区尚未自动化，当前保留在表中
- 运行日志采集器（Loki/CLS）未在仓库内配置，需部署侧接入

## 资源级项目归属（已补）

- `t_db_instance.project_id`
- `t_db_provision_task.project_id`
- 实例/任务列表按 project 过滤
- 实例详情、同步、修改、删除校验 `instance.project_id`
- 账号、Schema、Meta 接口通过所属实例校验项目
- 账号/任务审计日志的 `project_id` 来自受校验的请求上下文

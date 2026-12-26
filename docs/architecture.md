# Instance Service 代码分层与扩展点

## 1. 分层

```text
controller
  ├─ 参数绑定 / 错误码映射 / HTTP 响应
  └─ 不包含业务编排

service
  ├─ accountService             账号查询、更新、删除、授权
  ├─ accountCreateService       业务/全局账号创建流水线
  ├─ systemAccountService       系统账号 bootstrap、立即改密、轮换策略
  ├─ accountPolicy              只读/全局权限策略
  ├─ accountRotationLoop        到期轮换后台任务
  ├─ passwordRotator            按数据库类型注册的密码修改实现
  ├─ instanceSyncService        云上实例信息同步
  ├─ provisionService           实例创建编排
  └─ schemaService               Schema 生命周期

repository
  └─ GORM 数据访问；不写业务规则

cloud providers
  └─ 每个云实现 provision.Provider + CreateStep，通过统一 registry 注册
```

## 2. 扩展云厂商

1. 实现 `provision.Provider`
   - `DescribeInstance`：创建等待、信息同步共用
   - `DeleteInstance`：失败回滚和清理
   - `CreateStep`：固定 9 步创建流程
2. 在 `newProviderRegistry()` 注册一次
3. 创建、同步、任务列表、前端进度自动复用

同步层不出现腾讯云分支；云厂商能力由接口约束。

## 3. 扩展数据库类型

- 账号权限、Schema 等 SQL 行为由 `engine.Engine` 抽象，MySQL 实现为 `MySQLMetaStore`
- 系统账号密码轮换实现 `PasswordRotator`
- 在 `newPasswordRotatorRegistry()` 按 `instance.db_type` 注册
- 新增数据库类型时，账号服务和前端不改

## 4. 账号模型

- `business_r` / `business_rw`：业务账号
- `db_query` / `db_change`：系统账号
- 业务账号支持 Schema 作用域和全局作用域
- 只读策略集中在 `accountPolicy.go`，创建和授权共用
- 系统账号密码轮换字段与启停生命周期分离

## 5. 前端

```text
features/instances/
  ├─ instance-list.tsx / account-manage.tsx / schema-manage.tsx  页面编排
  ├─ columns/                                                    表格列
  ├─ components/                                                 独立业务组件
  ├─ api.ts                                                      类型化 API
  └─ hooks/                                                      复用查询/轮询逻辑
```

页面只做编排，表单、弹窗、列定义、状态展示拆成独立组件；枚举展示统一走 `shared.tsx`。

## 6. 管理面定时任务与审计日志

- 管理面定时任务：DB claim + robfig/cron 解析 + handler 白名单，租户不可见
- 审计日志：`tenant` / `admin` 双平面；租户按 IAM 项目作用域过滤
- 运行日志不入库，走 stdout + 外部日志系统
- 详见 `docs/scheduled-jobs.md`、`docs/audit-logs.md`

## 7. 运行日志

- `pkg/logging` 初始化 `log/slog` JSON handler
- RequestLogMiddleware 输出 `http_request` JSON 到 stdout
- 不写 MySQL；审计日志才入库
- 详见 `docs/runtime-logs.md`

## 8. 资源归属

- 实例/创建任务有 `project_id`
- 账号、Schema、Meta 通过所属实例做项目校验
- 租户请求必须带 `X-Project-Id`，且该值在 IAM 项目作用域内

## 9. 数据库/云厂商扩展

- 云厂商：实现 `provision.Provider` + `CreateStep` + `InstanceOperator`
- 数据库：实现 `engine.Engine`（账号/Schema/系统账号/密码/MetaReader/Ping）
- 核心 `AccountService`、`SchemaService`、`MetaController`、Provision 流程只依赖接口
- 新增数据库只需 `NewEngineRegistry()` 注册；新增云只需 `newProviderRegistry()` 注册
- 详见 `docs/database-engine-extension.md`

## 10. 测试

- 服务层：策略、同步、实例 CRUD 的 fake 测试
- 集成：本地 MySQL 覆盖 Schema、账号、系统账号、自动改密
- 前端：`tsc` / `eslint` / `build`

## 11. SQL 审核

- 规则元数据全部入库 `t_db_audit_rule`，代码不维护规则清单
- 审核函数统一实现 `audit.Handler`，按 `db_type + handler_key` 注册；规则通过数据库 `handler_key` 注入实现，所有规则统一按 DDL/DML/索引/命名/使用建议分文件
- 审核流程固定在 `audit.Template`（模板方法），新增数据库只实现 `audit.Dialect`
- MySQL 规则数据来自 `actiontech/sqle`，迁移见 `docs/sql/2026-12-18-audit-rules.sql`、`docs/sql/2026-12-18-audit-rule-handler.sql`、`docs/sql/2026-12-19-audit-rule-id-rename.sql`
- 284 条 MySQL 规则元数据入库，279 条审核函数实现已移植；其余 5 条是全局配置项
- change-service 已接入 `audit.Engine`：上传生成明细，`POST /change/audit/task/run` 执行审核并回写风险等级/审核结果
- 审核元数据查询复用 `pkg/executor.Executor`，不复制 SQLE 私有 executor
- SQL 变更执行按任务记录 `t_db_audit_execution_task` 与数据库 `session_id`，可通过 `POST /change/audit/execution/kill` 终止会话；迁移见 `docs/sql/2026-12-19-audit-execution.sql`；执行会话抽象在 `pkg/executor`，具体数据库实现 `SessionOpener` / `SessionKiller`，详见 `docs/change-execution.md`
- 详见 `docs/audit-rules.md`

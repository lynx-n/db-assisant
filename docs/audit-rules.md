# SQL 审核规则框架

SQL 变更审核能力从 `actiontech/sqle` 移植到 `pkg/audit`，并按以下三条约束重构：

1. **审核规则入库**：规则的名称、分类、说明、影响、级别、参数、文案、是否支持离线审核等元数据全部存放在 `t_db_audit_rule`，代码中不再维护规则清单。
2. **审核函数接口化**：每条规则的审核行为统一实现 `audit.Handler` 接口；数据库规则通过 `handler_key` 引用实现。
3. **标准模板模式**：审核流程固定在 `audit.Template` 中，数据库方言只实现 `audit.Dialect` 钩子，规则只实现 `audit.Handler`。

## 1. 分层

```text
Engine（按 DBType 路由）
  └─ Template（固定审核流程，模板方法）
       ├─ RuleStore        → t_db_audit_rule（数据库规则元数据）
       ├─ Dialect          → 解析 SQL、创建 Session、生命周期钩子
       └─ HandlerRegistry  → db_type + handler_key → Handler（审核函数）
```

目录：

```text
pkg/audit/
  rule.go        Rule / Params / RuleStore
  handler.go     Handler 接口、AuditContext、HandlerRegistry
  dialect.go     Dialect 接口、Statement、BaseDialect
  template.go    模板方法审核流程
  engine.go      方言路由与注册
  report.go      AuditResult / Report
  store/         基于 GORM 的 t_db_audit_rule 读取实现
  mysql/
    dialect.go   MySQL 方言
    adapter.go    规则函数 → audit.Handler 适配器
    handlers.go  MySQL handler_key → Handler 映射
    session.go   MySQL Session 与只读 executor
    internal/metadata/
                 元数据查询适配层，底层复用 pkg/executor.Executor
    internal/rule/
                 规则实现；普通规则和补充规则统一按 DDL/DML/索引/命名/使用建议分文件
                 支撑包为 astutil/session/util/keyword
                 日志使用项目公共 pkg/logging
```

## 2. 模板方法流程

`audit.Template.Audit` 的固定步骤如下，新增数据库不修改这段代码：

1. 按 `DBType` 从 `RuleStore` 读取已启用规则（来源是数据库）。
2. 调用 `Dialect.Parse` 将 SQL 拆成语句。
3. 请求未注入 Session 时，调用 `Dialect.NewSession` 创建方言会话。
4. 调用 `Dialect.BeforeAudit`。
5. 对每条语句：
   - `Dialect.BeforeStatement`
   - 对每条规则：检查启用状态、离线可用性，取 Handler 执行
   - `Dialect.AfterStatement`
6. 调用 `Dialect.AfterAudit`。
7. 返回 `*audit.Report`。

`BaseDialect` 提供了所有钩子的空实现，方言只需实现 `DBType`、`Parse`、`NewSession`，需要时再覆盖钩子。MySQL 方言在 `AfterStatement` 中把语句同步回 SQLE 的上下文，保证后续语句能看到前面 DDL/USE 的效果。

### 失败策略

- SQL 为空、数据库中没有任何启用规则、或该数据库类型没有注册任何 Handler 时，审核直接返回错误，避免规则空转导致“静默通过”。
- 单条规则的 Handler 报错或 panic 不会中断其他规则；错误记录在 `Report.Errors`，同时按规则级别生成一条审核结果，避免审核错误被静默忽略。
- 数据库中已存在但当前代码没有 Handler 的规则会被跳过，并记录在 `Report.MissingHandlers`。change-service 会把该情况视为审核失败并写入审核结果，避免启用未实现规则时静默通过。

## 3. 规则入库

迁移文件：

- `docs/sql/2026-12-18-audit-rules.sql`：新环境新建规则表并初始化 284 条规则；补充规则使用 `ddl_prohibit_drop_primary_key` 等英文语义 ID。
- `docs/sql/2026-12-18-audit-rule-handler.sql`：旧环境最初增加 `handler_key` 并回填旧实现绑定。
- `docs/sql/2026-12-19-audit-rule-id-rename.sql`：旧环境把补充规则 ID 从 `SQLE000xx` / 中间版本 ID / 数字 ID 迁移为英文语义 ID（例如 `ddl_prohibit_drop_primary_key`），并同步 `handler_key`；也兼容尚未增加 `handler_key` 的环境，推荐旧环境直接执行此迁移。
- `docs/sql/2026-12-18-audit-task-result.sql`：已有环境为 change-service 增加明细审核结果字段。

表结构：

```sql
CREATE TABLE t_db_audit_rule (
  rule_id       VARCHAR(128) NOT NULL,   -- 规则唯一标识，如 dml_check_affected_rows
  db_type       VARCHAR(32)  NOT NULL,   -- mysql / postgresql ...
  handler_key   VARCHAR(128) NOT NULL,   -- 引用代码注册的审核函数，如 checkIndex
  name          VARCHAR(255) NOT NULL,
  category      VARCHAR(128) NOT NULL,
  description   TEXT,
  impact        TEXT,
  message       TEXT,                    -- 命中文案，支持 %v 占位符
  level         VARCHAR(16),             -- normal / notice / warn / error
  params        JSON,                    -- 规则参数，如 [{key,value,desc,type}]
  allow_offline TINYINT(1),              -- 是否支持离线审核
  enabled       TINYINT(1),              -- 是否启用
  version       INT UNSIGNED,
  created_at    DATETIME,
  updated_at    DATETIME,
  PRIMARY KEY (db_type, rule_id)
);
```

当前已把上游的 284 条 MySQL 规则元数据写入该表：155 条常规规则 + 129 条补充规则。所有规则都按类别统一维护，不再按规则来源拆分子目录。SQL 使用 `INSERT IGNORE`，重复执行不会覆盖已通过后台修改的配置。

`handler_key` 是规则与审核实现的连接点：引擎从数据库读取规则时，按 `db_type + handler_key` 注入对应的 `audit.Handler`。同一实现可以被多条规则复用（279 条规则共 262 个 handler_key），规则 ID 与实现的对应关系不在 Go 代码中写死。

规则参数保存在 `params` JSON 中，Handler 通过 `ctx.ParamInt("first_key", 默认值)` 读取，例如影响行数阈值、表空间阈值。阈值修改只改数据库，不需要改代码。

## 4. 审核函数接口

```go
type Handler interface {
    Audit(ctx *AuditContext) error
}

func (c *AuditContext) AddResult(args ...any)        // 命中，使用数据库中的 message 模板
func (c *AuditContext) AddResultMessage(message string)
func (c *AuditContext) ParamInt(key string, def int) int
```

MySQL 的规则函数沿用移植时的签名 `func(*RuleHandlerInput) error`。`pkg/audit/mysql/adapter.go` 通过 `wrapRuleFunc` 把每个函数适配成 `audit.Handler`：

- `input.Node` ← `ctx.Statement.Node`
- `input.Rule` ← `ctx.Rule`（仅把 `Name` 替换为规则 ID 以兼容 SQLE 函数）
- `input.Res` ← 连接到 `ctx.AddResult` 的桥接对象
- `input.Ctx` ← MySQL Session 按需创建的规则审核上下文

规则实现已经直接使用 `audit.Rule`、`audit.Params`，不再保留单独的 driver/params 兼容包。

注册关系在 MySQL 方言的 `Handlers()` 中：

```go
func Handlers() map[string]audit.Handler {
    handlers := make(map[string]audit.Handler, len(rulepkg.Handlers)+len(aiRule.Handlers()))
    for handlerKey, fn := range rulepkg.Handlers {
        handlers[handlerKey] = wrapRuleFunc(fn)
    }
    for handlerKey, fn := range aiRule.Handlers() {
        handlers[handlerKey] = wrapRuleFunc(fn)
    }
    return handlers
}
```

代码侧只保留 handler_key → 实现函数的绑定；rule_id → handler_key 的绑定和规则元数据都在数据库。

## 5. 使用方式

```go
engine := audit.NewEngine(store.NewGormRuleStore(db.DB))
if err := engine.RegisterDialect(auditmysql.NewDialect()); err != nil {
    // ...
}
if err := engine.RegisterHandlers(auditmysql.DBType, auditmysql.Handlers()); err != nil {
    // ...
}

report, err := engine.Audit(ctx, audit.Request{
    DBType:     instance.DBType, // "MySQL" / "mysql" 均可
    InstanceID: instance.InstanceId,
    Schema:     schemaName,
    SQL:        sqlText,
    // Mode 默认 online；离线校验使用 audit.ModeOffline
})
```

- `online` 审核：带 `InstanceID` 时 MySQL 方言通过 `db_query` 系统账号创建只读执行器，供表空间、影响行数、执行计划等规则查询。
- `offline` 审核：不连接数据库，只执行 `allow_offline = 1` 的规则。
- PingCAP parser 无法解析的存储过程/函数/触发器语法：MySQL 方言将已知的 `CREATE PROCEDURE/FUNCTION/TRIGGER`、`ALTER PROCEDURE`、`DROP PROCEDURE/FUNCTION/TRIGGER` 保留为 `UnparsedStmt` 交给规则函数，由默认启用的规则给出 `error` 并阻断执行；其余无法解析的 SQL 仍在上传解析阶段拒绝。`CALL` 调用既有过程等语法当前仍未支持。
- 规则命中结果中的风险等级由 `level` 映射：`error → HIGH`、`warn → MEDIUM`、`notice → LOW`、`normal → NONE`。

## 6. 扩展到其他数据库

以 PostgreSQL 为例：

1. 在 `pkg/audit/postgres` 实现 `audit.Dialect`：
   - `DBType()` 返回 `"postgresql"`；
   - `Parse` 使用 PostgreSQL 解析器，返回 `[]audit.Statement`；
   - `NewSession` 创建该方言的 Session，需要数据库信息时注入执行器；
   - 按需覆盖 `BeforeAudit` / `AfterAudit` 等钩子。
2. 实现规则 Handler 并暴露 `Handlers() map[string]audit.Handler`。
3. 在数据库插入 `db_type = 'postgresql'` 的规则元数据。
4. 启动时注册：

```go
engine.RegisterDialect(postgres.NewDialect())
engine.RegisterHandlers(postgres.DBType, postgres.Handlers())
```

`Engine`、`Template`、`RuleStore`、`AuditContext` 均不需要修改；新增规则只加 Handler 和一条数据库记录。

## 7. MySQL 移植覆盖情况

- 规则元数据：284 条全部入库（155 条常规 + 129 条补充规则），规则行通过 `handler_key` 引用审核函数。
- 实现函数：279 条规则共使用 262 个 handler_key，已全部移植并注册，使用上游规则函数实现（150 条常规 + 129 条补充规则）。
- 剩余 5 条是 SQLE 的全局配置项，本身没有审核函数：
  - `ddl_osc_min_size`
  - `ddl_ghost_min_size`
  - `dml_enable_explain_pre_check`
  - `optimize_index_enabled`
  - `sql_is_executed`

这 5 条默认 `enabled = 0`，不会进入审核循环；如果手动启用，由于没有对应 Handler，会出现在 `Report.MissingHandlers`，change-service 会因此将审核标记为失败。

规则函数位于 `pkg/audit/mysql/internal/rule`：DDL 规则在 `ddl_rules.go`，DML 规则按语义拆为 `dml_query_rules.go`、`dml_write_rules.go`、`dml_join_rules.go`、`dml_schema_rules.go`、`dml_performance_rules.go`、`dml_function_rules.go`，类型辅助函数在 `dml_type_helpers.go`；索引、命名、使用建议分别在 `index_rules.go`、`naming_rules.go`、`usage_rules.go`。补充规则 ID 根据英文语义生成，例如 `ddl_prohibit_drop_primary_key`、`dml_bind_variable_count_limit`，Handler 函数名为 `checkDDLProhibitDropPrimaryKey`、`checkDMLBindVariableCountLimit`。该目录包含上游来源与 MPL-2.0 许可证说明。

## 8. 测试

- `pkg/audit/template_test.go` 验证模板方法各阶段调用顺序。
- `pkg/audit/mysql/audit_test.go` 直接使用 `audit.NewTemplate` + MySQL 方言 + 真实 Handler 跑标准审核流程，并覆盖普通规则、补充规则以及 handler_key 与 rule_id 分离的注入方式。
- `internal/change-service/service` 对风险聚合、阻断判断与结果格式化做单元测试。
- 另外用真实 MySQL 做过上传 → 审核 → 结果落库的端到端验证。
- SQL 变更执行流程、执行任务与会话终止见 `docs/change-execution.md`。

## 9. 接入 change-service

审核引擎已经接入 `internal/change-service`：

- `internal/change-service/service/auditRunService.go`
  - `RunAuditTask`：创建 MySQL 审核会话，对审核任务的每条 SQL 明细执行规则引擎，回写明细的风险等级、审核状态、命中规则，并更新任务状态和摘要。
  - `ListAuditRules`：从 `t_db_audit_rule` 读取规则，供接口和前端规则列表使用。
- `internal/change-service/controller/changeController.go`
  - `POST /tenant/api/v1/change/audit/task/run`：请求体 `{"auditTaskId":"任务ID"}`，返回审核后的任务。
  - `GET /tenant/api/v1/change/audit/rules?dbType=MySQL&enabled=true`：返回规则列表。
- 前端 `web/src/features/changes/`：
  - 变更详情页提供“立即审核”按钮；
  - 展示任务审核摘要和每条 SQL 的审核结果；
  - 变更列表页提供“审核规则”弹窗，查看数据库中的启用规则。

新增明细字段迁移见 `docs/sql/2026-12-18-audit-task-result.sql`（`database_name`、`audit_result`）。该迁移可重复执行。

审核结果处理：

- 审核后，只要某条 SQL 命中 `error` 级别规则，该明细状态为 `REJECTED`；否则为 `APPROVED`。尚未执行审核的明细保持 `PENDING`。
- 任务的审核状态由所有明细聚合：只要有明细 `REJECTED`，任务就是 `REJECTED`，否则为 `APPROVED`。
- 规则执行失败会作为该规则级别的一条审核结果展示，不会静默忽略。
- change-service 在审核完成后以一个事务同时写回全部明细审核结果和任务审核状态，避免中途失败留下部分更新。
- 当前默认启用全部 279 条有实现的规则；同时启用常规规则和同名语义的补充规则时会各自产出结果。后续可以通过规则的 `enabled` 字段关闭，或再实现上游的规则模板分组。

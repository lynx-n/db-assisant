# 变更管理后端测试报告

| 项目 | 内容 |
| --- | --- |
| 日期 | 2026-12-20 |
| 范围 | change-service：上传解析、规则审核、任务级执行、会话终止、列表/详情/规则聚合、认证与权限、DFX |
| 环境 | Go 1.23.8，MySQL 8.0.41，macOS arm64 |
| 依赖 | 同进程 Gin 路由；真实 MySQL、GORM、审核引擎、执行器；JWT 中间件；`db_query` 仅授予 `SELECT/SHOW VIEW`，`db_change` 授予测试 Schema 全部权限 |
| 结论 | 26 个集成叶子用例、5 个性能子测试（7 个测量场景）全部通过；单元测试、`-race`、`go vet` 通过；本轮累计修复 10 个缺陷；另有 8 项开放风险/待确认 |

## 0. 本轮逻辑漏洞审计结论

本轮先补齐了用户点名的场景：存储过程、存储过程 DROP/DELIMITER、`PENDING` 直接执行、执行中重审、执行完成后重审/再次执行，以及审核进行中并发执行。

在此基础上继续做主动漏洞审计，确认并修复：

1. 上传缺少文件时 nil panic。
2. 存储过程/函数/触发器语句在解析阶段被拒绝，规则处理器不可达。
3. 审核与执行启动缺少互斥。
4. 详情接口不传 `auditTaskId` 会返回全部任务的 SQL 明细。
5. 上传和触发审核接口缺少 `change:write` 鉴权，只读用户可直接调用。
6. 启用没有 Handler 的规则时审核静默通过，未暴露 `MissingHandlers`。
7. 进程重启后 RUNNING 执行卡死，活动门禁一直阻塞重试。
8. 执行结果/状态写库错误被忽略，SQL 成功后仍可能把执行任务标记为 COMPLETED。
9. 审核明细逐条更新，写回中途失败会留下部分审核结果和旧任务状态。
10. 列表查询和模型硬编码 `t_db_` 表前缀，无法跟随配置前缀。

当前已测业务顺序：

| 当前任务状态 | 调用 execute | 调用 audit |
| --- | --- | --- |
| 待审核 PENDING | 400，`S08` | 允许，`S08` |
| 审核拒绝 REJECTED | 400，`S03` | 允许且仍为 REJECTED，`S03` |
| 审核通过 APPROVED | 允许，`S01`/`S02` | 重新审核允许，`S09`/`S10` |
| 执行中 RUNNING | 409，`S06` | 409，`S05` |
| 执行完成 COMPLETED | 400，`S01` | 允许，`S09`（当前契约，待确认） |

## 1. 后端测试包

| 项目 | 内容 |
| --- | --- |
| 主包 | `coverage-plan` |
| 风险面 | 文件/参数校验、SQL 解析、审核规则结果与聚合、审核/执行顺序与并发、执行状态机、执行恢复、持久化失败、会话终止与清理、分页/过滤、认证与权限、规则 Handler 完整性、系统账号依赖、测试数据隔离 |
| 层次选择 | 纯逻辑单元测试；HTTP 集成测试（真实 MySQL）；性能/并发测试；不把完整前端或 IAM 登录纳入本包 |
| 依赖真实性 | 集成与性能层使用真实 MySQL 表、真实 GORM、真实 `audit.Engine`、真实 `pkg/executor`，不 mock 数据库和执行器；单元层使用已有 fake store/session |
| Fixture/隔离 | 每次顶层测试创建唯一后缀的测试库、`db_query`/`db_change` MySQL 用户、实例、账号、Schema 行和基础表；按实例 ID 清理任务及明细，最后删除测试库/用户/实例；审计原子性用例使用唯一 trigger，测试后删除；不触碰远程实例和用户数据 |
| 认证策略 | HTTP 层真实走 JWT 中间件；权限用例注入 `change:write` 身份和只读身份；IAM `/auth/me` 由 auth-service 负责，本包不启动独立 IAM |
| 执行车道 | 快速单元：`go test ./pkg/audit/mysql ./pkg/audit/store ./pkg/utils ./internal/change-service/...`；集成：`go test -tags=integration ...`；竞态：加 `-race`；性能/夜间：`-tags='integration performance'` |
| 路由出去 | IAM 登录/权限数据、实例/Schema 服务、独立 change-service 进程启动、前端交互、长时稳定性/夜跑对比 |

## 2. 测试用例

### 2.1 单元测试

| 编号 | 用例 | 断言 | 结果 |
| --- | --- | --- | --- |
| U01 | 审核规则行解析 | 错误/警告/提示/无前缀四级解析正确 | 通过 |
| U02 | 规则命中聚合 | 按级别+消息合并，统计命中 SQL 数量 | 通过 |
| U03 | 同级规则排序 | 命中次数降序、消息升序 | 通过 |
| U04 | 规则 SQL 查询参数校验 | nil、非法任务 ID、空消息均返回错误 | 通过 |
| U05 | MySQL 方言解析存储过程等语法 | `CREATE PROCEDURE/FUNCTION/TRIGGER`、`ALTER PROCEDURE`、`DROP PROCEDURE/FUNCTION/TRIGGER`、`DELIMITER` 脚本解析为 DDL 并保留 `UnparsedStmt`；非法 `SELEC` 仍解析失败 | 通过 |
| U06 | 存储过程审核阻断 | 规则 `ddl_check_create_procedure` / `usage_prohibit_stored_procedure` 命中并产生错误结果 | 通过 |
| U07 | 未支持语法边界 | `CALL` 目前没有对应规则处理器，仍在上传解析阶段拒绝 | 通过 |
| U08 | 执行恢复 | 会话已断的 RUNNING 执行恢复为失败、RUNNING 明细转失败；会话仍存活时保持不动；全部明细已完成时恢复为 COMPLETED | 通过 |
| U09 | 执行结果写回失败 | SQL 成功后明细写回持续失败时，执行任务不再标记 COMPLETED，而是 FAILED 并记录错误 | 通过 |
| U10 | 表前缀 | repository 的表名跟随 GORM 配置前缀，不再依赖硬编码 `t_db_` | 通过 |

同时回归了既有执行服务 fake 测试、`auditRunService` 单元测试和 `pkg/utils` 解析测试。

### 2.2 功能与场景集成测试

| 类型 | 编号 | 用例 | 关键断言 | 结果 |
| --- | --- | --- | --- | --- |
| 功能 | F01.1 | 上传缺少文件 | HTTP 400，返回结构化错误；不创建任务 | 通过 |
| 功能 | F01.2 | 不支持的扩展名 | 返回明确错误，不创建任务 | 通过 |
| 功能 | F01.3 | 非法 SQL 文本 | 解析失败，不创建任务 | 通过 |
| 功能 | F01.4 | 空 SQL 文件 | 无有效语句，不创建任务 | 通过 |
| 功能 | F01.5 | 缺少 Schema | 返回 Schema 校验错误 | 通过 |
| 功能 | F01.6 | 不存在的实例 | 返回实例不存在错误 | 通过 |
| 功能 | F01.7 | 变更说明超过 500 字 | 返回长度校验错误 | 通过 |
| 功能 | F02 | 任务列表过滤 | `keyword`、`status`、`taskStatus=PENDING/WAITING` 结果正确 | 通过 |
| 功能 | F03 | 明细过滤与分页 | `sqlType` 多值、风险、审核状态、执行状态、SQL/ID 关键字、分页均正确 | 通过 |
| 功能 | F04 | 规则命中与规则 SQL 列表 | 规则聚合非空；规则 SQL 匹配消息；缺消息返回 400 | 通过 |
| 场景 | S01 | DDL 上传→审核→执行 | 表实际创建；执行完成；会话关闭；已完成任务再次执行返回 400；再次终止返回 400；列表显示 `COMPLETED` | 通过 |
| 场景 | S02 | DML 上传→审核→执行 | 行实际插入；执行记录和历史可查；会话关闭 | 通过 |
| 场景 | S03 | 审核拒绝后执行 | `DROP TABLE` 被拒绝；执行返回 400；无执行记录；重新审核仍为 REJECTED | 通过 |
| 场景 | S04 | 第 2 条失败后停止与重试 | 首条完成、第二条失败、第三条保持 PENDING；重试不重复执行首条，再次失败；失败会话关闭 | 通过 |
| 场景 | S05 | 终止运行中会话 | `SELECT SLEEP(30)` 运行中可被 `KILL`；状态转 CANCELLED；执行中审核返回 409；列表显示 RUNNING/CANCELLED | 通过 |
| 场景 | S06 | 并发启动执行 | 两个并发请求恰好一个 200、一个 409；仅一条执行记录；终止后无残留会话 | 通过 |
| 场景 | S07 | SQL 含存储过程定义 | 含 `DROP PROCEDURE` + `DELIMITER` + `CREATE PROCEDURE` 的脚本上传成功；明细识别为 DDL；审核由规则拒绝；执行被拦截且无执行记录 | 通过 |
| 场景 | S08 | 先执行、后审核 | `PENDING` 任务先执行返回 400；随后审核通过并执行成功，验证正常“先审核后执行”顺序 | 通过 |
| 场景 | S09 | 执行完成后重新审核 | 当前契约允许重新审核；执行记录与明细 COMPLETED 状态保持不变 | 通过 |
| 场景 | S10 | 审核进行中并发执行 | 审核进行中启动执行返回 409；审核完成后正常执行成功，验证任务级锁生效并释放 | 通过 |
| DFX | D01 | 认证与权限 | 无 Token/坏 Token 被拒绝；有效 JWT 可访问；只读身份执行、终止、上传、触发审核均返回 403 | 通过 |
| DFX | D02 | 注入与边界 | 详情关键字 SQL 注入不扩大结果；缺少/非法 auditTaskId 返回 400；pageSize 上限、page 默认、畸形 JSON、未知执行 ID 均符合预期 | 通过 |
| DFX | D03 | 系统账号依赖失败 | 缺 `db_query` 时审核失败且任务仍 PENDING；恢复账号后重新审核成功（验证锁释放）；缺 `db_change` 时执行失败且不产生执行记录 | 通过 |
| DFX | D04 | 规则 Handler 缺失 | 启用无 Handler 的 `sql_is_executed` 后审核返回 REJECTED，明细明确提示“审核规则未实现”；测试后恢复规则状态 | 通过 |
| DFX | D05 | 审核写回原子性 | 通过 trigger 在第 2 条明细写回时强制失败；任务和两条明细保持原状态；删除 trigger 后重试审核成功 | 通过 |
| DFX | D06 | 会话存在性检查 | 真实数据库会话存活时 `SessionExists=true`；关闭后轮询变为 `false`，供重启恢复使用 | 通过 |

最终集成回归中 `PASS` 节点 28 个（顶级测试 1 个、子测试 20 个、F01 子用例 7 个），叶子用例 26 个。

### 2.3 性能测试

| 编号 | 场景 | 样本 | p50 | p95 | p99 | max | QPS | 错误 | 阈值 |
| --- | --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | --- |
| P01 | 上传解析并落库 500 条 SQL | 10 | 25.50ms | 30.22ms | 30.22ms | 175.43ms | 24.0 | 0 | p95 ≤ 5s |
| P02 | 查询 5000 条明细（未过滤，pageSize=50） | 100 | 6.49ms | 8.98ms | 11.96ms | 13.77ms | 145.4 | 0 | p95 ≤ 500ms |
| P03 | 查询 5000 条明细（过滤后 2500 条） | 100 | 5.77ms | 6.96ms | 7.64ms | 9.80ms | 167.7 | 0 | p95 ≤ 500ms |
| P04 | 20 Worker × 20 并发过滤详情请求 | 400 | 30.54ms | 71.11ms | 94.36ms | 139.82ms | 533.1 | 0 | p95 ≤ 1s |
| P05 | 规则命中聚合 2000 条明细 | 100 | 8.97ms | 12.47ms | 18.19ms | 19.27ms | 106.0 | 0 | p95 ≤ 500ms |
| P06 | 审核 20 条 SELECT | 3 | 107.49ms | 107.49ms | 107.49ms | 123.80ms | 9.1 | 0 | p95 ≤ 30s |
| P07 | 单条 INSERT 端到端执行（含异步完成等待） | 20 | 16.12ms | 21.97ms | 21.97ms | 33.39ms | 53.6 | 0 | p95 ≤ 3s |

说明：性能数据来自同机、同进程 HTTP 路由，不包含真实网络、网关和跨机数据库耗时；P06 样本数仅 3，结果用于冒烟判断，不作为容量结论。QPS 按端到端样本数/墙钟时间计算；P04 的请求并发数为 20。

## 3. 执行命令与结果

```bash
# 编译 change-service
go build ./cmd/change-service
# 通过

# 解析、审核、执行恢复相关单元测试
go test ./pkg/audit/mysql ./pkg/audit/store ./pkg/utils ./internal/change-service/... -count=1
# ok pkg/audit/mysql 0.734s
# ok pkg/utils 1.453s
# ok internal/change-service/repository 1.015s
# ok internal/change-service/service 1.925s

# 集成测试（26 个叶子用例）
go test -tags=integration ./api/service-api \
  -run '^TestChangeServiceIntegration$' -v -count=1 -timeout 5m
# PASS，包耗时 3.287s

# 竞态检测
go test -tags=integration -race ./api/service-api \
  -run '^TestChangeServiceIntegration$' -count=1 -timeout 10m
# ok DBAssistant/api/service-api 16.070s

# 性能/并发测试
go test -tags='integration performance' ./api/service-api \
  -run '^TestChangeServicePerformance$' -v -count=1 -timeout 10m
# PASS，包耗时 5.678s

# 静态检查
go vet ./pkg/audit/mysql ./pkg/audit/store ./pkg/utils ./internal/change-service/... ./api/service-api ./cmd/change-service
# 无输出

# 服务层单元 + API 集成联合覆盖率（辅助指标，不作为目标）
go test -tags=integration -coverpkg=./internal/change-service/... \
  -coverprofile=/tmp/report-cover.out \
  ./internal/change-service/service ./api/service-api -count=1 -timeout 5m
# 57.8% of statements in ./internal/change-service/...
```

集成测试和性能测试均有唯一化清理；最终核对结果：

| 核对项 | 数量 |
| --- | ---: |
| 变更测试实例/账号/任务/明细残留 | 0 |
| 变更测试库/用户残留 | 0 |
| 测试后 `sql_is_executed` enabled 恢复值 | 0 |
| 测试后 `trg_it_fail_%` trigger 残留 | 0 |
| 已有用户任务 `512640654479488` | 1 |
| 已有实例 `512634173198465` | 1 |

## 4. 缺陷与风险

### 4.1 已修复

1. **上传缺少文件会空指针。** 已在控制器和服务层增加 nil 校验，控制器返回结构化 400，服务层对直接调用返回错误。对应 F01.1。
2. **存储过程等语法在解析阶段被拒绝，规则处理器不可达。** MySQL 方言对已知的 `CREATE PROCEDURE/FUNCTION/TRIGGER`、`ALTER PROCEDURE`、`DROP PROCEDURE/FUNCTION/TRIGGER` 放行到规则引擎，其余无法解析的 SQL 仍在解析边界拒绝。对应 U05、U06、S07。
3. **审核进行中仍可启动执行。** 通过任务级 MySQL 命名锁串行化审核与执行启动；审核中启动执行返回 409，执行创建期间启动审核也会被拒绝。对应 S05、S06、S10。
4. **详情接口不传 `auditTaskId` 返回全库 SQL 明细。** 控制器和服务层都要求 `auditTaskId > 0`，缺少时返回 400。对应 D02。
5. **上传/触发审核接口缺少 `change:write` 鉴权。** 两条路由加入 `change:write` 权限校验，与前端隐藏按钮的行为一致。对应 D01。
6. **启用没有 Handler 的规则时审核静默通过。** 检查 `Report.MissingHandlers`，转为审核失败并在明细记录“审核规则未实现”。对应 D04。
7. **进程重启后 RUNNING 执行卡死。** 新增会话存在性检查 `executor.SessionExists`，服务启动和后台每 5 分钟恢复失去会话的 RUNNING 执行：RUNNING 明细转失败、任务转失败；会话仍存活则保持不动。对应 U08、D06。
8. **执行结果/状态写库失败被忽略。** 明细和执行任务状态写入增加重试；SQL 成功后结果写回仍失败时，任务以失败结束并记录错误，不再继续声称成功。对应 U09。
9. **审核明细非事务写回。** 新增 `SaveAuditResults`，全部明细审核结果和任务审核状态在一个事务内写回；失败时整体回滚。对应 D05。
10. **表前缀硬编码。** 执行模型、规则模型和列表查询改用 GORM 配置的命名策略；移除 `t_db_` 硬编码。对应 U10。

### 4.2 开放风险与待确认

| 编号 | 级别 | 漏洞/风险 | 证据 | 建议 |
| --- | --- | --- | --- | --- |
| O01 | 中 | 执行完成后仍可重新审核（S09）。若规则变化，已完成变更的任务可能被改成 REJECTED，但执行记录仍为 COMPLETED。 | 当前契约，S09 | 明确是否允许终态重审；若不允许，增加“已有执行记录即禁止审核” |
| O02 | 中 | 读接口无 `change:read` 校验和项目隔离：任何已登录用户可读取所有任务、明细、执行记录、规则结果；`authz.Identity` 的项目作用域未用于过滤。 | 路由与查询代码 | 补 `change:read` 并按项目/Schema/实例作用域过滤 |
| O03 | 中 | 部分有效 MySQL 语法仍无法进入规则引擎：`CREATE/ALTER/DROP EVENT`、`RENAME USER`、`CALL` 等；对应规则处理器仍不可达。 | 解析探测/规则扫描 | 若业务需要支持，按存储过程方式扩展方言并补规则 |
| O04 | 中 | 只读 `db_query` 下 DML 的 EXPLAIN 获取失败，最终回归 109 次 `get execution plan failed`；审核仍可能通过，计划类规则降级。 | 运行日志 | 确认生产 `db_query` 权限，或显式暴露降级并调整规则策略 |
| O05 | 中 | 上传校验错误除缺少文件外多映射为 HTTP 500。 | 控制器错误映射 | 类型化错误并映射为 400/422 |
| O06 | 中 | `schemaName` 只校验非空，未校验属于所选实例；在账号权限允许时可操作非预期 Schema。 | 上传/执行代码 | 通过实例/Schema 服务校验目标库 |
| O07 | 低/设计 | 任务级执行未默认开启事务，DML 逐条自动提交；第二条失败时第一条已提交。 | S04 | 明确产品预期；若需原子性，要求脚本显式 BEGIN/COMMIT 或提供任务级事务 |
| O08 | 中 | 执行幂等性残余：如果 SQL 已成功但结果写回在所有重试后仍失败，恢复/重试时可能再次执行该 SQL；目前没有语句级幂等键。 | 持久化失败路径/U09 | 引入执行结果幂等键或人工确认后人工补偿 |

### 4.3 测试范围边界

- IAM 登录、`/auth/me` 权限数据、实例/Schema 列表接口、独立 change-service 进程启动和前端交互不在本包范围。
- 性能测试是本地单机结果，未覆盖网络、网关、跨机数据库、长期 soak 和容量拐点。
- 规则 Handler 缺失测试会临时启用 `sql_is_executed`，测试结束已恢复为 `enabled=0`。
- 审核原子性测试会临时创建 `trg_it_fail_%` trigger，测试结束已删除。

## 5. 测试资产

| 文件 | 内容 |
| --- | --- |
| [change_service_api_integration_test.go](../../api/service-api/change_service_api_integration_test.go) | 功能、场景、顺序、并发、DFX 集成测试；真实 MySQL + Gin + JWT |
| [change_service_api_performance_test.go](../../api/service-api/change_service_api_performance_test.go) | 性能、并发测试；需 `integration performance` 标签 |
| [auditService_test.go](../../internal/change-service/service/auditService_test.go) | 审核规则解析、聚合、规则 SQL 参数校验 |
| [executionRecovery_test.go](../../internal/change-service/service/executionRecovery_test.go) | 执行恢复单元测试 |
| [executionService_test.go](../../internal/change-service/service/executionService_test.go) | 执行状态机、持久化失败、并发保护 |
| [audit_test.go](../../pkg/audit/mysql/audit_test.go) | MySQL 方言存储过程解析、规则阻断单元测试 |
| [auditRepository_test.go](../../internal/change-service/repository/auditRepository_test.go) | 表前缀命名单元测试 |
| [taskOperationLock.go](../../internal/change-service/service/taskOperationLock.go) | 审核/执行启动的任务级 MySQL 命名锁 |
| [executionRecovery.go](../../internal/change-service/service/executionRecovery.go) | 启动/周期恢复 RUNNING 执行 |
| [auditRunService.go](../../internal/change-service/service/auditRunService.go) | MissingHandlers 失败闭环、审核事务写回 |
| [executionService.go](../../internal/change-service/service/executionService.go) | 执行锁注入、状态写入重试 |
| [auditService.go](../../internal/change-service/service/auditService.go) | 规则聚合、上传参数 nil 保护、审核锁注入、详情参数校验 |
| [changeController.go](../../internal/change-service/controller/changeController.go) | 上传 `file` 保护、详情参数校验、审核/执行冲突状态码 |
| [change-service-api.go](../../api/service-api/change-service-api.go) | 上传/触发审核/执行/终止路由的 `change:write` 权限 |

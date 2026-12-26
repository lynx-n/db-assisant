# MySQL 规则实现与支撑代码

本目录的规则实现移植自 `github.com/actiontech/sqle`，上游版本 `7b8c6b469`（2026-12-15），许可证为 MPL-2.0，见同目录 `LICENSE`。

## 约定

- 规则元数据（名称、分类、说明、级别、参数、文案、handler_key）不在此维护，统一存放于数据库表 `t_db_audit_rule`。规则通过 `handler_key` 注入本目录注册的审核函数。
- 规则函数使用 `audit.Rule`、`audit.Params` 等在 `DBAssistant/pkg/audit` 中定义的类型。
- 规则函数依赖的数据库元数据由 `pkg/audit/mysql/internal/metadata/Reader` 提供。Reader 只把查询委托给 DBAssistant 的共享 `pkg/executor.Executor`，不包含连接池、断线重连等重复实现。
- 日志统一使用项目公共的 `pkg/logging`，不再维护独立的日志包。
- 所有规则统一按 DDL、DML、索引、命名、使用建议分类，不存在独立的规则来源子目录。
- 规则 ID 使用类别前缀：常规规则沿用 `ddl_check_*`、`dml_*` 等语义 ID；批量导入的补充规则根据英文语义生成稳定 ID，例如 `ddl_prohibit_drop_primary_key`、`dml_bind_variable_count_limit`。

## 文件组织

```text
rule/
  rule.go                  核心输入类型与默认参数 key
  rule_ids.go              常规规则 ID 常量（仅标识符）
  rule_helpers.go          多个规则复用的解析/判断辅助函数
  ddl_rules.go             DDL 规则
  dml_query_rules.go       DML 查询规则
  dml_write_rules.go       DML 写入规则
  dml_join_rules.go        DML 连接规则
  dml_schema_rules.go      DML 表结构相关规则
  dml_performance_rules.go DML 执行计划与性能规则
  dml_function_rules.go    DML 函数使用规则
  dml_type_helpers.go      DML 类型兼容辅助函数
  index_rules.go           索引规范/索引优化/索引失效规则
  naming_rules.go          命名规范规则
  usage_rules.go           使用建议类规则
  handlers.go              handler_key -> 规则函数映射
  astutil/                 规则使用的 AST 提取与查询辅助函数
  keyword/                 MySQL 保留关键字表
  session/                 审核会话上下文（Schema、表/索引元数据、执行计划缓存）
  util/                    规则与 session 共用的解析/格式化辅助函数
```

`metadata/Reader` 位于 `pkg/audit/mysql/internal/metadata`，负责把上述支撑代码需要的高级元数据查询落到 DBAssistant 共享 executor 上。

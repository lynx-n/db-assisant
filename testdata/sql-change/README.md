# SQL 变更流程测试脚本

建议选择测试实例和测试数据库（例如本地的 `dbc`），按顺序执行。

| 文件 | 预期审核结果 | 预期执行结果 | 说明 |
| --- | --- | --- | --- |
| `01_select_ok.sql` | 通过 | 成功 | 验证查询审核与执行、会话 ID 记录 |
| `02_create_test_table.sql` | 通过 | 成功 | 创建 `change_test_order` 测试表，后续脚本依赖 |
| `03_insert_test_data.sql` | 通过（需先建表） | 成功 | 验证 INSERT |
| `04_update_test_data.sql` | 通过（需先建表） | 成功 | 验证 UPDATE |
| `05_select_test_data.sql` | 通过（需先建表） | 成功 | 验证 SELECT 执行 |
| `06_multi_statement.sql` | 通过（需先建表） | 成功 | 一个任务包含 INSERT + SELECT |
| `07_long_running_kill.sql` | 通过 | 执行中可终止 | 执行 `SLEEP(30)` 后点击“终止会话” |
| `08_partial_failure.sql` | 通过（需先建表） | 第一条成功、第二条失败、第三条待执行 | 验证遇错停止和失败记录 |
| `09_audit_rejected.sql` | 拒绝 | 禁止执行 | 验证审核拒绝和执行门禁 |

执行前需要确认实例具备 `db_query` 和 `db_change` 系统账号。历史实例可以使用实例服务的“补齐系统账号”接口。

测试完成后，可以在 MySQL 客户端手工清理测试表：

```sql
DROP TABLE IF EXISTS change_test_order;
```

这条 DROP 语句会命中当前审核规则的错误级限制，因此不能通过平台执行，需要手工清理。

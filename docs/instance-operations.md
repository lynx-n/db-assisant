# 实例运维操作

## 支持的操作

| 类型 | 说明 | 腾讯云 API |
| --- | --- | --- |
| restart | 重启实例 | RestartDBInstances |
| scale | 调整 CPU/内存/磁盘 | UpgradeDBInstance |
| switch_master_slave | 主从角色切换 | SwitchDBInstanceMasterSlave |
| reset_root_password | 更新 root 密码 | ModifyAccountPassword |
| stop | 停止实例（隔离） | IsolateDBInstance |
| start | 启动实例（解隔离，按量计费） | ReleaseIsolatedDBInstances |
| backup | 手动备份 | CreateBackup |
| rename | 修改实例名 | ModifyDBInstanceName |
| security_groups | 全量替换安全组 | ModifyDBInstanceSecurityGroups |

停止/启动在腾讯云 CDB 的语义是“隔离/解隔离”。包年包月实例的解隔离需要走续费流程，接口会返回云厂商错误。

## 执行模型

```text
POST /instance/:instanceId/operation
        │
        ├─ 校验实例归属、状态、参数
        ├─ 写 t_db_instance_operation (PENDING)
        └─ goroutine
              ├─ Provider.ExecuteOperation
              ├─ WaitOperation（异步任务轮询）
              ├─ 本地元数据更新
              └─ Sync 云上状态/主从节点
```

- 同一实例只允许一个 PENDING/RUNNING 操作
- 操作历史只保存脱敏参数，不保存 root 密码
- 操作提交走 `instance:write` 权限（平台管理员 bypass）
- 操作记录表和审计日志都会留下操作人

## API

```text
GET  /tenant/api/v1/instance-operation/options
GET  /tenant/api/v1/instance-operation/:operationId
GET  /tenant/api/v1/instance/:instanceId/operations
POST /tenant/api/v1/instance/:instanceId/operation
```

## 表

`docs/sql/2026-12-13-instance-operations.sql`

## 前端

实例列表/详情页提供「运维操作」「操作历史」入口，操作弹窗按类型展示不同参数。

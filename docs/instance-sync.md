# 实例信息同步

云控制台上有人手工改实例后，平台需要能把变更拉回来。

## 接口

```http
POST /tenant/api/v1/instance/:instanceId/sync
```

前端实例列表每行提供「同步云上信息」按钮；同步成功后刷新列表。

## 实现

`InstanceSyncService` 不依赖具体云厂商：

1. 从 `t_db_instance` 读取实例的 `cloud_provider + cloud_instance_id`
2. 通过 `ProviderConfigLoader` 读取云厂商凭证/地域/网络配置
3. 通过注册表找到 `provision.Provider`
4. 调用 `Provider.DescribeInstance`
5. 回写统一字段：状态、地址、端口、可用区、地域、版本、内存、存储
6. 更新主节点 IP/端口，保留其他节点

新增云厂商时只需实现 `Provider.DescribeInstance`，同步层不改。

## 边界

- `source=imported` 且没有云实例 ID 的本地实例不支持同步，会返回明确错误
- 云厂商未注册同步能力时返回“云厂商 xxx 尚未注册同步能力”
- 同步是只读的云 API 调用，不修改云上实例
- 公网访问场景下，如果配置 `publicAccess=true`，同步会优先写回公网域名/端口

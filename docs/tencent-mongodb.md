# 腾讯云 MongoDB 实现

## 已实现

- 云 Provider：`cloud/tencent/mongodb`
- 数据库 Engine：`engine/mongodb`
- 同云多数据库 Provider 选择：`(cloud_provider, db_type)`
- 创建：`CreateDBInstanceHour`
  - 副本集：`topology.mode=REPLSET`
  - 分片集：`topology.mode=SHARD`
- 查询：`DescribeDBInstances`
- 删除：`IsolateDBInstance`（进入回收站，与 CDB 行为一致）
- 手动同步：复用 `DescribeDBInstances`
- 运维：
  - 重启：`RestartNodes`
  - 变配：`ModifyDBInstanceSpec`
  - 重置管理员密码：`ResetDBInstancePassword`
  - 改名：`RenameInstance`
- 创建时使用 `mongouser` 作为初始管理员账号，密码由服务端生成，满足 MongoDB 密码字符集要求。
- 管理端网络：`publicAccess=true` 表示需要公网入口；`clientCIDRs` 指定允许访问数据库的出口 CIDR。MySQL 会自动打开公网访问并向安全组添加对应端口的入站规则；MongoDB 目前支持安全组入站规则，公网入口仍待接入 CLB。
- 默认端口 27017。
- 部署形态由通用 `topology` 节点组区分：
  - `REPLSET`：`groups.replica.count=3`；`replicateSetNum=1`
  - `SHARD`：`groups.shard/replica/mongos/config`；`replicateSetNum=shard.count`，`nodeNum=replica.count`，`MongosNum=mongos.count`
- 同步会把 `DescribeDBInstances` 的 `ClusterType`/`ReplicationSetNum`/`ReplicaSets[].SecondaryNum`/`MongosNodeNum` 还原成 `topology` 节点组，并持久化到 `topology_json`。
- 数据库迁移见 [2026-12-13-mongodb-deployment.sql](sql/2026-12-13-mongodb-deployment.sql)。

## 数据库类型

```text
MySQL
MongoDB
```

同一个 `tencentcloud` Provider 名称下可以同时注册 MySQL 和 MongoDB：

```go
registry.MustRegister(tencent.New())          // MySQL
registry.MustRegister(mongodb.New())          // MongoDB
```

选择逻辑：

```go
provider, ok := registry.Get(cloudProvider, dbType)
```

## MongoDB Engine 当前能力

```text
Descriptor        ✓ MongoDB / 27017
Health            ✓ Ping
Accounts          ✓ 账号 CRUD / 授权 / 生命周期
Schemas           ✓ 数据库列表 / 存在性 / 删除
Meta              -
SystemAccounts    ✓ db_query / db_change
PasswordRotation  ✓ updateUser
```

账号通过 MongoDB 原生驱动管理，认证库固定为 `admin`：

- 业务只读：`readAnyDatabase` + `clusterMonitor`，schema 范围 `read`
- 业务读写：`readWriteAnyDatabase` + `clusterMonitor`，schema 范围 `readWrite`
- 系统只读：`readAnyDatabase` + `clusterMonitor`
- 系统变更：`readWriteAnyDatabase` + `dbAdminAnyDatabase` + `clusterMonitor`

MongoDB 没有关系型 Schema DDL。平台通过内部集合 `_dba_schema`
让 database 真正创建，列表会隐藏该内部集合；因此数据库列表/创建/删除可用。
`Meta` 能力暂未实现。

## 前端

创建实例弹窗新增“数据库”选择：

- MySQL：端口 3306，版本由云配置决定
- MongoDB：端口 27017，版本 6.0 / 5.0 / 4.4

创建请求会明确传 `dbType`，不再由后端默认 MySQL。

## 验证

```bash
go test ./internal/instance-service/cloud/tencent/mongodb
go test ./internal/instance-service/engine/mongodb
go test ./internal/instance-service/...
pnpm --dir web build
```

真实创建会消耗云资源；建议先用测试账号确认 VPC、子网、可用区和规格可用。

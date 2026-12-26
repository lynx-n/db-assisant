# 数据库类型 / 云厂商接入约定

核心目标：新增数据库类型或云厂商时，只新增实现并注册，不改生命周期主流程、任务表、Account/Schema 服务。

## 1. 核心接口

### 云厂商

`internal/instance-service/provision/contract.go`

```go
type Provider interface {
    Name() string
    DisplayName() string
    CreateStep() CreateStep
    DescribeInstance(ctx, cfg, cloudID) (*RemoteInstance, error)
    DeleteInstance(ctx, cfg, cloudID) error
}
```

- `CreateStep` 是固定 9 步生命周期协议
- `InstanceOperator`（`provision/operation.go`）负责重启/变配/主从/密码/备份/安全组
- 新云厂商：实现 `Provider` + `CreateStep` + `InstanceOperator`，在 `newProviderRegistry()` 注册

### 数据库类型

`internal/instance-service/engine/contracts.go`

```go
type Engine interface {
    Descriptor() Descriptor
    Capabilities() Capabilities
}
```

能力通过可选接口暴露：

```go
type AccountEngine interface { Accounts() AccountManager }
type SchemaEngine interface { Schemas() SchemaManager }
type SystemAccountEngine interface {
    SystemAccounts() SystemAccountManager
    AccountPolicy() AccountPolicy
}
type PasswordEngine interface { Passwords() PasswordManager }
type MetaEngine interface { Meta() MetaReader }
type HealthEngine interface { Ping(ctx, instance) error }
```

`AccountPolicy` 负责：

- 默认权限
- 只读/权限校验
- 系统账号定义（如 db_query/db_change）
- 权限 scope（global/schema）

核心账号服务不再包含 MySQL 权限名。

能力拆分：

| 能力 | 负责 |
| --- | --- |
| `AccountManager` | 账号存在性、创建、删除、改密、启停、授权、查权限 |
| `SchemaManager` | Schema 列表/存在/创建/修改/删除 |
| `SystemAccountManager` | 系统账号 bootstrap 与管理员补偿 |
| `AccountPolicy` | 默认权限、只读校验、系统账号定义 |
| `PasswordManager` | 系统账号管理员改密 |
| `MetaReader` | 表/列/索引/Schema/视图/函数/触发器/存储过程元数据 |

新数据库：实现 `Engine` 及其能力，在 `NewEngineRegistry()` 注册。

## 2. 生命周期步骤归属

| 步骤 | 责任方 |
| --- | --- |
| Validate | 公共/Runner |
| ResolveConfig | 云配置 Resolver |
| Precheck | 云 Provider（可选） |
| CreateInstance | 云 Provider |
| WaitReady | 公共 Base + Provider.DescribeInstance |
| InitAccount | 云 Provider（管理员账号已随云创建时校验） |
| InitSystemAccounts | **DatabaseEngine**，由公共 Base 调用 |
| InitWhitelist | 云 Provider |
| PersistInstance | 公共 Base |

`InitSystemAccounts` 已从腾讯云 `createStep` 上移到公共 `BaseCreateStep`，因此：

- 新增数据库：只实现 Engine 的 `SystemAccounts`，不要改云 Step
- 新增云：公共 Base 自动调用 Engine，不要写 db_query/db_change 逻辑

## 3. 服务解析方式

```text
AccountService/CreateAccount
  -> 读取 instance.db_type
  -> engine.Registry.Get(db_type)
  -> engine.Accounts().Create/SetPrivileges

SchemaService
  -> engine.Registry.Get(db_type)
  -> engine.Schemas().Create/List/Drop

MetaController
  -> engine.Registry.Get(db_type)
  -> engine.Meta().QueryTables/...

Provision Workflow
  -> Context.SystemAccounts.InitSystemAccounts
  -> engine.SystemAccounts().Ensure
```

核心服务中不再出现 `if dbType == MySQL` 的分支。

## 4. 接入一个新数据库的清单

1. 新建 engine 实现，满足 `engine.Engine`
2. 实现账号、Schema、系统账号、密码、MetaReader、Ping
3. 在 `NewEngineRegistry()` 注册
4. 前端新增数据库类型枚举/默认端口
5. 补充该数据库的创建规格（若云厂商支持）
6. 不改 `Workflow`、`Runner`、`ProvisionService`、`AccountService`、`SchemaService`、controller 骨架

## 5. 接入一个新云的清单

1. 实现 `provision.Provider` 和 `CreateStep`
2. 实现 `provision.InstanceOperator`
3. 在 `newProviderRegistry()` 注册
4. 配置 Resolver 增加该云的凭证/网络配置
5. 不改数据库 Engine 和账号/Schema 服务

## 6. 当前实现

- MySQL：`engine/mysql/engine.go` 适配 `MySQLMetaStore`
- 腾讯云：`cloud/tencent/provider.go` + `operations.go`
- 任务表/步骤表：公共，不随云/数据库变化

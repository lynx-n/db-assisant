# instance-service 目录约定

## 分层

```text
controller/          HTTP 参数、权限/项目校验、状态映射
service/             业务服务层，按领域拆子包
  account/           账号 CRUD、授权、系统账号、密码轮换
  schema/            Schema 生命周期
  instance/          实例查询、纳管、云同步
  operation/         实例运维操作
  scheduledjob/      管理面定时任务
  audit/             审计日志
  provision/         实例创建应用服务
  domain_facades.go  兼容/装配别名
  *_registry.go      组合根
engine/               数据库能力契约（Engine + 可选能力接口）
  mysql/              MySQL 实现（账号/Schema/Meta/策略）
cloud/                云厂商实现 + 注册
  tencent/            腾讯云实现
provision/            创建生命周期契约/Workflow/Runner（公共）
repository/           GORM 持久化
models/               模型
config/               云配置解析（通用适配）
middleware/           审计、访问日志、上下文
```

## 命名规则

- 领域实现放 `service/<domain>/`
- 云厂商实现放 `cloud/<vendor>/`
- 数据库实现放 `engine/<db>/`
- 公共契约保持在 `engine/`、`provision/`、`models/`、`repository/`
- Go 文件名统一 `snake_case`
- 领域服务入口使用领域名：`NewAccountService`、`NewSchemaService`、`NewInstanceService`、`NewOperationService`
- 云/数据库新增只实现对应接口并在注册表注册，不改领域服务

## 依赖方向

```text
controller -> service/<domain> -> engine/repository/provision
                                  ^
                         engine/mysql
cloud/<vendor> -> provision
service/<domain> -/-> cloud/<vendor>
```

约束：

- `service/account` 不 import `service/schema`
- `service/instance` 不 import `service/operation`
- `service` 根包只做装配/兼容，不放业务 SQL/云 API
- `cloud/tencent` 不 import `service`
- `engine/mysql` 不 import `service`

## 数据库实现

- `engine/mysql`：MySQL
- `engine/mongodb`：MongoDB（实例生命周期、账号、系统账号、密码轮换、数据库列表）
- `models.Topology`：通用拓扑（mode + 节点组 + 扩展参数）
- `ProviderCapabilities`：数据库类型、部署形态、操作、版本的元数据 map
- `cloud/tencent`：腾讯云 CDB MySQL
- `cloud/tencent/mongodb`：腾讯云 MongoDB

## 管理端网络

云配置支持 `publicAccess` 和 `clientCIDRs`；创建时会把 `clientCIDRs` 授权到安全组的数据库端口，避免依赖手工白名单。


## 测试

默认只跑纯单元测试：

```bash
go test ./internal/instance-service/...
go test ./api/service-api
```

依赖本地 MySQL、配置管理或腾讯云环境的测试使用 `integration` build tag：

```bash
go test -tags=integration ./internal/instance-service/...
go test -tags=integration ./api/service-api
```

性能测试额外使用 `performance` tag：

```bash
go test -tags='integration performance' ./api/service-api
```

线上腾讯云只读探针使用 `TENCENT_SECRET_ID` / `TENCENT_SECRET_KEY`，未配置时会自动跳过。

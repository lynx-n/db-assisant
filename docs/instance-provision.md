# 多云实例创建（Step 流水线）

## 1. 分层

```
API / Service（云无关）
  └─ provision.Runner                  固定 8 步公共流程
      ├─ BaseCreateStep                校验、解析配置、等待就绪、落库、默认回滚
      └─ Provider.CreateStep()         每朵云实现一个完整的 CreateStep 接口
          └─ cloud/tencent             腾讯云 CDB HTTP API（无 SDK）
              └─ config                从 t_db_sys_config 解析 AK/SK、VPC、子网、安全组、规格
```

- 用户只传 `cloudProvider + dbType + spec + instanceName`。
- 地域、可用区、VPC、子网、安全组、AK/SK、端口全部由配置管理解析。
- 新增一朵云：实现 `provision.Provider`，在 `NewProvisionService()` 里 `registry.MustRegister(...)`，编排层不改。

## 2. CreateStep 契约

每朵云实现**一个完整的 CreateStep 接口**，接口内部有 9 个子步骤。Runner 按固定顺序调用这些方法，Provider 不能增删或重排：

```go
type CreateStep interface {
    Validate(ctx, c) error       // 1. 参数校验
    ResolveConfig(ctx, c) error  // 2. 解析配置
    Precheck(ctx, c) error       // 3. 预检（可跳过）
    Create(ctx, c) error         // 4. 创建实例（必填）
    WaitReady(ctx, c) error      // 5. 等待就绪
    InitAccount(ctx, c) error       // 6. 校验/初始化管理员（可跳过）
    InitWhitelist(ctx, c) error     // 7. 配置安全组/白名单（可跳过）
    InitSystemAccounts(ctx, c) error // 8. 初始化系统账号（可跳过）
    Persist(ctx, c) error            // 9. 保存实例

    Rollback(ctx, c, failedStep StepCode) error
}

type Provider interface {
    Name() string
    DisplayName() string
    CreateStep() CreateStep
    DescribeInstance(...)
    DeleteInstance(...)
}
```

`BaseCreateStep` 提供云无关的通用实现：

- `Validate` / `ResolveConfig` / `WaitReady` / `Persist` 直接可用
- `Precheck` / `InitAccount` / `InitWhitelist` 默认返回 `SkipStep(reason)`
- `Rollback` 默认删除上下文中的云实例（有真实云上 ID 时）

云厂商只需嵌入 `BaseCreateStep`，覆盖自己需要的方法：

```go
type createStep struct {
    provision.BaseCreateStep
    provider *Provider
}

func (s *createStep) Create(ctx context.Context, c *provision.Context) error { ... }
func (s *createStep) InitWhitelist(ctx context.Context, c *provision.Context) error { ... }
```

公共流程固定为 9 步，所有云一致：

| # | Code | 实现 | 说明 |
|---|---|---|---|
| 1 | Validate | Base | 参数校验、生成管理员密码、实例草稿 |
| 2 | ResolveConfig | Base | 从 `t_db_sys_config` 解析云配置并落实例草稿 |
| 3 | Precheck | 腾讯云 | `CreateDBInstanceHour` + `DryRun=true` 预检 |
| 4 | CreateInstance | 云，必填 | 调云 API 创建实例 |
| 5 | WaitReady | Base | 调 `Provider.DescribeInstance` 轮询至 running |
| 6 | InitAccount | 腾讯云 | `DescribeAccounts` 校验创建时设置的 root 账号 |
| 7 | InitWhitelist | 腾讯云 | `AssociateSecurityGroups` 绑定配置管理里的安全组，必须先于系统账号步骤 |
| 8 | InitSystemAccounts | 腾讯云 | 用 root 初始化 `db_query`/`db_change` 系统账号并落库 |
| 9 | PersistInstance | Base | 回写 IP/端口/规格，写主节点 |

可选步骤返回 `SkipStep(reason)`，Runner 会记录为 `SKIPPED` 并继续，不会中断流程。前端看到的步骤列表在所有云上完全一致，差异只体现在“完成/跳过/失败”。

腾讯云当前：

- `Precheck`：`CreateDBInstanceHour` 的 `DryRun=true`，不产生订单。
- `Create`：`CreateDBInstanceHour`，按量计费。
- `InitAccount`：`DescribeAccounts` 确认 root 已存在；实例刚 running 时做有限重试。
- `InitWhitelist`：`AssociateSecurityGroups` 把 `sys_config` 里的安全组绑定到实例；没配安全组且未开公网时自动跳过。
- `publicAccess=true` 时，`InitWhitelist` 会调用 `OpenWanService`，等待 `WanDomain/WanPort` 就绪，并把实例地址写成公网地址；`Persist` 也会保留公网地址。默认关闭，生产走 VPC 私网。
- `InitSystemAccounts`：用实例 root 初始化 `db_query`、`db_change` 两个系统账号，授权并写入 `t_db_account`。后续新增系统账号只扩展该步骤和权限配置，不增加流程步骤。`db_change` 具备 DML、DDL、CREATE USER、GRANT OPTION 等平台管理权限。
- `CreateDBInstanceHour` 不再传 `SecurityGroup`，安全组职责单独落在 `InitWhitelist`；系统账号步骤必须在安全组之后，否则平台连不上实例。

失败处理：

- Runner 在任意子步骤失败后调用一次 `Rollback(ctx, c, failedStep)`。
- `BaseCreateStep.Rollback` 会删除已创建的云实例；云厂商可以覆盖它清理白名单、账号等额外资源。
- 创建成功但等待失败也会删云实例，避免持续计费。
- 补偿失败任务置 `ROLLBACK_FAILED`，前端提示人工检查。

## 3. 腾讯云 HTTP 调用

- 不引入腾讯云 SDK，使用 `net/http` + `TC3-HMAC-SHA256`。
- 文件：`internal/instance-service/cloud/tencent/client.go`。
- 接口：`CreateDBInstanceHour`（含 DryRun）、`DescribeDBInstances`、`DescribeAccounts`、`AssociateSecurityGroups`、`IsolateDBInstance`、`OfflineIsolatedInstances`。
- 创建参数已用腾讯云 `DryRun=true` 验证：VPC、子网、规格、密码规则、权限均通过，未真正下单。
- 真实创建需要腾讯云账户有可用余额；余额不足时 `CreateDBInstanceHour` 会返回 `InternalError.UndefinedError`。

## 4. 配置管理

复用 `t_db_sys_config`，约定：

- `config_model = cloud_provider`
- `config_code = cloud_provider_<provider>`
- `config_value` 为 JSON，示例见 [`docs/sql/cloud-provider-config.example.sql`](./sql/cloud-provider-config.example.sql)。

关键字段：

```json
{
  "secretId": "...",
  "secretKey": "...",
  "region": "ap-guangzhou",
  "zone": "ap-guangzhou-6",
  "vpcId": "vpc-xxx",
  "subnetId": "subnet-xxx",
  "securityGroupId": "sg-xxx",
  "defaultSpec": "2C4G",
  "specs": [{"logicalSpec": "2C4G", "memoryMB": 4000, "cpu": 2, "volumeGB": 100}]
}
```

> 当前 AK/SK 与管理员密码按现状明文入库。生产环境建议加 AES-GCM/KMS 加密，并对 `admin_password` 做同样的处理。

## 5. 接口

| 方法 | 路径 | 说明 |
|---|---|---|
| GET | `/tenant/api/v1/instance/provision/options` | 云厂商、规格、默认网络（不含密钥） |
| POST | `/tenant/api/v1/instance/provision` | 创建任务，立即返回 `taskId` |
| GET | `/tenant/api/v1/instance/provision/:taskId` | 任务与步骤进度 |

创建响应示例：

```json
{
  "taskId": "pt-xxx",
  "instanceId": "inst-xxx",
  "status": "PENDING",
  "steps": [{"seq": 1, "title": "校验参数", "status": "PENDING"}]
}
```

## 6. 数据表

- `t_db_provision_task` / `t_db_provision_task_step`：任务与步骤流水
- `t_db_instance` 新增：`cloud_instance_id`、`region`、`vpc_id`、`subnet_id`、`security_group_id`、`source`、`provision_task_id`、`storage_gb`、`cpu`
- 迁移脚本：[`docs/sql/2026-12-12-instance-provision.sql`](./sql/2026-12-12-instance-provision.sql)

## 7. 验证

```bash
# 账户余额 / 只读探针 / DryRun（需要环境变量，不产生费用）
TENCENT_SECRET_ID=xxx TENCENT_SECRET_KEY=xxx \
go test ./internal/instance-service/cloud/tencent -run TestLiveAccountBalance -v


TENCENT_SECRET_ID=xxx TENCENT_SECRET_KEY=xxx \
TENCENT_VPC_ID=xxx TENCENT_SUBNET_ID=xxx TENCENT_SECURITY_GROUP_ID=xxx \
go test ./internal/instance-service/cloud/tencent -run 'TestLive' -v

# Step 全流程 + 回滚（使用 fake provider，不调云）
go test ./internal/instance-service/service -run 'TestProvision' -v -vet=off

# HTTP 路由
go test ./api/service-api -run TestProvisionRoutes -v -vet=off
```

## 8. 后续

- 同步：在 `Provider` 上补 `ListInstances`，按 `(cloud_provider, cloud_instance_id)` upsert；云端消失标记 `UNKNOWN`，不物理删除。
- 删除/变配：复用 Provider 和 Task 表。
- 多账号/多地域：把 `t_db_sys_config` 单条 JSON 拆成 `cloud_account` / `cloud_network` / `cloud_spec` 结构化表，`ConfigResolver` 接口不变。
- 多副本：当前 `MarkInterrupted` 和 goroutine 执行假设单实例；扩副本前需要任务队列/分布式锁，并给每个副本配置不同的 Snowflake workerID。
- 安全：AK/SK、管理员密码目前按现有表结构明文入库；列表/详情接口已清空 `adminPassword` 回传，但落库加密仍需补。

## 9. 错误文案与常量约定

- 公共创建流程的错误/跳过原因：`internal/instance-service/provision/errors.go`
- 配置解析错误：`internal/instance-service/config/errors.go`
- 腾讯云 API 错误：`internal/instance-service/cloud/tencent/errors.go`
- 实例状态/角色/付费类型：`internal/instance-service/models/provision.go`
- 默认 DB 类型/端口/引擎版本/管理员账号：`pkg/constant/instanceConstant.go`
- 云厂商编码、配置 code、腾讯云 API action：`pkg/constant/SysConfigConstant.go`、`internal/instance-service/cloud/tencent/constants.go`
- 对外业务错误码：`pkg/constant/errorConstant.go`

约定：

- 固定错误用 `error` 变量，便于 `errors.Is` 判断。
- 带动态参数的文案用 `const` 格式串 + `fmt.Errorf`，保留 `%w` 错误链。
- 云厂商特有的 API 错误文案放在厂商包内，不污染公共常量。
- 状态值不允许在业务代码里写裸字符串。

## 10. 新增一个云厂商（前端侧清单）

页面不需要为新云厂商改布局，`GET /instance/provision/options` 返回什么就渲染什么：

1. **配置管理**：新增 `cloud_provider_<provider>`，填 AK/SK、地域/可用区、VPC/子网/安全组、规格映射（`specs[].logicalSpec/cpu/memoryMB/volumeGB`）。
2. **后端**：实现该云的 `Provider.CreateStep()` 并注册到 registry（`cloud/<provider>`），没注册的厂商不会出现在 options 里。
3. **前端**：零改动即出现新卡片；只有想要品牌图标时，在 `web/src/features/instances/components/provider-mark.tsx` 的 `PROVIDER_META` 加一条（渐变 + 图标），否则用中性云图标兜底。
4. **规格**：下拉自动列出该厂商的 `specs`，行内展示 CPU / 内存 / 默认磁盘；选中后把 `volumeGB` 作为存储初始值，用户可在 50–32000GB 之间改。
5. **地域**：chip 组来自 `regions`，可用区取 `defaultZone`；提交时带上 `region` 与 `zone`。

前端契约见 `web/src/features/instances/api.ts`（`ProvisionProvider` / `ProvisionSpec`）与 `components/provision-create-dialog.tsx`。

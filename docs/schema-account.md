# Schema 与账号管理

## 1. 连接层

Schema/账号平台操作使用系统账号连接 MySQL；只有初始化系统账号时使用实例管理员。

- 入口：`pkg/executor/executor.go` 的 `NewExecutor(instanceId, schema, accountType)`。
- 平台 Schema/账号/元数据操作只使用 `t_db_account` 中的 `db_query` / `db_change` 系统账号。
- 缺失系统账号时直接报 `ErrAccountNotFound`，**不再回退到 root**。
- 只有系统账号初始化（`EnsureSystemAccount`）允许使用 `t_db_instance.admin_account/admin_password`。
- DSN 使用 `mysql.Config.FormatDSN()`，避免管理员密码中的 `@`、`#` 等特殊字符破坏连接串。
- 连接超时 5s，读/写超时 10s；Ping 失败会关闭连接并尝试下一个账号。

## 1.1 系统账号初始化

新实例创建流程固定为 9 步，其中：

| # | 步骤 | 说明 |
|---|---|---|
| 7 | InitWhitelist | 先绑定安全组，保证平台能连上实例 |
| 8 | InitSystemAccounts | 用 root 初始化 `db_query`（只读）和 `db_change`（平台变更/账号管理） |

系统账号创建后写入 `t_db_account`，后续平台操作只使用它们。root 仅用于这两步 bootstrap。

历史实例没有系统账号时，调用：

```http
POST /tenant/api/v1/account/system/ensure
{"instanceId": "inst-xxx"}
```

该接口会用实例管理员补齐 `db_query` / `db_change`，可重复调用；也会按最新权限策略重新授权。

> 云数据库的地址通常是 VPC 私网 IP。生产部署时应把 instance-service 部署在同一个 VPC；
> 本地开发访问腾讯云 CDB 私网地址会超时，这不是代码问题。不要为了本地调试随意开公网访问。

如果确实需要从 VPC 外做临时调试，可在腾讯云配置里显式设置：

```json
{"publicAccess": true, "securityGroupId": ""}
```

创建流程会在 `InitWhitelist` 调用 `OpenWanService`，等待公网域名/端口并把实例地址写成公网地址；调试完必须删除实例并恢复配置。生产默认 `publicAccess=false`，走 VPC 私网。

## 2. Schema

接口：

| 方法 | 路径 | 说明 |
|---|---|---|
| POST | `/tenant/api/v1/schema` | 创建 Schema |
| POST | `/tenant/api/v1/schema/list` | 列表 |
| GET | `/tenant/api/v1/schema/:id` | 详情 |
| PUT | `/tenant/api/v1/schema` | 修改字符集/排序规则 |
| DELETE | `/tenant/api/v1/schema/:id` | 删除 |

实现要点：

- **以 MySQL `information_schema` 为事实来源**，列表时同步 `t_db_schema` 的 ID/字符集/表数/空间大小/时间。
- 创建前校验 Schema 名称、字符集、排序规则；系统库（mysql/information_schema/performance_schema/sys）禁止操作。
- 创建成功后写平台元数据；元数据写失败会补偿 `DROP DATABASE`。
- 删除使用 `DROP DATABASE`，前端有二次确认。
- 所有标识符用反引号包裹并做白名单校验，避免 SQL 注入。

## 3. 账号

接口：

| 方法 | 路径 | 说明 |
|---|---|---|
| POST | `/tenant/api/v1/account/list` | 列表 |
| POST | `/tenant/api/v1/account` | 创建，返回一次性密码 |
| PUT | `/tenant/api/v1/account` | 重置密码 / 启用禁用 |
| DELETE | `/tenant/api/v1/account/:id` | 删除 |
| GET | `/tenant/api/v1/account/:id` | 详情 |
| POST | `/tenant/api/v1/account/grant` | 覆盖式授权 |

账号类型：

- 业务账号：`business_r`（只读）、`business_rw`（读写）。
- 系统账号：`db_query`（全局 SELECT/PROCESS）、`db_change`（全局 SELECT/INSERT/UPDATE/DELETE、CREATE/DROP/ALTER、CREATE USER、GRANT OPTION 等平台管理权限）。
- 业务账号必须归属一个 Schema；系统账号可以只授全局权限。

行为：

- 密码留空由平台生成 16 位随机密码，**只在创建成功后返回一次**。
- 账号列表/详情不再回传密码（`Account.Password` 的 JSON tag 为 `-`）。
- 授权是**覆盖式**：先 `REVOKE ALL PRIVILEGES, GRANT OPTION`，再按页面提交的集合重新 `GRANT`。
- 支持 `WITH GRANT OPTION`；权限名做白名单校验。
- `SHOW GRANTS` 结果会拆成独立权限返回，前端逐项勾选后可以原样提交。
- 支持 `ALTER USER ... ACCOUNT LOCK/UNLOCK` 做启用/禁用。
- `root`/`admin` 账号禁止通过平台删除或修改。
- 创建账号失败会补偿 `DROP USER`；元数据写入失败同样补偿。

## 4. 前端

- Schema 页：选择实例、列表、创建、删除。
- 账号页：业务/系统 Tab、创建（一次性密码弹窗）、查看权限、覆盖授权、重置密码/启停、删除。
- 账号页已按 `columns/` + `components/` 拆分，列表使用 `useListQuery`。

## 5. 当前边界

- 账号列表展示的是**平台管理的账号**（`t_db_account`），不是 MySQL 全量账号。外部手工创建的账号不会自动出现在平台里。
- 密码仍按现有表结构明文入库；生产建议接 AES-GCM/KMS。
- 后端目前只校验登录态，`schema:write`/`account:grant` 仍主要靠前端显隐；生产应在网关或服务端补 RBAC。
- 历史实例若没有 `db_query/db_change`，Schema/账号操作会返回账号不存在，需要先调用 `POST /account/system/ensure`。
- 当前只实现 MySQL；其他数据库需要扩展 SQL 方言层。
- Schema/账号管理依赖 VPC 网络连通性，公网访问不是默认方案。

## 6. 验证

```bash
# 本地 MySQL 真实生命周期测试（创建/改/删 Schema + 账号授权/改密/禁用/删除）
go test ./internal/instance-service/service -run TestSchemaAndAccountLifecycle -v -vet=off
```

该测试会创建一个临时本地实例记录，先用实例管理员初始化 `db_query` / `db_change`，再用系统账号完成 Schema/账号生命周期，完成后清理测试 Schema、账号、实例元数据。

## 7. 实测截图

创建流程的 9 步进度（系统账号合并为 `InitSystemAccounts` 一步）：

![创建实例 9 步](images/provision-9-steps.png)

真实实例上的账号授权弹窗：

![账号授权](images/account-grant.png)

真实实例上的账号列表：

![账号列表](images/account-created.png)

## 8. 系统账号密码轮换

系统账号 (`account_category=sys`) 支持按月轮换密码，业务账号默认不自动轮换。

字段：

| 字段 | 说明 |
|---|---|
| `password_rotation_months` | 轮换周期（月），默认 6 |
| `password_updated_at` | 最近一次密码修改时间 |
| `password_next_rotation_at` | 下次自动改密时间 = 上次改密 + 周期 |
| `rotation_error` | 最近一次轮换失败原因 |

行为：

- 创建实例时 `InitSystemAccounts` 写入默认 6 个月周期
- 后台任务每 10 分钟扫描到期系统账号，通过 `PasswordRotator` 修改密码，并同步更新平台存储密码
- 多副本部署通过 `rotation_lock_until` 抢占，避免重复轮换
- 轮换失败会记录错误，并在 1 小时后重试
- 系统账号列表显示「下次改密」，支持修改周期和立即改密

接口：

```http
PUT /tenant/api/v1/account/rotation
{"id":"...","rotationMonths":12}

POST /tenant/api/v1/account/:id/rotate
```

多数据库抽象：`PasswordRotator` 按 `instance.db_type` 注册，MySQL 实现放在 `passwordRotator.go`；新增数据库类型时注册新的 rotator，不改账号服务。

迁移 SQL：

```text
docs/sql/2026-12-13-account-password-rotation.sql
```

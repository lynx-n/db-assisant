# 代码质量审计（instance-service）

审计范围：`internal/instance-service`、`api/service-api`，以及受重命名影响的 `pkg`、`internal/change-service`。

## 已修复

- `InitSystemAccounts` 不再吞掉所有错误；只有 Engine 明确声明“不支持”时才跳过。
- 安全组白名单逻辑从 MySQL/Mongo Provider 抽到 `cloud/tencent/network.go`。
- `NewMySQLMetaStore` 兼容包装已移除，集成测试直接使用 MySQL Engine。
- Engine 注册改为 `MustRegister`，重复/非法注册直接暴露为组合根错误。
- `GetInstanceByInstanceId` 统一为 `GetInstanceByInstanceID`。
- Go initialism 统一：`InstanceID`、`CloudInstanceID`、`VpcID`、`SubnetID`、`SecurityGroupID`、`ProjectID`、`IP`、`ID` 等；JSON/DB tag 保持不变。
- `initSystemAccounts` 等注释中的 MySQL 绑定措辞已改为通用数据库语义。
- Mongo `findUser` 使用 MongoDB `CommandError` code 11 判断用户不存在，不再匹配错误字符串。
- Mongo Provider 测试移除冗余 `contextWith` 包装。
- 测试按单元/集成隔离，集成测试使用 `//go:build integration`。

## 仍需处理

### 高优先级

- `AccountService` / `SchemaService` / `OperationService` 多个接口不传 `context.Context`，内部使用 `context.Background()`，无法传递取消和超时。
- `InstanceController.UpdateInstance` 直接绑定 `model.Instance` 并 `Save`，存在批量赋值和字段被空值覆盖的风险，应改用显式 Update DTO 和更新字段白名单。
- `Instance` 仍保留 `DeploymentMode` 与 `Topology` 的重复状态，以及 `Charset`、旧拓扑物理列等历史字段。
- MongoDB Provider 仍依赖 `cloud/tencent` CDB 包获取 Client，需要抽公共 Tencent HTTP Client 包。
- 云配置中的数据库版本/规格仍是按云配置整体维护，MongoDB 与 MySQL 共用同一份 Spec 列表。

### 中优先级

- 多处用 `strings.Contains(err.Error())` 判断业务错误（安全组规则已存在、实例不存在、未知 database 等），应改为 typed error / APIError code。
- `OperationService` 和定时任务多处忽略 Repository 更新错误。
- `cloud/tencent/mongodb/provider.go` 约 665 行，建议按 provider/create/operations/mapping 拆分。
- 部分 Controller 使用 `log.Printf` 而非结构化日志，分页参数解析忽略错误。
- API 响应中的 Go 字段已统一为 `ID`，但部分历史 JSON tag 仍是 `Id`（如 auth-service）。

### 低优先级

- `AccountService` 的业务方法还没有独立单元测试，主要靠 MySQL 集成测试。
- 没有 goroutine leak（goleak）检查；定时任务/异步执行相关测试可补。
- 缺少静态检查工具配置（golangci-lint/staticcheck）。

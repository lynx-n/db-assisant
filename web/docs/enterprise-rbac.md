# 企业版权限模型（单一组织树 + 作用域角色）

状态：已落地（后端 + 前端）。库：`t_db_iam`。

## 1. 节点语义

**两张表，两个作用域**：

- **组织树** `t_db_organization`：组织（可多层），没有租户层级；
- **项目表** `t_db_project`：独立实体，通过 `organization_id` 归属组织。

作用域只剩 `organization` 与 `project`；`global` 不再使用，超管就是根组织上的管理员。

> 历史：项目曾挂在组织树上当节点，后拆到独立表；租户层（`node_type='tenant'`）也在单公司部署的前提下移除。组织表的 `node_type` 列已删除。

| 字段 | 取值 | 用途 |
|---|---|---|
| `org_kind` | `group` / `company` / `department` / `team` / `business_unit` | 仅用于展示（集团/公司/部门…） |
| `depth` | 0 = 顶级组织 | 冗余，用于排序与展示 |
| `ancestor_path` | `/1/35…` | 物化路径，用于子树判断 |

| 概念 | 判定（统一口径） | 说明 |
|---|---|---|
| 租户 | `t_db_organization.node_type = 'tenant'` | 隔离与计费边界，必然 `depth = 0`；`parent_id` 的 9999 是历史占位根 |
| 组织/部门 | `t_db_organization.node_type = 'org'` | 长期稳定的组织单元，承载权限继承 |
| 项目 | `t_db_project` 的一行 | 有 `status / start_date / end_date`，归属 `organization_id`；资源与项目级权限都挂它 |

`t_db_projectss` 是历史遗留表，**代码中已无引用**，存量为空。
迁移脚本 `2026-12-12-org-rbac.sql` 会把其中数据按 `type=project` 合并进组织树（`INSERT IGNORE` 按 code 去重）。该表保留只读，不再写入。

## 2. 角色作用域

角色自带 `scope`，授予时必须与节点匹配（后端 `scopedRoleService.scopeAllowed` 强制，前端只做提前提示）：

| role.scope | 允许的节点 |
|---|---|
| `organization`（含空值） | 作用域是 `t_db_organization` 的组织节点 |
| `project` | 作用域是 `t_db_project` 的项目 |

越界会被拒绝，例如：

```
角色「项目管理员」的作用域是 project，不能授予在「集团公司」(group, 深度 0) 上
```

**唯一授权真源**：`/auth/me`、用户列表的角色、成员列表都从绑定表推导，旧的 `t_db_user_role` 写入路径已移除（路由/服务/仓储删除）。

绑定表：`t_db_user_role_binding (user_id, scope_type, scope_id, role_id, granted_by)`，唯一键 `(user_id, scope_type, scope_id, role_id)`，软删 `deleted_at`；`scope_type ∈ {tenant, organization, project}`，`scope_id` 指向组织节点或项目。

## 3. 接口

| 方法 | 路径 | 说明 |
|---|---|---|
| GET | `/auth/me/scopes` | 当前用户的全部作用域绑定（组织 + 角色 + 权限码） |
| GET | `/auth/user/role/scopes?UserId=` | 管理员查看某用户的绑定 |
| POST | `/auth/user/role/scoped` | `{UserId, ScopeType, ScopeId, RoleIds}` 授予（校验 scope） |
| DELETE | `/auth/user/role/scoped` | `{UserId, ScopeType, ScopeId, RoleId}` 移除 |
| GET/POST/PUT/DELETE | `/auth/project[/:id]` | 项目 CRUD（`OrganizationId` 归属组织） |
| GET | `/auth/project/:id/members` | 项目成员与角色 |
| GET | `/auth/organization?RootOnly=true` | 顶级组织列表 |
| GET | `/auth/organization?NodeType=project` | 项目列表 |
| GET | `/auth/organization/:id/members` | 某个作用域下的成员与角色 |

## 4. 前端

- 组织管理页：只显示 `t_db_organization`，可新建/编辑/删除组织并管理成员。
- 项目页：独立表，新建时选归属组织、状态与起止日期；行内可管理项目成员。
- 用户授权弹窗：作用域下拉列出组织与项目，角色按作用域类型过滤。
- 顶栏项目切换器：只列 `type=project`，无项目时提示去「权限管理 → 项目管理」创建。
- 用户授权弹窗：列出用户在每个作用域下的角色（可逐个移除）；新增时先选节点，角色列表按该节点的 `depth/type` 过滤，提交后由后端二次校验。
- **组织/项目成员**：租户页与项目页每行都有「成员」入口，弹窗内展示该作用域的成员及其角色（可逐个移除），并可直接添加成员——选用户 + 该节点兼容的角色即可。
- 租户/项目表格的「上级」显示上级名称（项目模式下会额外拉取租户列表做映射，「下级」用后端返回的 `ChildOrganizations` 计数）。

## 5. 尚未做（下一步）

1. **资源归属**：`t_db_instance` 等业务表还没有 `organization_id`/`ancestor_path`，项目切换目前不改变业务数据范围。需要：加列 + 写入时冗余祖先路径 + 查询按 `ancestor_path` 前缀过滤。
2. **权限继承**：目前按节点精确绑定，尚未实现"租户级角色自动继承到下级项目"。实现方式：鉴权时沿 `ancestor_path` 回溯，取并集。
3. **`/auth/me` 与 `/auth/me/scopes` 合并**：现在菜单用 `permissionCodes`（全局并集），细粒度判断应改为按当前项目作用域取。

## 6. 术语总表（界面 / 代码 / 数据库 一一对应）

| 中文 | 英文 | 数据库 | 接口字段 | 界面 |
|---|---|---|---|---|
| 组织单元（统称） | org unit / node | `t_db_organization` | `Organization` | 不直接露出 |
| 归属组织 | owner org | `t_db_project.organization_id` | `OrganizationId` | 「归属组织」 |
| 组织/部门 | organization / department | `t_db_organization` | `Organization` | 「组织」 |
| 项目 | project | `t_db_project` | `Project`, `ScopeType: "project"` | 「项目」 |
| 组织形态 | org kind | `org_kind` | `OrgKind` | 「组织形态」（集团/公司/部门…） |

规则：**行为判断只看 `node_type`，`org_kind` 永远不参与权限逻辑**。新增节点类型时必须同时更新本表和 §2 的匹配规则。

## 6.1 命名规范（业界对照）

### 6.1.1 概念与英文名

| 中文 | 英文（代码/接口） | 说明 |
|---|---|---|
| 租户 | `tenant` | 多租户 SaaS 的标准叫法，指隔离与计费边界（Stripe / Auth0 / WorkOS / Azure 都用 tenant）。也有产品在组织树根节点叫 `account`（AWS Organizations）或 `customer`（Google Workspace）。 |
| 组织 / 部门 | `organization` / `org_unit` | 企业 IAM 标准叫法（Okta、Azure AD 都叫 organizational unit）。 |
| 项目 / 工作区 | `project` / `workspace` | 资源归属单位。Jira 叫 project，GitHub 叫 repo，Slack 叫 workspace，GCP 叫 project。 |
| 权限作用域 | `scope` | 角色绑定的作用域，AWS IAM 用 scope，K8s 用 RoleBinding 的 namespace 维度。 |
| 角色绑定 | `role_binding` | 用户在某作用域上被授予角色，业界统一叫 (role) binding。 |
| 资源归属路径 | `path` / `ancestor_path` | 物化路径（materialized path），用于子树鉴权。 |

**结论**：`tenant` 是行业通用词，继续用没有问题；但如果根节点同时承担"组织"含义，接口和表里更准确的说法是 `organization` + `type`，`tenant` 只作为它的语义别名（本系统即如此：租户 = `organization(depth=0)`）。

### 6.1.2 现存命名欠账（不改代码，先登记）

| 位置 | 现状 | 规范建议 |
|---|---|---|
| `t_db_projectss` | 拼写错误且已废弃 | 不再写入；新代码禁止引用 |
| `t_db_user_organization_roles` | 名字长 | 若重命名：`t_db_user_role_binding(scope_type, scope_id, role_id)` |
| `t_db_organization` | 表名不体现"这是统一组织树" | 可改为 `t_db_org_unit`，`node_type` 已有 |
| `is_deleted` | 语义反直觉（`1` 表示有效） | 新表统一用 `deleted_at TIMESTAMP NULL`；旧表不迁移，代码注释标明 |
| JSON 大小写 | organization/permission 用 PascalCase，role/user 用小写 | 新接口统一 camelCase，旧接口保留 |
| `R_SUPER` 同时是 code 和 type | 字段冗余 | 新角色只用 `code`，`type` 留给分类 |
| `MenuIds` 承载 RoleIds | 历史 bug | 前端已兼容，后端应改名 `RoleIds` |

### 6.1.3 新代码的命名约定（本次起执行）

- 资源归属：`tenant_id`（根组织）+ `project_id`（项目节点）+ `project_path`（物化路径），**不用 `organization_id`**，避免和"任意组织节点"混淆。
- 角色绑定：`scope_type ∈ {tenant, organization, project}` + `scope_id` + `role_id`。
- 接口参数：`tenantId` / `projectId` / `scopeType` / `scopeId`，camelCase。
- 前端：类型名 `Tenant`、`OrgNode`、`Project`、`ScopeBinding`；中文标签保持"租户 / 组织 / 项目"。

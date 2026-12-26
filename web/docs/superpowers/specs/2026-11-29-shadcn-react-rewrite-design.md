# 前端重构设计：Vue 3 + Ant Design Vue → React 19 + shadcn/ui

日期：2026-11-29
范围：`/Users/darren/go/src/DBAssistant/web`（前端单体，Go 后端不在本次范围）
状态：**待批准**

---

## 1. 意图与原因

现在的 `web/` 是 Vue 3.3 + Ant Design Vue 4 + vue-router 4：36 个单文件组件、约 2.1 万行、21 个实际页面 / 24 条路由（含重定向）。样式价值主要靠 Ant Design 的默认观感，业务页面用 `a-table` 36 处、`a-modal` 36 处、`a-form-item` 109 处，深度绑在组件库 API 上。

决定整套换到 shadcn/ui，原因按用户原话归为三条：

1. **可改**：shadcn 的组件源码直接落在仓库里（`src/components/ui/*`），改样式/行为就是改自己的文件，不存在"覆盖组件库内部样式"这种和版本绑死的做法。
2. **好看**：模板的视觉基线（间距、留白、暗色模式、DataTable 密度）明显优于 antd 默认，接近现代 SaaS 后台。
3. **好扩展**：以后加页面 = 加 feature 目录 + `npx shadcn add` 一个组件，不牵动全局。

用户明确选择**彻底重写**而不是增量替换。

## 2. 目标

- 21 个页面全部在 React 侧落地。其中能真接后端的 12 页**功能对齐现有**；后端缺失的 9 页交付**可用的 UI 壳**（字段、布局、交互齐全，空态/错误态明确，不造假数据）。
- 地基用 shadcn-admin v2.2.1 的骨架：可折叠 Sidebar、全局搜索（`cmdk`）、DataTable（TanStack Table）、主题切换、认证路由外壳、错误页。
- **契约以真实后端为准**（见 §6.2）：路径、载荷、分页字段按 Go 代码修正，不再照抄前端现有的错误调用。
- Vite 代理按实际服务补齐（见 §8.4）。
- 全站 TypeScript，`tsc -b` 零错误，`eslint` 零 error。
- 暗色模式可用。

## 3. 非目标

- 不改 Go 后端，不新增接口。
- 不补后端目前不存在的端点（见 §6）。
- 对没有后端的 9 个页面只交付 UI 壳与空态/错误态，**不重造模拟数据**。
- 不做 i18n。现在是硬编码中文，重写后仍是硬编码中文，只把文案集中到常量里方便以后抽。
- 不做 RTL。
- 不做全新视觉设计。靠 shadcn 默认基线和品牌色 token，不重新画一遍 UI。
- 不引入 echarts。
- 不做 SSR / 不做微前端。

## 4. 反目标（做到这些算失败）

- React 工程里混进 antd，或旧 Vue 工程里混进新代码 —— 两套并存即失败。
- 重写完成后仍残留 faker mock 数据、模板演示域（`apps`/`chats`/`tasks`/`users`）或新的假数据。
- 为了"好看"顺手改掉权限判定、风险分级、变更审批这类业务逻辑。
- 旧工程被删，导致新站行为有争议时无处对照。
- 交付时 dev server 能跑但 `tsc -b` 一片红。

## 5. 约束

| 项 | 现状 |
|---|---|
| Node / 包管理 | Node v23.6.1 已装；模板要求 pnpm ≥ 10，本机未验证 |
| 版本库 | **整个 DBAssistant 没有 `.git`**。没有分支、没有回滚、没有 diff 保护 → 见 §12 D7 |
| 后端 | Go 服务在 8080/8081/8083/8084，本次开发期间未全部启动 |
| 模板版本 | shadcn-admin v2.2.1：React 19.2 / TS 6 / Vite 8 / Tailwind 4 / TanStack Router 1.168 / Query 5 / Table 8 / RHF 7 + zod 4 / zustand / sonner / recharts / vitest + playwright |
| 浏览器基线 | 模板按现代浏览器写，不做 IE/旧 Edge 兼容 |

## 6. 接口与页面现状（重写的事实基础）

### 6.1 页面可用性矩阵

**21 个页面里 10 个背后没有后端**，问题远不止权限那 3 页：

| 页面 | 状态 | 证据 |
|---|---|---|
| 实例列表/详情、数据库、账号 | 真接口（账号缺代理） | `api/instance.js`、`api/account.js` |
| 查询控制台 | 真接口 | `api/query.js` |
| 在线变更 + 详情 | 真接口 | `api/change.js` |
| GH-OST 列表 + 详情 | **纯模拟**，无任何 API import，进度靠 `setTimeout` 推进 | `GhostChangeDetail.vue:772,811` |
| 健康巡检 + 报告 | **纯模拟**，结果与报告在页面里生成，"导出"只弹 toast | `HealthInspection.vue:632,666,1160`、`ReportDetail.vue:250,256,394` |
| 系统配置 | **纯模拟**，配置数组写死、保存只写本地 | `SystemConfig.vue:176` |
| 会话 / 空间 / 慢日志 | **无法运行**：引用不存在的 `../mock/diagnosisMock` | `api/diagnosis.js:11,14` |
| 租户 / 项目 / 资源权限 | **无法运行**：`api/permission.js` 丢失 | 3 个页面 import 它 |

后端路由文件里没有任何 diagnosis / health-inspection / GH-OST / system-config 的注册。因此"每阶段与旧站逐项对照"对这些页面**没有可运行的基线** —— 旧站自己就是模拟的。这直接决定了 §8.8 的交付方式。

### 6.2 前后端契约冲突（以真实后端为准修正）

| 冲突 | 前端现状 | 后端现状 | 处理 |
|---|---|---|---|
| 用户接口路径 | `api/user.js` 打 `/auth/user/*` | `/tenant/api/v1/user/list\|PUT\|DELETE`，需 `Access_token` / `Refresh_token` 头（`auth-service-api.go:84-91`、`pkg/middlerware/auth/jwt.go:12-13`） | 改前端，按后端路径与头部 |
| 角色启停 | 只发 `{id,status}`（`RoleManage.vue:427`、`api/role.js:28-37`） | PUT 要求 `name` + `code`（`models/role.go:25-33`） | 补全字段，避免 400 |
| 列表总数 | 读 `res.total`（`InstanceList.vue:263`） | 返回 `pagination.total`（`pkg/response/response.go:47-51`） | 统一读 `pagination.total` |
| Vite 代理 | 无 `/account`、`/user` 规则 | 两类服务都已存在 | 补两条代理 |

### 6.3 权限模型缺口

5 个权限页按「租户 → 项目 → 角色 → 用户」搭建（`RoleManage.vue:16,30,259`、`UserManage.vue:322-350`），但：

- 后端无 `/auth/tenant`、`/auth/project`。
- `models/role.go`、`models/user.go:71-78` 的载荷里没有 `tenantId` / `projectId`。
- 后端有 `/tenant/api/v1/auth/organization`（`auth-service-api.go:22`），其 controller 工厂函数为 `NewProjectController()`（`organization_controller.go:17`）→ **判定：organization 即"项目"**（D3）。

### 6.4 其他既有问题（不修，只记录）

- `src/api/index.js` 引用 `./modules/{tenant,admin,auth}`，三个都不存在 → 死文件。
- `src/api/core/http.js` 引用 `@/utils/auth`（不存在）且 `@` 别名未配置 → 死文件。
- `src/router/modules/permission.js` 未被任何文件引用 → 死文件。
- `src/views/Login.vue` 是**纯 mock**：`localStorage.setItem('token','mock-token')`，验证码是本地 svg，填什么都过。
- `src/views/Dashboard.vue`（230 行，唯一用 echarts）**没有挂路由**，是孤儿文件 → D5 丢弃。

## 7. 方案对比（已选定 A）

### A. 整仓 fork shadcn-admin v2.2.1，剥演示域后逐页替换 —— 采用

在模板上开工：删掉 `features/{apps,chats,tasks,users}` 与 faker mock，保留 sidebar / 命令面板 / auth 外壳 / DataTable / 主题 / 测试脚手架，然后按模块把 21 个页面换成业务页。

- 优势：地基现成且调好了。业务现状是重表格重表单（`a-table` 36、`a-modal` 36、`a-form-item` 109），模板最值钱的恰好就是 DataTable + 表单模式，自己搭一遍是重复劳动。
- 代价：TanStack Router 文件路由 + `routeTree.gen.ts`、playwright browser 测试、knip、ESLint 10 / Prettier 整套一起进来；模板的 `settings` 页（账号/外观/通知）与我们的"系统配置"不是一回事，要改造；清 faker 要彻底。

### B. 空 Vite + React + TS 工程，从模板搬骨架 —— 未采用

- 优势：零演示包袱，依赖最干净。
- 代价：路由、表格封装、表单校验要自建（约 1~2 天），且容易搭得不如模板；与上游脱钩。

### C. 保留 Vue，改用 shadcn-vue 移植版 —— 未采用

与"基于 shadcn-admin 这个模板"直接冲突（模板是 React），生态与示例远少于 React 侧。

## 8. 已确定的"怎么做"

### 8.1 工程与目录

```
web/
  legacy-vue/                 # 旧工程原样移入，只读参照，不参与构建，P7 后经确认删除
  src/
    components/ui/            # shadcn 组件（源码归我们所有）
    components/layout/        # sidebar / header / command-menu 等模板骨架
    routes/                   # TanStack Router 文件路由
    features/
      instances/  query/  changes/  inspection/
      diagnosis/  permissions/  system/  auth/
    api/                      # 按服务分组的请求函数 + TS 类型
    lib/                      # request 实例、工具、常量
    styles/                   # tailwind + 主题 token
```

`features/<domain>/{api.ts, types.ts, components/, index.tsx}`，跨域复用的才上提到 `components/`。

### 8.2 路由映射（旧 → 新）

| 旧路由 | 新路由 | 页面 |
|---|---|---|
| `/login` | `/sign-in` | 登录 |
| `/instance/list` | `/instances` | 实例列表 |
| `/instance/:id` | `/instances/$id` | 实例详情 |
| `/instance/schema` | `/instances/schema` | 数据库管理 |
| `/instance/account` | `/instances/accounts` | 账号管理 |
| `/query/console` | `/query` | 查询控制台 |
| `/db-change/online` | `/changes/online` | 在线变更 |
| `/db-change/ghost` | `/changes/ghost` | GH-OST 变更 |
| `/db-change/online/detail/:id` | `/changes/online/$id` | 变更详情 |
| `/db-change/ghost/detail/:id` | `/changes/ghost/$id` | GH-OST 详情 |
| `/health-inspection` | `/inspection` | 健康巡检 |
| `/health-inspection/report/:id` | `/inspection/reports/$id` | 巡检报告 |
| `/diagnosis/session` | `/diagnosis/sessions` | 会话管理 |
| `/diagnosis/space` | `/diagnosis/space` | 空间管理 |
| `/diagnosis/slow-log` | `/diagnosis/slow-logs` | 慢日志 |
| `/permission/tenant` | `/permissions/tenants` | 租户管理 |
| `/permission/project` | `/permissions/projects` | 项目管理 |
| `/permission/role` | `/permissions/roles` | 角色管理 |
| `/permission/user` | `/permissions/users` | 用户管理 |
| `/permission/resource` | `/permissions/resources` | 资源权限 |
| `/system/config` | `/system/config` | 系统配置 |
| `/` | `/` | 重定向到 `/instances` |

侧边栏为**二级菜单**：一级是可展开的功能模块（实例管理 / 变更管理 / 智能诊断 / 权限管理），二级是具体页面；只有单一页面的模块（数据查询 / 健康巡检 / 系统设置）直接作为一级链接，不套一层。不使用模板的"分类标题"式分组。现有"数据提取"与"监控告警"两个菜单项没有对应页面，删除。

### 8.3 组件替换对照

| 现在 | 换成 |
|---|---|
| `a-table` + 手写 filter | DataTable（TanStack Table + shadcn） |
| `a-modal` | `Dialog` / `Sheet` |
| `a-form` / `a-form-item` | react-hook-form + zod + `Form` |
| `a-select` / `a-select-option` | `Select`；实例/库表选择用 `Combobox` |
| `a-tag` | `Badge` |
| `a-descriptions` | `Card` + `dl` 网格 |
| `a-tabs` | `Tabs` |
| `a-tree`（库表树） | `Collapsible` 自建树（模板无 tree 组件） |
| `a-progress` | `Progress` |
| `monaco-editor` + `monaco-editor-vue3` | `@monaco-editor/react` |
| `echarts` | `recharts`（仅剩图表需求在变更详情） |
| `vue-json-viewer` | 自定义 JSON 折叠展示 |
| `message.success/error` | `sonner` 的 `toast` |

### 8.4 API 层

- `lib/request.ts`：单 axios 实例，保留成功判定语义 —— 响应 `data.code` 为 `200` 或 `0` 视为成功并返回 `data`，否则 reject `new Error(msg)`；超时 10s；`401` 统一清 token + 跳登录 + toast。
- **契约以真实后端为准**（D2）：按 §6.2 修正四处调用的路径、载荷与分页字段。
- Vite 代理迁到新 `vite.config.ts`，除现有 6 条外**补 `/tenant/api/v1/account`（8080）与 `/tenant/api/v1/user`（8084）**。
- 按域拆 `features/<domain>/api.ts`，每个函数带请求/响应类型；类型手写，不引代码生成。
- 旧 13 个 `src/api/*.js` 中 11 个被真实引用；死文件（`index.js`、`core/http.js`、`modules/query/queryTenant.js`）不迁移。
- 丢失的 `api/permission.js`（无备份）按后端已有路由重写：`/auth/permission`、`/auth/role/permission`、`/auth/role/menu`、`/auth/organization`。

### 8.5 认证

- 登录改为真实调用 `POST /tenant/api/v1/auth/login`（8084），成功后写入 `localStorage` 的 `token` / `user` 两个 key（沿用旧 key，避免影响任何其它代码）。
- **登录页去掉假验证码与忘记密码链接**（D4），只留用户名 + 密码。
- TanStack Router `beforeLoad` 守卫：无 token → `/sign-in?redirect=<path>`；已登录访问 `/sign-in` → `/instances`。
- 保留 `VITE_USE_MOCK_AUTH` 开关，后端未起时可注入假 token（用户字段结构照抄旧的 `陈思远/admin`）。

### 8.6 主题

- 品牌主色 `#1890ff` 的 oklch 等价色写入 `--primary`，其余沿用模板 neutral 基线。
- 暗色模式随模板启用；业务状态色用 shadcn 语义 token，禁止硬编码十六进制（品牌主色除外，集中在 `styles/theme.css` 一处）。
- 字体、圆角、间距全部走模板默认，不逐页微调。

### 8.7 分阶段交付

每阶段结束都要 `tsc -b && build` 通过。

| 阶段 | 内容 | 出口 |
|---|---|---|
| P0 | fork 模板、剥演示域、清 faker、主题 token、Legacy 迁移、代理、request、auth 外壳 | 空壳站能登录、侧边栏正确、暗色可切 |
| P1 | 实例：列表 / 详情 / 数据库 / 账号 | 4 页真接并对齐 |
| P2 | 变更：在线 + 详情（真接）、GH-OST 列表 + 详情（壳） | 含风险分布图表（recharts） |
| P3 | 查询控制台：monaco + 库表树 + 结果/历史多标签 | 最重一页 |
| P4 | 诊断：会话 / 空间 / 慢日志（壳） | 3 页布局与交互完整 |
| P5 | 权限：项目（接 organization）/ 角色 / 用户（真接）；租户、资源权限（壳/部分） | 字段按后端全局模型 |
| P6 | 巡检 + 报告（壳）+ 系统配置（壳） | 收尾 |
| P7 | 清理：删 legacy（经确认）、lint/format、README | 交付 |

### 8.8 页面交付方式（21 页）

| 交付 | 页面 | 数量 |
|---|---|---|
| **真接后端** | 登录、实例列表 / 详情 / 数据库 / 账号、查询控制台、在线变更 + 详情、项目、角色、用户 | 11 |
| **部分接** | 资源权限（`/auth/permission`、`/auth/role/permission` 可用，其余待后端） | 1 |
| **UI 壳** | GH-OST 列表 + 详情、健康巡检 + 报告、会话、空间、慢日志、租户、系统配置 | 9 |

"UI 壳"的定义：布局、字段、交互、校验、空态、错误态、加载态齐全；数据层留一个返回空数组/未实现的 `api.ts` 函数并标 `TODO(backend)`；不出现任何硬编码假数据、不出现 `setTimeout` 演的进度条。

### 8.9 验收

- 每个真接页面：字段一致、操作一致、空态/加载/错误态存在、文案与旧站一致。
- 每个壳页面：无假数据；后端未起或接口未实现时显示明确空态/错误态，不白屏。
- `tsc -b` 0 error；`eslint .` 0 error；`vite build` 成功，首屏 JS gzip 不显著大于旧站（旧站引 antd 全量，新站应更小）。
- 暗色模式逐页过一遍，无不可读文字。
- 仅对 request 层与关键工具函数写单测；端到端留后续。

## 9. 留给 builder 决定的

- 每页具体字段排布、列宽、默认排序列、每页条数。
- 图标选择（lucide 统一）。
- loading 骨架屏粒度。
- `Sheet` vs `Dialog` 的个别取舍。
- 库表树的具体交互（展开/搜索/右键菜单）。
- 暗色模式个别业务色微调。

## 10. 风险

| 风险 | 影响 | 应对 |
|---|---|---|
| 无 git 仓库 | 无法回滚、无法 diff 审查 | D7：动手前 `git init` + 基线提交 + `.gitignore`（node_modules、dist、.DS_Store） |
| 体量：21 页 / 2.1 万行 | 周期长、易疲劳出错 | 按 §8.7 分阶段，每阶段可停可验 |
| 8 个壳页面给人"还没做完"的观感 | 演示时尴尬 | 壳页面显式写"后端接口待接入"，不伪装成可用功能 |
| 模板升级牵动 RTL 定制组件 | 以后 `shadcn add` 覆写要手工合并 | 只覆盖用到的组件；升级前读模板 README 的组件清单 |
| TanStack Router 生成文件 | 手改 `routeTree.gen.ts` 会被覆盖 | 只改 `routes/` |
| monaco 体积 | 首屏变慢 | 查询控制台路由级懒加载 |
| 后端未起 | 开发期到处 ECONNREFUSED | 保留 mock auth；错误态设计成可读提示 |

## 11. 决策记录

| # | 决策 | 依据 |
|---|---|---|
| D1 | 无后端的 8 页交付 UI 壳，不造模拟数据 | 重写不是重造假数据；也避免 §4 反目标 |
| D2 | 契约以真实后端为准，修正 §6.2 四处调用并补两条代理 | 照抄现有调用会 400 或 404，无法验收 |
| D3 | `organization` 即"项目"；租户页做壳；角色/用户改为后端全局模型（去掉 `tenantId`/`projectId` 依赖） | 后端无 tenant/project 端点，且 role/user 模型无租户字段 |
| D4 | 登录页删除假验证码与忘记密码，只留用户名 + 密码 | 假验证码填什么都过，留着等于骗人 |
| D5 | 丢弃 `Dashboard.vue`，登录后首页为 `/instances` | 孤儿文件、无后端聚合接口、唯一 echarts 用户 |
| D6 | 旧工程移入 `web/legacy-vue/`，只读参照，P7 后经确认删除 | 有争议时能对照 |
| D7 | 动手前 `git init` 并提交基线 | 现在无任何版本控制，重写风险失控 |
| D8 | 丢失的 `api/permission.js`、`mock/diagnosisMock.js` 无备份，按后端路由重建/放弃 | 用户确认没有备份 |

## 12. 下一步

文档批准后进入实施计划（按 §8.7 的阶段拆成可执行任务清单）。注意：本仓库缺少 `superpowers:writing-plans` 技能（只装了 `brainstorming`），计划由我按同等结构直接产出，或者先补装该技能——待你选。

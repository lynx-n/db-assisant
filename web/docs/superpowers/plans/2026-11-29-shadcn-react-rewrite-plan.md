# 实施计划：Vue → React + shadcn/ui 重写

对应设计文档：[2026-11-29-shadcn-react-rewrite-design.md](../specs/2026-11-29-shadcn-react-rewrite-design.md)
创建：2026-11-29

## 全局约定

- 每阶段出口统一：`pnpm tsc -b`、`pnpm lint`、`pnpm build` 三项全绿，且该阶段页面在 dev server 上手动过一遍。
- 不碰 Go 后端。遇到后端缺失能力，写 `TODO(backend)` 并交付 UI 壳，不造数据。
- 每阶段结束提交一次 git；提交信息前缀 `P<n>:`。
- 旧工程只读参照：`web/legacy-vue/`。

---

## P0 地基

- [x] T0.1 仓库根 `git init`、`.gitignore`（node_modules/dist/.idea/coverage）、基线提交
- [x] T0.2 旧 Vue 工程移入 `web/legacy-vue/`（不含 node_modules），单独提交
- [x] T0.3 取 shadcn-admin v2.2.1 源码到 `web/`（依赖见设计 §5）
- [x] T0.4 剥演示域：删 `src/features/{apps,chats,tasks,users}`、`@faker-js/faker`、相关路由与 mock
- [x] T0.5 主题：`--primary` 换品牌色 oklch，暗色模式通过；文案常量集中
- [x] T0.6 `vite.config.ts`：端口 5173，8 条代理（原 6 条 + `/account` + `/user`）
- [x] T0.7 `src/lib/request.ts`：单实例、`code===200||0` 成功语义、10s 超时、401 统一处理
- [x] T0.8 认证：真实 `POST /auth/login`、`localStorage` 的 `token`/`user`、`beforeLoad` 守卫、`VITE_USE_MOCK_AUTH`
- [x] T0.9 侧边栏 7 组 + 21 条路由骨架（占位页）
- [x] T0.10 登录页：仅用户名 + 密码（删假验证码/忘记密码）

**出口**：能真实登录进站；侧边栏分组正确；暗色可切；21 条路由都能打开占位页；三项检查全绿。

## P1 实例（4 页，真接）

- [x] T1.1 实例列表：DataTable、分页读 `pagination.total`、状态 Badge、跳详情
- [x] T1.2 实例详情：概览 + 库表 + 账号三块
- [x] T1.3 数据库管理：schema 列表、建库表单（RHF + zod）
- [x] T1.4 账号管理：账号列表、授权 Dialog（补 `/account` 代理后联调）

**出口**：4 页字段/操作对齐旧站；分页与状态色正确。

## P2 变更（4 页）

- [ ] T2.1 在线变更列表：审计任务列表 + 创建表单
- [ ] T2.2 变更详情：任务详情、受影响表、高风险原因、风险分布（recharts）
- [ ] T2.3 GH-OST 列表：UI 壳（表格 + 空态 + `TODO(backend)`）
- [ ] T2.4 GH-OST 详情：UI 壳（不伪造进度条）

**出口**：在线变更两页真接可用；GH-OST 两页无假数据、空态清晰。

## P3 查询控制台（最重）

- [ ] T3.1 布局三栏：库表树 / monaco 编辑器 / 结果区
- [ ] T3.2 `@monaco-editor/react` 集成，SQL 关键词高亮沿用 `sqlKeywords`
- [ ] T3.3 库表树：`Collapsible` 自建，异步加载 `meta`
- [ ] T3.4 结果 / 历史多标签、分页、复制、导出
- [ ] T3.5 路由级懒加载，控制 monaco 体积

**出口**：能选库表、写 SQL、执行、看结果与历史；首屏不含 monaco。

## P4 诊断（3 页，壳）

- [ ] T4.1 会话管理壳：表格 + 字段 + 空态
- [ ] T4.2 空间管理壳
- [ ] T4.3 慢日志壳

**出口**：布局与交互完整，数据层标 `TODO(backend)`。

## P5 权限（5 页）

- [ ] T5.1 项目管理：接 `organization`，CRUD
- [ ] T5.2 角色管理：按后端全局模型，PUT 补 `name`+`code`
- [ ] T5.3 用户管理：改 `/tenant/api/v1/user/*` + `Access_token` 头
- [ ] T5.4 资源权限：接 `permission` / `role/permission` / `role/menu`，其余标 TODO
- [ ] T5.5 租户管理：UI 壳

**出口**：项目/角色/用户真接可用；租户页壳。

## P6 巡检与配置（3 页，壳）

- [ ] T6.1 健康巡检壳
- [ ] T6.2 巡检报告壳
- [ ] T6.3 系统配置壳（不再写死保存在本地）

**出口**：三页空态/错误态明确。

## P7 收尾

- [ ] T7.1 全站暗色模式逐页检查
- [ ] T7.2 `request` 层与工具函数单测
- [ ] T7.3 README：启动、代理、mock 开关、壳页面清单
- [ ] T7.4 经确认后删除 `legacy-vue/`
- [ ] T7.5 最终提交

**出口**：三项检查全绿，构建产物可用，README 能让人从零跑起来。

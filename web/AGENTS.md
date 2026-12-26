# web/ — 前端仓库约定

完整规范见 [docs/frontend-conventions.md](docs/frontend-conventions.md)。改代码前请先读，以下是最容易被忽略的硬性要求。

## 技术栈边界

- React 19 + TypeScript + Vite + Tailwind v4 + shadcn/ui + TanStack Router/Table。
- **不许引入 antd / element / 其它组件库**；组件源码放 `src/components/ui/`。
- 图标用 lucide-react，图表用 recharts，编辑器用本地打包的 monaco（不要走 CDN），不要引外部字体。
- `legacy-vue/` 只读参考，不参与构建，不要修改。

## 模块分层

- 单个页面文件超过 ~300 行就拆：`*-page.tsx`（取数/弹窗开关）+ `columns/`（表头，纯函数）+ `components/`（弹窗，含自己的请求）。
- 列表取数用 `hooks/use-list-query.ts`，不要每页手写 loading/toast/分页。
- 示例见 `features/rbac/`。

## 页面写法

- 路由文件只装配：`createFileRoute` + `component` + `beforeLoad`，业务写在 `features/`。
- 列表一律用 `components/data-table/data-table.tsx`，不要手写 `<Table>`。
- 服务端分页读后端 `pagination.total`；GET 列表用 `api.pageGet`，POST 列表用 `api.page`。
- 分页状态一律用 `useTablePagination()`；每页条数统一 `[10, 20, 50, 100]` 且跨页持久化，禁止各页自己写 `useState(10)` 或自建翻页按钮。
- 表格密度：表头 `h-8`、单元格 `px-2 py-1`、`text-xs`、表头吸顶。
- 英文枚举必须映射中文；状态用语义色 Badge；空值显示 `—`。

## 工作台页（查询控制台这类）

整页不滚动，只有内部区域滚动：

```tsx
<Main fluid className='flex h-[calc(100svh-5rem)] flex-col overflow-hidden py-4'>
```

`5rem = 4rem 顶栏 + 1rem 侧边栏 inset 外边距`，少扣会多出 16px 整页滚动。内部滚动容器必须带 `min-h-0`。

配置类页面（角色权限矩阵、成员/授权配置）同样按这个规则：顶栏固定操作、左侧列表与右侧面板各自滚动，禁止整页滚动。

## 弹窗

- 一律用 `components/form-dialog.tsx`（标题带图标 + 分隔线、内容滚动、底栏固定）；不要在业务里手写 `<Dialog><DialogContent>`。
- 尺寸：`sm` 单列表单、`md` 常规、`lg` 复杂面板；表单**一律单列**、标签在输入框上方（同 shadcn 官方示例）。
- 输入框/Select 占满整行；`SelectTrigger` 默认 `w-fit`，表单里要显式加 `w-full`。
- 只读查看器也用 FormDialog，底栏只放「关闭」；危险操作统一 `ConfirmDialog`。

## 术语（必须统一）

- **两张表**：组织树 `t_db_organization`（只有组织，无租户层级）与项目表 `t_db_project`（`organization_id` 归属组织）。
- `org_kind`（group/company/department/team/business_unit）只用于展示，禁止参与权限判断。
- 角色绑定统一为 `scope_type ∈ {organization, project}` + `scope_id`（表 `t_db_user_role_binding`）。
- 界面文案固定为：组织 / 项目；禁止再出现"租户"，也禁止把项目当成组织树节点。

## 权限

- 展示层 `usePermission().has(code)`；管理员页 `beforeLoad` 里校验 `viewRole`。
- 权限码以 `/auth/me` 的 `permissionCodes` 为准，新模块要同步在 `t_db_permission` 种码并绑角色。
- 前端显隐不是安全边界，后端必须自己鉴权。

## 没有后端接口时

用 `<BackendPending planned={...} endpoints={...} />`，**禁止假数据**：不要 setTimeout 假进度、不要写死 mock、不要让"导出"只弹 toast。

## 交付前

1. `pnpm exec tsc -b` / `pnpm exec eslint .` / `pnpm build` 全绿（0 error）；权限相关改动再跑 `pnpm rbac:smoke`。
2. 无头浏览器实测目标页：有真实数据、console 无 error、无尺寸溢出（固定视口页断言 `scrollHeight === clientHeight`），截图留档。
3. 提交信息 `type(scope): 摘要`，正文写"为什么"；涉及 SQL 变更时放进 `docs/sql/`。

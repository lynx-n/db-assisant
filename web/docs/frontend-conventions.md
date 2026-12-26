# 前端开发规范（shadcn-admin 基线）

适用范围：`web/`（React 19 + TypeScript + Vite + Tailwind v4 + shadcn/ui + TanStack Router/Table）。
本文件是约定，不是建议。新增或改造页面前先对照最后一节的清单。

---

## 1. 分层与目录

```
src/
  api/                  跨域共享的请求函数（auth / me / project / rbac）
  components/
    ui/                 shadcn 组件，源码归本仓库所有
    layout/             侧边栏、顶栏、项目切换、角色切换
    data-table/         通用表格（工具栏 / 分页 / 视图）
    backend-pending.tsx 无后端页面的标准壳
  features/<domain>/
    api.ts              该域的请求函数与类型
    components/         该域内部组件
    <page>.tsx          页面入口
  hooks/                use-is-admin / use-permission 等
  lib/request.ts        axios 实例 + api 封装
  routes/               TanStack Router 文件路由（只做装配）
  stores/               zustand（auth / project）
```

规则：

- 路由文件只允许 `createFileRoute` + `component` + `beforeLoad`，**不写业务**。
- 跨域复用的组件放 `components/`，只服务单页的放 `features/<domain>/components/`。
- 一个域一个 `api.ts`，禁止页面里直接写 URL。

## 2. 页面骨架

列表页（页面自身滚动）：

```tsx
<Header fixed />
<Main>
  <div className='mb-4'>
    <h1 className='text-2xl font-bold tracking-tight'>标题</h1>
    <p className='text-muted-foreground'>一句话说明这页能干什么。</p>
  </div>
  <DataTable ... />
</Main>
```

工作台页（锁定视口、禁止整页滚动）见 §7。

## 2.1 模块内部分层（以 rbac 为例）

一个业务模块超过 ~300 行就按下面拆，页面文件只做装配：

```
features/rbac/
  org-page.tsx            页面：取数 + 弹窗开关 + 组合列与表格
  project-page.tsx
  role-page.tsx
  user-page.tsx
  grants-page.tsx
  columns/               表头定义，纯函数，接收动作回调
    org-columns.tsx
    project-columns.tsx
    user-columns.tsx
  components/            弹窗/面板，只负责自己的表单与请求
    org-dialog.tsx
    project-dialog.tsx
    role-dialog.tsx
    user-create-dialog.tsx
    reset-password-dialog.tsx
    user-scope-dialog.tsx
    scope-members-dialog.tsx
  scope.ts               枚举中文映射（只做展示）
```

规则：

| 层 | 职责 | 禁止 |
|---|---|---|
| `*-page.tsx` | 取数、分页、弹窗开关、权限判断 | 写表头细节、写表单字段 |
| `columns/*` | 列定义，动作通过回调注入 | 直接调用接口、`useState` |
| `components/*` | 单个弹窗的完整职责（表单+请求+toast） | 处理列表分页 |
| `scope.ts` | 展示用映射 | 参与权限判断 |

列表取数统一用 `hooks/use-list-query.ts`：分页、加载态、错误提示、`reload()` 一次给齐，
页面里不要再手写 `useEffect + setIsLoading + toast` 三件套。

## 3. 表格规范

**统一使用 `components/data-table/data-table.tsx`**，不要手写 `<Table>`（除非是详情内的小表）。

| 项 | 规定 |
|---|---|
| 分页 | 服务端分页传 `total`，分页字段读后端 `pagination.total`；状态一律用 `useTablePagination()` |
| 每页条数 | 统一 `PAGE_SIZE_OPTIONS = [10, 20, 50, 100]`，默认 10，**跨页面共享并持久化**（`localStorage.tablePageSize`），不允许各页自己写死 |
| 密度 | 表头 `h-8`、单元格 `px-2 py-1`、容器 `text-xs`；行高约 33px |
| 表头 | 吸顶（`sticky top-0 z-10 bg-card`），表头行不加 hover 底色 |
| 搜索 | `keyword/onKeywordChange`，服务端过滤时加 250ms 防抖 |
| 筛选 | 用 `filters` 的虚线按钮（分面多选），右上有 Reset |
| 列显隐 | 由 DataTableViewOptions 提供，列定义需有 `accessorKey` |
| 空态 | 必填 `emptyText`，写清"为什么空"（如"请先选择实例"） |
| Loading | `isLoading` 显示行内"加载中…"，不要整页骨架遮挡操作 |
| 主操作 | `actions` 放右上角主按钮（新建 / 纳管），按权限码控制显示 |

金额、时间、状态的呈现统一走 `features/*/components/shared.tsx` 里的格式化函数，不要在页面里重复实现。

## 4. 状态与文案

- 后端返回的英文枚举**必须映射成中文**再展示（`running → 运行中`、`PENDING → 待审核`）。
- 状态用 `Badge`：成功绿、警告黄、失败红、进行中蓝、未知灰；颜色只允许用语义 token 或 `emerald/amber/destructive/sky` 系列。
- 空值统一显示 `—`，`null` 在结果集里显示斜体 `NULL`。
- 时间统一 `YYYY-MM-DD HH:mm:ss`，空/`0001-*` 显示 `—`。

## 5. 表单与弹窗

### 5.1 统一弹窗骨架 `FormDialog`

所有弹窗必须用 `components/form-dialog.tsx`，**禁止在业务里手写 `<Dialog><DialogContent>` 外壳**。

```tsx
<FormDialog
  open={open}
  onOpenChange={onOpenChange}
  title='新建项目'
  description='项目归属一个组织，编码全局唯一。'
  icon={FolderKanban}          // 标题左侧图标块
  size='md'                    // sm | md | lg | xl
  footer={
    <>
      <Button type='button' variant='outline' onClick={() => onOpenChange(false)}>取消</Button>
      <Button type='submit' form='project-form' disabled={submitting}>保存</Button>
    </>
  }
>
  <Form {...form}>
    <form id='project-form' onSubmit={form.handleSubmit(onSubmit)} className='grid gap-4'>
      {/* fields */}
    </form>
  </Form>
</FormDialog>
```

规则：

| 项 | 规定 |
|---|---|
| 尺寸 | `sm` 单列表单（≤3 字段）、`md` 双列表单、`lg` 复杂面板（成员/授权矩阵）、`xl` 例外 |
| 标题 | 一句话，动词开头或名词短语；不写"请在此……" |
| 描述 | 说明**影响与后果**（如"删除后角色绑定失效"），不重复标题 |
| 图标 | 与内容语义一致的 lucide 图标，左上方 36px 圆角块 |
| 内容 | **单列**、字段之间 `gap-4`、标签在输入框上方（与 shadcn 官方 Dialog 示例一致）；超长内容由 FormDialog 内部滚动（`max-h-[65vh]`） |
| 控件宽度 | 输入框与 Select 必须占满整行（`SelectTrigger className='w-full'`，官方默认是 `w-fit`） |
| 选择型字段 | 云厂商、规格这类"选项少但要展示参数"的字段用**卡片网格**，不要塞进 Select；卡片里直接给关键参数（CPU/内存/默认磁盘），选中态用 `border-primary + ring` |
| 数值字段 | 存储这类数值给"快捷值 chip + 数字输入"，并标注范围与默认值 |
| 选项随上下文变化 | 选项集合会随上一个字段变化的（地域、引擎版本），用 **chip 组**而不要用 Radix `Select`：选项卸载重建时 `SelectValue` 会退回 placeholder，看起来像"值丢了" |
| 长选项列表 | 规格这类选项多、且要展示参数的，用**受控 Popover 下拉**（`components/spec-select.tsx`）：触发器一行显示已选参数，展开行内给 CPU/内存/磁盘，超过 6 项自动带搜索 |
| 复杂配置弹窗 | 字段多时优先压缩成"标签在左、控件一行"的紧凑行；确认能一屏放完就用 `scrollable={false}` 关掉内部滚动，做不到再退回两栏 + 内部滚动 |
| 一屏校验 | 交付前在 1440×900 / 1280×800 / 1024×768 三个视口断言 `dialog.bottom <= innerHeight` 且主体 `scrollHeight === clientHeight` |
| 品牌色块 | 渐变品牌图标只用在卡片、汇总等大尺寸场景；表格行、下拉行、触发器一律用 `variant='plain'`（中性底 + 描边），避免色块盖过文字 |
| 默认值 | Select 的默认值必须与某个 option 的 value 完全一致，否则显示为空 |
| 底栏 | 主操作在右、`type='submit' form='<formId>'`；取消在左、`variant='outline'` |
| 只读查看器 | 也用 `FormDialog`，`footer` 只放「关闭」，不要另起外壳 |
| 危险操作 | 一律 `ConfirmDialog`，文案写清后果与范围，按钮用 `destructive` |

### 5.2 表单

- `react-hook-form` + `zod`；字段用 `Form/FormField/FormLabel/FormMessage`。
- 提交按钮 `disabled` 绑定提交态；成功后 `toast.success` → 关闭 → 刷新列表。
- 后端错误统一 `toast.error(message)`，**错误文案必须中文化**（见 §6）。
- 长表单或多步骤改流程时用 `Sheet`，不要在一个 Dialog 里堆三个分组。

## 6. API 层

- 只用 `lib/request.ts` 的 `api.get/post/put/delete/page/pageGet`。
- 成功判定：`data.code === 200 || data.code === 0`；其余抛 `Error(msg)`。
- 分页：POST 列表用 `api.page`，GET 列表用 `api.pageGet`，都返回 `{ data, page, pageSize, total }`。
- 鉴权头由拦截器统一注入 `Authorization` / `Access_token` / `Refresh_token`，并把响应头里轮换的新 token 写回 localStorage。
- 401：清 token → 跳 `/sign-in?redirect=...`，不做静默重试。
- 后端英文错误在域内 `api.ts` 里翻译（例：`invalid credentials → 用户名或密码错误`），不要把英文抛给用户。

## 7. 工作台页的固定视口（查询控制台模式）

要求：整页不滚动，只有内部区域滚动。

```tsx
<Main fluid className='flex h-[calc(100svh-5rem)] flex-col overflow-hidden py-4'>
  <div className='flex shrink-0 ...'>工具栏</div>
  <div className='mt-3 flex min-h-0 flex-1 gap-3'>
    <aside style={{ width: 340 }} className='h-full min-h-0 shrink-0'>…</aside>
    <section className='flex min-h-0 min-w-0 flex-1 flex-col gap-3'>
      <div className='shrink-0 …'>固定高度区域（编辑器）</div>
      <div className='flex min-h-0 flex-1 flex-col'>可滚动区域（表格 / 分页）</div>
    </section>
  </div>
</Main>
```

- 高度公式：`100svh − 4rem（顶栏）− 1rem（侧边栏 inset 上下各 8px 外边距）`。少扣这 1rem 就会出现 16px 的整页滚动，已在查询页踩过。
- 内部滚动容器一律 `min-h-0`，否则 flex 子项不会收缩。
- **配置类页面同样适用**（角色权限矩阵、成员/授权配置）：顶栏固定操作区 + 左列表 + 右面板，左右各自滚动，整页不滚。参见 `features/rbac/role-manage.tsx`。
- 配置面板的通用结构：
  ```
  顶栏：当前对象 + 未保存标记 + 新建/编辑/删除/保存
  左侧：搜索 + 列表（overflow-y-auto，w-64~72）
  右侧：搜索 + 模块快捷筛选 + 已选/总数 + 全选当前
        内容区 overflow-y-auto（分组 + 复选网格）
  ```
- 可调宽面板必须把宽度持久化到 localStorage（见 `queryTreeWidth`），并给 4px 的 `cursor-col-resize` 拖拽条。

## 8. 权限

- 展示层：`const { has } = usePermission()`，`has('instance:write')` 控制按钮/菜单显隐。
- 路由层：管理员专属页在 `beforeLoad` 里校验 `viewRole`，非管理员 `redirect` 到 `/instances`。
- 权限码以后端 `/auth/me` 的 `permissionCodes` 为准；新增业务模块需同时在 `t_db_permission` 种码并绑定角色（见 `docs/sql/2026-12-02-rbac-seed.sql`）。
- 前端的显隐**不是安全边界**，后端必须自己鉴权。

## 8. 测试脚本

权限模块有一套可重复执行的冒烟脚本：`scripts/rbac-smoke.mjs`（`pnpm rbac:smoke`）。

- 覆盖 API 契约与 UI 行为，共 35 项：登录/me、作用域越界、组织/项目/角色/用户 CRUD、授权与撤销、授权总览、五个页面渲染、角色页不滚动、console 无 error。
- 数据全部用 `smoke-<时间戳>` 后缀，结束时清理；可重复运行。
- 前置：后端四个服务 + 前端已启动；`BASE_URL` 默认 `http://127.0.0.1:5173`。
- 修改权限相关代码后必须跑一遍；脚本失败项就是缺陷清单。
- 新增断言直接在 `testXxx()` 里加 `check(name, ok, detail)`，不要另起框架。

## 9. 无后端页面

后端接口不存在时：

- 使用 `<BackendPending title description planned endpoints />`。
- 必须列出「页面将提供」和「需要的后端端点」，让下一个人知道补什么。
- **禁止假数据**：不允许 `setTimeout` 模拟进度、不允许写死 mock 数组、不允许"导出"只弹 toast。

## 10. 依赖与图标

- 图标统一 `lucide-react`；品牌图标用 `assets/brand-icons`。
- 图表统一 `recharts`（不引 echarts）。
- 编辑器统一本地打包的 monaco（`features/query/editor.tsx`），**不允许走 CDN**——内网环境会白屏。
- 不引外部字体（Google Fonts 在离线环境会阻塞 load 事件）。

## 11. 验证（每个页面交付前必做）

1. `pnpm exec tsc -b`、`pnpm exec eslint .`、`pnpm build` 三项必须全绿（warning 允许，error 不允许）。
2. 无头浏览器跑一遍真实登录 + 目标页：

```js
// 在 web/ 目录下执行，playwright 已安装
const login = await fetch('http://localhost:4173/tenant/api/v1/auth/login', {
  method: 'POST', headers: { 'Content-Type': 'application/json' },
  body: JSON.stringify({ username: 'admin', password: '123456' }),
}).then((r) => r.json())
const ctx = await browser.newContext({ viewport: { width: 1440, height: 950 } })
await ctx.addInitScript(([t, r]) => {
  localStorage.setItem('token', t); localStorage.setItem('refreshToken', r)
  localStorage.setItem('viewRole', 'admin')
}, [login.data.token, login.data.refreshToken])
```

3. 断言三件事：**表格有真实行数**、**console 无 error**、**该观测的尺寸为 0 溢出**（固定视口页断言 `scrollHeight === clientHeight`）。
4. 截图留档，肉眼确认没有被裁切、没有重叠、没有溢出面板。

## 12. 提交

- 一个提交只做一件事；信息格式 `type(scope): 中文/英文摘要`，正文写清"为什么"。
- 涉及数据库结构或权限种子，必须把 SQL 放进 `docs/sql/` 并在提交信息里点名。

---

## 13. 交付前检查清单

- [ ] 页面骨架用 `Header + Main`，标题与说明齐全
- [ ] 列表用通用 `DataTable`，服务端分页读 `pagination.total`
- [ ] 表格列有中文表头、空态文案、loading 行
- [ ] 英文枚举已映射中文，状态用语义色 Badge
- [ ] 表单走 RHF + zod，危险操作有确认弹窗
- [ ] 错误提示中文，来自后端 message 而非硬编码猜测
- [ ] 按钮/菜单按权限码显隐，管理员页有 `beforeLoad` 守卫
- [ ] 无接口的页面用 `BackendPending`，零假数据
- [ ] 工作台页整页不可滚，内部区域 `min-h-0` 且各自滚动
- [ ] 可拖拽尺寸持久化到 localStorage
- [ ] `tsc` / `eslint` / `build` 全绿
- [ ] 无头浏览器实测：有数据、无 console error、无溢出，截图留档

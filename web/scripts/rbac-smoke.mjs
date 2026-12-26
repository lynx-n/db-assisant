#!/usr/bin/env node
/**
 * 权限模块冒烟测试（API + UI）
 *
 * 前置：四个后端服务与前端已启动（默认经 vite 代理 5173 访问）
 * 运行：pnpm rbac:smoke        或   BASE_URL=http://127.0.0.1:5173 node scripts/rbac-smoke.mjs
 *
 * 覆盖：
 *  1. 登录、/auth/me 的角色与权限码来自作用域绑定
 *  2. 作用域越界（项目角色绑组织 / 组织角色绑项目）被拒绝
 *  3. 组织 CRUD
 *  4. 项目 CRUD（归属组织）
 *  5. 角色 CRUD + 作用域
 *  6. 用户生命周期：创建 → 登录 → 重置密码 → 停用（禁止登录）→ 启用 → 删除
 *  7. 授权：授予项目角色 → 成员可见 → 越界拒绝 → 授权总览可查 → 撤销
 *  8. UI：五个权限页面有数据、无 console error；角色页整页不滚动
 *
 * 所有临时数据使用 runId 后缀，结束时清理。
 */
import { chromium } from 'playwright'

const BASE = process.env.BASE_URL ?? 'http://127.0.0.1:5173'
const RUN = `smoke-${Date.now().toString(36)}`
const ADMIN = { username: 'admin', password: '123456' }

let token = ''
let refreshToken = ''
const created = { orgId: 0, projectId: 0, roleId: 0, userId: 0 }
const results = []

function check(name, ok, detail = '') {
  results.push({ name, ok, detail })
  console.log(`${ok ? '✓' : '✗'} ${name}${detail ? ` — ${detail}` : ''}`)
}

async function api(path, { method = 'GET', body, auth = true } = {}) {
  const headers = { 'Content-Type': 'application/json' }
  if (auth) {
    headers.Access_token = token
    headers.Refresh_token = refreshToken
  }
  const res = await fetch(`${BASE}${path}`, {
    method,
    headers,
    body: body === undefined ? undefined : JSON.stringify(body),
  })
  let json = null
  try {
    json = await res.json()
  } catch {
    json = null
  }
  return { status: res.status, json }
}

const code = (r) => r.json?.code ?? r.status
const data = (r) => r.json?.data

async function cleanup() {
  if (created.userId) await api(`/tenant/api/v1/user/${created.userId}`, { method: 'DELETE' }).catch(() => {})
  if (created.projectId) await api(`/tenant/api/v1/auth/project/${created.projectId}`, { method: 'DELETE' }).catch(() => {})
  if (created.roleId) await api(`/tenant/api/v1/auth/role/${created.roleId}`, { method: 'DELETE' }).catch(() => {})
  if (created.orgId) await api(`/tenant/api/v1/auth/organization/${created.orgId}`, { method: 'DELETE' }).catch(() => {})
}

// ---------------------------------------------------------------- API 测试
async function testAuth() {
  const login = await api('/tenant/api/v1/auth/login', {
    method: 'POST',
    body: ADMIN,
    auth: false,
  })
  token = data(login)?.token ?? ''
  refreshToken = data(login)?.refreshToken ?? ''
  check('管理员登录', code(login) === 200 && !!token)

  const me = await api('/tenant/api/v1/auth/me')
  const roles = (data(me)?.roles ?? []).map((r) => r.code)
  const codes = data(me)?.permissionCodes ?? []
  check('me 返回绑定角色', roles.includes('R_SUPER'), roles.join(','))
  check(
    'me 权限码来自作用域绑定',
    ['org:read', 'user:read', 'project:read'].every((c) => codes.includes(c)),
    `${codes.length} 个权限码`
  )
}

async function testScopes(orgId, projectId) {
  const bad1 = await api('/tenant/api/v1/auth/user/role/scoped', {
    method: 'POST',
    body: { UserId: 1, ScopeType: 'organization', ScopeId: orgId, RoleIds: [4] },
  })
  check(
    '项目角色不能绑组织',
    code(bad1) === 400 && /scope|作用域/.test(bad1.json?.msg ?? ''),
    bad1.json?.msg
  )

  const bad2 = await api('/tenant/api/v1/auth/user/role/scoped', {
    method: 'POST',
    body: { UserId: 1, ScopeType: 'project', ScopeId: projectId, RoleIds: [2] },
  })
  check(
    '组织角色不能绑项目',
    code(bad2) === 400,
    bad2.json?.msg
  )
}

async function testOrg() {
  const create = await api('/tenant/api/v1/auth/organization', {
    method: 'POST',
    body: {
      Name: `冒烟组织-${RUN}`,
      Code: `ORG-${RUN}`,
      OrgKind: 'department',
      ParentId: 1,
      CreatorId: 1,
    },
  })
  created.orgId = data(create)?.Id ?? data(create)?.id ?? 0
  check('创建组织', code(create) === 200 && created.orgId > 0)

  const list = await api(
    `/tenant/api/v1/auth/organization?Page=1&PageSize=50&Name=${encodeURIComponent(RUN)}`
  )
  check('组织出现在列表', (data(list) ?? []).some((o) => o.Id === created.orgId))

  const update = await api('/tenant/api/v1/auth/organization', {
    method: 'PUT',
    body: { Id: created.orgId, Name: `冒烟组织改-${RUN}`, OrgKind: 'team' },
  })
  check('更新组织', code(update) === 200)

  const members = await api(
    `/tenant/api/v1/auth/organization/${created.orgId}/members`
  )
  check('组织成员接口可用', code(members) === 200)
}

async function testProject() {
  const create = await api('/tenant/api/v1/auth/project', {
    method: 'POST',
    body: {
      OrganizationId: created.orgId,
      Name: `冒烟项目-${RUN}`,
      Code: `PRJ-${RUN}`,
      Status: 'planning',
      StartDate: '2026-01-01',
    },
  })
  created.projectId = data(create)?.id ?? 0
  check('创建项目', code(create) === 200 && created.projectId > 0)

  const list = await api(
    `/tenant/api/v1/auth/project?Page=1&PageSize=50&Name=${encodeURIComponent(RUN)}`
  )
  const row = (data(list) ?? []).find((p) => p.id === created.projectId)
  check('项目归属组织正确', row?.organizationId === created.orgId, `org=${row?.organizationId}`)

  const update = await api('/tenant/api/v1/auth/project', {
    method: 'PUT',
    body: { Id: created.projectId, Status: 'active' },
  })
  check('更新项目', code(update) === 200)
}

async function testRole() {
  const create = await api('/tenant/api/v1/auth/role', {
    method: 'POST',
    body: {
      Name: `冒烟角色-${RUN}`,
      Code: `smoke_${RUN}`.replace(/-/g, '_'),
      Scope: 'project',
      Description: '自动化测试角色',
    },
  })
  check('创建项目作用域角色', code(create) === 200)

  const list = await api('/tenant/api/v1/auth/role?page=1&pageSize=200')
  const role = (data(list) ?? []).find((r) => r.code === `smoke_${RUN}`.replace(/-/g, '_'))
  created.roleId = role?.id ?? 0
  check('角色出现在列表且作用域为 project', role?.scope === 'project', role?.scope)

  if (created.roleId) {
    const update = await api('/tenant/api/v1/auth/role', {
      method: 'PUT',
      body: {
        Id: created.roleId,
        Name: `冒烟角色-${RUN}`,
        Code: `smoke_${RUN}`.replace(/-/g, '_'),
        Scope: 'project',
        Description: 'updated',
        IsActive: 1,
      },
    })
    check('更新角色', code(update) === 200)
  }
}

async function testUser() {
  const username = `u${RUN}`.replace(/-/g, '_')
  const create = await api('/tenant/api/v1/user', {
    method: 'POST',
    body: { username, password: 'Init@12345' },
  })
  created.userId = data(create)?.id ?? 0
  check('创建用户', code(create) === 200 && created.userId > 0)

  const login = await api('/tenant/api/v1/auth/login', {
    method: 'POST',
    body: { username, password: 'Init@12345' },
    auth: false,
  })
  check('新用户可登录', code(login) === 200)

  const reset = await api('/tenant/api/v1/user', {
    method: 'PUT',
    body: { id: created.userId, password: 'Reset@12345' },
  })
  check('重置密码', code(reset) === 200)

  const oldPwd = await api('/tenant/api/v1/auth/login', {
    method: 'POST',
    body: { username, password: 'Init@12345' },
    auth: false,
  })
  const newPwd = await api('/tenant/api/v1/auth/login', {
    method: 'POST',
    body: { username, password: 'Reset@12345' },
    auth: false,
  })
  check('旧密码失效、新密码可登录', code(oldPwd) !== 200 && code(newPwd) === 200)

  const disable = await api('/tenant/api/v1/user', {
    method: 'PUT',
    body: { id: created.userId, status: 0 },
  })
  check('停用用户', code(disable) === 200)

  const disabledLogin = await api('/tenant/api/v1/auth/login', {
    method: 'POST',
    body: { username, password: 'Reset@12345' },
    auth: false,
  })
  check('停用后禁止登录', code(disabledLogin) !== 200)

  const enable = await api('/tenant/api/v1/user', {
    method: 'PUT',
    body: { id: created.userId, status: 1 },
  })
  const enabledLogin = await api('/tenant/api/v1/auth/login', {
    method: 'POST',
    body: { username, password: 'Reset@12345' },
    auth: false,
  })
  check('启用后可登录', code(enable) === 200 && code(enabledLogin) === 200)
}

async function testGrant() {
  if (!created.roleId || !created.projectId || !created.userId) {
    check('授予项目角色（前置数据缺失，跳过）', false)
    return
  }
  const grant = await api('/tenant/api/v1/auth/user/role/scoped', {
    method: 'POST',
    body: {
      UserId: created.userId,
      ScopeType: 'project',
      ScopeId: created.projectId,
      RoleIds: [created.roleId],
    },
  })
  check('授予项目角色', code(grant) === 200, grant.json?.msg)

  const members = await api(
    `/tenant/api/v1/auth/project/${created.projectId}/members`
  )
  const member = (data(members) ?? []).find((m) => m.userId === created.userId)
  check('项目成员包含该用户', !!member, (member?.roles ?? []).map((r) => r.code).join(','))

  const scopes = await api(
    `/tenant/api/v1/auth/user/role/scopes?UserId=${created.userId}`
  )
  check(
    '用户作用域含该项目',
    (data(scopes) ?? []).some(
      (b) => b.scopeType === 'project' && b.scopeId === created.projectId
    )
  )

  const overview = await api(
    `/tenant/api/v1/auth/role/binding?Page=1&PageSize=200&ScopeType=project&Keyword=${encodeURIComponent(RUN)}`
  )
  const binding = (data(overview) ?? []).find(
    (b) => b.userId === created.userId && b.roleId === created.roleId
  )
  check('授权总览可查到该绑定', !!binding)

  const revoke = await api('/tenant/api/v1/auth/user/role/scoped', {
    method: 'DELETE',
    body: {
      UserId: created.userId,
      ScopeType: 'project',
      ScopeId: created.projectId,
      RoleId: created.roleId,
    },
  })
  const after = await api(
    `/tenant/api/v1/auth/user/role/scopes?UserId=${created.userId}`
  )
  check(
    '撤销后作用域为空',
    code(revoke) === 200 && (data(after) ?? []).length === 0
  )
}

// ---------------------------------------------------------------- UI 测试
async function testUi() {
  const browser = await chromium.launch()
  const ctx = await browser.newContext({ viewport: { width: 1440, height: 950 } })
  await ctx.addInitScript(
    ([t, r]) => {
      localStorage.setItem('token', t)
      localStorage.setItem('refreshToken', r)
      localStorage.setItem('viewRole', 'admin')
    },
    [token, refreshToken]
  )
  const page = await ctx.newPage()
  const errors = []
  page.on('pageerror', (e) => errors.push(e.message))
  page.on('console', (m) => {
    if (m.type() === 'error' && !m.text().includes('Failed to load resource')) {
      errors.push(m.text())
    }
  })

  const pages = [
    ['/permissions/tenants', 'org', /组织管理/],
    ['/permissions/projects', 'project', /项目管理/],
    ['/permissions/users', 'user', /用户与角色/],
    ['/permissions/resources', 'grant', /授权总览/],
  ]
  for (const [path, name, title] of pages) {
    await page.goto(`${BASE}${path}`, { waitUntil: 'load' })
    await page.waitForTimeout(1500)
    const heading = await page.locator('h1').first().innerText().catch(() => '')
    const rows = await page.locator('table tbody tr').count()
    check(`UI ${name} 页加载`, title.test(heading) && rows > 0, `${heading} / ${rows} 行`)
  }

  // 角色页：整页不滚动 + 矩阵可勾选
  await page.goto(`${BASE}/permissions/roles`, { waitUntil: 'load' })
  await page.waitForTimeout(1800)
  const scroll = await page.evaluate(() => {
    const de = document.documentElement
    return de.scrollHeight - de.clientHeight
  })
  check('角色页整页不滚动', scroll === 0, `溢出 ${scroll}px`)

  await page.getByRole('button', { name: /组织成员/ }).first().click()
  await page.waitForTimeout(1200)
  const counter = await page.getByText(/已选 \d+ \/ \d+/).innerText()
  await page.locator('label').filter({ hasText: '查看实例' }).first().click()
  await page.waitForTimeout(300)
  const counter2 = await page.getByText(/已选 \d+ \/ \d+/).innerText()
  check('权限矩阵可勾选并计数', counter !== counter2, `${counter} → ${counter2}`)

  // 弹窗：新建组织
  await page.goto(`${BASE}/permissions/tenants`, { waitUntil: 'load' })
  await page.waitForTimeout(1400)
  await page.getByRole('button', { name: /新建组织/ }).click()
  await page.waitForTimeout(500)
  const dialogTitle = await page.locator('[role="dialog"]').innerText()
  check('新建组织弹窗可打开', dialogTitle.includes('新建组织'))
  await page.keyboard.press('Escape')

  check('UI 无 console error', errors.length === 0, errors.slice(0, 2).join(' | '))

  await browser.close()
}

// ---------------------------------------------------------------- main
try {
  await testAuth()
  await testOrg()
  await testProject()
  await testScopes(created.orgId || 1, created.projectId || 1)
  await testRole()
  await testUser()
  await testGrant()
  await testUi()
} catch (error) {
  check('测试执行异常', false, error instanceof Error ? error.message : String(error))
} finally {
  await cleanup()
}

const failed = results.filter((r) => !r.ok)
console.log(
  `\n${results.length - failed.length}/${results.length} 通过` +
    (failed.length ? `，失败：${failed.map((f) => f.name).join('、')}` : '')
)
process.exit(failed.length ? 1 : 0)

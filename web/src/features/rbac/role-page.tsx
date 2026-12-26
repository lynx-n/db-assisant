import { useCallback, useEffect, useMemo, useState } from 'react'
import {
  CheckCheck,
  Loader2,
  Pencil,
  Plus,
  Save,
  Search,
  ShieldCheck,
  Trash2,
} from 'lucide-react'
import { toast } from 'sonner'
import { Header } from '@/components/layout/header'
import { Main } from '@/components/layout/main'
import { ConfirmDialog } from '@/components/confirm-dialog'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Checkbox } from '@/components/ui/checkbox'
import { Input } from '@/components/ui/input'
import { usePermission } from '@/hooks/use-permission'
import { cn } from '@/lib/utils'
import { RoleDialog } from './components/role-dialog'
import {
  deleteRole,
  listPermissions,
  listRolePermissions,
  listRoles,
  removeRolePermission,
  replaceRolePermissions,
  type Permission,
  type Role,
} from '@/api/rbac'

/** 后端权限模块名可能是英文，展示时统一成中文 */
const MODULE_LABEL: Record<string, string> = {
  system: '权限管理',
}

const moduleLabel = (name: string) => MODULE_LABEL[name] ?? name

export function RolePage() {
  const [roles, setRoles] = useState<Role[]>([])
  const [permissions, setPermissions] = useState<Permission[]>([])
  const [selectedRole, setSelectedRole] = useState<Role | null>(null)
  const [granted, setGranted] = useState<Set<number>>(new Set())
  const [original, setOriginal] = useState<Set<number>>(new Set())
  const [roleKeyword, setRoleKeyword] = useState('')
  const [permKeyword, setPermKeyword] = useState('')
  const [moduleFilter, setModuleFilter] = useState<string>('__all__')
  const [loadingRole, setLoadingRole] = useState(false)
  const [saving, setSaving] = useState(false)
  const [dialogOpen, setDialogOpen] = useState(false)
  const [editing, setEditing] = useState<Role | null>(null)
  const [deleteTarget, setDeleteTarget] = useState<Role | null>(null)
  const { has } = usePermission()

  const reloadRoles = useCallback(async () => {
    const res = await listRoles({ Page: 1, PageSize: 200 })
    setRoles(res.data ?? [])
  }, [])

  useEffect(() => {
    const timer = setTimeout(async () => {
      try {
        const [roleRes, permRes] = await Promise.all([
          listRoles({ Page: 1, PageSize: 200 }),
          listPermissions({ Page: 1, PageSize: 500 }),
        ])
        setRoles(roleRes.data ?? [])
        setPermissions(permRes.data ?? [])
      } catch (error) {
        toast.error(
          error instanceof Error ? error.message : '获取角色/权限失败'
        )
      }
    }, 0)
    return () => clearTimeout(timer)
  }, [])

  const loadRolePermissions = useCallback(async (role: Role) => {
    setSelectedRole(role)
    setLoadingRole(true)
    try {
      const res = await listRolePermissions({ RoleId: role.id })
      const ids = new Set((res.data ?? []).map((p) => p.Id))
      setGranted(ids)
      setOriginal(new Set(ids))
    } catch (error) {
      toast.error(error instanceof Error ? error.message : '获取角色权限失败')
      setGranted(new Set())
      setOriginal(new Set())
    } finally {
      setLoadingRole(false)
    }
  }, [])

  const modules = useMemo(() => {
    const map = new Map<string, Permission[]>()
    permissions.forEach((p) => {
      const key = p.Module || '其他'
      map.set(key, [...(map.get(key) ?? []), p])
    })
    return [...map.entries()].sort((a, b) => a[0].localeCompare(b[0]))
  }, [permissions])

  const visibleModules = useMemo(() => {
    const kw = permKeyword.trim().toLowerCase()
    return modules
      .filter(([name]) => moduleFilter === '__all__' || name === moduleFilter)
      .map(([name, items]) => [
        name,
        kw
          ? items.filter(
              (p) =>
                p.Name.toLowerCase().includes(kw) ||
                p.Code.toLowerCase().includes(kw)
            )
          : items,
      ] as [string, Permission[]])
      .filter(([, items]) => items.length > 0)
  }, [moduleFilter, modules, permKeyword])

  const dirty =
    granted.size !== original.size ||
    [...granted].some((id) => !original.has(id))

  const filteredRoles = roleKeyword
    ? roles.filter((r) =>
        `${r.name} ${r.code}`.toLowerCase().includes(roleKeyword.toLowerCase())
      )
    : roles

  const totalShown = visibleModules.reduce((n, [, items]) => n + items.length, 0)

  function toggle(id: number) {
    setGranted((prev) => {
      const next = new Set(prev)
      if (next.has(id)) next.delete(id)
      else next.add(id)
      return next
    })
  }

  function setMany(items: Permission[], checked: boolean) {
    setGranted((prev) => {
      const next = new Set(prev)
      items.forEach((p) => (checked ? next.add(p.Id) : next.delete(p.Id)))
      return next
    })
  }

  async function save() {
    if (!selectedRole) return
    setSaving(true)
    try {
      const added = [...granted].filter((id) => !original.has(id))
      const removed = [...original].filter((id) => !granted.has(id))
      if (added.length || (removed.length && granted.size > 0)) {
        await replaceRolePermissions({
          RoleId: selectedRole.id,
          PermissionIds: [...granted],
        })
      } else if (removed.length) {
        for (const id of removed) {
          await removeRolePermission({
            RoleId: selectedRole.id,
            PermissionId: id,
          })
        }
      }
      setOriginal(new Set(granted))
      toast.success(`「${selectedRole.name}」权限已保存`)
    } catch (error) {
      toast.error(error instanceof Error ? error.message : '保存失败')
    } finally {
      setSaving(false)
    }
  }

  return (
    <>
      <Header fixed />
      <Main
        fluid
        className='flex h-[calc(100svh-5rem)] flex-col overflow-hidden py-4'
      >
        {/* 顶栏：当前角色 + 操作 */}
        <div className='flex shrink-0 flex-wrap items-center justify-between gap-2 rounded-md border bg-card px-3 py-2'>
          <div className='flex items-center gap-2'>
            <ShieldCheck className='size-4 text-primary' />
            <span className='text-sm font-medium'>角色权限</span>
            {selectedRole ? (
              <Badge variant='secondary' className='font-normal'>
                {selectedRole.name}
                <span className='ms-1 font-mono text-[10px] opacity-70'>
                  {selectedRole.code}
                </span>
              </Badge>
            ) : (
              <span className='text-xs text-muted-foreground'>
                先在左侧选择角色
              </span>
            )}
            {dirty && (
              <Badge className='border-amber-500/30 bg-amber-500/10 text-amber-700 dark:text-amber-400'>
                未保存
              </Badge>
            )}
          </div>

          <div className='flex items-center gap-2'>
            {has('role:assign') && (
              <Button
                size='sm'
                variant='outline'
                onClick={() => {
                  setEditing(null)
                  setDialogOpen(true)
                }}
              >
                <Plus /> 新建角色
              </Button>
            )}
            {selectedRole && has('role:assign') && (
              <>
                <Button
                  size='sm'
                  variant='outline'
                  onClick={() => {
                    setEditing(selectedRole)
                    setDialogOpen(true)
                  }}
                >
                  <Pencil /> 编辑
                </Button>
                <Button
                  size='sm'
                  variant='outline'
                  className='text-destructive'
                  onClick={() => setDeleteTarget(selectedRole)}
                >
                  <Trash2 /> 删除
                </Button>
              </>
            )}
            <Button
              size='sm'
              onClick={() => void save()}
              disabled={!dirty || saving || !has('role:assign')}
            >
              {saving ? <Loader2 className='animate-spin' /> : <Save />}
              保存权限
            </Button>
          </div>
        </div>

        <div className='mt-3 flex min-h-0 flex-1 gap-3'>
          {/* 左：角色列表 */}
          <aside className='flex w-64 shrink-0 flex-col overflow-hidden rounded-md border bg-card'>
            <div className='border-b p-2'>
              <div className='relative'>
                <Search className='absolute top-2 left-2 size-4 text-muted-foreground' />
                <Input
                  value={roleKeyword}
                  onChange={(e) => setRoleKeyword(e.target.value)}
                  placeholder='搜索角色'
                  className='h-8 pl-8'
                />
              </div>
            </div>
            <div className='min-h-0 flex-1 overflow-y-auto p-1'>
              {filteredRoles.length === 0 && (
                <p className='py-6 text-center text-xs text-muted-foreground'>
                  没有匹配的角色
                </p>
              )}
              {filteredRoles.map((role) => (
                <button
                  key={role.id}
                  onClick={() => void loadRolePermissions(role)}
                  className={cn(
                    'flex w-full items-center gap-2 rounded-md px-2 py-1.5 text-start text-sm transition-colors',
                    selectedRole?.id === role.id
                      ? 'bg-secondary text-secondary-foreground'
                      : 'hover:bg-muted'
                  )}
                >
                  <ShieldCheck className='size-3.5 shrink-0 opacity-60' />
                  <span className='flex min-w-0 flex-1 flex-col'>
                    <span className='truncate font-medium'>{role.name}</span>
                    <span className='truncate font-mono text-[10px] text-muted-foreground'>
                      {role.code}
                    </span>
                  </span>
                  <Badge
                    variant='outline'
                    className='shrink-0 px-1 text-[10px] font-normal'
                  >
                    {role.scope || 'organization'}
                  </Badge>
                </button>
              ))}
            </div>
          </aside>

          {/* 右：权限面板 */}
          <section className='flex min-h-0 min-w-0 flex-1 flex-col overflow-hidden rounded-md border bg-card'>
            <div className='shrink-0 space-y-2 border-b p-2'>
              <div className='flex flex-wrap items-center gap-2'>
                <div className='relative'>
                  <Search className='absolute top-2 left-2 size-4 text-muted-foreground' />
                  <Input
                    value={permKeyword}
                    onChange={(e) => setPermKeyword(e.target.value)}
                    placeholder='搜索权限名称或编码'
                    className='h-8 w-64 pl-8'
                  />
                </div>
                <Badge variant='outline' className='font-normal'>
                  已选 {granted.size} / {permissions.length}
                </Badge>
                <span className='text-xs text-muted-foreground'>
                  当前展示 {totalShown} 项
                </span>
                <div className='ms-auto flex items-center gap-2'>
                  <Button
                    size='sm'
                    variant='outline'
                    className='h-7'
                    disabled={!selectedRole || totalShown === 0}
                    onClick={() => setMany(
                      visibleModules.flatMap(([, items]) => items),
                      true
                    )}
                  >
                    <CheckCheck /> 全选当前
                  </Button>
                  <Button
                    size='sm'
                    variant='ghost'
                    className='h-7'
                    disabled={!selectedRole || totalShown === 0}
                    onClick={() => setMany(
                      visibleModules.flatMap(([, items]) => items),
                      false
                    )}
                  >
                    清空当前
                  </Button>
                </div>
              </div>

              {/* 模块快捷筛选 */}
              <div className='flex flex-wrap gap-1'>
                <button
                  onClick={() => setModuleFilter('__all__')}
                  className={cn(
                    'rounded-full border px-2 py-0.5 text-xs',
                    moduleFilter === '__all__'
                      ? 'border-primary bg-primary/10 text-primary'
                      : 'hover:bg-muted'
                  )}
                >
                  全部
                </button>
                {modules.map(([name, items]) => (
                  <button
                    key={name}
                    onClick={() =>
                      setModuleFilter(moduleFilter === name ? '__all__' : name)
                    }
                    className={cn(
                      'rounded-full border px-2 py-0.5 text-xs',
                      moduleFilter === name
                        ? 'border-primary bg-primary/10 text-primary'
                        : 'hover:bg-muted'
                    )}
                  >
                    {moduleLabel(name)}
                    <span className='ms-1 opacity-60'>{items.length}</span>
                  </button>
                ))}
              </div>
            </div>

            <div className='min-h-0 flex-1 overflow-y-auto p-3'>
              {!selectedRole ? (
                <div className='flex h-full items-center justify-center text-sm text-muted-foreground'>
                  请选择左侧角色
                </div>
              ) : loadingRole ? (
                <div className='flex h-full items-center justify-center gap-2 text-sm text-muted-foreground'>
                  <Loader2 className='size-4 animate-spin' /> 加载权限…
                </div>
              ) : visibleModules.length === 0 ? (
                <div className='flex h-full items-center justify-center text-sm text-muted-foreground'>
                  没有匹配的权限
                </div>
              ) : (
                <div className='space-y-4'>
                  {visibleModules.map(([name, items]) => {
                    const allChecked = items.every((p) => granted.has(p.Id))
                    const selected = items.filter((p) => granted.has(p.Id)).length
                    return (
                      <div key={name}>
                        <div className='mb-1.5 flex items-center gap-2'>
                          <span className='text-sm font-medium'>
                            {moduleLabel(name)}
                          </span>
                          <Badge variant='secondary' className='font-normal'>
                            {selected}/{items.length}
                          </Badge>
                          <Button
                            variant='ghost'
                            size='sm'
                            className='ms-auto h-6 px-2 text-xs'
                            onClick={() => setMany(items, !allChecked)}
                          >
                            {allChecked ? '全不选' : '全选'}
                          </Button>
                        </div>
                        <div className='grid gap-1.5 sm:grid-cols-2 xl:grid-cols-3'>
                          {items.map((p) => (
                            <label
                              key={p.Id}
                              className={cn(
                                'flex cursor-pointer items-start gap-2 rounded-md border p-2 text-sm transition-colors',
                                granted.has(p.Id)
                                  ? 'border-primary/40 bg-primary/5'
                                  : 'hover:bg-muted/50'
                              )}
                            >
                              <Checkbox
                                checked={granted.has(p.Id)}
                                onCheckedChange={() => toggle(p.Id)}
                                className='mt-0.5'
                              />
                              <span className='min-w-0'>
                                <span className='block truncate font-medium'>
                                  {p.Name}
                                </span>
                                <span className='block truncate font-mono text-[10px] text-muted-foreground'>
                                  {p.Code}
                                </span>
                              </span>
                            </label>
                          ))}
                        </div>
                      </div>
                    )
                  })}
                </div>
              )}
            </div>
          </section>
        </div>
      </Main>

      <RoleDialog
        key={editing?.id ?? 'new'}
        open={dialogOpen}
        onOpenChange={setDialogOpen}
        role={editing}
        onSuccess={reloadRoles}
      />

      <ConfirmDialog
        open={!!deleteTarget}
        onOpenChange={(open) => !open && setDeleteTarget(null)}
        title='删除角色'
        desc={`确定删除角色「${deleteTarget?.name ?? ''}」吗？已授予该角色的用户会失去对应权限。`}
        confirmText='删除'
        destructive
        handleConfirm={async () => {
          if (!deleteTarget) return
          try {
            await deleteRole(deleteTarget.id)
            toast.success('角色已删除')
            if (selectedRole?.id === deleteTarget.id) setSelectedRole(null)
            setDeleteTarget(null)
            await reloadRoles()
          } catch (error) {
            toast.error(error instanceof Error ? error.message : '删除失败')
          }
        }}
      />
    </>
  )
}

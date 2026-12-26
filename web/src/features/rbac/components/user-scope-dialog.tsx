import { useCallback, useEffect, useState } from 'react'
import { Loader2, ShieldCheck, X } from 'lucide-react'
import { toast } from 'sonner'
import {
  assignScopedRole,
  listRoles,
  listUserScopes,
  removeScopedRole,
  type Role,
  type ScopeBinding,
  type UserRow,
} from '@/api/rbac'
import {
  listOrganizations,
  listProjects,
  type Organization,
  type Project,
} from '@/api/project'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Checkbox } from '@/components/ui/checkbox'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { Separator } from '@/components/ui/separator'
import { FormDialog } from '@/components/form-dialog'
import { compatibleScopesForScopeType, scopeLabel } from '../scope'

type ScopeOption = {
  key: string
  scopeType: 'organization' | 'project'
  scopeId: number
  label: string
  hint: string
}

/** 给某个用户按作用域授权：组织 / 项目 */
export function UserScopeDialog({
  user,
  onOpenChange,
}: {
  user: UserRow | null
  onOpenChange: (open: boolean) => void
}) {
  const [bindings, setBindings] = useState<ScopeBinding[]>([])
  const [scopes, setScopes] = useState<ScopeOption[]>([])
  const [roles, setRoles] = useState<Role[]>([])
  const [scopeKey, setScopeKey] = useState('')
  const [selected, setSelected] = useState<number[]>([])
  const [loading, setLoading] = useState(false)
  const [saving, setSaving] = useState(false)

  const loadBindings = useCallback(async (userId: number) => {
    setBindings((await listUserScopes(userId)) ?? [])
  }, [])

  useEffect(() => {
    if (!user) return
    const timer = setTimeout(async () => {
      setLoading(true)
      try {
        const [orgRes, projectRes, roleRes] = await Promise.all([
          listOrganizations({ Page: 1, PageSize: 200 }),
          listProjects({ Page: 1, PageSize: 200 }),
          listRoles({ Page: 1, PageSize: 200 }),
        ])
        const orgOptions: ScopeOption[] = (orgRes.data ?? []).map((o: Organization) => ({
          key: `organization:${o.Id}`,
          scopeType: 'organization',
          scopeId: o.Id,
          label: o.Name,
          hint: '组织',
        }))
        const projectOptions: ScopeOption[] = (projectRes.data ?? []).map(
          (p: Project) => ({
            key: `project:${p.id}`,
            scopeType: 'project',
            scopeId: p.id,
            label: p.name,
            hint: '项目',
          })
        )
        setScopes([...orgOptions, ...projectOptions])
        setRoles(roleRes.data ?? [])
        await loadBindings(user.id)
      } catch (error) {
        toast.error(error instanceof Error ? error.message : '加载授权信息失败')
      } finally {
        setLoading(false)
      }
    }, 0)
    return () => clearTimeout(timer)
  }, [user, loadBindings])

  const currentScope = scopes.find((s) => s.key === scopeKey) ?? null
  const allowed = compatibleScopesForScopeType(currentScope?.scopeType)
  const availableRoles = roles.filter((r) => allowed.includes(r.scope ?? ''))

  async function grant() {
    if (!user || !currentScope) {
      toast.error('请选择作用域')
      return
    }
    if (!selected.length) {
      toast.error('请选择至少一个角色')
      return
    }
    setSaving(true)
    try {
      await assignScopedRole({
        UserId: user.id,
        ScopeType: currentScope.scopeType,
        ScopeId: currentScope.scopeId,
        RoleIds: selected,
      })
      toast.success('已授予')
      setSelected([])
      await loadBindings(user.id)
    } catch (error) {
      toast.error(error instanceof Error ? error.message : '授予失败')
    } finally {
      setSaving(false)
    }
  }

  async function revoke(binding: ScopeBinding, roleId: number) {
    if (!user) return
    try {
      await removeScopedRole({
        UserId: user.id,
        ScopeType: binding.scopeType as 'organization' | 'project',
        ScopeId: binding.scopeId,
        RoleId: roleId,
      })
      toast.success('已移除')
      await loadBindings(user.id)
    } catch (error) {
      toast.error(error instanceof Error ? error.message : '移除失败')
    }
  }

  return (
    <FormDialog
      open={!!user}
      onOpenChange={onOpenChange}
      title={`${user?.username ?? ''} 的授权`}
      description='每个作用域单独授权；角色作用域与作用域类型不匹配时后端会拒绝。'
      icon={ShieldCheck}
      size='lg'
      footer={
        <>
          <Button variant='outline' onClick={() => onOpenChange(false)}>
            关闭
          </Button>
          <Button
            onClick={() => void grant()}
            disabled={saving || loading || !currentScope}
          >
            授予
          </Button>
        </>
      }
    >
      {loading ? (
        <div className='py-10 text-center text-muted-foreground'>
          <Loader2 className='mx-auto mb-2 size-4 animate-spin' />
          加载中…
        </div>
      ) : (
        <div className='space-y-4'>
          <div>
            <p className='mb-2 text-xs font-medium text-muted-foreground'>
              已授予的作用域
            </p>
            {bindings.length === 0 ? (
              <p className='text-sm text-muted-foreground'>暂无授权</p>
            ) : (
              <div className='space-y-2'>
                {bindings.map((b) => (
                  <div
                    key={`${b.scopeType}:${b.scopeId}`}
                    className='rounded-md border p-2'
                  >
                    <div className='flex items-center gap-2 text-sm'>
                      <span className='font-medium'>{b.scopeName}</span>
                      <Badge variant='outline' className='font-normal'>
                        {scopeLabel(b.scopeType)}
                      </Badge>
                      <span className='text-xs text-muted-foreground'>
                        {b.permissionCodes.length} 项权限
                      </span>
                    </div>
                    <div className='mt-1.5 flex flex-wrap gap-1'>
                      {b.roles.map((r) => (
                        <span
                          key={r.id}
                          className='inline-flex items-center gap-1 rounded bg-secondary px-1.5 py-0.5 text-xs'
                        >
                          {r.name}
                          <button
                            className='text-muted-foreground hover:text-destructive'
                            onClick={() => void revoke(b, r.id)}
                            title='移除该角色'
                          >
                            <X className='size-3' />
                          </button>
                        </span>
                      ))}
                    </div>
                  </div>
                ))}
              </div>
            )}
          </div>

          <Separator />

          <div className='space-y-2'>
            <p className='text-xs font-medium text-muted-foreground'>新增授权</p>
            <Select
              value={scopeKey}
              onValueChange={(v) => {
                setScopeKey(v)
                setSelected([])
              }}
            >
              <SelectTrigger className='w-full'>
                <SelectValue placeholder='选择作用域（组织 / 项目）' />
              </SelectTrigger>
              <SelectContent>
                {scopes.map((s) => (
                  <SelectItem key={s.key} value={s.key}>
                    {s.label} · {s.hint}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>

            {currentScope && (
              <div className='grid gap-1.5 rounded-md border p-2'>
                {availableRoles.length === 0 && (
                  <p className='text-xs text-muted-foreground'>
                    该作用域没有可用的角色（作用域不匹配）
                  </p>
                )}
                {availableRoles.map((role) => (
                  <label
                    key={role.id}
                    className='flex cursor-pointer items-center gap-2 text-sm'
                  >
                    <Checkbox
                      checked={selected.includes(role.id)}
                      onCheckedChange={() =>
                        setSelected((prev) =>
                          prev.includes(role.id)
                            ? prev.filter((i) => i !== role.id)
                            : [...prev, role.id]
                        )
                      }
                    />
                    <span className='font-medium'>{role.name}</span>
                    <span className='font-mono text-xs text-muted-foreground'>
                      {role.code}
                    </span>
                    <Badge variant='outline' className='ms-auto font-normal'>
                      {role.scope || 'organization'}
                    </Badge>
                  </label>
                ))}
              </div>
            )}
          </div>
        </div>
      )}
    </FormDialog>
  )
}

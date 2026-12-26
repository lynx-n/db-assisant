import { useCallback, useEffect, useState } from 'react'
import { Loader2, UserPlus, Users, X } from 'lucide-react'
import { toast } from 'sonner'
import {
  assignScopedRole,
  listOrgMembers,
  listProjectMembers,
  listRoles,
  listUsers,
  removeScopedRole,
  type OrgMember,
  type Role,
  type UserRow,
} from '@/api/rbac'
import { FormDialog } from '@/components/form-dialog'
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
import { compatibleScopesForScopeType, scopeLabel } from '../scope'

type ScopeType = 'organization' | 'project'

/** 任一作用域（租户/组织/项目）的成员与角色管理 */
export function ScopeMembersDialog({
  scopeType,
  scopeId,
  scopeName,
  onOpenChange,
}: {
  scopeType: ScopeType
  scopeId: number | null
  scopeName?: string
  onOpenChange: (open: boolean) => void
}) {
  const [members, setMembers] = useState<OrgMember[]>([])
  const [users, setUsers] = useState<UserRow[]>([])
  const [roles, setRoles] = useState<Role[]>([])
  const [userId, setUserId] = useState('')
  const [selected, setSelected] = useState<number[]>([])
  const [loading, setLoading] = useState(false)
  const [saving, setSaving] = useState(false)

  const loadMembers = useCallback(
    async (id: number) => {
      const data =
        scopeType === 'project'
          ? await listProjectMembers(id)
          : await listOrgMembers(id)
      setMembers((data as OrgMember[]) ?? [])
    },
    [scopeType]
  )

  useEffect(() => {
    if (!scopeId) return
    const timer = setTimeout(async () => {
      setLoading(true)
      try {
        const [userRes, roleRes] = await Promise.all([
          listUsers({ page: 1, pageSize: 200 }),
          listRoles({ Page: 1, PageSize: 200 }),
        ])
        setUsers(userRes.data ?? [])
        setRoles(roleRes.data ?? [])
        await loadMembers(scopeId)
      } catch (error) {
        toast.error(error instanceof Error ? error.message : '加载成员失败')
      } finally {
        setLoading(false)
      }
    }, 0)
    return () => clearTimeout(timer)
  }, [scopeId, loadMembers])

  const allowed = compatibleScopesForScopeType(scopeType)
  const availableRoles = roles.filter((r) => allowed.includes(r.scope ?? ''))

  async function grant() {
    if (!scopeId) return
    if (!userId) {
      toast.error('请选择用户')
      return
    }
    if (!selected.length) {
      toast.error('请选择至少一个角色')
      return
    }
    setSaving(true)
    try {
      await assignScopedRole({
        UserId: Number(userId),
        ScopeType: scopeType,
        ScopeId: scopeId,
        RoleIds: selected,
      })
      toast.success('已添加成员')
      setSelected([])
      setUserId('')
      await loadMembers(scopeId)
    } catch (error) {
      toast.error(error instanceof Error ? error.message : '添加失败')
    } finally {
      setSaving(false)
    }
  }

  async function revoke(member: OrgMember, roleId: number) {
    if (!scopeId) return
    try {
      await removeScopedRole({
        UserId: member.userId,
        ScopeType: scopeType,
        ScopeId: scopeId,
        RoleId: roleId,
      })
      toast.success('已移除角色')
      await loadMembers(scopeId)
    } catch (error) {
      toast.error(error instanceof Error ? error.message : '移除失败')
    }
  }

  return (
    <FormDialog
      open={!!scopeId}
      onOpenChange={onOpenChange}
      title={
        <>
          {scopeName ?? '作用域'} 的成员
          <Badge variant='outline' className='ms-2 align-middle font-normal'>
            {scopeLabel(scopeType)}
          </Badge>
        </>
      }
      description='角色绑定在该作用域上；角色作用域与作用域类型不匹配时会被拒绝。'
      icon={Users}
      size='lg'
      footer={
        <>
          <Button variant='outline' onClick={() => onOpenChange(false)}>
            关闭
          </Button>
          <Button
            onClick={() => void grant()}
            disabled={saving || loading || !userId || !selected.length}
          >
            <UserPlus /> 添加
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
                成员（{members.length}）
              </p>
              {members.length === 0 ? (
                <p className='text-sm text-muted-foreground'>暂无成员</p>
              ) : (
                <div className='space-y-2'>
                  {members.map((m) => (
                    <div
                      key={m.userId}
                      className='flex items-start gap-2 rounded-md border p-2'
                    >
                      <div className='min-w-0 flex-1'>
                        <div className='text-sm font-medium'>
                          {m.displayName || m.username}
                          <span className='ms-1.5 font-mono text-xs text-muted-foreground'>
                            {m.username}
                          </span>
                        </div>
                        <div className='mt-1 flex flex-wrap gap-1'>
                          {m.roles.map((r) => (
                            <span
                              key={r.id}
                              className='inline-flex items-center gap-1 rounded bg-secondary px-1.5 py-0.5 text-xs'
                            >
                              {r.name}
                              <button
                                className='text-muted-foreground hover:text-destructive'
                                title='移除该角色'
                                onClick={() => void revoke(m, r.id)}
                              >
                                <X className='size-3' />
                              </button>
                            </span>
                          ))}
                        </div>
                      </div>
                    </div>
                  ))}
                </div>
              )}
            </div>

            <Separator />

            <div className='space-y-2'>
              <p className='text-xs font-medium text-muted-foreground'>
                添加成员
              </p>
              <div className='grid gap-2 sm:grid-cols-2'>
                <Select value={userId} onValueChange={setUserId}>
                  <SelectTrigger className='h-9 w-full'>
                    <SelectValue placeholder='选择用户' />
                  </SelectTrigger>
                  <SelectContent>
                    {users.map((u) => (
                      <SelectItem key={u.id} value={String(u.id)}>
                        {u.displayName || u.username}（{u.username}）
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
                <div className='text-xs text-muted-foreground sm:self-center'>
                  可选角色 {availableRoles.length} 个（
                  {allowed.filter(Boolean).join(' / ') || '无'}）
                </div>
              </div>

              <div className='grid gap-1.5 rounded-md border p-2 sm:grid-cols-2'>
                {availableRoles.length === 0 && (
                  <p className='text-xs text-muted-foreground'>
                    该作用域没有可用的角色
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
                  </label>
                ))}
              </div>
            </div>
          </div>
        )}

    </FormDialog>
  )
}

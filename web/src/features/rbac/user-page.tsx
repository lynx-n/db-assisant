import { useState } from 'react'
import { Plus } from 'lucide-react'
import { toast } from 'sonner'
import { Header } from '@/components/layout/header'
import { Main } from '@/components/layout/main'
import { ConfirmDialog } from '@/components/confirm-dialog'
import { DataTable } from '@/components/data-table/data-table'
import { Button } from '@/components/ui/button'
import { usePermission } from '@/hooks/use-permission'
import { useListQuery } from '@/hooks/use-list-query'
import {
  deleteUser,
  listUsers,
  updateUser,
  type UserRow,
} from '@/api/rbac'
import { userColumns } from './columns/user-columns'
import { UserCreateDialog } from './components/user-create-dialog'
import { ResetPasswordDialog } from './components/reset-password-dialog'
import { UserScopeDialog } from './components/user-scope-dialog'

export function UserPage() {
  const [keyword, setKeyword] = useState('')
  const [createOpen, setCreateOpen] = useState(false)
  const [scopeTarget, setScopeTarget] = useState<UserRow | null>(null)
  const [resetTarget, setResetTarget] = useState<UserRow | null>(null)
  const [deleteTarget, setDeleteTarget] = useState<UserRow | null>(null)
  const { has } = usePermission()

  const { rows, total, isLoading, pageIndex, pageSize, onPaginationChange, resetPage, reload } =
    useListQuery<UserRow>(
      ({ page, pageSize }) =>
        listUsers({ page, pageSize, username: keyword || undefined }),
      [keyword],
      '获取用户失败'
    )

  async function toggleStatus(user: UserRow) {
    try {
      await updateUser({ id: user.id, status: user.status === 1 ? 0 : 1 })
      toast.success(user.status === 1 ? '已停用' : '已启用')
      reload()
    } catch (error) {
      toast.error(error instanceof Error ? error.message : '操作失败')
    }
  }

  const columns = userColumns({
    onAuthorize: setScopeTarget,
    onToggleStatus: (u) => void toggleStatus(u),
    onResetPassword: setResetTarget,
    onDelete: setDeleteTarget,
    canUpdate: has('user:update'),
    canDelete: has('user:delete'),
  })

  return (
    <>
      <Header fixed />
      <Main>
        <div className='mb-4'>
          <h1 className='text-2xl font-bold tracking-tight'>用户与角色</h1>
          <p className='text-muted-foreground'>
            角色按作用域授予：组织级、项目级，越界授予会被拒绝。
          </p>
        </div>

        <DataTable
          columns={columns}
          data={rows}
          total={total}
          pageIndex={pageIndex}
          pageSize={pageSize}
          isLoading={isLoading}
          keyword={keyword}
          onKeywordChange={(v) => {
            resetPage()
            setKeyword(v)
          }}
          searchPlaceholder='搜索用户名'
          emptyText='暂无用户'
          actions={
            has('user:create') ? (
              <Button size='sm' onClick={() => setCreateOpen(true)}>
                <Plus /> 新建用户
              </Button>
            ) : null
          }
          onPaginationChange={onPaginationChange}
        />
      </Main>

      <UserCreateDialog
        key={createOpen ? 'open' : 'closed'}
        open={createOpen}
        onOpenChange={setCreateOpen}
        onSuccess={reload}
      />

      <UserScopeDialog
        key={`scope-${scopeTarget?.id ?? 'none'}`}
        user={scopeTarget}
        onOpenChange={(open) => !open && setScopeTarget(null)}
      />

      <ResetPasswordDialog
        key={`reset-${resetTarget?.id ?? 'none'}`}
        user={resetTarget}
        onOpenChange={(open) => !open && setResetTarget(null)}
      />

      <ConfirmDialog
        open={!!deleteTarget}
        onOpenChange={(open) => !open && setDeleteTarget(null)}
        title='删除用户'
        desc={`确定删除用户「${deleteTarget?.username ?? ''}」吗？该用户的角色绑定会一并失效。`}
        confirmText='删除'
        destructive
        handleConfirm={async () => {
          if (!deleteTarget) return
          try {
            await deleteUser(deleteTarget.id)
            toast.success('用户已删除')
            setDeleteTarget(null)
            reload()
          } catch (error) {
            toast.error(error instanceof Error ? error.message : '删除失败')
          }
        }}
      />
    </>
  )
}

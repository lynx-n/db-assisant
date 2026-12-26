import { useMemo, useState } from 'react'
import { Plus } from 'lucide-react'
import { toast } from 'sonner'
import { Header } from '@/components/layout/header'
import { Main } from '@/components/layout/main'
import { ConfirmDialog } from '@/components/confirm-dialog'
import { DataTable } from '@/components/data-table/data-table'
import { Button } from '@/components/ui/button'
import { usePermission } from '@/hooks/use-permission'
import { useListQuery } from '@/hooks/use-list-query'
import { deleteOrganization } from '@/api/rbac'
import { listOrganizations, type Organization } from '@/api/project'
import { orgColumns } from './columns/org-columns'
import { OrgDialog } from './components/org-dialog'
import { ScopeMembersDialog } from './components/scope-members-dialog'

export function OrgPage() {
  const [keyword, setKeyword] = useState('')
  const [editing, setEditing] = useState<Organization | null>(null)
  const [dialogOpen, setDialogOpen] = useState(false)
  const [deleteTarget, setDeleteTarget] = useState<Organization | null>(null)
  const [memberTarget, setMemberTarget] = useState<Organization | null>(null)
  const { has } = usePermission()

  const { rows, total, isLoading, pageIndex, pageSize, onPaginationChange, resetPage, reload } =
    useListQuery<Organization>(
      ({ page, pageSize }) =>
        listOrganizations({
          Page: page,
          PageSize: pageSize,
          Name: keyword || undefined,
        }),
      [keyword],
      '获取组织失败'
    )

  const nameById = useMemo(() => {
    const map = new Map<number, string>()
    rows.forEach((r) => map.set(r.Id, r.Name))
    return map
  }, [rows])

  const columns = orgColumns({
    parentName: (id) => nameById.get(id),
    onMembers: setMemberTarget,
    onEdit: (o) => {
      setEditing(o)
      setDialogOpen(true)
    },
    onDelete: setDeleteTarget,
    canUpdate: has('org:update'),
    canDelete: has('org:delete'),
  })

  return (
    <>
      <Header fixed />
      <Main>
        <div className='mb-4'>
          <h1 className='text-2xl font-bold tracking-tight'>组织管理</h1>
          <p className='text-muted-foreground'>
            组织是人员与权限的骨架，可多层嵌套；项目独立管理，不在这棵树里。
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
          searchPlaceholder='搜索名称'
          emptyText='还没有组织'
          actions={
            has('org:create') ? (
              <Button
                size='sm'
                onClick={() => {
                  setEditing(null)
                  setDialogOpen(true)
                }}
              >
                <Plus /> 新建组织
              </Button>
            ) : null
          }
          onPaginationChange={onPaginationChange}
        />
      </Main>

      <OrgDialog
        key={editing?.Id ?? 'new'}
        open={dialogOpen}
        onOpenChange={setDialogOpen}
        org={editing}
        onSuccess={reload}
      />

      <ScopeMembersDialog
        scopeType='organization'
        scopeId={memberTarget?.Id ?? null}
        scopeName={memberTarget?.Name}
        onOpenChange={(open: boolean) => !open && setMemberTarget(null)}
      />

      <ConfirmDialog
        open={!!deleteTarget}
        onOpenChange={(open) => !open && setDeleteTarget(null)}
        title='删除组织'
        desc={`确定删除「${deleteTarget?.Name ?? ''}」吗？其下的子组织需要先处理。`}
        confirmText='删除'
        destructive
        handleConfirm={async () => {
          if (!deleteTarget) return
          try {
            await deleteOrganization(deleteTarget.Id)
            toast.success('已删除')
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

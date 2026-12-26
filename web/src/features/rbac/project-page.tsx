import { useEffect, useState } from 'react'
import { Plus } from 'lucide-react'
import { toast } from 'sonner'
import { Header } from '@/components/layout/header'
import { Main } from '@/components/layout/main'
import { ConfirmDialog } from '@/components/confirm-dialog'
import { DataTable } from '@/components/data-table/data-table'
import { Button } from '@/components/ui/button'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { usePermission } from '@/hooks/use-permission'
import { useListQuery } from '@/hooks/use-list-query'
import {
  PROJECT_STATUS_LABEL,
  deleteProject,
  listOrganizations,
  listProjects,
  type Organization,
  type Project,
} from '@/api/project'
import { projectColumns } from './columns/project-columns'
import { ProjectDialog } from './components/project-dialog'
import { ScopeMembersDialog } from './components/scope-members-dialog'

const STATUS_OPTIONS = Object.entries(PROJECT_STATUS_LABEL).map(
  ([value, label]) => ({ value, label })
)

export function ProjectPage() {
  const [keyword, setKeyword] = useState('')
  const [status, setStatus] = useState('')
  const [orgs, setOrgs] = useState<Organization[]>([])
  const [editing, setEditing] = useState<Project | null>(null)
  const [dialogOpen, setDialogOpen] = useState(false)
  const [deleteTarget, setDeleteTarget] = useState<Project | null>(null)
  const [memberTarget, setMemberTarget] = useState<Project | null>(null)
  const { has } = usePermission()

  const { rows, total, isLoading, pageIndex, pageSize, onPaginationChange, resetPage, reload } =
    useListQuery<Project>(
      ({ page, pageSize }) =>
        listProjects({
          Page: page,
          PageSize: pageSize,
          Name: keyword || undefined,
          Status: status || undefined,
        }),
      [keyword, status],
      '获取项目失败'
    )

  useEffect(() => {
    const timer = setTimeout(async () => {
      try {
        const res = await listOrganizations({ Page: 1, PageSize: 200 })
        setOrgs(res.data ?? [])
      } catch {
        setOrgs([])
      }
    }, 0)
    return () => clearTimeout(timer)
  }, [])

  const orgName = (id: number) => orgs.find((o) => o.Id === id)?.Name ?? `#${id}`

  const columns = projectColumns({
    orgName,
    onMembers: setMemberTarget,
    onEdit: (p) => {
      setEditing(p)
      setDialogOpen(true)
    },
    onDelete: setDeleteTarget,
    canUpdate: has('project:update'),
    canDelete: has('project:delete'),
  })

  return (
    <>
      <Header fixed />
      <Main>
        <div className='mb-4'>
          <h1 className='text-2xl font-bold tracking-tight'>项目管理</h1>
          <p className='text-muted-foreground'>
            项目独立于组织树，归属某个组织；实例、变更、权限都以项目为单位。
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
          searchPlaceholder='搜索项目名称'
          emptyText='还没有项目'
          toolbarExtra={
            <Select
              value={status || 'all'}
              onValueChange={(v) => {
                resetPage()
                setStatus(v === 'all' ? '' : v)
              }}
            >
              <SelectTrigger className='h-8 w-32'>
                <SelectValue placeholder='状态' />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value='all'>全部状态</SelectItem>
                {STATUS_OPTIONS.map((o) => (
                  <SelectItem key={o.value} value={o.value}>
                    {o.label}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
          }
          actions={
            has('project:create') ? (
              <Button
                size='sm'
                onClick={() => {
                  setEditing(null)
                  setDialogOpen(true)
                }}
              >
                <Plus /> 新建项目
              </Button>
            ) : null
          }
          onPaginationChange={onPaginationChange}
        />
      </Main>

      <ProjectDialog
        key={editing?.id ?? 'new'}
        open={dialogOpen}
        onOpenChange={setDialogOpen}
        project={editing}
        orgs={orgs}
        onSuccess={reload}
      />

      <ScopeMembersDialog
        scopeType='project'
        scopeId={memberTarget?.id ?? null}
        scopeName={memberTarget?.name}
        onOpenChange={(open: boolean) => !open && setMemberTarget(null)}
      />

      <ConfirmDialog
        open={!!deleteTarget}
        onOpenChange={(open) => !open && setDeleteTarget(null)}
        title='删除项目'
        desc={`确定删除「${deleteTarget?.name ?? ''}」吗？项目下的资源归属会保留，但将无法再按项目授权。`}
        confirmText='删除'
        destructive
        handleConfirm={async () => {
          if (!deleteTarget) return
          try {
            await deleteProject(deleteTarget.id)
            toast.success('项目已删除')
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

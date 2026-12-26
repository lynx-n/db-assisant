import { useCallback, useEffect, useMemo, useState } from 'react'
import { Link2, Play, Plus, RefreshCw, Trash2 } from 'lucide-react'
import { toast } from 'sonner'
import { Header } from '@/components/layout/header'
import { Main } from '@/components/layout/main'
import { DataTable } from '@/components/data-table/data-table'
import { ConfirmDialog } from '@/components/confirm-dialog'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { useListQuery } from '@/hooks/use-list-query'
import { fmtDateTime } from '@/lib/format'
import { cn } from '@/lib/utils'
import {
  deleteScheduledJob,
  listScheduledJobHandlers,
  listScheduledJobs,
  runScheduledJob,
  updateScheduledJob,
  type ScheduledJob,
  type ScheduledJobInput,
} from './api'
import { JobFormDialog } from './job-form-dialog'
import { JobRunsDialog } from './job-runs-dialog'

const STATUS_LABEL: Record<string, string> = {
  PENDING: '待执行',
  RUNNING: '执行中',
  SUCCEEDED: '成功',
  FAILED: '失败',
  SKIPPED: '跳过',
}

const STATUS_CLASS: Record<string, string> = {
  SUCCEEDED:
    'border-emerald-500/30 bg-emerald-500/10 text-emerald-700 dark:text-emerald-400',
  RUNNING: 'border-sky-500/30 bg-sky-500/10 text-sky-700 dark:text-sky-400',
  FAILED: 'border-destructive/30 bg-destructive/10 text-destructive',
  SKIPPED: 'border-amber-500/30 bg-amber-500/10 text-amber-700 dark:text-amber-400',
  PENDING: 'border-slate-500/30 bg-slate-500/10 text-slate-600',
}

function toInput(job: ScheduledJob): ScheduledJobInput {
  return {
    name: job.name,
    handlerKey: job.handlerKey,
    cronExpr: job.cronExpr,
    timezone: job.timezone,
    payload: job.payload ?? {},
    enabled: job.enabled,
    timeoutSeconds: job.timeoutSeconds,
    maxRetries: job.maxRetries,
    concurrencyPolicy: job.concurrencyPolicy,
  }
}

export function ScheduledJobs() {
  const [handlers, setHandlers] = useState<string[]>([])
  const [formOpen, setFormOpen] = useState(false)
  const [editJob, setEditJob] = useState<ScheduledJob | null>(null)
  const [runsJob, setRunsJob] = useState<ScheduledJob | null>(null)
  const [deleteTarget, setDeleteTarget] = useState<ScheduledJob | null>(null)

  const fetchJobs = useCallback(
    ({ page, pageSize }: { page: number; pageSize: number }) =>
      listScheduledJobs({ page, pageSize }),
    []
  )
  const {
    rows,
    total,
    isLoading,
    pageIndex,
    pageSize,
    onPaginationChange,
    resetPage,
    reload,
  } = useListQuery(fetchJobs, [])

  useEffect(() => {
    const timer = window.setTimeout(() => {
      listScheduledJobHandlers()
        .then(setHandlers)
        .catch((error: unknown) => {
          toast.error(
            error instanceof Error ? error.message : '获取任务处理器失败'
          )
        })
    }, 0)
    return () => window.clearTimeout(timer)
  }, [])

  const columns = useMemo(
    () => [
      {
        accessorKey: 'name',
        header: '任务名称',
        cell: ({ row }: { row: { original: ScheduledJob } }) => (
          <span className='font-medium'>{row.original.name}</span>
        ),
      },
      {
        accessorKey: 'handlerKey',
        header: '处理器',
        cell: ({ row }: { row: { original: ScheduledJob } }) => (
          <span className='font-mono text-xs'>{row.original.handlerKey}</span>
        ),
      },
      {
        accessorKey: 'cronExpr',
        header: 'cron',
        cell: ({ row }: { row: { original: ScheduledJob } }) => (
          <span className='font-mono text-xs'>{row.original.cronExpr}</span>
        ),
      },
      {
        accessorKey: 'enabled',
        header: '状态',
        cell: ({ row }: { row: { original: ScheduledJob } }) => (
          <Button
            variant='link'
            size='sm'
            className='h-auto p-0'
            onClick={async () => {
              try {
                await updateScheduledJob(row.original.id, {
                  ...toInput(row.original),
                  enabled: !row.original.enabled,
                })
                toast.success(row.original.enabled ? '任务已停用' : '任务已启用')
                reload()
              } catch (error) {
                toast.error(
                  error instanceof Error ? error.message : '更新任务失败'
                )
              }
            }}
          >
            <Badge
              variant='outline'
              className={cn(
                'font-normal',
                row.original.enabled
                  ? 'border-emerald-500/30 bg-emerald-500/10 text-emerald-700'
                  : 'border-slate-500/30 bg-slate-500/10 text-slate-600'
              )}
            >
              {row.original.enabled ? '已启用' : '已停用'}
            </Badge>
          </Button>
        ),
      },
      {
        accessorKey: 'lastStatus',
        header: '上次结果',
        cell: ({ row }: { row: { original: ScheduledJob } }) => (
          <Badge
            variant='outline'
            className={cn(
              'font-normal',
              STATUS_CLASS[row.original.lastStatus]
            )}
          >
            {STATUS_LABEL[row.original.lastStatus] ?? row.original.lastStatus}
          </Badge>
        ),
      },
      {
        accessorKey: 'nextRunAt',
        header: '下次执行',
        cell: ({ row }: { row: { original: ScheduledJob } }) => (
          <span className='text-xs text-muted-foreground'>
            {row.original.nextRunAt
              ? fmtDateTime(row.original.nextRunAt)
              : '—'}
          </span>
        ),
      },
      {
        id: 'actions',
        header: '',
        cell: ({ row }: { row: { original: ScheduledJob } }) => (
          <div className='flex items-center justify-end gap-1'>
            <Button
              variant='ghost'
              size='sm'
              className='h-auto p-1'
              title='立即执行'
              onClick={async () => {
                try {
                  await runScheduledJob(row.original.id)
                  toast.success('任务已提交执行')
                  reload()
                } catch (error) {
                  toast.error(
                    error instanceof Error ? error.message : '执行任务失败'
                  )
                }
              }}
            >
              <Play className='size-3.5' />
            </Button>
            <Button
              variant='ghost'
              size='sm'
              className='h-auto p-1'
              title='执行记录'
              onClick={() => setRunsJob(row.original)}
            >
              <Link2 className='size-3.5' />
            </Button>
            <Button
              variant='link'
              size='sm'
              className='h-auto p-0'
              onClick={() => {
                setEditJob(row.original)
                setFormOpen(true)
              }}
            >
              编辑
            </Button>
            <Button
              variant='ghost'
              size='sm'
              className='h-auto p-1 text-destructive'
              title='删除任务'
              onClick={() => setDeleteTarget(row.original)}
            >
              <Trash2 className='size-3.5' />
            </Button>
          </div>
        ),
      },
    ],
    [reload]
  )

  return (
    <>
      <Header fixed />
      <Main>
        <div className='mb-4'>
          <h1 className='text-2xl font-bold tracking-tight'>定时任务</h1>
          <p className='text-muted-foreground'>
            平台管理面任务，支持 cron 表达式、启停、立即执行和执行历史。租户不可见。
          </p>
        </div>
        <DataTable
          columns={columns}
          data={rows}
          total={total}
          pageIndex={pageIndex}
          pageSize={pageSize}
          isLoading={isLoading}
          emptyText='还没有定时任务'
          actions={
            <div className='flex items-center gap-2'>
              <Button variant='outline' size='sm' onClick={() => reload()}>
                <RefreshCw /> 刷新
              </Button>
              <Button
                size='sm'
                onClick={() => {
                  setEditJob(null)
                  setFormOpen(true)
                }}
              >
                <Plus /> 新建任务
              </Button>
            </div>
          }
          onPaginationChange={onPaginationChange}
        />
      </Main>

      {formOpen && (
        <JobFormDialog
          key={editJob?.id ?? 'new'}
          job={editJob}
          handlers={handlers}
          onOpenChange={(open) => {
            if (!open) {
              setFormOpen(false)
              setEditJob(null)
            }
          }}
          onSaved={() => {
            resetPage()
            reload()
          }}
        />
      )}

      {runsJob && (
        <JobRunsDialog
          job={runsJob}
          onOpenChange={(open) => !open && setRunsJob(null)}
        />
      )}

      <ConfirmDialog
        open={!!deleteTarget}
        onOpenChange={(open) => !open && setDeleteTarget(null)}
        title='删除定时任务'
        desc={`确定删除「${deleteTarget?.name ?? ''}」及其执行记录吗？`}
        confirmText='删除'
        destructive
        handleConfirm={async () => {
          if (!deleteTarget) return
          try {
            await deleteScheduledJob(deleteTarget.id)
            toast.success('任务已删除')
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

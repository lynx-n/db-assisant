import { useCallback, useEffect, useState } from 'react'
import { Link } from '@tanstack/react-router'
import { type ColumnDef, type ColumnFiltersState } from '@tanstack/react-table'
import { BookOpen, Plus } from 'lucide-react'
import { toast } from 'sonner'
import { Header } from '@/components/layout/header'
import { Main } from '@/components/layout/main'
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
import { useTablePagination } from '@/hooks/use-table-pagination'
import { fmtDateTime, humanizeSize } from '@/lib/format'
import { listAuditTasks, stashAuditTask, type AuditTask } from './api'
import { TASK_STATUS_OPTIONS } from './task-status'
import { TaskStatusBadge } from './components/badges'
import { AuditRulesDialog } from './components/audit-rules-dialog'
import { ChangeCreateDialog } from './components/change-create-dialog'

const DATE_RANGE_OPTIONS = [
  { label: '全部时间', value: 'all' },
  { label: '近 7 天', value: '7d' },
  { label: '近 30 天', value: '30d' },
  { label: '近 90 天', value: '90d' },
]

function startDateForRange(range: string) {
  if (range === 'all') return undefined
  const days = range === '7d' ? 7 : range === '30d' ? 30 : 90
  const date = new Date()
  date.setHours(0, 0, 0, 0)
  date.setDate(date.getDate() - (days - 1))
  const pad = (value: number) => String(value).padStart(2, '0')
  return `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())}`
}

/** 概览只显示 月-日 时:分，完整时间放 title */
function shortDateTime(value?: string) {
  if (!value) return '—'
  return value.slice(5, 16).replace('T', ' ')
}

export function OnlineChange() {
  const { has } = usePermission()
  const [rows, setRows] = useState<AuditTask[]>([])
  const [total, setTotal] = useState(0)
  const { page, pageSize, pageIndex, onPaginationChange, resetPage } =
    useTablePagination()
  const [filters, setFilters] = useState<ColumnFiltersState>([])
  const [keyword, setKeyword] = useState('')
  const [dateRange, setDateRange] = useState('all')
  const [isLoading, setIsLoading] = useState(false)
  const [dialogOpen, setDialogOpen] = useState(false)
  const [rulesOpen, setRulesOpen] = useState(false)

  const fetchData = useCallback(async () => {
    setIsLoading(true)
    try {
      const statusValue = filters.find((f) => f.id === 'taskStatus')?.value
      const taskStatus = Array.isArray(statusValue)
        ? statusValue.map(String).join(',')
        : statusValue
          ? String(statusValue)
          : undefined
      const res = await listAuditTasks({
        pageNum: page,
        pageSize,
        keyword: keyword.trim() || undefined,
        taskStatus,
        startDate: startDateForRange(dateRange),
      })
      setRows(res.data)
      setTotal(res.total)
    } catch (error) {
      setRows([])
      setTotal(0)
      toast.error(error instanceof Error ? error.message : '获取变更列表失败')
    } finally {
      setIsLoading(false)
    }
  }, [page, pageSize, filters, keyword, dateRange])

  useEffect(() => {
    const timer = setTimeout(fetchData, 200)
    return () => clearTimeout(timer)
  }, [fetchData])

  const columns: ColumnDef<AuditTask>[] = [
    {
      accessorKey: 'title',
      header: '变更标题',
      cell: ({ row }) => (
        <div className='min-w-0'>
          <Link
            to='/changes/online/$id'
            params={{ id: row.original.id }}
            onClick={() => stashAuditTask(row.original)}
            className='block truncate font-medium hover:underline'
            title={row.original.title || '未命名'}
          >
            {row.original.title || '未命名'}
          </Link>
          {row.original.remark && row.original.remark.trim() !== (row.original.title || '').trim() && (
            <div
              className='truncate text-[11px] text-muted-foreground'
              title={row.original.remark}
            >
              {row.original.remark}
            </div>
          )}
        </div>
      ),
    },
    {
      id: 'instance',
      header: '实例 / 库',
      cell: ({ row }) => (
        <div className='min-w-0'>
          <div className='flex min-w-0 items-center gap-1.5'>
            <span className='truncate' title={row.original.instanceName}>
              {row.original.instanceName || '—'}
            </span>
            {row.original.dbType && (
              <span className='shrink-0 rounded bg-muted px-1 text-[10px] text-muted-foreground'>
                {row.original.dbType}
              </span>
            )}
          </div>
          <div
            className='truncate font-mono text-xs text-muted-foreground'
            title={row.original.schemaName}
          >
            {row.original.schemaName || '—'}
          </div>
        </div>
      ),
    },
    {
      id: 'file',
      header: '脚本',
      cell: ({ row }) => (
        <div className='min-w-0'>
          <div
            className='truncate font-mono text-xs'
            title={row.original.fileName}
          >
            {row.original.fileName || '—'}
          </div>
          <div className='text-[10px] text-muted-foreground'>
            {humanizeSize(row.original.fileSize)}
          </div>
        </div>
      ),
    },
    {
      id: 'taskStatus',
      header: '任务状态',
      cell: ({ row }) => (
        <TaskStatusBadge
          auditStatus={row.original.auditStatus}
          executionStatus={row.original.executionStatus}
        />
      ),
    },
    {
      accessorKey: 'createdBy',
      header: '创建人',
      cell: ({ row }) => (
        <span className='truncate text-xs' title={row.original.createdBy}>
          {row.original.createdBy || '—'}
        </span>
      ),
    },
    {
      accessorKey: 'createdTime',
      header: '创建时间',
      cell: ({ row }) => (
        <span
          className='whitespace-nowrap text-xs text-muted-foreground'
          title={fmtDateTime(row.original.createdTime)}
        >
          {shortDateTime(row.original.createdTime)}
        </span>
      ),
    },
    {
      id: 'actions',
      header: '操作',
      cell: ({ row }) => (
        <Button variant='link' size='sm' className='h-auto p-0' asChild>
          <Link
            to='/changes/online/$id'
            params={{ id: row.original.id }}
            onClick={() => stashAuditTask(row.original)}
          >
            详情
          </Link>
        </Button>
      ),
    },
  ]

  return (
    <>
      <Header fixed />
      <Main>
        <div className='mb-4'>
          <h1 className='text-2xl font-bold tracking-tight'>在线变更</h1>
          <p className='text-muted-foreground'>
            提交 SQL 变更，经规则审核后在目标实例执行。
          </p>
        </div>

        <DataTable
          columns={columns}
          data={rows}
          total={total}
          pageIndex={pageIndex}
          pageSize={pageSize}
          isLoading={isLoading}
          emptyText={
            has('change:write')
              ? '还没有变更任务，点击「新建变更」创建'
              : '还没有变更任务'
          }
          keyword={keyword}
          onKeywordChange={(value) => {
            resetPage()
            setKeyword(value)
          }}
          searchPlaceholder='搜索标题 / 实例 / 库 / 脚本 / 创建人'
          filters={[
            {
              columnId: 'taskStatus',
              title: '任务状态',
              options: TASK_STATUS_OPTIONS,
            },
          ]}
          toolbarExtra={
            <Select
              value={dateRange}
              onValueChange={(value) => {
                resetPage()
                setDateRange(value)
              }}
            >
              <SelectTrigger
                className='h-8 w-32'
                aria-label='提交时间范围'
              >
                <SelectValue />
              </SelectTrigger>
              <SelectContent>
                {DATE_RANGE_OPTIONS.map((option) => (
                  <SelectItem key={option.value} value={option.value}>
                    {option.label}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
          }
          tableClassName='text-xs'
          columnWidths={{
            title: '25%',
            instance: '22%',
            file: '18%',
            taskStatus: '10%',
            createdBy: '7%',
            createdTime: '11%',
            actions: '7%',
          }}
          onFiltersChange={(next) => {
            resetPage()
            setFilters(next)
          }}
          actions={
            <div className='flex gap-2'>
              <Button
                size='sm'
                variant='outline'
                onClick={() => setRulesOpen(true)}
              >
                <BookOpen /> 审核规则
              </Button>
              {has('change:write') ? (
                <Button size='sm' onClick={() => setDialogOpen(true)}>
                  <Plus /> 新建变更
                </Button>
              ) : null}
            </div>
          }
          onPaginationChange={onPaginationChange}
        />
      </Main>

      <ChangeCreateDialog
        open={dialogOpen}
        onOpenChange={setDialogOpen}
        onSuccess={fetchData}
      />

      <AuditRulesDialog open={rulesOpen} onOpenChange={setRulesOpen} />
    </>
  )
}

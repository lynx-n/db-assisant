import { type ColumnDef } from '@tanstack/react-table'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { cn } from '@/lib/utils'
import { fmtDateTime } from '@/lib/format'
import type { AuditLog } from '../api'

const PLANE_LABEL: Record<string, string> = { admin: '管理面', tenant: '租户面' }

const RESULT_LABEL: Record<string, string> = { success: '成功', failed: '失败' }

function shortTime(value?: string) {
  if (!value) return '—'
  return fmtDateTime(value).slice(5)
}

export function buildAuditLogColumns(
  isAdmin: boolean,
  onView: (log: AuditLog) => void
): ColumnDef<AuditLog>[] {
  const columns: ColumnDef<AuditLog>[] = [
    {
      accessorKey: 'createdAt',
      header: '时间',
      cell: ({ row }) => (
        <span
          className='text-xs whitespace-nowrap text-muted-foreground'
          title={fmtDateTime(row.original.createdAt)}
        >
          {shortTime(row.original.createdAt)}
        </span>
      ),
    },
  ]

  if (isAdmin) {
    columns.push({
      accessorKey: 'plane',
      header: '平面',
      cell: ({ row }) => (
        <Badge variant='outline' className='font-normal'>
          {PLANE_LABEL[row.original.plane] ?? row.original.plane}
        </Badge>
      ),
    })
  }

  columns.push(
    {
      accessorKey: 'actorName',
      header: '操作人',
      cell: ({ row }) => (
        <span className='text-xs'>{row.original.actorName || '—'}</span>
      ),
    },
    {
      accessorKey: 'action',
      header: '操作',
      cell: ({ row }) => (
        <span className='font-mono text-xs'>{row.original.action || '—'}</span>
      ),
    },
    {
      id: 'resource',
      header: '资源',
      accessorFn: (row) =>
        `${row.resourceType ?? ''}${row.resourceId ? `/${row.resourceId}` : ''}`,
      cell: ({ row }) => (
        <span
          className='block max-w-56 truncate font-mono text-xs'
          title={`${row.original.resourceType}/${row.original.resourceId}`}
        >
          {row.original.resourceType || '—'}
          {row.original.resourceId ? (
            <span className='text-muted-foreground'>
              /{row.original.resourceId}
            </span>
          ) : null}
        </span>
      ),
    },
    {
      accessorKey: 'result',
      header: '结果',
      cell: ({ row }) => (
        <Badge
          variant='outline'
          className={cn(
            'font-normal',
            row.original.result === 'success'
              ? 'border-emerald-500/30 bg-emerald-500/10 text-emerald-700 dark:text-emerald-400'
              : 'border-destructive/30 bg-destructive/10 text-destructive'
          )}
        >
          {RESULT_LABEL[row.original.result] ?? row.original.result}
          {row.original.statusCode ? ` ${row.original.statusCode}` : ''}
        </Badge>
      ),
    },
    {
      accessorKey: 'path',
      header: '路径',
      cell: ({ row }) => (
        <span
          className='block max-w-64 truncate font-mono text-[11px] text-muted-foreground'
          title={`${row.original.method} ${row.original.path}`}
        >
          <span className='text-foreground'>{row.original.method}</span>{' '}
          {row.original.path || '—'}
        </span>
      ),
    },
    {
      accessorKey: 'durationMs',
      header: '耗时',
      cell: ({ row }) => (
        <span className='tabular-nums text-xs text-muted-foreground'>
          {row.original.durationMs != null ? `${row.original.durationMs} ms` : '—'}
        </span>
      ),
    },
    {
      accessorKey: 'ip',
      header: '来源 IP',
      cell: ({ row }) => (
        <span className='font-mono text-xs text-muted-foreground'>
          {row.original.ip || '—'}
        </span>
      ),
    },
    {
      id: 'actions',
      header: '',
      cell: ({ row }) => (
        <Button
          variant='link'
          size='sm'
          className='h-auto p-0'
          onClick={() => onView(row.original)}
        >
          详情
        </Button>
      ),
    },
    // ---- 默认隐藏 ----
    {
      accessorKey: 'traceId',
      header: 'Trace ID',
      cell: ({ row }) => (
        <span className='font-mono text-[10px]'>{row.original.traceId || '—'}</span>
      ),
    },
    {
      accessorKey: 'requestId',
      header: 'Request ID',
      cell: ({ row }) => (
        <span className='font-mono text-[10px]'>
          {row.original.requestId || '—'}
        </span>
      ),
    },
    {
      accessorKey: 'userAgent',
      header: 'User-Agent',
      cell: ({ row }) => (
        <span className='block max-w-64 truncate text-[11px] text-muted-foreground'>
          {row.original.userAgent || '—'}
        </span>
      ),
    },
    {
      accessorKey: 'detailJson',
      header: '详情 JSON',
      cell: ({ row }) => (
        <span className='block max-w-64 truncate font-mono text-[10px] text-muted-foreground'>
          {row.original.detailJson || '—'}
        </span>
      ),
    }
  )

  return columns
}

export const AUDIT_LOG_HIDDEN_COLUMNS = [
  'traceId',
  'requestId',
  'userAgent',
  'detailJson',
]

export const AUDIT_LOG_COLUMN_WIDTHS: Record<string, string> = {
  createdAt: '12%',
  plane: '6%',
  actorName: '8%',
  action: '12%',
  resource: '14%',
  result: '7%',
  path: '16%',
  durationMs: '6%',
  ip: '8%',
  actions: '6%',
}

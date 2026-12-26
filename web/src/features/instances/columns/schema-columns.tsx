import { type ColumnDef } from '@tanstack/react-table'
import { Trash2 } from 'lucide-react'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import type { Schema } from '../api'
import { fmtTime, humanizeSize } from '../components/shared'

function shortTime(value?: string) {
  if (!value) return '—'
  return value.slice(5, 16).replace('T', ' ')
}

export function buildSchemaColumns(
  canDelete: boolean,
  onDelete: (schema: Schema) => void
): ColumnDef<Schema>[] {
  return [
    {
      accessorKey: 'schemaName',
      header: 'Schema 名称',
      cell: ({ row }) => (
        <span className='font-medium'>{row.original.schemaName || '—'}</span>
      ),
    },
    {
      accessorKey: 'charset',
      header: '字符集',
      cell: ({ row }) => (
        <Badge variant='outline' className='font-mono text-[10px] font-normal'>
          {row.original.charset || '—'}
        </Badge>
      ),
    },
    {
      accessorKey: 'tables',
      header: '表数量',
      cell: ({ row }) => (
        <span className='tabular-nums'>{row.original.tables ?? 0}</span>
      ),
    },
    {
      accessorKey: 'size',
      header: '空间大小',
      cell: ({ row }) => (
        <span className='tabular-nums' title={row.original.size}>
          {humanizeSize(row.original.size)}
        </span>
      ),
    },
    {
      accessorKey: 'createdTime',
      header: '创建时间',
      cell: ({ row }) => (
        <span
          className='text-xs whitespace-nowrap text-muted-foreground'
          title={fmtTime(row.original.createdTime)}
        >
          {shortTime(row.original.createdTime)}
        </span>
      ),
    },
    {
      id: 'actions',
      header: '',
      cell: ({ row }) =>
        canDelete ? (
          <Button
            variant='ghost'
            size='sm'
            className='h-auto p-1 text-destructive'
            title='删除 Schema'
            onClick={() => onDelete(row.original)}
          >
            <Trash2 className='size-3.5' />
          </Button>
        ) : null,
    },
    // ---- 默认隐藏，可在「列」菜单打开 ----
    {
      accessorKey: 'collation',
      header: '排序规则',
      cell: ({ row }) => (
        <span className='font-mono text-[10px]'>{row.original.collation || '—'}</span>
      ),
    },
    {
      accessorKey: 'updatedTime',
      header: '更新时间',
      cell: ({ row }) => (
        <span className='text-xs text-muted-foreground'>
          {fmtTime(row.original.updatedTime)}
        </span>
      ),
    },
  ]
}

export const SCHEMA_HIDDEN_COLUMNS = ['collation', 'updatedTime']

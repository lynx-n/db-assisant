import { type ColumnDef } from '@tanstack/react-table'
import { Trash2 } from 'lucide-react'
import { PROJECT_STATUS_LABEL, type Project } from '@/api/project'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'

export type ProjectColumnHandlers = {
  orgName: (id: number) => string
  onMembers: (project: Project) => void
  onEdit: (project: Project) => void
  onDelete: (project: Project) => void
  canUpdate: boolean
  canDelete: boolean
}

export function projectColumns({
  orgName,
  onMembers,
  onEdit,
  onDelete,
  canUpdate,
  canDelete,
}: ProjectColumnHandlers): ColumnDef<Project>[] {
  return [
    {
      accessorKey: 'name',
      header: '项目名称',
      cell: ({ row }) => (
        <span className='font-medium'>{row.original.name}</span>
      ),
    },
    {
      accessorKey: 'code',
      header: '编码',
      cell: ({ row }) => (
        <span className='font-mono text-xs'>{row.original.code}</span>
      ),
    },
    {
      id: 'org',
      header: '归属组织',
      cell: ({ row }) => orgName(row.original.organizationId),
    },
    {
      accessorKey: 'status',
      header: '状态',
      cell: ({ row }) => {
        const key = row.original.status
        return (
          <Badge
            variant='outline'
            className={
              key === 'active'
                ? 'border-emerald-500/30 bg-emerald-500/10 text-emerald-700 dark:text-emerald-400'
                : key === 'planning'
                  ? 'border-amber-500/30 bg-amber-500/10 text-amber-700 dark:text-amber-400'
                  : 'font-normal'
            }
          >
            {PROJECT_STATUS_LABEL[key] ?? key}
          </Badge>
        )
      },
    },
    {
      id: 'period',
      header: '起止',
      cell: ({ row }) => (
        <span className='text-xs text-muted-foreground'>
          {row.original.startDate?.slice(0, 10) ?? '—'} ~{' '}
          {row.original.endDate?.slice(0, 10) ?? '—'}
        </span>
      ),
    },
    {
      id: 'actions',
      header: '',
      cell: ({ row }) => (
        <div className='flex items-center gap-1'>
          <Button
            variant='link'
            size='sm'
            className='h-auto p-0'
            onClick={() => onMembers(row.original)}
          >
            成员
          </Button>
          {canUpdate && (
            <Button
              variant='ghost'
              size='sm'
              className='h-auto p-1'
              onClick={() => onEdit(row.original)}
            >
              编辑
            </Button>
          )}
          {canDelete && (
            <Button
              variant='ghost'
              size='sm'
              className='h-auto p-1 text-destructive'
              onClick={() => onDelete(row.original)}
            >
              <Trash2 className='size-3.5' />
            </Button>
          )}
        </div>
      ),
    },
  ]
}

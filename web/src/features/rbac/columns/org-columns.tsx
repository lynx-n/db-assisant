import { type ColumnDef } from '@tanstack/react-table'
import { Pencil, Trash2 } from 'lucide-react'
import { type Organization } from '@/api/project'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { orgKindLabel } from '../scope'

export type OrgColumnHandlers = {
  parentName: (id: number) => string | undefined
  onMembers: (org: Organization) => void
  onEdit: (org: Organization) => void
  onDelete: (org: Organization) => void
  canUpdate: boolean
  canDelete: boolean
}

export function orgColumns({
  parentName,
  onMembers,
  onEdit,
  onDelete,
  canUpdate,
  canDelete,
}: OrgColumnHandlers): ColumnDef<Organization>[] {
  return [
    {
      accessorKey: 'Name',
      header: '名称',
      cell: ({ row }) => (
        <span className='font-medium'>{row.original.Name}</span>
      ),
    },
    {
      accessorKey: 'Code',
      header: '编码',
      cell: ({ row }) => (
        <span className='font-mono text-xs'>{row.original.Code}</span>
      ),
    },
    {
      accessorKey: 'OrgKind',
      header: '组织形态',
      cell: ({ row }) => (
        <span className='text-sm text-muted-foreground'>
          {orgKindLabel(row.original.OrgKind)}
        </span>
      ),
    },
    {
      id: 'parent',
      header: '上级',
      cell: ({ row }) => {
        const parentId = Number(row.original.ParentId ?? 0)
        if (!parentId || parentId === 9999) {
          return <span className='text-muted-foreground'>—</span>
        }
        return parentName(parentId) ?? `#${parentId}`
      },
    },
    {
      id: 'children',
      header: '下级',
      cell: ({ row }) => {
        const count = row.original.ChildOrganizations?.length ?? 0
        return count ? (
          <Badge variant='secondary' className='font-normal'>
            {count}
          </Badge>
        ) : (
          <span className='text-muted-foreground'>—</span>
        )
      },
    },
    {
      accessorKey: 'Description',
      header: '描述',
      cell: ({ row }) => (
        <span className='text-sm text-muted-foreground'>
          {row.original.Description || '—'}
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
              <Pencil className='size-4' />
            </Button>
          )}
          {canDelete && (
            <Button
              variant='ghost'
              size='sm'
              className='h-auto p-1 text-destructive'
              onClick={() => onDelete(row.original)}
            >
              <Trash2 className='size-4' />
            </Button>
          )}
        </div>
      ),
    },
  ]
}

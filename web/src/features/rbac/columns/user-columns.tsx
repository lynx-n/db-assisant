import { type ColumnDef } from '@tanstack/react-table'
import { KeyRound, ShieldCheck, Trash2 } from 'lucide-react'
import { type UserRow } from '@/api/rbac'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { fmtDateTime } from '@/lib/format'

export type UserColumnHandlers = {
  onAuthorize: (user: UserRow) => void
  onToggleStatus: (user: UserRow) => void
  onResetPassword: (user: UserRow) => void
  onDelete: (user: UserRow) => void
  canUpdate: boolean
  canDelete: boolean
}

/** 用户列表列定义；权限与动作由调用方注入 */
export function userColumns({
  onAuthorize,
  onToggleStatus,
  onResetPassword,
  onDelete,
  canUpdate,
  canDelete,
}: UserColumnHandlers): ColumnDef<UserRow>[] {
  return [
    {
      accessorKey: 'username',
      header: '用户名',
      cell: ({ row }) => (
        <span className='font-medium'>{row.original.username}</span>
      ),
    },
    { accessorKey: 'displayName', header: '显示名' },
    {
      accessorKey: 'email',
      header: '邮箱',
      cell: ({ row }) => (
        <span className='text-xs text-muted-foreground'>
          {row.original.email || '—'}
        </span>
      ),
    },
    { accessorKey: 'phone', header: '手机号' },
    {
      accessorKey: 'status',
      header: '状态',
      cell: ({ row }) =>
        row.original.status === 1 ? (
          <Badge className='border-emerald-500/30 bg-emerald-500/10 text-emerald-700 dark:text-emerald-400'>
            启用
          </Badge>
        ) : (
          <Badge variant='outline' className='text-muted-foreground'>
            停用
          </Badge>
        ),
    },
    {
      accessorKey: 'createdTime',
      header: '创建时间',
      cell: ({ row }) => (
        <span className='text-xs text-muted-foreground'>
          {fmtDateTime(row.original.createdTime)}
        </span>
      ),
    },
    {
      id: 'actions',
      header: '',
      cell: ({ row }) => (
        <div className='flex items-center gap-1'>
          {canUpdate && (
            <Button
              variant='link'
              size='sm'
              className='h-auto p-0'
              onClick={() => onAuthorize(row.original)}
            >
              <ShieldCheck className='size-3.5' /> 授权
            </Button>
          )}
          {canUpdate && (
            <Button
              variant='ghost'
              size='sm'
              className='h-auto px-1.5 text-xs'
              onClick={() => onToggleStatus(row.original)}
            >
              {row.original.status === 1 ? '停用' : '启用'}
            </Button>
          )}
          {canUpdate && (
            <Button
              variant='ghost'
              size='sm'
              className='h-auto p-1'
              title='重置密码'
              onClick={() => onResetPassword(row.original)}
            >
              <KeyRound className='size-3.5' />
            </Button>
          )}
          {canDelete && (
            <Button
              variant='ghost'
              size='sm'
              className='h-auto p-1 text-destructive'
              title='删除用户'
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

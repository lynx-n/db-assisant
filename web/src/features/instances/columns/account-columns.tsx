import { type ColumnDef } from '@tanstack/react-table'
import { KeyRound, RefreshCw, Settings2, ShieldCheck, Trash2 } from 'lucide-react'
import { Button } from '@/components/ui/button'
import type { Account } from '../api'
import { fmtDateTime } from '@/lib/format'
import { StatusBadge, accountTypeLabel } from '../components/shared'

export function buildAccountColumns(options: {
  canWrite: boolean
  canGrant: boolean
  onPrivileges: (account: Account) => void
  onGrant: (account: Account) => void
  onEdit: (account: Account) => void
  onDelete: (account: Account) => void
  canRotate: boolean
  onRotation: (account: Account) => void
  onRotateNow: (account: Account) => void
}): ColumnDef<Account>[] {
  const {
    canWrite,
    canGrant,
    onPrivileges,
    onGrant,
    onEdit,
    onDelete,
    canRotate,
    onRotation,
    onRotateNow,
  } = options
  return [
    { accessorKey: 'username', header: '用户名' },
    { accessorKey: 'host', header: '主机' },
    {
      accessorKey: 'accountType',
      header: '账号类型',
      cell: ({ row }) => accountTypeLabel(row.original.accountType),
    },
    {
      accessorKey: 'schemaName',
      header: '归属 Schema',
      cell: ({ row }) =>
        row.original.schemaName ? (
          <span className='font-mono text-xs'>{row.original.schemaName}</span>
        ) : (
          <span className='text-muted-foreground'>全局</span>
        ),
    },
    {
      accessorKey: 'lifecycle',
      header: '生命周期',
      cell: ({ row }) =>
        row.original.lifecycle ? (
          <StatusBadge status={row.original.lifecycle} />
        ) : (
          <span className='text-muted-foreground'>—</span>
        ),
    },
    {
      accessorKey: 'passwordNextRotationAt',
      header: '下次改密',
      cell: ({ row }) =>
        row.original.passwordRotationMonths ? (
          <span
            className='text-xs text-muted-foreground'
            title={`每 ${row.original.passwordRotationMonths} 个月轮换`}
          >
            {row.original.passwordNextRotationAt
              ? fmtDateTime(row.original.passwordNextRotationAt)
              : '待计算'}
          </span>
        ) : (
          <span className='text-muted-foreground'>—</span>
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
            onClick={() => onPrivileges(row.original)}
          >
            查看权限
          </Button>
          {canGrant && (
            <Button
              variant='link'
              size='sm'
              className='h-auto p-0'
              title='授权'
              onClick={() => onGrant(row.original)}
            >
              <ShieldCheck className='size-3.5' /> 授权
            </Button>
          )}
          {canRotate && (
            <>
              <Button
                variant='ghost'
                size='sm'
                className='h-auto p-1'
                title='改密策略'
                onClick={() => onRotation(row.original)}
              >
                <Settings2 className='size-3.5' />
              </Button>
              <Button
                variant='ghost'
                size='sm'
                className='h-auto p-1'
                title='立即改密'
                onClick={() => onRotateNow(row.original)}
              >
                <RefreshCw className='size-3.5' />
              </Button>
            </>
          )}
          {canWrite && (
            <Button
              variant='ghost'
              size='sm'
              className='h-auto p-1'
              title='重置密码 / 启停'
              onClick={() => onEdit(row.original)}
            >
              <KeyRound className='size-3.5' />
            </Button>
          )}
          {canWrite && (
            <Button
              variant='ghost'
              size='sm'
              className='h-auto p-1 text-destructive'
              title='删除账号'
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

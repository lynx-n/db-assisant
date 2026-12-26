import { Link } from '@tanstack/react-router'
import { type ColumnDef } from '@tanstack/react-table'
import { History, MoreHorizontal, RefreshCw, Trash2, Wrench } from 'lucide-react'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import type { Instance } from '../api'
import { CloudProviderLabel, DbTypeLabel, StatusBadge, fmtTime } from '../components/shared'
import { CopyValue } from '../components/copy-value'
import { IdCopy } from '../components/id-copy'

const SOURCE_LABEL: Record<string, string> = {
  provisioned: '平台创建',
  imported: '纳管',
}

/** 概览只显示 月-日 时:分，完整时间放 title */
function shortTime(value?: string) {
  if (!value) return '—'
  return value.slice(5, 16).replace('T', ' ')
}

function specSummary(row: Instance) {
  const parts = [
    row.spec,
    row.storageGb ? `${row.storageGb}GB` : row.memory ? `${row.memory}GB` : '',
  ].filter(Boolean)
  return parts.length ? parts.join(' · ') : '—'
}

/**
 * 实例列表默认只承担"概览"职责：一眼看清是谁、哪种库、在哪、状态如何。
 * 规格、网络、账号、存储等细节放详情页，低频列收进「列」菜单。
 */
export function buildInstanceColumns(
  isAdmin: boolean,
  onDelete: (instance: Instance) => void,
  onSync: (instance: Instance) => void,
  syncingId: string,
  canOperate: boolean,
  onRestart: (instance: Instance) => void,
  onPower: (instance: Instance) => void,
  onHistory: (instance: Instance) => void
): ColumnDef<Instance>[] {
  return [
    {
      id: 'cloudInstanceId',
      header: '实例 ID',
      accessorFn: (row) => row.cloudInstanceId || row.instanceId,
      cell: ({ row }) => (
        <IdCopy
          value={row.original.cloudInstanceId || row.original.instanceId}
        />
      ),
    },
    {
      accessorKey: 'instanceName',
      header: '实例名称',
      cell: ({ row }) => (
        <Link
          to='/instances/$id'
          params={{ id: String(row.original.instanceId) }}
          className='block max-w-40 truncate font-medium hover:underline'
          title={row.original.instanceName}
        >
          {row.original.instanceName || '—'}
        </Link>
      ),
    },
    {
      id: 'dbType',
      header: '数据库类型',
      accessorFn: (row) => row.dbType,
      cell: ({ row }) => (
        <span className='block truncate' title={row.original.dbType}>
          <DbTypeLabel dbType={row.original.dbType} />
        </span>
      ),
    },
    {
      id: 'version',
      header: '内核',
      accessorFn: (row) => row.version,
      cell: ({ row }) =>
        row.original.version ? (
          <span className='font-mono text-xs whitespace-nowrap'>
            {row.original.version}
          </span>
        ) : (
          <span className='text-muted-foreground'>—</span>
        ),
    },
    {
      id: 'ip',
      header: '地址',
      accessorFn: (row) => row.ip,
      cell: ({ row }) =>
        row.original.ip ? (
          <CopyValue value={row.original.ip} className='flex w-full min-w-0'>
            <span
              className='min-w-0 flex-1 truncate font-mono text-xs'
              title={row.original.ip}
            >
              {row.original.ip}
            </span>
          </CopyValue>
        ) : (
          <span className='text-muted-foreground'>—</span>
        ),
    },
    {
      id: 'port',
      header: '端口',
      accessorFn: (row) => row.port,
      cell: ({ row }) =>
        row.original.port ? (
          <span className='font-mono text-xs'>{row.original.port}</span>
        ) : (
          <span className='text-muted-foreground'>—</span>
        ),
    },
    {
      accessorKey: 'cloudProvider',
      header: '云厂商',
      cell: ({ row }) => (
        <CloudProviderLabel provider={row.original.cloudProvider} />
      ),
    },
    {
      accessorKey: 'chargeType',
      header: '付费类型',
      cell: ({ row }) => (
        <span className='text-xs'>{row.original.chargeType || '—'}</span>
      ),
    },
    {
      accessorKey: 'status',
      header: '状态',
      cell: ({ row }) => <StatusBadge status={row.original.status} />,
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
      cell: ({ row }) => (
        <div className='flex items-center justify-end gap-0.5 whitespace-nowrap'>
          <Button
            variant='link'
            size='sm'
            className='h-auto shrink-0 p-0'
            asChild
          >
            <Link
              to='/instances/$id'
              params={{ id: String(row.original.instanceId) }}
            >
              详情
            </Link>
          </Button>
          {(isAdmin || canOperate) && (
            <DropdownMenu>
              <DropdownMenuTrigger asChild>
                <Button
                  variant='ghost'
                  size='sm'
                  className='h-7 w-7 shrink-0 p-0'
                  title='更多操作'
                >
                  <MoreHorizontal className='size-4' />
                </Button>
              </DropdownMenuTrigger>
              <DropdownMenuContent align='end'>
                {canOperate && (
                  <>
                    <DropdownMenuItem
                      disabled={row.original.status !== 'running'}
                      onSelect={() => onRestart(row.original)}
                    >
                      <RefreshCw />
                      重启实例
                    </DropdownMenuItem>
                    <DropdownMenuItem
                      onSelect={() => onPower(row.original)}
                      disabled={
                        row.original.status !== 'running' &&
                        row.original.status !== 'isolated'
                      }
                    >
                      <Wrench />
                      {row.original.status === 'isolated' ? '启动实例' : '停止实例'}
                    </DropdownMenuItem>
                    <DropdownMenuItem onSelect={() => onHistory(row.original)}>
                      <History />
                      操作历史
                    </DropdownMenuItem>
                    <DropdownMenuSeparator />
                  </>
                )}
                {isAdmin && (
                  <>
                    <DropdownMenuItem
                      disabled={syncingId === String(row.original.instanceId)}
                      onSelect={() => onSync(row.original)}
                    >
                      <RefreshCw
                        className={
                          syncingId === String(row.original.instanceId)
                            ? 'animate-spin'
                            : undefined
                        }
                      />
                      同步云上信息
                    </DropdownMenuItem>
                    <DropdownMenuSeparator />
                    <DropdownMenuItem
                      variant='destructive'
                      onSelect={() => onDelete(row.original)}
                    >
                      <Trash2 />
                      删除实例
                    </DropdownMenuItem>
                  </>
                )}
              </DropdownMenuContent>
            </DropdownMenu>
          )}
        </div>
      ),
    },

    {
      id: 'deployment',
      header: '部署形态',
      accessorFn: (row) =>
        row.dbType === 'MongoDB'
          ? (row.deploymentMode || row.topology?.mode || '')
          : '',
      cell: ({ row }) => {
        if (row.original.dbType !== 'MongoDB') {
          return <span className='text-muted-foreground'>—</span>
        }
        const groups = row.original.topology?.groups ?? {}
        const mode =
          row.original.deploymentMode || row.original.topology?.mode || ''
        const shard = mode === 'SHARD'
        const shardCount = groups.shard?.count ?? row.original.shardCount
        const nodeCount = groups.replica?.count ?? row.original.nodeCount
        const mongosCount = groups.mongos?.count ?? row.original.mongosCount
        return (
          <div className='flex flex-col'>
            <span className='text-xs'>
              {shard ? '分片集' : '副本集'}
            </span>
            <span className='font-mono text-[10px] text-muted-foreground'>
              {shard
                ? `${shardCount ?? '—'}×${nodeCount ?? '—'} · M${mongosCount ?? '—'}`
                : `${nodeCount ?? '—'} 节点`}
            </span>
          </div>
        )
      },
    },

    // ---- 以下为详情页信息，默认隐藏，可在「列」菜单打开 ----
    {
      id: 'spec',
      header: '规格',
      accessorFn: (row) => specSummary(row),
      cell: ({ row }) => (
        <span className='text-xs whitespace-nowrap text-muted-foreground'>
          {specSummary(row.original)}
        </span>
      ),
    },
    {
      id: 'address',
      header: '连接地址',
      accessorFn: (row) => (row.ip ? `${row.ip}:${row.port ?? ''}` : ''),
      cell: ({ row }) => {
        const { ip, port } = row.original
        if (!ip) return <span className='text-muted-foreground'>—</span>
        return (
          <CopyValue value={port ? `${ip}:${port}` : ip}>
            <span className='font-mono text-xs'>
              {ip}
              <span className='text-muted-foreground'>:{port || '—'}</span>
            </span>
          </CopyValue>
        )
      },
    },
    {
      id: 'region',
      header: '地域 / 可用区',
      accessorFn: (row) => `${row.region || ''} ${row.zone || ''}`,
      cell: ({ row }) => {
        const { region, zone } = row.original
        if (!region && !zone) return <span className='text-muted-foreground'>—</span>
        return (
          <div className='flex flex-col'>
            <span className='text-xs'>{region || zone}</span>
            {region && zone && (
              <span className='font-mono text-[10px] text-muted-foreground'>
                {zone}
              </span>
            )}
          </div>
        )
      },
    },
    {
      id: 'source',
      header: '来源',
      accessorFn: (row) => SOURCE_LABEL[row.source ?? ''] ?? row.source,
      cell: ({ row }) =>
        row.original.source ? (
          <Badge variant='outline' className='font-normal'>
            {SOURCE_LABEL[row.original.source] ?? row.original.source}
          </Badge>
        ) : (
          <span className='text-muted-foreground'>—</span>
        ),
    },
    {
      id: 'platformInstanceId',
      header: '平台实例 ID',
      accessorFn: (row) => row.instanceId,
      cell: ({ row }) => <IdCopy value={row.original.instanceId} />,
    },
    {
      accessorKey: 'adminAccount',
      header: '管理员账号',
      cell: ({ row }) => (
        <span className='font-mono text-xs'>
          {row.original.adminAccount || '—'}
        </span>
      ),
    },
    {
      accessorKey: 'vpcId',
      header: 'VPC',
      cell: ({ row }) => (
        <span className='font-mono text-[10px]'>
          {row.original.vpcId || '—'}
        </span>
      ),
    },
    {
      accessorKey: 'storageType',
      header: '存储类型',
      cell: ({ row }) => (
        <span className='text-xs'>{row.original.storageType || '—'}</span>
      ),
    },
    {
      accessorKey: 'charset',
      header: '字符集',
      cell: ({ row }) => (
        <span className='font-mono text-[10px]'>
          {row.original.charset || '—'}
        </span>
      ),
    },
    {
      accessorKey: 'expireTime',
      header: '到期时间',
      cell: ({ row }) => (
        <span className='text-xs text-muted-foreground'>
          {fmtTime(row.original.expireTime)}
        </span>
      ),
    },
  ]
}

export const INSTANCE_HIDDEN_COLUMNS = [
  'deployment',
  'spec',
  'address',
  'region',
  'source',
  'platformInstanceId',
  'adminAccount',
  'vpcId',
  'storageType',
  'charset',
  'expireTime',
]

import { useEffect, useMemo, useState } from 'react'
import { Link } from '@tanstack/react-router'
import {
  ArrowLeft,
  Copy,
  Database,
  KeyRound,
  MoreHorizontal,
  RefreshCw,
  Users,
} from 'lucide-react'
import { toast } from 'sonner'
import { type ColumnDef } from '@tanstack/react-table'
import { Header } from '@/components/layout/header'
import { Main } from '@/components/layout/main'
import { DataTable } from '@/components/data-table/data-table'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from '@/components/ui/card'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import { usePermission } from '@/hooks/use-permission'
import {
  getInstanceDetail,
  listInstanceOperationOptions,
  type InstanceDetail as DetailData,
  type InstanceOperationInput,
  type InstanceOperationType,
  type InstanceNode,
  type InstanceOperationOption,
} from './api'
import {
  CloudProviderLabel,
  DbTypeLabel,
  StatusBadge,
  fmtTime,
  roleLabel,
} from './components/shared'
import { CopyValue } from './components/copy-value'
import { IdCopy } from './components/id-copy'
import { ProviderMark } from './components/provider-mark'
import { InstanceOperationHistory } from './components/instance-operation-history'
import { OperationPanel } from './components/operation-panel'
import { OperationPopconfirm } from './components/operation-popconfirm'
import { ResetPasswordDialog } from './components/reset-password-dialog'
import { useOperationRunner } from './components/use-operation-runner'
import { OPERATION_LABEL } from './constants'

const SOURCE_LABEL: Record<string, string> = {
  provisioned: '平台创建',
  imported: '纳管',
}

const MONGODB_OPERATIONS: InstanceOperationType[] = [
  'restart',
  'scale',
  'reset_root_password',
  'rename',
]

const MORE_TYPES: InstanceOperationType[] = [
  'scale',
  'switch_master_slave',
  'backup',
  'reset_root_password',
  'rename',
  'security_groups',
]

function text(value?: string | number | null) {
  if (value === undefined || value === null || value === '') return '—'
  return value
}

function Field({
  label,
  children,
  mono,
  full,
}: {
  label: string
  children: React.ReactNode
  mono?: boolean
  full?: boolean
}) {
  return (
    <div
      className={
        full
          ? 'col-span-full flex items-baseline gap-3'
          : 'flex min-w-0 items-baseline gap-3'
      }
    >
      <dt className='w-20 shrink-0 text-xs text-muted-foreground'>{label}</dt>
      <dd
        className={
          mono
            ? 'min-w-0 flex-1 truncate font-mono text-xs'
            : 'min-w-0 flex-1 truncate text-sm'
        }
      >
        {children}
      </dd>
    </div>
  )
}

export function InstanceDetail({ instanceId }: { instanceId: string }) {
  const [detail, setDetail] = useState<DetailData | null>(null)
  const [isLoading, setIsLoading] = useState(true)
  const [options, setOptions] = useState<InstanceOperationOption[]>([])
  const [panelType, setPanelType] = useState<InstanceOperationType | null>(null)
  const [panelDstSlave, setPanelDstSlave] = useState<string | undefined>()
  const [historyOpen, setHistoryOpen] = useState(false)
  const [resetOpen, setResetOpen] = useState(false)
  const { has } = usePermission()
  const canOperate = has('instance:write')

  useEffect(() => {
    listInstanceOperationOptions()
      .then(setOptions)
      .catch(() => setOptions([]))
  }, [])

  useEffect(() => {
    let alive = true
    getInstanceDetail(instanceId)
      .then((data) => {
        if (alive) setDetail(data)
      })
      .catch((error: unknown) => {
        if (!alive) return
        toast.error(
          error instanceof Error ? error.message : '获取实例详情失败'
        )
      })
      .finally(() => {
        if (alive) setIsLoading(false)
      })
    return () => {
      alive = false
    }
  }, [instanceId])

  const instance = detail?.instance
  const nodes = detail?.instanceNodes ?? []
  const { run, busy } = useOperationRunner(instanceId, () => {
    getInstanceDetail(instanceId)
      .then(setDetail)
      .catch(() => undefined)
  })

  function submitPanel(body: InstanceOperationInput) {
    void run(body)
    setPanelType(null)
    setPanelDstSlave(undefined)
  }

  const nodeColumns = useMemo<ColumnDef<InstanceNode>[]>(
    () => [
      {
        accessorKey: 'role',
        header: '角色',
        cell: ({ row }) => (
          <Badge variant='outline' className='font-normal'>
            {roleLabel(row.original.role)}
          </Badge>
        ),
      },
      {
        accessorKey: 'nodeName',
        header: '节点名称',
        cell: ({ row }) => (
          <span
            className='block max-w-56 truncate font-mono text-xs'
            title={row.original.nodeName}
          >
            {row.original.nodeName || '—'}
          </span>
        ),
      },
      {
        id: 'address',
        header: '地址',
        cell: ({ row }) => (
          <CopyValue
            value={`${row.original.ip}:${row.original.port ?? ''}`}
            className='max-w-full'
          >
            <span
              className='block max-w-72 truncate font-mono text-xs'
              title={`${row.original.ip}:${row.original.port}`}
            >
              {row.original.ip}
              <span className='text-muted-foreground'>:{row.original.port}</span>
            </span>
          </CopyValue>
        ),
      },
      {
        accessorKey: 'disk',
        header: '磁盘',
        cell: ({ row }) => (
          <span className='tabular-nums text-xs'>
            {row.original.disk ? `${row.original.disk} GB` : '—'}
          </span>
        ),
      },
      {
        accessorKey: 'version',
        header: '版本',
        cell: ({ row }) => (
          <span className='font-mono text-xs'>{row.original.version || '—'}</span>
        ),
      },
      {
        accessorKey: 'status',
        header: '状态',
        cell: ({ row }) => <StatusBadge status={row.original.status} />,
      },
      {
        id: 'actions',
        header: '',
        cell: ({ row }) => {
          if (!canOperate || instance?.status !== 'running') return null
          const isMaster = /master|primary|主/i.test(row.original.role ?? '')
          if (isMaster) {
            return (
              <OperationPopconfirm
                title='重启主节点'
                description='实例会短暂中断连接，确认重启？'
                trigger={
                  <Button variant='link' size='sm' className='h-auto p-0'>
                    重启
                  </Button>
                }
                onConfirm={() => run({ type: 'restart' })}
              />
            )
          }
          const slaves = nodes.filter(
            (n) => !/master|primary|主/i.test(n.role ?? '')
          )
          const index = slaves.findIndex((n) => n.id === row.original.id)
          const dst = ['first', 'second', 'third'][index] ?? 'first'
          return (
            <Button
              variant='link'
              size='sm'
              className='h-auto p-0'
              onClick={() => {
                setPanelDstSlave(dst)
                setPanelType('switch_master_slave')
              }}
            >
              从升主
            </Button>
          )
        },
      },
    ],
    [canOperate, instance?.status, nodes]
  )

  async function copyEndpoint() {
    if (!instance?.ip) {
      toast.error('暂无连接地址')
      return
    }
    try {
      await navigator.clipboard.writeText(`${instance.ip}:${instance.port ?? ''}`)
      toast.success('连接地址已复制')
    } catch {
      toast.error('复制失败')
    }
  }

  const isMongo = instance?.dbType === 'MongoDB'
  const allowed = (type: InstanceOperationType) =>
    !isMongo || MONGODB_OPERATIONS.includes(type)
  const available = (type: InstanceOperationType) =>
    allowed(type) && options.some((o) => o.type === type)
  const label = (type: InstanceOperationType) =>
    options.find((o) => o.type === type)?.label ?? OPERATION_LABEL[type]

  const primaryType: InstanceOperationType | null =
    instance?.status === 'running'
      ? 'restart'
      : instance?.status === 'isolated'
        ? 'start'
        : null

  return (
    <>
      <Header fixed />
      <Main>
        <div className='mb-4 flex flex-wrap items-start justify-between gap-3'>
          <div className='flex items-start gap-2'>
            <Button variant='ghost' size='icon' asChild>
              <Link to='/instances'>
                <ArrowLeft />
              </Link>
            </Button>
            <div>
              <div className='flex flex-wrap items-center gap-2'>
                <h1 className='text-2xl font-bold tracking-tight'>
                  {instance?.instanceName || instanceId}
                </h1>
                {instance && (
                  <>
                    <StatusBadge status={instance.status} />
                    <DbTypeLabel dbType={instance.dbType} />
                    {instance.source && (
                      <Badge variant='outline' className='font-normal'>
                        {SOURCE_LABEL[instance.source] ?? instance.source}
                      </Badge>
                    )}
                  </>
                )}
              </div>
              <p className='mt-1 flex flex-wrap items-center gap-x-4 gap-y-1 text-sm text-muted-foreground'>
                <span className='inline-flex items-center gap-1'>
                  云实例 ID
                  <IdCopy value={instance?.cloudInstanceId} />
                </span>
                <span className='inline-flex items-center gap-1'>
                  平台 ID
                  <IdCopy value={instance?.instanceId || instanceId} />
                </span>
              </p>
            </div>
          </div>

          {instance && (
            <div className='flex items-center gap-2'>
              <Button size='sm' variant='outline' onClick={() => void copyEndpoint()}>
                <Copy /> 复制连接
              </Button>
              <Button size='sm' variant='outline' asChild>
                <Link to='/instances/schema' search={{ instanceId }}>
                  <Database /> 数据库
                </Link>
              </Button>
              <Button size='sm' variant='outline' asChild>
                <Link to='/instances/accounts'>
                  <Users /> 账号
                </Link>
              </Button>
              {canOperate && primaryType && (
                <OperationPopconfirm
                  title={label(primaryType)}
                  description={
                    primaryType === 'restart'
                      ? '实例会短暂中断连接，确认重启？'
                      : '确认启动该实例？'
                  }
                  trigger={
                    <Button size='sm' disabled={busy}>
                      <RefreshCw /> {label(primaryType)}
                    </Button>
                  }
                  onConfirm={() => run({ type: primaryType })}
                />
              )}
              {canOperate && (
                <DropdownMenu>
                  <DropdownMenuTrigger asChild>
                    <Button size='sm' variant='outline'>
                      更多 <MoreHorizontal />
                    </Button>
                  </DropdownMenuTrigger>
                  <DropdownMenuContent align='end' className='w-44'>
                    <DropdownMenuLabel>运维操作</DropdownMenuLabel>
                    <DropdownMenuSeparator />
                    {MORE_TYPES.filter((type) => available(type)).map((type) => (
                      <DropdownMenuItem
                        key={type}
                        onSelect={() => {
                          if (type === 'reset_root_password') {
                            setResetOpen(true)
                            return
                          }
                          setPanelDstSlave(undefined)
                          setPanelType(type)
                        }}
                      >
                        {label(type)}
                      </DropdownMenuItem>
                    ))}
                    <DropdownMenuSeparator />
                    <DropdownMenuItem onSelect={() => setHistoryOpen(true)}>
                      操作历史
                    </DropdownMenuItem>
                  </DropdownMenuContent>
                </DropdownMenu>
              )}
            </div>
          )}
        </div>

        {instance && panelType && (
          <div className='mb-4'>
            <OperationPanel
              key={`${panelType}-${panelDstSlave ?? ''}`}
              type={panelType}
              instance={instance}
              initialDstSlave={panelDstSlave}
              onCancel={() => {
                setPanelType(null)
                setPanelDstSlave(undefined)
              }}
              onSubmit={submitPanel}
            />
          </div>
        )}

        {isLoading ? (
          <Card>
            <CardContent className='py-10 text-center text-muted-foreground'>
              加载中…
            </CardContent>
          </Card>
        ) : !instance ? (
          <Card>
            <CardContent className='py-10 text-center text-muted-foreground'>
              未获取到实例信息。请确认后端 instance-service 已启动。
            </CardContent>
          </Card>
        ) : (
          <div className='space-y-4'>
            <Card>
              <CardHeader>
                <CardTitle>连接信息</CardTitle>
                <CardDescription>应用侧连接该实例所需的信息</CardDescription>
              </CardHeader>
              <CardContent>
                <dl className='grid gap-x-6 gap-y-2 sm:grid-cols-2 xl:grid-cols-3'>
                  <Field label='连接地址' full mono>
                    <CopyValue value={`${instance.ip}:${instance.port ?? ''}`}>
                      <span>
                        {text(instance.ip)}:{instance.port ?? '—'}
                      </span>
                    </CopyValue>
                  </Field>
                  <Field label='管理员账号'>
                    <span className='inline-flex items-center gap-2'>
                      <span className='font-mono text-xs'>
                        {text(instance.adminAccount)}
                      </span>
                      {canOperate && (
                        <Button
                          variant='link'
                          size='sm'
                          className='h-auto p-0 text-xs'
                          onClick={() => setResetOpen(true)}
                        >
                          <KeyRound className='size-3' /> 重置密码
                        </Button>
                      )}
                    </span>
                  </Field>
                  <Field label='字符集'>{text(instance.charset)}</Field>
                  <Field label='网络类型'>{text(instance.network)}</Field>
                  <Field label='VPC' mono>
                    {text(instance.vpcId)}
                  </Field>
                  <Field label='子网' mono>
                    {text(instance.subnetId)}
                  </Field>
                  <Field label='安全组' mono>
                    {text(instance.securityGroupId)}
                  </Field>
                </dl>
              </CardContent>
            </Card>

            <Card>
              <CardHeader>
                <CardTitle>规格与计费</CardTitle>
                <CardDescription>实例容量与付费方式</CardDescription>
              </CardHeader>
              <CardContent>
                <dl className='grid gap-x-6 gap-y-2 sm:grid-cols-2 xl:grid-cols-3'>
                  <Field label='规格'>{text(instance.spec)}</Field>
                  <Field label='CPU'>
                    {instance.cpu ? `${instance.cpu} 核` : '—'}
                  </Field>
                  <Field label='内存'>
                    {instance.memory ? `${instance.memory} GB` : '—'}
                  </Field>
                  <Field label='存储'>
                    {instance.storageGb ? `${instance.storageGb} GB` : '—'}
                  </Field>
                  <Field label='存储类型'>{text(instance.storageType)}</Field>
                  <Field label='内核版本'>{text(instance.version)}</Field>
                  <Field label='付费类型'>{text(instance.chargeType)}</Field>
                  <Field label='到期时间'>{fmtTime(instance.expireTime)}</Field>
                  <Field label='创建时间'>{fmtTime(instance.createdTime)}</Field>
                </dl>
              </CardContent>
            </Card>

            <Card>
              <CardHeader>
                <CardTitle>云与归属</CardTitle>
                <CardDescription>实例来自哪朵云、归属于哪个平台对象</CardDescription>
              </CardHeader>
              <CardContent>
                <dl className='grid gap-x-6 gap-y-2 sm:grid-cols-2 xl:grid-cols-3'>
                  <Field label='云厂商'>
                    <span className='inline-flex items-center gap-1.5'>
                      <ProviderMark
                        provider={instance.cloudProvider || 'unknown'}
                        size='sm'
                        variant='plain'
                      />
                      <CloudProviderLabel provider={instance.cloudProvider} />
                    </span>
                  </Field>
                  <Field label='地域' mono>
                    {text(instance.region)}
                  </Field>
                  <Field label='可用区' mono>
                    {text(instance.zone)}
                  </Field>
                  <Field label='来源'>
                    {instance.source
                      ? (SOURCE_LABEL[instance.source] ?? instance.source)
                      : '—'}
                  </Field>
                  <Field label='描述' full>
                    {text(instance.description)}
                  </Field>
                </dl>
              </CardContent>
            </Card>

            {isMongo && (
              <Card>
                <CardHeader>
                  <CardTitle>部署形态</CardTitle>
                  <CardDescription>
                    MongoDB 的集群拓扑，创建后由云上同步
                  </CardDescription>
                </CardHeader>
                <CardContent>
                  <dl className='grid gap-x-6 gap-y-2 sm:grid-cols-2 xl:grid-cols-4'>
                    <Field label='形态'>
                      {(instance.deploymentMode ||
                        instance.topology?.mode) === 'SHARD'
                        ? '分片集'
                        : '副本集'}
                    </Field>
                    <Field label='分片数'>
                      {text(
                        instance.topology?.groups?.shard?.count ??
                          instance.shardCount
                      )}
                    </Field>
                    <Field label='每副本集节点'>
                      {text(
                        instance.topology?.groups?.replica?.count ??
                          instance.nodeCount
                      )}
                    </Field>
                    <Field label='Mongos'>
                      {(instance.deploymentMode ||
                        instance.topology?.mode) === 'SHARD'
                        ? text(
                            instance.topology?.groups?.mongos?.count ??
                              instance.mongosCount
                          )
                        : '—'}
                    </Field>
                  </dl>
                </CardContent>
              </Card>
            )}

            <Card>
              <CardHeader>
                <CardTitle>节点</CardTitle>
                <CardDescription>
                  主从复制状态（共 {nodes.length} 个节点）
                </CardDescription>
              </CardHeader>
              <CardContent>
                <DataTable
                  minimal
                  columns={nodeColumns}
                  data={nodes}
                  emptyText='暂无节点数据'
                  columnWidths={{
                    role: '9%',
                    nodeName: '24%',
                    address: '33%',
                    disk: '9%',
                    version: '9%',
                    status: '8%',
                    actions: '8%',
                  }}
                />
              </CardContent>
            </Card>
          </div>
        )}
      </Main>

      {instance && historyOpen && (
        <InstanceOperationHistory
          instance={instance}
          onOpenChange={setHistoryOpen}
        />
      )}
      {instance && resetOpen && (
        <ResetPasswordDialog
          open={resetOpen}
          onOpenChange={setResetOpen}
          instance={instance}
          onSettled={() => {
            getInstanceDetail(instanceId)
              .then(setDetail)
              .catch(() => undefined)
          }}
        />
      )}
    </>
  )
}

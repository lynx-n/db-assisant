import { useCallback, useEffect, useState } from 'react'
import { History, Loader2, RefreshCw } from 'lucide-react'
import { FormDialog } from '@/components/form-dialog'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { fmtDateTime } from '@/lib/format'
import { cn } from '@/lib/utils'
import {
  listInstanceOperations,
  type Instance,
  type InstanceOperation,
  type InstanceOperationType,
} from '../api'

const TYPE_LABEL: Record<InstanceOperationType, string> = {
  restart: '重启',
  scale: '变配',
  switch_master_slave: '主从倒换',
  reset_root_password: 'root 密码',
  stop: '停止',
  start: '启动',
  backup: '备份',
  rename: '改名',
  security_groups: '安全组',
}

const STATUS_LABEL: Record<string, string> = {
  PENDING: '排队中',
  RUNNING: '执行中',
  SUCCEEDED: '成功',
  FAILED: '失败',
  SKIPPED: '已跳过',
}

const STATUS_CLASS: Record<string, string> = {
  PENDING: 'border-slate-500/30 bg-slate-500/10 text-slate-600',
  RUNNING: 'border-sky-500/30 bg-sky-500/10 text-sky-700',
  SUCCEEDED: 'border-emerald-500/30 bg-emerald-500/10 text-emerald-700',
  FAILED: 'border-destructive/30 bg-destructive/10 text-destructive',
  SKIPPED: 'border-muted bg-muted text-muted-foreground',
}

export function InstanceOperationHistory({
  instance,
  onOpenChange,
}: {
  instance: Instance
  onOpenChange: (open: boolean) => void
}) {
  const [rows, setRows] = useState<InstanceOperation[]>([])
  const [loading, setLoading] = useState(true)

  const load = useCallback(async () => {
    setLoading(true)
    try {
      const result = await listInstanceOperations(instance.instanceId, {
        page: 1,
        pageSize: 50,
      })
      setRows(result.data)
    } catch {
      setRows([])
    } finally {
      setLoading(false)
    }
  }, [instance.instanceId])

  useEffect(() => {
    const timer = window.setTimeout(() => void load(), 0)
    return () => window.clearTimeout(timer)
  }, [load])

  return (
    <FormDialog
      open
      onOpenChange={onOpenChange}
      title={`操作历史 · ${instance.instanceName || instance.instanceId}`}
      description='展示该实例最近的运维操作和结果'
      icon={History}
      size='lg'
      footer={
        <>
          <Button variant='outline' onClick={() => void load()}>
            <RefreshCw /> 刷新
          </Button>
          <Button onClick={() => onOpenChange(false)}>关闭</Button>
        </>
      }
    >
      {loading ? (
        <div className='flex items-center justify-center py-10 text-sm text-muted-foreground'>
          <Loader2 className='mr-2 size-4 animate-spin' /> 正在加载…
        </div>
      ) : rows.length === 0 ? (
        <p className='py-10 text-center text-sm text-muted-foreground'>
          还没有运维操作记录
        </p>
      ) : (
        <div className='space-y-2'>
          {rows.map((row) => (
            <div key={row.operationId} className='rounded-md border p-3 text-xs'>
              <div className='flex flex-wrap items-center gap-2'>
                <span className='font-medium'>
                  {TYPE_LABEL[row.operationType] ?? row.operationType}
                </span>
                <Badge
                  variant='outline'
                  className={cn('font-normal', STATUS_CLASS[row.status])}
                >
                  {STATUS_LABEL[row.status] ?? row.status}
                </Badge>
                <span className='text-muted-foreground'>
                  {fmtDateTime(row.createdAt)}
                </span>
                <span className='text-muted-foreground'>{row.operator}</span>
              </div>
              {row.message && (
                <p className='mt-2 text-muted-foreground'>{row.message}</p>
              )}
              {row.error && (
                <p className='mt-2 break-all text-destructive'>{row.error}</p>
              )}
              {row.backupId ? (
                <p className='mt-1 font-mono text-muted-foreground'>
                  BackupId: {row.backupId}
                </p>
              ) : null}
              {row.steps?.length ? (
                <div className='mt-2 space-y-1 border-l pl-2'>
                  {row.steps.map((step) => (
                    <div key={step.seq} className='flex items-center gap-2'>
                      <Badge
                        variant='outline'
                        className={cn('font-normal', STATUS_CLASS[step.status])}
                      >
                        {STATUS_LABEL[step.status] ?? step.status}
                      </Badge>
                      <span>{step.title || step.name}</span>
                      {step.error ? (
                        <span className='truncate text-destructive'>
                          {step.error}
                        </span>
                      ) : null}
                    </div>
                  ))}
                </div>
              ) : null}
              <p className='mt-1 font-mono text-[10px] text-muted-foreground/70'>
                {row.operationId}
              </p>
            </div>
          ))}
        </div>
      )}
    </FormDialog>
  )
}

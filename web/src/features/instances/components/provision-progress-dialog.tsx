import { useEffect, useRef, useState } from 'react'
import {
  CheckCircle2,
  Circle,
  Cloud,
  Loader2,
  SkipForward,
  XCircle,
} from 'lucide-react'
import { toast } from 'sonner'
import { FormDialog } from '@/components/form-dialog'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { cn } from '@/lib/utils'
import {
  getProvisionTask,
  type ProvisionStepStatus,
  type ProvisionTask,
} from '../api'
import {
  PROVIDER_LABEL,
  TASK_STATUS_LABEL,
  isTerminalTask,
  taskStatusClass,
} from './provision-status'

const STEP_STATUS_LABEL: Record<ProvisionStepStatus, string> = {
  PENDING: '等待中',
  RUNNING: '执行中',
  SUCCEEDED: '完成',
  FAILED: '失败',
  SKIPPED: '跳过',
}

function StepIcon({ status }: { status: ProvisionStepStatus }) {
  switch (status) {
    case 'RUNNING':
      return (
        <Loader2 className='mt-0.5 size-4 shrink-0 animate-spin text-sky-600' />
      )
    case 'SUCCEEDED':
      return (
        <CheckCircle2 className='mt-0.5 size-4 shrink-0 text-emerald-600' />
      )
    case 'FAILED':
      return <XCircle className='mt-0.5 size-4 shrink-0 text-destructive' />
    case 'SKIPPED':
      return (
        <SkipForward className='mt-0.5 size-4 shrink-0 text-muted-foreground' />
      )
    default:
      return <Circle className='mt-0.5 size-4 shrink-0 text-muted-foreground/50' />
  }
}

export function ProvisionProgressDialog({
  open,
  taskId,
  onOpenChange,
  onSettled,
}: {
  open: boolean
  taskId: string
  onOpenChange: (open: boolean) => void
  onSettled: () => void
}) {
  const [task, setTask] = useState<ProvisionTask | null>(null)
  const notifiedRef = useRef(false)
  const settledRef = useRef(false)
  const onSettledRef = useRef(onSettled)

  useEffect(() => {
    onSettledRef.current = onSettled
  }, [onSettled])

  useEffect(() => {
    if (!open || !taskId) return
    let alive = true
    let timer: ReturnType<typeof setTimeout> | undefined
    notifiedRef.current = false
    settledRef.current = false

    const poll = async () => {
      try {
        const next = await getProvisionTask(taskId)
        if (!alive) return
        setTask(next)
        if (isTerminalTask(next.status)) {
          if (!notifiedRef.current) {
            notifiedRef.current = true
            if (next.status === 'SUCCEEDED') {
              toast.success('实例创建成功')
            } else {
              toast.error(next.error || '实例创建失败')
            }
          }
          if (!settledRef.current) {
            settledRef.current = true
            onSettledRef.current()
          }
          return
        }
        timer = setTimeout(poll, 2000)
      } catch (error) {
        if (!alive) return
        toast.error(
          error instanceof Error ? error.message : '查询创建进度失败'
        )
        timer = setTimeout(poll, 4000)
      }
    }
    void poll()

    return () => {
      alive = false
      if (timer) clearTimeout(timer)
    }
  }, [open, taskId])

  // taskId 切换时旧任务不展示；不在 effect 里同步 setState。
  const current = task?.taskId === taskId ? task : null
  const running = current ? !isTerminalTask(current.status) : true

  return (
    <FormDialog
      open={open}
      onOpenChange={onOpenChange}
      title='创建实例进度'
      description={
        current
          ? `${current.instanceId} · ${PROVIDER_LABEL[current.cloudProvider] ?? current.cloudProvider} · ${current.spec}`
          : '正在获取任务状态…'
      }
      icon={Cloud}
      size='md'
      footer={
        <>
          {running ? (
            <Button variant='outline' onClick={() => onOpenChange(false)}>
              后台执行
            </Button>
          ) : (
            <Button onClick={() => onOpenChange(false)}>完成</Button>
          )}
        </>
      }
    >
      {!current ? (
        <div className='flex items-center justify-center py-10 text-sm text-muted-foreground'>
          <Loader2 className='mr-2 size-4 animate-spin' />
          正在读取任务状态…
        </div>
      ) : (
        <div className='space-y-4'>
          <div className='flex items-center justify-between gap-3'>
            <div className='text-sm text-muted-foreground'>
              {running ? '每 2 秒自动刷新' : '任务已结束'}
            </div>
            <Badge
              variant='outline'
              className={cn('font-normal', taskStatusClass(current.status))}
            >
              {TASK_STATUS_LABEL[current.status]}
            </Badge>
          </div>

          <p className='text-xs text-muted-foreground'>
            关闭弹窗不会中断任务；可在实例页「创建任务」继续查看步骤。
          </p>

          {current.error && (
            <div className='rounded-md border border-destructive/30 bg-destructive/5 p-3 text-xs leading-relaxed text-destructive'>
              {current.error}
              {/i\/o timeout|连接数据库失败|connection refused|no route to host/i.test(
                current.error
              ) && (
                <p className='mt-2 font-medium'>
                  实例使用 VPC 私网地址，当前服务网络不通。请将
                  instance-service 部署到同一 VPC，或临时开启实例公网访问后重试。
                </p>
              )}
              {current.status === 'ROLLBACK_FAILED' && (
                <p className='mt-1 font-medium'>
                  自动回滚失败，请到云控制台检查是否残留实例。
                </p>
              )}
            </div>
          )}

          <div className='space-y-2'>
            {current.steps.map((step) => (
              <div
                key={step.seq}
                className={cn(
                  'flex gap-3 rounded-md border p-3',
                  step.status === 'RUNNING' &&
                    'border-sky-500/40 bg-sky-500/5',
                  step.status === 'FAILED' &&
                    'border-destructive/40 bg-destructive/5'
                )}
              >
                <StepIcon status={step.status} />
                <div className='min-w-0 flex-1'>
                  <div className='flex items-center justify-between gap-2'>
                    <span className='text-sm font-medium'>{step.title}</span>
                    <span className='shrink-0 text-xs text-muted-foreground'>
                      {STEP_STATUS_LABEL[step.status]}
                    </span>
                  </div>
                  {step.status === 'SKIPPED' && step.reason && (
                    <p className='mt-1 text-xs text-muted-foreground'>
                      {step.reason}
                    </p>
                  )}
                  {step.status !== 'SKIPPED' && step.error && (
                    <p className='mt-1 break-all text-xs text-destructive'>
                      {step.error}
                    </p>
                  )}
                </div>
              </div>
            ))}
          </div>
        </div>
      )}
    </FormDialog>
  )
}

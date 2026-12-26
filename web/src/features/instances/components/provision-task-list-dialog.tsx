import { useCallback, useEffect, useState } from 'react'
import { ChevronRight, History, Loader2, RefreshCw } from 'lucide-react'
import { FormDialog } from '@/components/form-dialog'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { fmtDateTime } from '@/lib/format'
import { cn } from '@/lib/utils'
import { listProvisionTasks, type ProvisionTaskSummary } from '../api'
import {
  PROVIDER_LABEL,
  TASK_STATUS_LABEL,
  taskStatusClass,
} from './provision-status'

/**
 * 创建任务列表。刷新页面、关闭进度弹窗后，仍然可以回到这里查看步骤。
 * 这里只列最近 20 条，不做分页。
 */
export function ProvisionTaskListDialog({
  onOpenChange,
  onSelect,
}: {
  onOpenChange: (open: boolean) => void
  onSelect: (taskId: string) => void
}) {
  const [tasks, setTasks] = useState<ProvisionTaskSummary[]>([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')

  const load = useCallback(async () => {
    setLoading(true)
    setError('')
    try {
      setTasks(await listProvisionTasks({ status: 'all', limit: 20 }))
    } catch (err) {
      setError(err instanceof Error ? err.message : '获取创建任务失败')
    } finally {
      setLoading(false)
    }
  }, [])

  useEffect(() => {
    const timer = window.setTimeout(() => void load(), 0)
    return () => window.clearTimeout(timer)
  }, [load])

  return (
    <FormDialog
      open
      onOpenChange={onOpenChange}
      title='创建任务'
      description='最近 20 条创建任务。任务在后台执行，关闭页面后仍可回来查看。'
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
          <Loader2 className='mr-2 size-4 animate-spin' />
          正在读取任务…
        </div>
      ) : error ? (
        <div className='rounded-md border border-destructive/30 bg-destructive/5 p-3 text-sm text-destructive'>
          {error}
        </div>
      ) : tasks.length === 0 ? (
        <p className='py-10 text-center text-sm text-muted-foreground'>
          还没有创建任务
        </p>
      ) : (
        <div className='divide-y rounded-md border'>
          {tasks.map((task) => (
            <button
              key={task.taskId}
              type='button'
              onClick={() => onSelect(task.taskId)}
              className='flex w-full items-center gap-3 px-3 py-2.5 text-start transition-colors hover:bg-muted/60'
            >
              <div className='min-w-0 flex-1'>
                <div className='flex flex-wrap items-center gap-2'>
                  <span className='font-mono text-xs'>{task.instanceId}</span>
                  <Badge
                    variant='outline'
                    className={cn('font-normal', taskStatusClass(task.status))}
                  >
                    {TASK_STATUS_LABEL[task.status]}
                  </Badge>
                  <span className='text-xs text-muted-foreground'>
                    {PROVIDER_LABEL[task.cloudProvider] ?? task.cloudProvider} ·{' '}
                    {task.spec} · {task.dbType}
                  </span>
                </div>
                <p className='mt-1 text-xs text-muted-foreground'>
                  {fmtDateTime(task.createdAt)}
                  {task.finishedAt
                    ? ` · 结束于 ${fmtDateTime(task.finishedAt)}`
                    : ''}
                </p>
                {task.error && (
                  <p className='mt-1 truncate text-xs text-destructive'>
                    {task.error}
                  </p>
                )}
              </div>
              <ChevronRight className='size-4 shrink-0 text-muted-foreground' />
            </button>
          ))}
        </div>
      )}
    </FormDialog>
  )
}

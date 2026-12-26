import { ArrowRight, Loader2, RefreshCw } from 'lucide-react'
import { Button } from '@/components/ui/button'
import type { ProvisionTaskSummary } from '../api'
import { PROVIDER_LABEL, TASK_STATUS_LABEL } from './provision-status'

/**
 * 后台创建任务横幅。
 *
 * 用户点“后台执行”或直接刷新页面后，实例列表仍然能看到正在创建的任务，
 * 不需要记住 taskId 或重新提交。
 */
export function ProvisionTasksBanner({
  tasks,
  onOpen,
  onRefresh,
}: {
  tasks: ProvisionTaskSummary[]
  onOpen: (taskId: string) => void
  onRefresh: () => void
}) {
  if (tasks.length === 0) return null

  return (
    <div className='mb-4 rounded-lg border border-sky-500/30 bg-sky-500/5 p-3'>
      <div className='flex flex-wrap items-center justify-between gap-2'>
        <div className='flex items-center gap-2'>
          <Loader2 className='size-4 animate-spin text-sky-600' />
          <div>
            <p className='text-sm font-medium'>
              有 {tasks.length} 个实例正在后台创建
            </p>
            <p className='text-xs text-muted-foreground'>
              创建在服务端执行，关闭弹窗或刷新页面都不会中断；列表会自动刷新。
            </p>
          </div>
        </div>
        <Button variant='ghost' size='sm' onClick={onRefresh}>
          <RefreshCw /> 刷新
        </Button>
      </div>
      <div className='mt-2 flex flex-wrap gap-2'>
        {tasks.map((task) => (
          <Button
            key={task.taskId}
            variant='outline'
            size='sm'
            className='bg-background'
            onClick={() => onOpen(task.taskId)}
          >
            {PROVIDER_LABEL[task.cloudProvider] ?? task.cloudProvider} ·{' '}
            {task.spec} · {TASK_STATUS_LABEL[task.status]}
            <ArrowRight />
          </Button>
        ))}
      </div>
    </div>
  )
}

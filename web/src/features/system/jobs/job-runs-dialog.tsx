import { useCallback, useEffect, useState } from 'react'
import { History, Loader2, RefreshCw } from 'lucide-react'
import { FormDialog } from '@/components/form-dialog'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { fmtDateTime } from '@/lib/format'
import { cn } from '@/lib/utils'
import {
  listScheduledJobRuns,
  type ScheduledJob,
  type ScheduledJobRun,
} from './api'

const STATUS_CLASS: Record<string, string> = {
  SUCCEEDED:
    'border-emerald-500/30 bg-emerald-500/10 text-emerald-700 dark:text-emerald-400',
  RUNNING: 'border-sky-500/30 bg-sky-500/10 text-sky-700 dark:text-sky-400',
  FAILED: 'border-destructive/30 bg-destructive/10 text-destructive',
  SKIPPED: 'border-amber-500/30 bg-amber-500/10 text-amber-700 dark:text-amber-400',
  PENDING: 'border-slate-500/30 bg-slate-500/10 text-slate-600',
}

export function JobRunsDialog({
  job,
  onOpenChange,
}: {
  job: ScheduledJob
  onOpenChange: (open: boolean) => void
}) {
  const [runs, setRuns] = useState<ScheduledJobRun[]>([])
  const [loading, setLoading] = useState(true)

  const load = useCallback(async () => {
    setLoading(true)
    try {
      const result = await listScheduledJobRuns(job.id, {
        page: 1,
        pageSize: 50,
      })
      setRuns(result.data)
    } catch {
      setRuns([])
    } finally {
      setLoading(false)
    }
  }, [job.id])

  useEffect(() => {
    const timer = window.setTimeout(() => void load(), 0)
    return () => window.clearTimeout(timer)
  }, [load])

  return (
    <FormDialog
      open
      onOpenChange={onOpenChange}
      title={`执行记录 · ${job.name}`}
      description={`${job.handlerKey} · ${job.cronExpr}`}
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
          <Loader2 className='mr-2 size-4 animate-spin' /> 正在加载执行记录…
        </div>
      ) : runs.length === 0 ? (
        <p className='py-10 text-center text-sm text-muted-foreground'>
          还没有执行记录
        </p>
      ) : (
        <div className='space-y-2'>
          {runs.map((run) => (
            <div key={run.id} className='rounded-md border p-3 text-xs'>
              <div className='flex flex-wrap items-center gap-2'>
                <Badge
                  variant='outline'
                  className={cn('font-normal', STATUS_CLASS[run.status])}
                >
                  {run.status}
                </Badge>
                <span className='text-muted-foreground'>
                  {run.triggerType === 'manual' ? '手动' : '定时'}
                </span>
                <span className='text-muted-foreground'>
                  {fmtDateTime(run.startedAt)}
                </span>
                <span className='font-mono text-muted-foreground'>
                  {run.durationMs}ms
                </span>
              </div>
              {run.output && (
                <p className='mt-2 break-all font-mono text-muted-foreground'>
                  {run.output}
                </p>
              )}
              {run.error && (
                <p className='mt-2 break-all font-mono text-destructive'>
                  {run.error}
                </p>
              )}
              {run.traceId && (
                <p className='mt-1 font-mono text-[10px] text-muted-foreground/70'>
                  trace: {run.traceId}
                </p>
              )}
            </div>
          ))}
        </div>
      )}
    </FormDialog>
  )
}

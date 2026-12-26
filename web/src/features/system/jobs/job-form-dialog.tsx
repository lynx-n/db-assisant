import { useState } from 'react'
import { Clock } from 'lucide-react'
import { toast } from 'sonner'
import { FormDialog } from '@/components/form-dialog'
import { Button } from '@/components/ui/button'
import { Checkbox } from '@/components/ui/checkbox'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { Textarea } from '@/components/ui/textarea'
import {
  createScheduledJob,
  updateScheduledJob,
  type ScheduledJob,
  type ScheduledJobInput,
} from './api'

const TIMEZONES = ['Asia/Shanghai', 'UTC']

export function JobFormDialog({
  job,
  handlers,
  onOpenChange,
  onSaved,
}: {
  job: ScheduledJob | null
  handlers: string[]
  onOpenChange: (open: boolean) => void
  onSaved: () => void
}) {
  const [name, setName] = useState(job?.name ?? '')
  const [handlerKey, setHandlerKey] = useState(
    job?.handlerKey ?? handlers[0] ?? ''
  )
  const [cronExpr, setCronExpr] = useState(job?.cronExpr ?? '*/10 * * * *')
  const [timezone, setTimezone] = useState(job?.timezone ?? 'Asia/Shanghai')
  const [enabled, setEnabled] = useState(job?.enabled ?? true)
  const [timeoutSeconds, setTimeoutSeconds] = useState(
    job?.timeoutSeconds ?? 300
  )
  const [maxRetries, setMaxRetries] = useState(job?.maxRetries ?? 0)
  const [payloadText, setPayloadText] = useState(
    JSON.stringify(job?.payload ?? {}, null, 2)
  )
  const [submitting, setSubmitting] = useState(false)

  async function save() {
    if (!name.trim() || !handlerKey || !cronExpr.trim()) {
      toast.error('任务名称、处理器和 cron 不能为空')
      return
    }
    let payload: Record<string, unknown>
    try {
      payload = JSON.parse(payloadText || '{}') as Record<string, unknown>
    } catch {
      toast.error('payload 不是合法 JSON')
      return
    }
    const input: ScheduledJobInput = {
      name: name.trim(),
      handlerKey,
      cronExpr: cronExpr.trim(),
      timezone,
      payload,
      enabled,
      timeoutSeconds,
      maxRetries,
      concurrencyPolicy: 'skip',
    }
    setSubmitting(true)
    try {
      if (job) await updateScheduledJob(job.id, input)
      else await createScheduledJob(input)
      toast.success(job ? '任务已更新' : '任务已创建')
      onOpenChange(false)
      onSaved()
    } catch (error) {
      toast.error(error instanceof Error ? error.message : '保存任务失败')
    } finally {
      setSubmitting(false)
    }
  }

  return (
    <FormDialog
      open
      onOpenChange={onOpenChange}
      title={job ? '编辑定时任务' : '新建定时任务'}
      description='cron 使用 5 段表达式，最小粒度为分钟；任务仅在管理面可见。'
      icon={Clock}
      size='lg'
      footer={
        <>
          <Button variant='outline' onClick={() => onOpenChange(false)}>
            取消
          </Button>
          <Button onClick={() => void save()} disabled={submitting}>
            {submitting ? '保存中…' : '保存'}
          </Button>
        </>
      }
    >
      <div className='grid gap-4'>
        <div className='grid gap-2'>
          <Label>任务名称</Label>
          <Input
            value={name}
            onChange={(e) => setName(e.target.value)}
            placeholder='如 系统账号密码轮换'
          />
        </div>
        <div className='grid gap-2'>
          <Label>处理器</Label>
          <Select value={handlerKey} onValueChange={setHandlerKey}>
            <SelectTrigger className='w-full'>
              <SelectValue placeholder='选择处理器' />
            </SelectTrigger>
            <SelectContent>
              {handlers.map((handler) => (
                <SelectItem key={handler} value={handler}>
                  {handler}
                </SelectItem>
              ))}
            </SelectContent>
          </Select>
        </div>
        <div className='grid gap-4 sm:grid-cols-2'>
          <div className='grid gap-2'>
            <Label>cron 表达式</Label>
            <Input
              value={cronExpr}
              onChange={(e) => setCronExpr(e.target.value)}
              placeholder='*/10 * * * *'
              className='font-mono'
            />
            <p className='text-xs text-muted-foreground'>
              5 段：分 时 日 月 周，例如 */10 * * * *
            </p>
          </div>
          <div className='grid gap-2'>
            <Label>时区</Label>
            <Select value={timezone} onValueChange={setTimezone}>
              <SelectTrigger className='w-full'>
                <SelectValue />
              </SelectTrigger>
              <SelectContent>
                {TIMEZONES.map((zone) => (
                  <SelectItem key={zone} value={zone}>
                    {zone}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
          </div>
        </div>
        <div className='grid gap-4 sm:grid-cols-2'>
          <div className='grid gap-2'>
            <Label>超时（秒）</Label>
            <Input
              type='number'
              value={timeoutSeconds}
              onChange={(e) => setTimeoutSeconds(Number(e.target.value))}
              min={1}
              max={3600}
            />
          </div>
          <div className='grid gap-2'>
            <Label>失败重试次数</Label>
            <Input
              type='number'
              value={maxRetries}
              onChange={(e) => setMaxRetries(Number(e.target.value))}
              min={0}
              max={10}
            />
          </div>
        </div>
        <label className='flex items-center gap-2 text-sm'>
          <Checkbox
            checked={enabled}
            onCheckedChange={(value) => setEnabled(value === true)}
          />
          启用任务
        </label>
        <div className='grid gap-2'>
          <Label>payload（JSON）</Label>
          <Textarea
            value={payloadText}
            onChange={(e) => setPayloadText(e.target.value)}
            className='min-h-24 font-mono text-xs'
          />
          <p className='text-xs text-muted-foreground'>
            没有参数时保持 {'{}'}；后端会按处理器做 schema 校验。
          </p>
        </div>
      </div>
    </FormDialog>
  )
}

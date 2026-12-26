import { useState } from 'react'
import { Check, Copy, ScrollText } from 'lucide-react'
import { toast } from 'sonner'
import { FormDialog } from '@/components/form-dialog'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { fmtDateTime } from '@/lib/format'
import { cn } from '@/lib/utils'
import type { AuditLog } from '../api'

const PLANE_LABEL: Record<string, string> = { admin: '管理面', tenant: '租户面' }
const RESULT_LABEL: Record<string, string> = { success: '成功', failed: '失败' }

function Field({ label, children }: { label: string; children: React.ReactNode }) {
  return (
    <div className='min-w-0'>
      <dt className='text-[11px] text-muted-foreground'>{label}</dt>
      <dd className='mt-0.5 truncate text-sm'>{children}</dd>
    </div>
  )
}

function prettyJson(raw?: string) {
  if (!raw) return '—'
  try {
    return JSON.stringify(JSON.parse(raw), null, 2)
  } catch {
    return raw
  }
}

/** 审计日志详情：列表只给概览，完整请求/追踪/明细在这里看 */
export function AuditLogDetailDialog({
  log,
  onOpenChange,
}: {
  log: AuditLog | null
  onOpenChange: (open: boolean) => void
}) {
  const [copied, setCopied] = useState(false)
  const json = prettyJson(log?.detailJson)

  async function copy() {
    if (!log) return
    try {
      await navigator.clipboard.writeText(
        JSON.stringify(
          { ...log, detailJson: prettyJson(log.detailJson) },
          null,
          2
        )
      )
      setCopied(true)
      toast.success('已复制整条记录')
      setTimeout(() => setCopied(false), 1500)
    } catch {
      toast.error('复制失败')
    }
  }

  return (
    <FormDialog
      open={!!log}
      onOpenChange={onOpenChange}
      title='审计详情'
      description='只追加记录，不可修改；完整字段与明细 JSON 如下。'
      icon={ScrollText}
      size='lg'
      footer={
        <>
          <Button variant='outline' onClick={() => void copy()}>
            {copied ? <Check /> : <Copy />} 复制记录
          </Button>
          <Button onClick={() => onOpenChange(false)}>关闭</Button>
        </>
      }
    >
      {log && (
        <div className='grid gap-4'>
          <dl className='grid gap-3 sm:grid-cols-2'>
            <Field label='时间'>{fmtDateTime(log.createdAt)}</Field>
            <Field label='平面'>
              <Badge variant='outline' className='font-normal'>
                {PLANE_LABEL[log.plane] ?? log.plane}
              </Badge>
            </Field>
            <Field label='操作人'>
              {log.actorName || '—'}
              <span className='ms-1 font-mono text-[10px] text-muted-foreground'>
                #{log.actorId ?? '—'}
              </span>
            </Field>
            <Field label='操作'>
              <span className='font-mono text-xs'>{log.action || '—'}</span>
            </Field>
            <Field label='结果'>
              <Badge
                variant='outline'
                className={cn(
                  'font-normal',
                  log.result === 'success'
                    ? 'border-emerald-500/30 bg-emerald-500/10 text-emerald-700 dark:text-emerald-400'
                    : 'border-destructive/30 bg-destructive/10 text-destructive'
                )}
              >
                {RESULT_LABEL[log.result] ?? log.result}
                {log.statusCode ? ` ${log.statusCode}` : ''}
              </Badge>
            </Field>
            <Field label='耗时'>
              {log.durationMs != null ? `${log.durationMs} ms` : '—'}
            </Field>
            <Field label='资源'>
              <span className='font-mono text-xs'>
                {log.resourceType || '—'}
                {log.resourceId ? `/${log.resourceId}` : ''}
              </span>
            </Field>
            <Field label='项目 / 租户'>
              <span className='font-mono text-xs'>
                project #{log.projectId ?? '—'} · tenant #{log.tenantId ?? '—'}
              </span>
            </Field>
          </dl>

          <div>
            <p className='mb-1 text-xs font-medium'>请求</p>
            <div className='rounded-md border bg-muted/40 p-2 font-mono text-xs break-all'>
              <span className='text-foreground'>{log.method}</span>{' '}
              {log.path || '—'}
            </div>
            <p className='mt-1 text-[11px] text-muted-foreground'>
              来源 {log.ip || '—'} · UA {log.userAgent || '—'}
            </p>
          </div>

          <div>
            <p className='mb-1 text-xs font-medium'>追踪</p>
            <dl className='grid gap-1 text-[11px] sm:grid-cols-2'>
              <div className='flex gap-1'>
                <dt className='text-muted-foreground'>Request</dt>
                <dd className='truncate font-mono'>{log.requestId || '—'}</dd>
              </div>
              <div className='flex gap-1'>
                <dt className='text-muted-foreground'>Trace</dt>
                <dd className='truncate font-mono'>{log.traceId || '—'}</dd>
              </div>
            </dl>
          </div>

          <div>
            <p className='mb-1 text-xs font-medium'>明细 JSON</p>
            <pre className='max-h-56 overflow-auto rounded-md border bg-muted/40 p-2 font-mono text-[11px] whitespace-pre-wrap'>
              {json}
            </pre>
          </div>
        </div>
      )}
    </FormDialog>
  )
}

import { fmtDateTime, humanizeSize } from '@/lib/format'
import { cn } from '@/lib/utils'
import type { AuditExecutionTask, AuditRuleHit, AuditTask } from '../api'
import { AuditSummary } from './audit-summary'
import { TaskStatusBadge } from './badges'

function Field({
  label,
  children,
}: {
  label: string
  children: React.ReactNode
}) {
  return (
    <div>
      <dt className='text-[11px] text-muted-foreground'>{label}</dt>
      <dd className='mt-0.5 text-sm'>{children}</dd>
    </div>
  )
}

/**
 * 工单总览：左「任务详情」、右「审核汇总」放在同一张工单里，
 * 用一条分隔线区分信息与判定，不再各自成为悬浮卡片。
 */
export function ChangeOverview({
  task,
  execution,
  totalStatements,
  auditing,
  ruleHits,
  ruleHitsLoading,
}: {
  task: AuditTask
  execution?: AuditExecutionTask
  totalStatements: number
  auditing: boolean
  ruleHits: AuditRuleHit[]
  ruleHitsLoading: boolean
}) {
  const accent =
    task.auditStatus === 'APPROVED'
      ? 'border-l-emerald-500'
      : task.auditStatus === 'REJECTED'
        ? 'border-l-destructive'
        : 'border-l-amber-500'

  return (
    <section
      className={cn(
        'mb-4 overflow-hidden rounded-lg border border-l-4 bg-card',
        accent
      )}
    >
      <div className='grid lg:grid-cols-[minmax(0,1.08fr)_minmax(0,1fr)]'>
        <div className='p-4'>
          <h2 className='text-sm font-medium'>任务详情</h2>
          <div className='mt-2 flex items-center gap-2'>
            <span className='text-[11px] text-muted-foreground'>任务状态</span>
            <TaskStatusBadge
              auditStatus={task.auditStatus}
              executionStatus={execution?.status}
            />
          </div>
          <dl className='mt-3 grid gap-x-6 gap-y-3 sm:grid-cols-2'>
            <Field label='实例名称'>
              {task.instanceName || '—'}
            </Field>
            <Field label='实例 ID'>
              <span className='font-mono text-xs break-all'>
                {task.instanceId || '—'}
              </span>
            </Field>
            <Field label='数据库'>
              <span className='font-mono text-sm'>
                {task.schemaName || '—'}
              </span>
            </Field>
            <Field label='数据库类型'>{task.dbType || '—'}</Field>
            <Field label='数据库 IP'>
              <span className='font-mono text-sm'>
                {task.instanceIp || '—'}
              </span>
            </Field>
            <Field label='脚本文件'>
              <span className='font-mono text-xs break-all'>
                {task.fileName || '—'}
              </span>
              {task.fileSize ? (
                <span className='ms-2 text-[11px] text-muted-foreground'>
                  {humanizeSize(task.fileSize)}
                </span>
              ) : null}
            </Field>
            <Field label='创建人'>{task.createdBy || '—'}</Field>
            <Field label='创建时间'>
              <span className='text-xs'>{fmtDateTime(task.createdTime)}</span>
            </Field>
          </dl>

          <div className='mt-3 border-t pt-3'>
            <div className='text-[11px] text-muted-foreground'>变更说明</div>
            <p
              className={cn(
                'mt-0.5 text-sm whitespace-pre-wrap',
                !task.remark && 'text-muted-foreground'
              )}
            >
              {task.remark || '—'}
            </p>
          </div>
        </div>

        <div className='border-t p-4 lg:border-s lg:border-t-0'>
          <AuditSummary
            task={task}
            totalStatements={totalStatements}
            auditing={auditing}
            ruleHits={ruleHits}
            ruleHitsLoading={ruleHitsLoading}
          />
        </div>
      </div>
    </section>
  )
}

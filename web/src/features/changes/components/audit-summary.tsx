import { useState } from 'react'
import { ChevronRight, Loader2 } from 'lucide-react'
import { fmtDateTime } from '@/lib/format'
import { cn } from '@/lib/utils'
import { Button } from '@/components/ui/button'
import type { AuditRuleHit, AuditTask } from '../api'
import { parseAuditSummary } from '../audit-summary-utils'
import {
  AUDIT_RULE_PREVIEW_COUNT,
  ruleLevelClass,
  ruleLevelLabel,
  ruleMessageText,
  ruleSeverityRank,
} from '../audit-rule-utils'
import { AuditStatusBadge } from './badges'
import { RuleHitsDialog } from './rule-hits-dialog'

function Metric({
  label,
  value,
  tone = 'default',
}: {
  label: string
  value: number
  tone?: 'default' | 'success' | 'danger'
}) {
  return (
    <div>
      <dt className='text-[11px] text-muted-foreground'>{label}</dt>
      <dd
        className={cn(
          'mt-0.5 text-xl font-semibold tabular-nums',
          tone === 'success' &&
            value > 0 &&
            'text-emerald-700 dark:text-emerald-400',
          tone === 'danger' && value > 0 && 'text-destructive'
        )}
      >
        {value}
      </dd>
    </div>
  )
}

function RuleHitRow({ hit }: { hit: AuditRuleHit }) {
  return (
    <div className='flex items-start gap-2 border-t py-2 text-xs first:border-t-0 first:pt-0'>
      <span
        className={cn(
          'shrink-0 rounded px-1.5 py-0.5 text-[10px] font-medium',
          ruleLevelClass(hit.level)
        )}
      >
        {ruleLevelLabel(hit.level)}
      </span>
      <span className='min-w-0 flex-1 break-words'>
        {ruleMessageText(hit.message)}
      </span>
      <span className='shrink-0 text-[11px] text-muted-foreground'>
        {hit.count} 条
      </span>
    </div>
  )
}

/**
 * 审核汇总：作为「任务详情」右侧的判定区展示。
 * 几千条规则命中时只在总览露出少量高危规则，全部明细在弹窗里搜索/筛选/分页。
 */
export function AuditSummary({
  task,
  totalStatements,
  auditing,
  ruleHits,
  ruleHitsLoading,
}: {
  task: AuditTask
  totalStatements: number
  auditing: boolean
  ruleHits: AuditRuleHit[]
  ruleHitsLoading: boolean
}) {
  const [allRulesOpen, setAllRulesOpen] = useState(false)
  const summary = parseAuditSummary(task.auditResult)
  const status = task.auditStatus
  const pending = status === 'PENDING' || !status

  const sortedRuleHits = [...ruleHits].sort((a, b) => {
    const rank = ruleSeverityRank(a.level) - ruleSeverityRank(b.level)
    return rank !== 0 ? rank : b.count - a.count
  })
  const highRiskHits = sortedRuleHits.filter(
    (hit) => hit.level === 'ERROR' || hit.level === 'WARNING'
  )
  const previewPool = highRiskHits.length > 0 ? highRiskHits : sortedRuleHits
  const previewRuleHits = previewPool.slice(0, AUDIT_RULE_PREVIEW_COUNT)
  const ruleGroupLabel = highRiskHits.length > 0 ? '高危规则' : '命中规则'
  const ruleGroupCount =
    highRiskHits.length > 0 ? highRiskHits.length : sortedRuleHits.length

  const conclusion =
    status === 'APPROVED'
      ? '审核通过，可以执行 SQL。'
      : status === 'REJECTED'
        ? '审核未通过，存在错误级问题，当前不能执行。'
        : '尚未完成审核。'

  return (
    <div className='flex h-full flex-col'>
      <div className='flex flex-wrap items-center gap-2'>
        <h2 className='text-sm font-medium'>审核汇总</h2>
        <AuditStatusBadge status={status} />
        {auditing && (
          <Loader2 className='size-3.5 animate-spin text-muted-foreground' />
        )}
      </div>

      {summary ? (
        <>
          <dl className='mt-3 grid grid-cols-2 gap-x-6 gap-y-3 sm:grid-cols-4'>
            <Metric label='SQL 总数' value={summary.total} />
            <Metric label='通过' value={summary.passed} tone='success' />
            <Metric label='未通过' value={summary.rejected} tone='danger' />
            <Metric label='命中规则' value={summary.hits} />
          </dl>

          <div className='mt-3 flex flex-wrap gap-1.5 text-xs'>
            <span
              className={cn(
                'rounded border px-2 py-0.5',
                summary.errors > 0
                  ? 'border-destructive/30 bg-destructive/10 text-destructive'
                  : 'border-border text-muted-foreground'
              )}
            >
              错误 {summary.errors}
            </span>
            <span
              className={cn(
                'rounded border px-2 py-0.5',
                summary.warnings > 0
                  ? 'border-amber-500/30 bg-amber-500/10 text-amber-700 dark:text-amber-400'
                  : 'border-border text-muted-foreground'
              )}
            >
              警告 {summary.warnings}
            </span>
            <span
              className={cn(
                'rounded border px-2 py-0.5',
                summary.notices > 0
                  ? 'border-sky-500/30 bg-sky-500/10 text-sky-700 dark:text-sky-400'
                  : 'border-border text-muted-foreground'
              )}
            >
              提示 {summary.notices}
            </span>
          </div>

          <p className='mt-2 text-xs text-muted-foreground'>
            审核人 {task.auditedBy || '—'}
            <span className='mx-1.5'>·</span>
            {fmtDateTime(task.auditedTime)}
          </p>

          <div className='mt-auto pt-3'>
            {ruleHitsLoading ? (
              <div className='flex items-center gap-2 text-xs text-muted-foreground'>
                <Loader2 className='size-3.5 animate-spin' /> 加载命中规则...
              </div>
            ) : sortedRuleHits.length > 0 ? (
              <>
                <div className='flex items-center justify-between text-xs'>
                  <span className='font-medium'>{ruleGroupLabel}</span>
                  <span className='text-[11px] text-muted-foreground'>
                    {ruleGroupCount.toLocaleString()} 条
                  </span>
                </div>
                <div className='mt-1 border-t pt-1'>
                  {previewRuleHits.map((hit, index) => (
                    <RuleHitRow
                      key={`preview-${hit.level}-${hit.message}-${index}`}
                      hit={hit}
                    />
                  ))}
                </div>
                {sortedRuleHits.length > previewRuleHits.length && (
                  <Button
                    type='button'
                    variant='outline'
                    size='sm'
                    className='mt-2 w-full justify-between'
                    onClick={() => setAllRulesOpen(true)}
                  >
                    <span>
                      查看全部 {sortedRuleHits.length.toLocaleString()} 条
                    </span>
                    <ChevronRight className='size-3.5' />
                  </Button>
                )}
                <RuleHitsDialog
                  open={allRulesOpen}
                  onOpenChange={setAllRulesOpen}
                  auditTaskId={task.id}
                  hits={sortedRuleHits}
                />
              </>
            ) : (
              <p className='text-xs text-muted-foreground'>未命中审核规则</p>
            )}
          </div>
        </>
      ) : (
        <div className='mt-2 space-y-2'>
          <p
            className={cn(
              'text-sm',
              status === 'REJECTED'
                ? 'text-destructive'
                : 'text-muted-foreground'
            )}
          >
            {auditing
              ? '正在审核 SQL，请稍候...'
              : pending
                ? `共 ${totalStatements} 条 SQL 已解析，尚未审核。请在 SQL 明细右上角点击“审核”。`
                : task.auditResult || conclusion}
          </p>
          {status === 'REJECTED' && task.auditResult && (
            <pre className='max-h-40 overflow-auto rounded-md bg-muted p-3 font-mono text-xs whitespace-pre-wrap'>
              {task.auditResult}
            </pre>
          )}
        </div>
      )}
    </div>
  )
}

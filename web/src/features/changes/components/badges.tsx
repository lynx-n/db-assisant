import { Badge } from '@/components/ui/badge'
import { cn } from '@/lib/utils'
import { AUDIT_STATUS_LABEL, EXEC_STATUS_LABEL, RISK_LABEL } from '../api'
import { resolveTaskStatus } from '../task-status'

const AUDIT_CLASS: Record<string, string> = {
  PENDING: 'border-amber-500/30 bg-amber-500/10 text-amber-700 dark:text-amber-400',
  APPROVED: 'border-emerald-500/30 bg-emerald-500/10 text-emerald-700 dark:text-emerald-400',
  REJECTED: 'border-destructive/30 bg-destructive/10 text-destructive',
}

const EXEC_CLASS: Record<string, string> = {
  PENDING: 'border-slate-500/30 bg-slate-500/10 text-slate-600 dark:text-slate-300',
  RUNNING: 'border-sky-500/30 bg-sky-500/10 text-sky-700 dark:text-sky-400',
  COMPLETED: 'border-emerald-500/30 bg-emerald-500/10 text-emerald-700 dark:text-emerald-400',
  FAILED: 'border-destructive/30 bg-destructive/10 text-destructive',
  CANCELLED: 'border-slate-500/30 bg-slate-500/10 text-slate-600 dark:text-slate-300',
}

const RISK_CLASS: Record<string, string> = {
  CRITICAL: 'border-destructive/40 bg-destructive/15 text-destructive',
  HIGH: 'border-orange-500/30 bg-orange-500/10 text-orange-700 dark:text-orange-400',
  MEDIUM: 'border-amber-500/30 bg-amber-500/10 text-amber-700 dark:text-amber-400',
  LOW: 'border-sky-500/30 bg-sky-500/10 text-sky-700 dark:text-sky-400',
  NONE: 'border-slate-500/30 bg-slate-500/10 text-slate-600 dark:text-slate-300',
  NOT_AUDIT: 'border-slate-500/30 bg-slate-500/10 text-slate-600 dark:text-slate-300',
}

export function AuditStatusBadge({ status }: { status?: string }) {
  const key = status ?? ''
  return (
    <Badge variant='outline' className={cn('font-normal', AUDIT_CLASS[key])}>
      {AUDIT_STATUS_LABEL[key] ?? key ?? '-'}
    </Badge>
  )
}

export function ExecStatusBadge({ status }: { status?: string }) {
  const key = status ?? ''
  return (
    <Badge variant='outline' className={cn('font-normal', EXEC_CLASS[key])}>
      {EXEC_STATUS_LABEL[key] ?? key ?? '-'}
    </Badge>
  )
}

export function TaskStatusBadge({
  auditStatus,
  executionStatus,
}: {
  auditStatus?: string
  executionStatus?: string
}) {
  const status = resolveTaskStatus(auditStatus, executionStatus)
  return (
    <Badge variant='outline' className={cn('font-normal', status.className)}>
      {status.label}
    </Badge>
  )
}

export function RiskBadge({ level }: { level?: string }) {
  const key = level ?? ''
  return (
    <Badge variant='outline' className={cn('font-normal', RISK_CLASS[key])}>
      {RISK_LABEL[key] ?? key ?? '-'}
    </Badge>
  )
}

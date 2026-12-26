import { useState, type ReactNode } from 'react'
import { Check, Loader2, Play, RefreshCw, ShieldCheck, Square } from 'lucide-react'
import { Button } from '@/components/ui/button'
import { FormDialog } from '@/components/form-dialog'
import type { AuditExecutionTask, AuditTask } from '../api'

export function SqlActionControls({
  task,
  executions,
  auditing,
  canWrite,
  onAudit,
  onExecute,
  onKill,
  children,
}: {
  task: AuditTask
  executions: AuditExecutionTask[]
  auditing: boolean
  canWrite: boolean
  onAudit: () => Promise<void>
  onExecute: () => Promise<void>
  onKill: (executionTaskId: string) => Promise<void>
  children: (actions: ReactNode) => ReactNode
}) {
  const [executing, setExecuting] = useState(false)
  const [killing, setKilling] = useState(false)
  const [confirmExecuteOpen, setConfirmExecuteOpen] = useState(false)
  const [confirmKillOpen, setConfirmKillOpen] = useState(false)

  const latest = executions[0]
  const running = executions.find((execution) => execution.status === 'RUNNING')
  const auditStatus = task.auditStatus
  const approved = auditStatus === 'APPROVED'
  const completed = latest?.status === 'COMPLETED'
  const canContinue =
    !!latest && ['FAILED', 'CANCELLED'].includes(latest.status)

  async function handleExecute() {
    setExecuting(true)
    try {
      await onExecute()
      setConfirmExecuteOpen(false)
    } catch {
      // 错误提示由页面统一处理，保留确认框让用户修正后重试。
    } finally {
      setExecuting(false)
    }
  }

  async function handleKill() {
    if (!running) return
    setKilling(true)
    try {
      await onKill(running.id)
      setConfirmKillOpen(false)
    } catch {
      // 错误提示由页面统一处理。
    } finally {
      setKilling(false)
    }
  }

  const primaryAuditLabel = auditing
    ? '审核中'
    : auditStatus === 'PENDING' || !auditStatus
      ? '审核'
      : '重新审核'
  const primaryExecutionLabel = running
    ? '执行中'
    : executing
      ? '提交中'
      : completed
        ? '已完成'
        : canContinue
          ? '继续执行'
          : '执行 SQL'
  const auditButton = (
    <Button
      size='sm'
      onClick={() => void onAudit()}
      disabled={auditing || !!running}
    >
      {auditing ? (
        <Loader2 className='animate-spin' />
      ) : auditStatus === 'REJECTED' ? (
        <RefreshCw />
      ) : (
        <ShieldCheck />
      )}
      {primaryAuditLabel}
    </Button>
  )
  const executeButton = (
    <Button
      size='sm'
      onClick={() => setConfirmExecuteOpen(true)}
      disabled={executing || completed || !!running}
    >
      {running || executing ? (
        <Loader2 className='animate-spin' />
      ) : completed ? (
        <Check />
      ) : (
        <Play />
      )}
      {primaryExecutionLabel}
    </Button>
  )
  const killButton = (
    <Button
      variant='destructive'
      size='sm'
      onClick={() => setConfirmKillOpen(true)}
      disabled={killing || running?.cancelRequested}
    >
      <Square /> {running?.cancelRequested ? '终止中' : '终止会话'}
    </Button>
  )
  const actions = (
    <>
      {canWrite && auditButton}
      {canWrite && approved && !completed && executeButton}
      {canWrite && running && killButton}
    </>
  )

  return (
    <>
      {children(actions)}

      <FormDialog
        open={confirmExecuteOpen}
        onOpenChange={setConfirmExecuteOpen}
        title='确认执行 SQL'
        description='执行会按顺序提交该任务中未完成的 SQL，遇到错误会立即停止。'
        size='md'
        footer={
          <>
            <Button
              variant='outline'
              onClick={() => setConfirmExecuteOpen(false)}
              disabled={executing}
            >
              取消
            </Button>
            <Button onClick={() => void handleExecute()} disabled={executing}>
              {executing ? '执行中...' : '确认执行'}
            </Button>
          </>
        }
      >
        <div className='space-y-2 text-sm text-muted-foreground'>
          <p>
            目标实例：{task.instanceName || task.instanceId || '—'} /{' '}
            {task.schemaName || '—'}
          </p>
          <p>DDL 语句在 MySQL 中可能无法回滚，请确认变更内容与目标库。</p>
          <p>
            当前任务剩余待执行记录以服务端校验为准；首次执行会创建新的执行任务并记录数据库会话
            ID。
          </p>
        </div>
      </FormDialog>

      <FormDialog
        open={confirmKillOpen}
        onOpenChange={setConfirmKillOpen}
        title='确认终止数据库会话'
        description='终止后当前正在执行的 SQL 可能失败，后续 SQL 不会再执行。'
        size='md'
        footer={
          <>
            <Button
              variant='outline'
              onClick={() => setConfirmKillOpen(false)}
              disabled={killing}
            >
              取消
            </Button>
            <Button
              variant='destructive'
              onClick={() => void handleKill()}
              disabled={killing}
            >
              {killing ? '终止中...' : '确认终止'}
            </Button>
          </>
        }
      >
        <div className='space-y-2 text-sm'>
          <p>
            执行任务 ID：
            <span className='font-mono'>{running?.id || '—'}</span>
          </p>
          <p>
            数据库会话 ID：
            <span className='font-mono'>{running?.sessionId || '—'}</span>
          </p>
        </div>
      </FormDialog>

    </>
  )
}

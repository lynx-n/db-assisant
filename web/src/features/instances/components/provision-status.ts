import type { ProvisionTaskStatus } from '../api'

export const TASK_STATUS_LABEL: Record<ProvisionTaskStatus, string> = {
  PENDING: '排队中',
  RUNNING: '执行中',
  SUCCEEDED: '创建成功',
  FAILED: '创建失败',
  ROLLBACK_FAILED: '回滚失败',
  INTERRUPTED: '已中断',
}

export const PROVIDER_LABEL: Record<string, string> = {
  tencentcloud: '腾讯云',
  tencent: '腾讯云',
  aliyun: '阿里云',
  volcengine: '火山引擎',
  aws: 'AWS',
}

export function isTerminalTask(status: ProvisionTaskStatus) {
  return (
    status === 'SUCCEEDED' ||
    status === 'FAILED' ||
    status === 'ROLLBACK_FAILED' ||
    status === 'INTERRUPTED'
  )
}

export function taskStatusClass(status: ProvisionTaskStatus) {
  switch (status) {
    case 'SUCCEEDED':
      return 'border-emerald-500/30 bg-emerald-500/10 text-emerald-700 dark:text-emerald-400'
    case 'RUNNING':
      return 'border-sky-500/30 bg-sky-500/10 text-sky-700 dark:text-sky-400'
    case 'PENDING':
      return 'border-amber-500/30 bg-amber-500/10 text-amber-700 dark:text-amber-400'
    default:
      return 'border-destructive/30 bg-destructive/10 text-destructive'
  }
}

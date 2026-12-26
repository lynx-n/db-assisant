export interface TaskStatusInfo {
  label: string
  className: string
}

/** 任务状态 = 审核状态 + 最近一次执行状态，和详情页保持一致 */
export function resolveTaskStatus(
  auditStatus?: string,
  executionStatus?: string
): TaskStatusInfo {
  if (!auditStatus || auditStatus === 'PENDING') {
    return {
      label: '待审核',
      className:
        'border-amber-500/30 bg-amber-500/10 text-amber-700 dark:text-amber-400',
    }
  }
  if (auditStatus === 'REJECTED') {
    return {
      label: '审核未通过',
      className:
        'border-destructive/30 bg-destructive/10 text-destructive',
    }
  }
  switch (executionStatus) {
    case 'RUNNING':
      return {
        label: '执行中',
        className:
          'border-sky-500/30 bg-sky-500/10 text-sky-700 dark:text-sky-400',
      }
    case 'COMPLETED':
      return {
        label: '已完成',
        className:
          'border-emerald-500/30 bg-emerald-500/10 text-emerald-700 dark:text-emerald-400',
      }
    case 'FAILED':
      return {
        label: '执行失败',
        className:
          'border-destructive/30 bg-destructive/10 text-destructive',
      }
    case 'CANCELLED':
      return {
        label: '已取消',
        className:
          'border-slate-500/30 bg-slate-500/10 text-slate-600 dark:text-slate-300',
      }
    default:
      return {
        label: '待执行',
        className:
          'border-slate-500/30 bg-slate-500/10 text-slate-600 dark:text-slate-300',
      }
  }
}

/** 列表筛选项与后端 taskStatus 参数对应 */
export const TASK_STATUS_OPTIONS = [
  { label: '待审核', value: 'PENDING' },
  { label: '审核未通过', value: 'REJECTED' },
  { label: '待执行', value: 'WAITING' },
  { label: '执行中', value: 'RUNNING' },
  { label: '已完成', value: 'COMPLETED' },
  { label: '执行失败', value: 'FAILED' },
  { label: '已取消', value: 'CANCELLED' },
]

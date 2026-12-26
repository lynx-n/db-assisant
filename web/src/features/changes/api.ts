import { api, type PageResult } from '@/lib/request'

export interface AuditTask {
  id: string
  title: string
  instanceId: string
  instanceName: string
  instanceIp: string
  schemaName: string
  dbType: string
  fileName: string
  type: string
  fileSize?: number
  remark?: string
  auditStatus: string
  executionStatus?: string
  auditResult?: string
  auditedBy?: string
  auditedTime?: string
  createdBy: string
  createdTime: string
  updatedTime?: string
}

export interface AuditTaskDetail {
  id: string
  auditTaskId: string
  statement: string
  sqlType: string
  tableName?: string
  databaseName?: string
  affectedRows?: number
  executionTime?: number
  riskLevel?: string
  auditStatus: string
  executionStatus: string
  executionResult?: string
  auditResult?: string
  auditedBy?: string
  auditedTime?: string
  executedBy?: string
  executedTime?: string
  executionTaskId?: string
  createdTime?: string
}

export const listAuditTasks = (query: {
  pageNum: number
  pageSize: number
  type?: string
  status?: string
  taskStatus?: string
  keyword?: string
  createdBy?: string
  startDate?: string
  endDate?: string
}): Promise<PageResult<AuditTask>> =>
  api.pageGet<AuditTask>('/tenant/api/v1/change/audit/task', query)

export const listAuditTaskDetail = (query: {
  auditTaskId: string
  page: number
  pageSize: number
  keyword?: string
  sqlType?: string
  riskLevel?: string
  auditStatus?: string
  executionStatus?: string
}): Promise<PageResult<AuditTaskDetail>> =>
  api.pageGet<AuditTaskDetail>('/tenant/api/v1/change/audit/task/detail', query)

export interface AuditRuleHit {
  level: string
  message: string
  count: number
}

export const listAuditTaskRuleHits = (auditTaskId: string) =>
  api.get<AuditRuleHit[]>('/tenant/api/v1/change/audit/task/rules', {
    auditTaskId,
  })

/** 命中某条规则的具体 SQL 明细 */
export const listAuditRuleSQLs = (query: {
  auditTaskId: string
  level: string
  message: string
  keyword?: string
  page: number
  pageSize: number
}): Promise<PageResult<AuditTaskDetail>> =>
  api.pageGet<AuditTaskDetail>(
    '/tenant/api/v1/change/audit/task/rule-sqls',
    query
  )

/** 后端接收 multipart：file / title / instanceId / dbType / schemaName */
export const createAuditTask = (form: FormData) =>
  api.post<AuditTask>('/tenant/api/v1/change/audit/task', form, {
    headers: { 'Content-Type': 'multipart/form-data' },
  })

/** 使用规则引擎审核指定任务，返回更新后的任务（含审核状态与摘要） */
export const runAuditTask = (auditTaskId: string) =>
  api.post<AuditTask>(
    '/tenant/api/v1/change/audit/task/run',
    { auditTaskId },
    { timeout: 120000 }
  )

export interface AuditExecutionTask {
  id: string
  auditTaskId: string
  instanceId: string
  schemaName: string
  dbType: string
  status: string
  sessionId: string
  cancelRequested?: boolean
  cancelRequestedBy?: string
  cancelRequestedAt?: string
  totalStatements: number
  executedStatements: number
  successStatements: number
  failedStatements: number
  cancelledStatements: number
  executedBy: string
  startedAt?: string
  finishedAt?: string
  errorMessage?: string
  createdTime?: string
  updatedTime?: string
}

/** 以任务为粒度执行审核任务中未完成的 SQL */
export const executeAuditTask = (auditTaskId: string) =>
  api.post<AuditExecutionTask>(
    '/tenant/api/v1/change/audit/task/execute',
    { auditTaskId },
    { timeout: 30000 }
  )

export const listAuditExecutionTasks = (auditTaskId: string) =>
  api.get<AuditExecutionTask[]>('/tenant/api/v1/change/audit/task/executions', {
    auditTaskId,
  })

export const getAuditExecutionTask = (executionTaskId: string) =>
  api.get<AuditExecutionTask>('/tenant/api/v1/change/audit/execution', {
    executionTaskId,
  })

export const killAuditExecutionTask = (executionTaskId: string) =>
  api.post<AuditExecutionTask>(
    '/tenant/api/v1/change/audit/execution/kill',
    { executionTaskId },
    { timeout: 30000 }
  )

export interface AuditRule {
  id: string
  dbType: string
  handlerKey?: string
  name: string
  category: string
  description?: string
  impact?: string
  message?: string
  level: string
  params?: Array<{ key: string; value: string; desc: string; type: string }>
  allowOffline?: boolean
  enabled: boolean
  version?: number
}

export const listAuditRules = (query?: {
  dbType?: string
  enabled?: boolean
}) => api.get<AuditRule[]>('/tenant/api/v1/change/audit/rules', query)

export const SQL_TYPE_LABEL: Record<string, string> = {
  DDL: 'DDL',
  DML: 'DML',
  DQL: 'DQL',
  DCL: 'DCL',
  UNKNOWN: '未知',
}

export const AUDIT_STATUS_LABEL: Record<string, string> = {
  PENDING: '待审核',
  APPROVED: '已通过',
  REJECTED: '已拒绝',
}

export const EXEC_STATUS_LABEL: Record<string, string> = {
  PENDING: '待执行',
  RUNNING: '执行中',
  COMPLETED: '已完成',
  FAILED: '失败',
  CANCELLED: '已取消',
}

export const RISK_LABEL: Record<string, string> = {
  CRITICAL: '致命',
  HIGH: '高',
  MEDIUM: '中',
  LOW: '低',
  NONE: '无',
  NOT_AUDIT: '未审核',
}

/** 详情页通过 sessionStorage 传递列表里选中的任务，避免再开一个接口 */
const CURRENT_TASK_KEY = 'currentAuditTask'

export function stashAuditTask(task: AuditTask) {
  sessionStorage.setItem(CURRENT_TASK_KEY, JSON.stringify(task))
}

export function readAuditTask(): AuditTask | null {
  const raw = sessionStorage.getItem(CURRENT_TASK_KEY)
  if (!raw) return null
  try {
    return JSON.parse(raw) as AuditTask
  } catch {
    return null
  }
}

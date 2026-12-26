import { api } from '@/lib/request'

export type ScheduledJobStatus =
  | 'PENDING'
  | 'RUNNING'
  | 'SUCCEEDED'
  | 'FAILED'
  | 'SKIPPED'

export interface ScheduledJob {
  id: number
  name: string
  handlerKey: string
  cronExpr: string
  timezone: string
  payload: Record<string, unknown>
  enabled: boolean
  timeoutSeconds: number
  maxRetries: number
  concurrencyPolicy: string
  nextRunAt?: string
  lastRunAt?: string
  lastStatus: ScheduledJobStatus
  lastError?: string
  createdBy: string
  createdAt: string
  updatedAt: string
}

export interface ScheduledJobInput {
  name: string
  handlerKey: string
  cronExpr: string
  timezone: string
  payload: Record<string, unknown>
  enabled: boolean
  timeoutSeconds: number
  maxRetries: number
  concurrencyPolicy: string
}

export interface ScheduledJobRun {
  id: number
  jobId: number
  triggerType: 'cron' | 'manual'
  status: ScheduledJobStatus
  startedAt: string
  finishedAt?: string
  durationMs: number
  output?: string
  error?: string
  traceId?: string
}

export const listScheduledJobHandlers = () =>
  api.get<string[]>('/tenant/api/v1/system/jobs/handlers')

export const listScheduledJobs = (params: { page: number; pageSize: number }) =>
  api.pageGet<ScheduledJob>('/tenant/api/v1/system/jobs', params)

export const createScheduledJob = (body: ScheduledJobInput) =>
  api.post<ScheduledJob>('/tenant/api/v1/system/jobs', body)

export const updateScheduledJob = (id: number, body: ScheduledJobInput) =>
  api.put<ScheduledJob>(`/tenant/api/v1/system/jobs/${id}`, body)

export const deleteScheduledJob = (id: number) =>
  api.delete<unknown>(`/tenant/api/v1/system/jobs/${id}`)

export const runScheduledJob = (id: number) =>
  api.post<ScheduledJobRun>(`/tenant/api/v1/system/jobs/${id}/run`, {})

export const listScheduledJobRuns = (
  id: number,
  params: { page: number; pageSize: number }
) =>
  api.pageGet<ScheduledJobRun>(
    `/tenant/api/v1/system/jobs/${id}/runs`,
    params
  )

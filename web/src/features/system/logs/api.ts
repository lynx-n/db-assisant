import { api } from '@/lib/request'

export type AuditPlane = 'tenant' | 'admin'
export type AuditResult = 'success' | 'failed'

export interface AuditLog {
  id: number
  plane: AuditPlane
  tenantId: number
  projectId: number
  actorId: number
  actorName: string
  action: string
  resourceType: string
  resourceId: string
  method: string
  path: string
  result: AuditResult
  statusCode: number
  durationMs: number
  ip: string
  userAgent: string
  requestId: string
  traceId: string
  detailJson: string
  createdAt: string
}

export interface AuditLogFilters {
  plane?: string
  actor?: string
  action?: string
  result?: string
  keyword?: string
  from?: string
  to?: string
}

type PageParams = AuditLogFilters & { page: number; pageSize: number }

export const listTenantAuditLogs = (params: PageParams) =>
  api.pageGet<AuditLog>('/tenant/api/v1/logs', params)

export const listAdminAuditLogs = (params: PageParams) =>
  api.pageGet<AuditLog>('/tenant/api/v1/system/logs', params)

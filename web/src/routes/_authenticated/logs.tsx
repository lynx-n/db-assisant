import { createFileRoute } from '@tanstack/react-router'
import { AuditLogs } from '@/features/system/logs/audit-logs'

export const Route = createFileRoute('/_authenticated/logs')({
  component: AuditLogs,
})

import { createFileRoute, redirect } from '@tanstack/react-router'
import { useAuthStore } from '@/stores/auth-store'
import { AuditLogs } from '@/features/system/logs/audit-logs'

export const Route = createFileRoute('/_authenticated/system/logs')({
  beforeLoad: () => {
    if (useAuthStore.getState().auth.viewRole !== 'admin') {
      throw redirect({ to: '/instances' })
    }
  },
  component: AuditLogs,
})

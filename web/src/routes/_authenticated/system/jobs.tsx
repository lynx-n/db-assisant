import { createFileRoute, redirect } from '@tanstack/react-router'
import { useAuthStore } from '@/stores/auth-store'
import { ScheduledJobs } from '@/features/system/jobs/scheduled-jobs'

export const Route = createFileRoute('/_authenticated/system/jobs')({
  beforeLoad: () => {
    if (useAuthStore.getState().auth.viewRole !== 'admin') {
      throw redirect({ to: '/instances' })
    }
  },
  component: ScheduledJobs,
})

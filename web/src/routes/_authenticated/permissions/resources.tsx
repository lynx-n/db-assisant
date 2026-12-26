import { createFileRoute, redirect } from '@tanstack/react-router'
import { useAuthStore } from '@/stores/auth-store'
import { GrantsPage } from '@/features/rbac/grants-page'

export const Route = createFileRoute('/_authenticated/permissions/resources')({
  beforeLoad: () => {
    if (useAuthStore.getState().auth.viewRole !== 'admin') {
      throw redirect({ to: '/instances' })
    }
  },
  component: GrantsPage,
})

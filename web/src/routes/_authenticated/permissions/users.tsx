import { createFileRoute, redirect } from '@tanstack/react-router'
import { useAuthStore } from '@/stores/auth-store'
import { UserPage } from '@/features/rbac/user-page'

export const Route = createFileRoute('/_authenticated/permissions/users')({
  beforeLoad: () => {
    if (useAuthStore.getState().auth.viewRole !== 'admin') {
      throw redirect({ to: '/instances' })
    }
  },
  component: UserPage,
})

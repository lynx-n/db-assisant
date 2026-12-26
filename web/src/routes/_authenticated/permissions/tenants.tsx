import { createFileRoute, redirect } from '@tanstack/react-router'
import { useAuthStore } from '@/stores/auth-store'
import { OrgPage } from '@/features/rbac/org-page'

export const Route = createFileRoute('/_authenticated/permissions/tenants')({
  beforeLoad: () => {
    if (useAuthStore.getState().auth.viewRole !== 'admin') {
      throw redirect({ to: '/instances' })
    }
  },
  component: OrgPage,
})

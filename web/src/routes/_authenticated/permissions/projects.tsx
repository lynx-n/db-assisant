import { createFileRoute, redirect } from '@tanstack/react-router'
import { useAuthStore } from '@/stores/auth-store'
import { ProjectPage } from '@/features/rbac/project-page'

export const Route = createFileRoute('/_authenticated/permissions/projects')({
  beforeLoad: () => {
    if (useAuthStore.getState().auth.viewRole !== 'admin') {
      throw redirect({ to: '/instances' })
    }
  },
  component: ProjectPage,
})

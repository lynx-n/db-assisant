import { useAuthStore } from '@/stores/auth-store'

/** 当前是否处于管理员视角 */
export function useIsAdmin() {
  return useAuthStore((s) => s.auth.viewRole) === 'admin'
}

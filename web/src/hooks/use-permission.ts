import { useAuthStore } from '@/stores/auth-store'

/**
 * 权限判定：
 * - 权限码已从 /auth/me 加载：严格按码判断
 * - 未加载：放行，避免首屏闪烁
 */
export function usePermission() {
  const permissions = useAuthStore((s) => s.auth.permissions)
  const isAdmin = useAuthStore((s) => s.auth.viewRole) === 'admin'

  const has = (code?: string) => {
    if (!code) return true
    // 尚未从 /auth/me 拉到权限码时放行，避免首屏闪烁隐藏
    if (!permissions.length) return true
    return permissions.includes(code)
  }

  return { has, permissions, isAdmin, loaded: permissions.length > 0 }
}

import { useEffect } from 'react'
import { Outlet } from '@tanstack/react-router'
import { getMe } from '@/api/me'
import { useAuthStore } from '@/stores/auth-store'
import { getCookie } from '@/lib/cookies'
import { cn } from '@/lib/utils'
import { LayoutProvider } from '@/context/layout-provider'
import { SearchProvider } from '@/context/search-provider'
import { SidebarInset, SidebarProvider } from '@/components/ui/sidebar'
import { AppSidebar } from '@/components/layout/app-sidebar'
import { SkipToMain } from '@/components/skip-to-main'

type AuthenticatedLayoutProps = {
  children?: React.ReactNode
}

export function AuthenticatedLayout({ children }: AuthenticatedLayoutProps) {
  const defaultOpen = getCookie('sidebar_state') !== 'false'
  const setPermissions = useAuthStore((s) => s.auth.setPermissions)
  const setUser = useAuthStore((s) => s.auth.setUser)

  useEffect(() => {
    const timer = setTimeout(async () => {
      try {
        const me = await getMe()
        setPermissions(me.permissionCodes ?? [])
        if (me.user) {
          setUser({
            id: me.user.id,
            username: me.user.username,
            name: me.user.displayName || me.user.username,
            role: me.roles?.[0]?.code ?? 'user',
            email: me.user.email,
          })
        }
      } catch {
        // 未登录或后端不可用时保持本地状态
      }
    }, 0)
    return () => clearTimeout(timer)
  }, [setPermissions, setUser])
  return (
    <SearchProvider>
      <LayoutProvider>
        <SidebarProvider defaultOpen={defaultOpen}>
          <SkipToMain />
          <AppSidebar />
          <SidebarInset
            className={cn(
              // Set content container, so we can use container queries
              '@container/content',

              // If layout is fixed, set the height
              // to 100svh to prevent overflow
              'has-data-[layout=fixed]:h-svh',

              // If layout is fixed and sidebar is inset,
              // set the height to 100svh - spacing (total margins) to prevent overflow
              'peer-data-[variant=inset]:has-data-[layout=fixed]:h-[calc(100svh-(var(--spacing)*4))]'
            )}
          >
            {children ?? <Outlet />}
          </SidebarInset>
        </SidebarProvider>
      </LayoutProvider>
    </SearchProvider>
  )
}

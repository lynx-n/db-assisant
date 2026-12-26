import { useMemo } from 'react'
import { useLayout } from '@/context/layout-provider'
import { useAuthStore } from '@/stores/auth-store'
import { useIsAdmin } from '@/hooks/use-is-admin'
import { usePermission } from '@/hooks/use-permission'
import {
  Sidebar,
  SidebarContent,
  SidebarFooter,
  SidebarHeader,
  SidebarRail,
} from '@/components/ui/sidebar'
import { AppTitle } from './app-title'
import { sidebarData } from './data/sidebar-data'
import { NavGroup } from './nav-group'
import { NavUser } from './nav-user'

export function AppSidebar() {
  const { collapsible, variant } = useLayout()
  const user = useAuthStore((s) => s.auth.user)
  const isAdmin = useIsAdmin()
  const { has } = usePermission()

  const navGroups = useMemo(
    () =>
      sidebarData.navGroups
        .map((group) => ({
          ...group,
          items: group.items
            .filter((item) => (isAdmin || !item.adminOnly) && has(item.permission))
            .map((item) =>
              item.items
                ? {
                    ...item,
                    items: item.items.filter((sub) => isAdmin || !sub.adminOnly),
                  }
                : item
            ),
        }))
        .filter((group) => group.items.length > 0),
    [isAdmin, has]
  )

  return (
    <Sidebar collapsible={collapsible} variant={variant}>
      <SidebarHeader>
        <AppTitle />
      </SidebarHeader>
      <SidebarContent>
        {navGroups.map((props, index) => (
          // 无标题的分组也要有稳定 key，否则 React 会告警
          <NavGroup key={props.title ?? `nav-group-${index}`} {...props} />
        ))}
      </SidebarContent>
      <SidebarFooter>
        <NavUser
          user={{
            name: user?.name ?? sidebarData.user.name,
            email: user?.email ?? user?.username ?? '',
            avatar: '',
          }}
        />
      </SidebarFooter>
      <SidebarRail />
    </Sidebar>
  )
}

import {
  Activity,
  Database,
  GitBranch,
  Search,
  Settings,
  ShieldCheck,
  ScrollText,
  Stethoscope,
} from 'lucide-react'
import { type SidebarData } from '../types'

export const sidebarData: SidebarData = {
  user: {
    name: '未登录',
    email: '',
    avatar: '',
  },
  teams: [
    {
      name: '数据库助手',
      logo: Database,
      plan: 'DevOps 平台',
    },
  ],
  navGroups: [
    {
      // 不设分类标题：一级为功能模块，二级为具体页面
      items: [
        {
          title: '实例管理',
          icon: Database,
          permission: 'instance:read',
          items: [
            { title: '实例列表', url: '/instances' },
            { title: '数据库管理', url: '/instances/schema' },
            { title: '账号管理', url: '/instances/accounts' },
          ],
        },
        {
          title: '变更管理',
          icon: GitBranch,
          permission: 'change:read',
          items: [
            { title: '在线变更', url: '/changes/online' },
            { title: 'GH-OST 变更', url: '/changes/ghost' },
          ],
        },
        {
          title: '数据查询',
          icon: Search,
          permission: 'query:execute',
          url: '/query',
        },
        {
          title: '健康巡检',
          icon: Stethoscope,
          permission: 'inspection:read',
          url: '/inspection',
        },
        {
          title: '智能诊断',
          icon: Activity,
          permission: 'diagnosis:read',
          items: [
            { title: '会话管理', url: '/diagnosis/sessions' },
            { title: '空间管理', url: '/diagnosis/space' },
            { title: '慢日志管理', url: '/diagnosis/slow-logs' },
          ],
        },
        {
          title: '权限管理',
          icon: ShieldCheck,
          adminOnly: true,
          permission: 'user:read',
          items: [
            { title: '组织管理', url: '/permissions/tenants' },
            { title: '项目管理', url: '/permissions/projects' },
            { title: '角色管理', url: '/permissions/roles' },
            { title: '用户管理', url: '/permissions/users' },
            { title: '授权总览', url: '/permissions/resources' },
          ],
        },
        {
          title: '审计日志',
          icon: ScrollText,
          url: '/logs',
        },
        {
          title: '系统设置',
          icon: Settings,
          adminOnly: true,
          permission: 'system:config',
          items: [
            { title: '平台配置', url: '/system/config' },
            { title: '定时任务', url: '/system/jobs' },
            { title: '日志中心', url: '/system/logs' },
          ],
        },
      ],
    },
  ],
}

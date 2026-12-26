import { createFileRoute, redirect } from '@tanstack/react-router'
import { Settings2 } from 'lucide-react'
import { BackendPending } from '@/components/backend-pending'
import { useAuthStore } from '@/stores/auth-store'

export const Route = createFileRoute('/_authenticated/system/config')({
  beforeLoad: () => {
    if (useAuthStore.getState().auth.viewRole !== 'admin') {
      throw redirect({ to: '/instances' })
    }
  },
  component: () => (
    <BackendPending
      title='系统配置'
      description='平台级参数、审批策略与通知渠道。'
      icon={Settings2}
      planned={[
        '变更审批策略（是否需要双人复核）',
        '查询超时与结果集上限',
        '告警通知渠道（邮件/Webhook）',
        '配置变更记录',
      ]}
      endpoints={['GET /tenant/api/v1/system/config', 'PUT /tenant/api/v1/system/config']}
    />
  ),
})

import { createFileRoute } from '@tanstack/react-router'
import { Timer } from 'lucide-react'
import { BackendPending } from '@/components/backend-pending'

export const Route = createFileRoute('/_authenticated/diagnosis/sessions')({
  component: () => (
    <BackendPending
      title='会话管理'
      description='实时查看实例会话，定位长事务与阻塞源头。'
      icon={Timer}
      planned={[
        '会话列表（用户/Host/命令/状态/耗时）',
        '按实例与状态筛选',
        '查看会话正在执行的 SQL',
        '终止会话（需二次确认）',
      ]}
      endpoints={['GET /tenant/api/v1/diagnosis/session', 'POST /tenant/api/v1/diagnosis/session/kill']}
    />
  ),
})

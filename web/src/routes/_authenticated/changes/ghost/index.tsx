import { createFileRoute } from '@tanstack/react-router'
import { GitBranch } from 'lucide-react'
import { BackendPending } from '@/components/backend-pending'

export const Route = createFileRoute('/_authenticated/changes/ghost/')({
  component: () => (
    <BackendPending
      title='GH-OST 变更'
      description='大表在线结构变更，基于 GH-OST 的无锁切换流程。'
      icon={GitBranch}
      planned={[
        '变更任务列表与执行阶段',
        '拷贝速率、剩余行数与 ETA',
        '切换（cut-over）操作与二次确认',
        '失败回滚记录',
      ]}
      endpoints={[
        'GET /tenant/api/v1/change/ghost/task',
        'POST /tenant/api/v1/change/ghost/task',
        'POST /tenant/api/v1/change/ghost/cutover',
      ]}
    />
  ),
})

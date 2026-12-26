import { createFileRoute } from '@tanstack/react-router'
import { Stethoscope } from 'lucide-react'
import { BackendPending } from '@/components/backend-pending'

export const Route = createFileRoute('/_authenticated/inspection/')({
  component: () => (
    <BackendPending
      title='健康巡检'
      description='按实例执行巡检项，汇总健康评分与风险项。'
      icon={Stethoscope}
      planned={[
        '巡检任务列表与执行状态',
        '按实例/巡检模板发起巡检',
        '健康评分、风险项与建议',
        '巡检报告导出',
      ]}
      endpoints={['POST /tenant/api/v1/inspection/task', 'GET /tenant/api/v1/inspection/task']}
    />
  ),
})

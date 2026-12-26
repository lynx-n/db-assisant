import { createFileRoute } from '@tanstack/react-router'
import { Gauge } from 'lucide-react'
import { BackendPending } from '@/components/backend-pending'

export const Route = createFileRoute('/_authenticated/diagnosis/slow-logs')({
  component: () => (
    <BackendPending
      title='慢日志'
      description='慢查询聚合与执行计划分析。'
      icon={Gauge}
      planned={[
        '慢日志列表（耗时/扫描行数/锁等待）',
        'SQL 指纹聚合与趋势',
        '执行计划与索引建议',
        '一键跳到查询控制台复现',
      ]}
      endpoints={['GET /tenant/api/v1/diagnosis/slowlog']}
    />
  ),
})

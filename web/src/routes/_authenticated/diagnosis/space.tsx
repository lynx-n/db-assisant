import { createFileRoute } from '@tanstack/react-router'
import { HardDrive } from 'lucide-react'
import { BackendPending } from '@/components/backend-pending'

export const Route = createFileRoute('/_authenticated/diagnosis/space')({
  component: () => (
    <BackendPending
      title='空间管理'
      description='库表容量分布与碎片分析，识别可回收空间。'
      icon={HardDrive}
      planned={[
        '库/表空间占用排行',
        '数据与索引占比',
        '碎片率与可回收空间',
        '优化建议（重建/清理）',
      ]}
      endpoints={['GET /tenant/api/v1/diagnosis/space']}
    />
  ),
})

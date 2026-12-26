import { createFileRoute, useParams } from '@tanstack/react-router'
import { GitBranch } from 'lucide-react'
import { BackendPending } from '@/components/backend-pending'

export const Route = createFileRoute('/_authenticated/changes/ghost/$id')({
  component: GhostDetail,
})

function GhostDetail() {
  const { id } = useParams({ from: '/_authenticated/changes/ghost/$id' })
  return (
    <BackendPending
      title={`GH-OST 变更 #${id}`}
      description='单次 GH-OST 变更的执行详情。'
      icon={GitBranch}
      planned={[
        '当前阶段：创建影子表 / 拷贝 / 切换 / 清理',
        '已拷贝行数、剩余行数、预计剩余时间',
        '复制延迟与限流状态',
        '暂停 / 恢复 / 强制切换',
      ]}
      endpoints={[`GET /tenant/api/v1/change/ghost/task/${id}`]}
    />
  )
}

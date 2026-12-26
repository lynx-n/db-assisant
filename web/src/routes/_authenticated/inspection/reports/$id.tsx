import { createFileRoute, useParams } from '@tanstack/react-router'
import { FileText } from 'lucide-react'
import { BackendPending } from '@/components/backend-pending'

export const Route = createFileRoute('/_authenticated/inspection/reports/$id')({
  component: ReportDetail,
})

function ReportDetail() {
  const { id } = useParams({ from: '/_authenticated/inspection/reports/$id' })
  return (
    <BackendPending
      title={`巡检报告 #${id}`}
      description='单次巡检的完整结果与建议。'
      icon={FileText}
      planned={[
        '总体健康评分与趋势',
        '分项检查结果（连接数/慢查询/空间/复制）',
        '风险等级与修复建议',
        '导出 PDF / 分享链接',
      ]}
      endpoints={[`GET /tenant/api/v1/inspection/report/${id}`]}
    />
  )
}

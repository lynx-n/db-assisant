import { createFileRoute } from '@tanstack/react-router'
import { ChangeDetail } from '@/features/changes/change-detail'

export const Route = createFileRoute('/_authenticated/changes/online/$id')({
  component: ChangeDetailRoute,
})

function ChangeDetailRoute() {
  const { id } = Route.useParams()
  return <ChangeDetail taskId={id} />
}

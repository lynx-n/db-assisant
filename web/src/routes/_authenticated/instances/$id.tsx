import { createFileRoute } from '@tanstack/react-router'
import { InstanceDetail } from '@/features/instances/instance-detail'

export const Route = createFileRoute('/_authenticated/instances/$id')({
  component: InstanceDetailRoute,
})

function InstanceDetailRoute() {
  const { id } = Route.useParams()
  return <InstanceDetail instanceId={id} />
}

import { createFileRoute } from '@tanstack/react-router'
import { InstanceList } from '@/features/instances/instance-list'

export const Route = createFileRoute('/_authenticated/instances/')({
  component: InstanceList,
})

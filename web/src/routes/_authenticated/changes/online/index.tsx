import { createFileRoute } from '@tanstack/react-router'
import { OnlineChange } from '@/features/changes/online-change'

export const Route = createFileRoute('/_authenticated/changes/online/')({
  component: OnlineChange,
})

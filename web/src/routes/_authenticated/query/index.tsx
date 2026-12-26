import { createFileRoute } from '@tanstack/react-router'
import { QueryConsole } from '@/features/query/query-console'

export const Route = createFileRoute('/_authenticated/query/')({
  component: QueryConsole,
})

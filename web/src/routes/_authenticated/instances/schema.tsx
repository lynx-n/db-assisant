import { createFileRoute } from '@tanstack/react-router'
import { SchemaManage } from '@/features/instances/schema-manage'

export const Route = createFileRoute('/_authenticated/instances/schema')({
  component: SchemaManage,
})

import { createFileRoute } from '@tanstack/react-router'
import { AccountManage } from '@/features/instances/account-manage'

export const Route = createFileRoute('/_authenticated/instances/accounts')({
  component: AccountManage,
})

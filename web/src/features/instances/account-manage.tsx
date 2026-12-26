import { useCallback, useEffect, useMemo, useState } from 'react'
import { Plus } from 'lucide-react'
import { toast } from 'sonner'
import { Header } from '@/components/layout/header'
import { Main } from '@/components/layout/main'
import { DataTable } from '@/components/data-table/data-table'
import { Button } from '@/components/ui/button'
import { ConfirmDialog } from '@/components/confirm-dialog'
import { Tabs, TabsList, TabsTrigger } from '@/components/ui/tabs'
import { useListQuery } from '@/hooks/use-list-query'
import { usePermission } from '@/hooks/use-permission'
import {
  deleteAccount,
  getAccountPrivileges,
  listAccounts,
  listAllInstances,
  rotateSystemAccount,
  type Account,
  type AccountPrivileges,
  type Instance,
} from './api'
import { buildAccountColumns } from './columns/account-columns'
import { AccountCreateDialog } from './components/account-create-dialog'
import { AccountEditDialog } from './components/account-edit-dialog'
import { AccountGrantDialog } from './components/account-grant-dialog'
import { AccountPasswordDialog } from './components/account-password-dialog'
import { AccountPrivilegesDialog } from './components/account-privileges-dialog'
import { SystemAccountRotationDialog } from './components/system-account-rotation-dialog'
import { InstancePicker } from './components/instance-picker'

export function AccountManage() {
  const [instances, setInstances] = useState<Instance[]>([])
  const [pickedInstanceId, setPickedInstanceId] = useState('')
  const instanceId =
    pickedInstanceId || (instances[0] ? String(instances[0].instanceId) : '')
  const [category, setCategory] = useState<'business' | 'sys'>('business')
  const [createOpen, setCreateOpen] = useState(false)
  const [editTarget, setEditTarget] = useState<Account | null>(null)
  const [deleteTarget, setDeleteTarget] = useState<Account | null>(null)
  const [grantTarget, setGrantTarget] = useState<Account | null>(null)
  const [privilegeOpen, setPrivilegeOpen] = useState(false)
  const [privilegeTarget, setPrivilegeTarget] =
    useState<AccountPrivileges | null>(null)
  const [createdPassword, setCreatedPassword] = useState('')
  const [rotationTarget, setRotationTarget] = useState<Account | null>(null)
  const [rotateNowTarget, setRotateNowTarget] = useState<Account | null>(null)
  const { has } = usePermission()

  useEffect(() => {
    listAllInstances()
      .then(setInstances)
      .catch((error: unknown) => {
        toast.error(
          error instanceof Error ? error.message : '获取实例列表失败'
        )
      })
  }, [])

  const fetchAccounts = useCallback(
    async ({ page, pageSize }: { page: number; pageSize: number }) => {
      if (!instanceId) {
        return { data: [], total: 0, page, pageSize }
      }
      return listAccounts({
        instanceId,
        accountCategory: category,
        page,
        pageSize,
      })
    },
    [instanceId, category]
  )

  const {
    rows,
    total,
    isLoading,
    pageIndex,
    pageSize,
    onPaginationChange,
    resetPage,
    reload,
  } = useListQuery(fetchAccounts, [instanceId, category], '获取账号列表失败')

  const openPrivileges = useCallback(
    async (account: Account) => {
      try {
        const privileges = await getAccountPrivileges({
          instanceId,
          username: account.username,
          host: account.host,
          schemaName: account.schemaName,
        })
        setPrivilegeTarget(privileges)
        setPrivilegeOpen(true)
      } catch (error) {
        toast.error(
          error instanceof Error ? error.message : '获取权限信息失败'
        )
      }
    },
    [instanceId]
  )

  const systemCategory = category === 'sys'
  const columns = useMemo(
    () =>
      buildAccountColumns({
        canWrite: has('account:grant') && !systemCategory,
        canGrant: has('account:grant') && !systemCategory,
        onPrivileges: (account) => void openPrivileges(account),
        onGrant: setGrantTarget,
        onEdit: setEditTarget,
        onDelete: setDeleteTarget,
        canRotate: has('account:grant') && systemCategory,
        onRotation: setRotationTarget,
        onRotateNow: setRotateNowTarget,
      }),
    [has, openPrivileges, systemCategory]
  )

  return (
    <>
      <Header fixed />
      <Main>
        <div className='mb-4'>
          <h1 className='text-2xl font-bold tracking-tight'>账号</h1>
          <p className='text-muted-foreground'>
            管理实例下的业务账号与系统账号，支持最小权限授权、改密和启停。
          </p>
        </div>

        <DataTable
          columns={columns}
          data={rows}
          total={total}
          pageIndex={pageIndex}
          pageSize={pageSize}
          isLoading={isLoading}
          emptyText={instanceId ? '暂无账号' : '请先选择实例'}
          toolbarExtra={
            <div className='flex items-center gap-2'>
              <InstancePicker
                instances={instances}
                value={instanceId}
                onChange={(value) => {
                  resetPage()
                  setPickedInstanceId(value)
                }}
              />
              <Tabs
                value={category}
                onValueChange={(value) => {
                  resetPage()
                  setCategory(value as 'business' | 'sys')
                }}
              >
                <TabsList>
                  <TabsTrigger value='business'>业务账号</TabsTrigger>
                  <TabsTrigger value='sys'>系统账号</TabsTrigger>
                </TabsList>
              </Tabs>
            </div>
          }
          actions={
            has('account:grant') && instanceId && !systemCategory ? (
              <Button size='sm' onClick={() => setCreateOpen(true)}>
                <Plus /> 新建账号
              </Button>
            ) : null
          }
          onPaginationChange={onPaginationChange}
        />
      </Main>

      <AccountPrivilegesDialog
        open={privilegeOpen}
        privileges={privilegeTarget}
        onOpenChange={setPrivilegeOpen}
      />

      <AccountCreateDialog
        key={`${category}-${instanceId}-${createOpen ? 'open' : 'closed'}`}
        open={createOpen}
        onOpenChange={setCreateOpen}
        instanceId={instanceId}
        category={category}
        onCreated={(password) => {
          setCreatedPassword(password)
          resetPage()
          reload()
        }}
      />

      <AccountEditDialog
        key={editTarget?.id ?? 'edit-none'}
        account={editTarget}
        onOpenChange={(open) => !open && setEditTarget(null)}
        onSuccess={reload}
      />

      <AccountGrantDialog
        key={grantTarget?.id ?? 'grant-none'}
        account={grantTarget}
        instanceId={instanceId}
        onOpenChange={(open) => !open && setGrantTarget(null)}
        onSuccess={reload}
      />

      <AccountPasswordDialog
        password={createdPassword}
        onClose={() => setCreatedPassword('')}
      />

      {rotationTarget && (
        <SystemAccountRotationDialog
          account={rotationTarget}
          onOpenChange={(open) => !open && setRotationTarget(null)}
          onSuccess={reload}
        />
      )}

      <ConfirmDialog
        open={!!rotateNowTarget}
        onOpenChange={(open) => !open && setRotateNowTarget(null)}
        title='立即修改系统账号密码'
        desc={`确定立即轮换「${rotateNowTarget?.username ?? ''}@${rotateNowTarget?.host ?? ''}」的密码吗？平台会同步更新存储密码。`}
        confirmText='立即改密'
        destructive
        handleConfirm={async () => {
          if (!rotateNowTarget) return
          try {
            await rotateSystemAccount(rotateNowTarget.id)
            toast.success('系统账号密码已轮换')
            setRotateNowTarget(null)
            reload()
          } catch (error) {
            toast.error(
              error instanceof Error ? error.message : '改密失败'
            )
          }
        }}
      />

      <ConfirmDialog
        open={!!deleteTarget}
        onOpenChange={(open) => !open && setDeleteTarget(null)}
        title='删除账号'
        desc={`确定删除账号「${deleteTarget?.username ?? ''}@${deleteTarget?.host ?? ''}」吗？删除后无法恢复。`}
        confirmText='删除'
        destructive
        handleConfirm={async () => {
          if (!deleteTarget) return
          try {
            await deleteAccount(deleteTarget.id)
            toast.success('账号已删除')
            setDeleteTarget(null)
            reload()
          } catch (error) {
            toast.error(error instanceof Error ? error.message : '删除失败')
          }
        }}
      />
    </>
  )
}

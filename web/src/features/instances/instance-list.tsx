import { useCallback, useMemo, useState } from 'react'
import { type ColumnFiltersState } from '@tanstack/react-table'
import { History, Plus, Server } from 'lucide-react'
import { toast } from 'sonner'
import { Header } from '@/components/layout/header'
import { Main } from '@/components/layout/main'
import { DataTable } from '@/components/data-table/data-table'
import { Button } from '@/components/ui/button'
import { ConfirmDialog } from '@/components/confirm-dialog'
import { useListQuery } from '@/hooks/use-list-query'
import { useProvisionTasks } from './hooks/use-provision-tasks'
import { usePermission } from '@/hooks/use-permission'
import {
  deleteInstance,
  listInstances,
  submitInstanceOperation,
  syncInstance,
  type Instance,
} from './api'
import {
  INSTANCE_HIDDEN_COLUMNS,
  buildInstanceColumns,
} from './columns/instance-columns'
import { ManageInstanceDialog } from './components/manage-instance-dialog'
import { ProvisionCreateDialog } from './components/provision-create-dialog'
import { ProvisionProgressDialog } from './components/provision-progress-dialog'
import { ProvisionTaskListDialog } from './components/provision-task-list-dialog'
import { ProvisionTasksBanner } from './components/provision-tasks-banner'
import { InstanceOperationHistory } from './components/instance-operation-history'
import { DB_TYPE_OPTIONS } from './components/shared'

export function InstanceList() {
  const [keyword, setKeyword] = useState('')
  const [filters, setFilters] = useState<ColumnFiltersState>([])
  const [manageOpen, setManageOpen] = useState(false)
  const [provisionOpen, setProvisionOpen] = useState(false)
  const [progressTaskId, setProgressTaskId] = useState<string | null>(null)
  const [taskListOpen, setTaskListOpen] = useState(false)
  const [deleteTarget, setDeleteTarget] = useState<Instance | null>(null)
  const [syncingId, setSyncingId] = useState('')
  const [confirmOp, setConfirmOp] = useState<{
    instance: Instance
    type: 'restart' | 'stop' | 'start'
  } | null>(null)
  const [historyTarget, setHistoryTarget] = useState<Instance | null>(null)
  const { has, isAdmin } = usePermission()

  const fetchInstances = useCallback(
    async ({ page, pageSize }: { page: number; pageSize: number }) => {
      const picked = filters.find((f) => f.id === 'dbType')?.value
      return listInstances({
        page,
        pageSize,
        // 关键字同时匹配实例名称、平台 ID 与云实例 ID
        keyword: keyword || undefined,
        dbType:
          Array.isArray(picked) && picked.length
            ? String(picked[0])
            : undefined,
      })
    },
    [keyword, filters]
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
  } = useListQuery(fetchInstances, [keyword, filters])

  const columns = useMemo(
    () =>
      buildInstanceColumns(
        isAdmin,
        setDeleteTarget,
        (instance) => {
          const id = String(instance.instanceId)
          if (syncingId) return
          setSyncingId(id)
          syncInstance(id)
            .then(() => {
              toast.success('实例信息已同步')
              reload()
            })
            .catch((error: unknown) => {
              toast.error(
                error instanceof Error ? error.message : '同步实例失败'
              )
            })
            .finally(() => setSyncingId(''))
        },
        syncingId,
        has('instance:write'),
        (instance) => setConfirmOp({ instance, type: 'restart' }),
        (instance) =>
          setConfirmOp({
            instance,
            type: instance.status === 'isolated' ? 'start' : 'stop',
          }),
        setHistoryTarget
      ),
    // reload 是 useListQuery 的稳定触发器
    [isAdmin, syncingId, reload, has]
  )


  const { tasks: activeTasks, refresh: refreshActiveTasks } = useProvisionTasks(reload)

  return (
    <>
      <Header fixed />
      <Main>
        <div className='mb-4'>
          <h1 className='text-2xl font-bold tracking-tight'>实例</h1>
          <p className='text-muted-foreground'>
            创建或纳管多云数据库实例，统一管理连接、规格与账号。
          </p>
        </div>

        <ProvisionTasksBanner
          tasks={activeTasks}
          onOpen={setProgressTaskId}
          onRefresh={() => {
            void refreshActiveTasks()
            reload()
          }}
        />

        <DataTable
          columns={columns}
          defaultHiddenColumns={INSTANCE_HIDDEN_COLUMNS}
          columnWidths={{
            cloudInstanceId: '16%',
            instanceName: '14%',
            dbType: '8%',
            version: '7%',
            ip: '12%',
            port: '6%',
            cloudProvider: '8%',
            chargeType: '8%',
            status: '6%',
            createdTime: '8%',
            actions: '8%',
          }}
          data={rows}
          total={total}
          pageIndex={pageIndex}
          pageSize={pageSize}
          isLoading={isLoading}
          keyword={keyword}
          onKeywordChange={(v) => {
            resetPage()
            setKeyword(v)
          }}
          searchPlaceholder='搜索实例名称 / 实例 ID'
          filters={[
            { columnId: 'dbType', title: '数据库类型', options: DB_TYPE_OPTIONS },
          ]}
          onFiltersChange={(next) => {
            resetPage()
            setFilters(next)
          }}
          emptyText='还没有实例，先创建一个或纳管一个吧'
          actions={
            <div className='flex items-center gap-2'>
              <Button
                size='sm'
                variant='outline'
                onClick={() => setTaskListOpen(true)}
              >
                <History /> 创建任务
              </Button>
              {has('instance:write') && (
                <>
                  <Button
                    size='sm'
                    variant='outline'
                    onClick={() => setManageOpen(true)}
                  >
                    <Server /> 纳管实例
                  </Button>
                  <Button size='sm' onClick={() => setProvisionOpen(true)}>
                    <Plus /> 创建实例
                  </Button>
                </>
              )}
            </div>
          }
          onPaginationChange={onPaginationChange}
        />
      </Main>

      <ConfirmDialog
        open={!!deleteTarget}
        onOpenChange={(open) => !open && setDeleteTarget(null)}
        title='移除实例'
        desc={`确定移除实例「${deleteTarget?.instanceName ?? ''}」吗？移除后平台不再纳管该实例，数据库本身不受影响。`}
        confirmText='移除'
        destructive
        handleConfirm={async () => {
          if (!deleteTarget) return
          try {
            await deleteInstance(String(deleteTarget.instanceId))
            toast.success('实例已移除')
            setDeleteTarget(null)
            reload()
          } catch (error) {
            toast.error(error instanceof Error ? error.message : '移除失败')
          }
        }}
      />

      <ManageInstanceDialog
        open={manageOpen}
        onOpenChange={setManageOpen}
        onSuccess={() => {
          resetPage()
          reload()
        }}
      />

      {provisionOpen && (
        <ProvisionCreateDialog
          open
          onOpenChange={setProvisionOpen}
          onStarted={(task) => {
            setProgressTaskId(task.taskId)
            void refreshActiveTasks()
            resetPage()
            // 立即刷新一次，创建中的草稿实例马上出现在列表
            reload()
          }}
        />
      )}

      {taskListOpen && (
        <ProvisionTaskListDialog
          onOpenChange={setTaskListOpen}
          onSelect={(taskId) => {
            setTaskListOpen(false)
            setProgressTaskId(taskId)
          }}
        />
      )}

      <ProvisionProgressDialog
        open={!!progressTaskId}
        taskId={progressTaskId ?? ''}
        onOpenChange={(open) => {
          if (!open) setProgressTaskId(null)
        }}
        onSettled={() => {
          void refreshActiveTasks()
          resetPage()
          reload()
        }}
      />

      <ConfirmDialog
        open={!!confirmOp}
        onOpenChange={(open) => !open && setConfirmOp(null)}
        title={
          confirmOp?.type === 'restart'
            ? '重启实例'
            : confirmOp?.type === 'start'
              ? '启动实例'
              : '停止实例'
        }
        desc={
          confirmOp?.type === 'restart'
            ? `将对「${confirmOp?.instance.instanceName ?? ''}」执行重启，连接会短暂中断。`
            : confirmOp?.type === 'start'
              ? `将启动（解隔离）「${confirmOp?.instance.instanceName ?? ''}」。`
              : `将停止（隔离）「${confirmOp?.instance.instanceName ?? ''}」，停后无法通过 IP/端口访问。`
        }
        confirmText='确认执行'
        destructive={confirmOp?.type === 'stop'}
        handleConfirm={async () => {
          if (!confirmOp) return
          try {
            await submitInstanceOperation(confirmOp.instance.instanceId, {
              type: confirmOp.type,
            })
            toast.success('操作已提交，后台执行中')
            setConfirmOp(null)
            setTimeout(() => reload(), 1500)
          } catch (error) {
            toast.error(error instanceof Error ? error.message : '提交失败')
          }
        }}
      />
      {historyTarget && (
        <InstanceOperationHistory
          instance={historyTarget}
          onOpenChange={(open) => !open && setHistoryTarget(null)}
        />
      )}
    </>
  )
}

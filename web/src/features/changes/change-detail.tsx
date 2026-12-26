import { useCallback, useEffect, useRef, useState } from 'react'
import { Link } from '@tanstack/react-router'
import { type ColumnDef, type ColumnFiltersState } from '@tanstack/react-table'
import { ArrowLeft } from 'lucide-react'
import { toast } from 'sonner'
import { usePermission } from '@/hooks/use-permission'
import { useTablePagination } from '@/hooks/use-table-pagination'
import { Button } from '@/components/ui/button'
import { DataTable } from '@/components/data-table/data-table'
import { Header } from '@/components/layout/header'
import { Main } from '@/components/layout/main'
import {
  AUDIT_STATUS_LABEL,
  EXEC_STATUS_LABEL,
  RISK_LABEL,
  SQL_TYPE_LABEL,
  executeAuditTask,
  killAuditExecutionTask,
  listAuditExecutionTasks,
  listAuditTaskDetail,
  listAuditTasks,
  listAuditTaskRuleHits,
  readAuditTask,
  runAuditTask,
  stashAuditTask,
  type AuditExecutionTask,
  type AuditRuleHit,
  type AuditTask,
  type AuditTaskDetail,
} from './api'
import { ChangeOverview } from './components/change-overview'
import {
  AuditStatusBadge,
  ExecStatusBadge,
  RiskBadge,
} from './components/badges'
import { SqlActionControls } from './components/sql-action-controls'
import {
  SqlDetailDialog,
  type SqlDetailMode,
  type SqlDetailTab,
} from './components/sql-detail-dialog'

const toFilterOptions = (labels: Record<string, string>) =>
  Object.entries(labels).map(([value, label]) => ({ label, value }))

const DETAIL_FILTERS = [
  {
    columnId: 'sqlType',
    title: 'SQL 类型',
    options: toFilterOptions(SQL_TYPE_LABEL),
  },
  {
    columnId: 'riskLevel',
    title: '风险',
    options: toFilterOptions(RISK_LABEL),
  },
  {
    columnId: 'auditStatus',
    title: '审核',
    options: toFilterOptions(AUDIT_STATUS_LABEL),
  },
  {
    columnId: 'executionStatus',
    title: '执行',
    options: toFilterOptions(EXEC_STATUS_LABEL),
  },
]

export function ChangeDetail({ taskId }: { taskId: string }) {
  const { has } = usePermission()
  const canWrite = has('change:write')
  const [task, setTask] = useState<AuditTask | null>(() => {
    const cached = readAuditTask()
    return cached && String(cached.id) === String(taskId) ? cached : null
  })

  useEffect(() => {
    if (task) return
    let alive = true
    listAuditTasks({ pageNum: 1, pageSize: 100 })
      .then((res) => {
        if (!alive) return
        const found = res.data.find((t) => String(t.id) === String(taskId))
        if (found) setTask(found)
      })
      .catch(() => undefined)
    return () => {
      alive = false
    }
  }, [task, taskId])
  const [rows, setRows] = useState<AuditTaskDetail[]>([])
  const [total, setTotal] = useState(0)
  const { page, pageSize, pageIndex, onPaginationChange, resetPage } =
    useTablePagination()
  const [isLoading, setIsLoading] = useState(false)
  const [detailDialog, setDetailDialog] = useState<{
    row: AuditTaskDetail
    tab: SqlDetailTab
    mode: SqlDetailMode
  } | null>(null)
  const [executions, setExecutions] = useState<AuditExecutionTask[]>([])
  const [auditing, setAuditing] = useState(false)
  const [ruleHits, setRuleHits] = useState<AuditRuleHit[]>([])
  const [ruleHitsLoading, setRuleHitsLoading] = useState(false)
  const [keyword, setKeyword] = useState('')
  const [filters, setFilters] = useState<ColumnFiltersState>([])

  const getFilterValues = (id: string) => {
    const value = filters.find((filter) => filter.id === id)?.value
    if (Array.isArray(value)) return value.map(String)
    return value == null ? [] : [String(value)]
  }
  const keywordValue = keyword.trim()
  const sqlTypeValue = getFilterValues('sqlType').join(',')
  const riskLevelValue = getFilterValues('riskLevel').join(',')
  const auditStatusValue = getFilterValues('auditStatus').join(',')
  const executionStatusValue = getFilterValues('executionStatus').join(',')

  const fetchData = useCallback(
    async (silent = false) => {
      if (!silent) setIsLoading(true)
      try {
        const res = await listAuditTaskDetail({
          auditTaskId: taskId,
          page,
          pageSize,
          keyword: keywordValue || undefined,
          sqlType: sqlTypeValue || undefined,
          riskLevel: riskLevelValue || undefined,
          auditStatus: auditStatusValue || undefined,
          executionStatus: executionStatusValue || undefined,
        })
        setRows(res.data)
        setTotal(res.total)
      } catch (error) {
        setRows([])
        setTotal(0)
        if (!silent) {
          toast.error(
            error instanceof Error ? error.message : '获取审核明细失败'
          )
        }
      } finally {
        if (!silent) setIsLoading(false)
      }
    },
    [
      taskId,
      page,
      pageSize,
      keywordValue,
      sqlTypeValue,
      riskLevelValue,
      auditStatusValue,
      executionStatusValue,
    ]
  )

  const fetchExecutions = useCallback(
    async (silent = false) => {
      try {
        setExecutions((await listAuditExecutionTasks(taskId)) ?? [])
      } catch (error) {
        if (!silent) {
          toast.error(
            error instanceof Error ? error.message : '获取执行记录失败'
          )
        }
      }
    },
    [taskId]
  )

  const fetchRuleHits = useCallback(
    async (silent = false) => {
      if (!silent) setRuleHitsLoading(true)
      try {
        setRuleHits((await listAuditTaskRuleHits(taskId)) ?? [])
      } catch (error) {
        if (!silent) {
          toast.error(
            error instanceof Error ? error.message : '获取审核规则失败'
          )
        }
      } finally {
        if (!silent) setRuleHitsLoading(false)
      }
    },
    [taskId]
  )

  useEffect(() => {
    const timer = setTimeout(() => void fetchData(), 200)
    return () => clearTimeout(timer)
  }, [fetchData])

  useEffect(() => {
    const timer = setTimeout(() => void fetchRuleHits(), 0)
    return () => clearTimeout(timer)
  }, [fetchRuleHits])

  useEffect(() => {
    const timer = setTimeout(() => void fetchExecutions(), 0)
    return () => clearTimeout(timer)
  }, [fetchExecutions])

  const hasRunningExecution = executions.some(
    (execution) => execution.status === 'RUNNING'
  )

  useEffect(() => {
    if (!hasRunningExecution) return
    const timer = setInterval(() => {
      void fetchExecutions(true)
      void fetchData(true)
    }, 2000)
    return () => clearInterval(timer)
  }, [fetchData, fetchExecutions, hasRunningExecution])

  // 执行结束后补一次刷新：最后一轮轮询可能还没把逐条状态写回
  const wasRunning = useRef(false)
  useEffect(() => {
    if (wasRunning.current && !hasRunningExecution) {
      void fetchExecutions(true)
      void fetchData(true)
    }
    wasRunning.current = hasRunningExecution
  }, [fetchData, fetchExecutions, hasRunningExecution])

  const executeTask = async () => {
    try {
      const execution = await executeAuditTask(taskId)
      toast.success(
        execution.sessionId
          ? `执行任务已创建，数据库会话 ID：${execution.sessionId}`
          : '执行任务已创建'
      )
      await Promise.all([fetchExecutions(), fetchData(false)])
    } catch (error) {
      toast.error(error instanceof Error ? error.message : '执行失败')
      throw error
    }
  }

  const killExecution = async (executionTaskId: string) => {
    try {
      await killAuditExecutionTask(executionTaskId)
      toast.success('已发送终止数据库会话请求')
      await Promise.all([fetchExecutions(), fetchData(false)])
    } catch (error) {
      toast.error(error instanceof Error ? error.message : '终止会话失败')
      throw error
    }
  }

  const reviewSql = async () => {
    setAuditing(true)
    try {
      const updated = await runAuditTask(taskId)
      setTask(updated)
      stashAuditTask(updated)
      toast.success(
        updated.auditStatus === 'REJECTED'
          ? '审核完成，存在未通过项'
          : '审核完成'
      )
      await Promise.all([fetchData(), fetchRuleHits()])
    } catch (error) {
      toast.error(error instanceof Error ? error.message : '审核失败')
    } finally {
      setAuditing(false)
    }
  }

  const openDetail = (
    row: AuditTaskDetail,
    tab: SqlDetailTab,
    mode: SqlDetailMode
  ) => {
    setDetailDialog({ row, tab, mode })
  }

  const activeDetail = detailDialog
    ? (rows.find((row) => row.id === detailDialog.row.id) ?? detailDialog.row)
    : null

  const columns: ColumnDef<AuditTaskDetail>[] = [
    {
      accessorKey: 'id',
      header: 'ID',
      cell: ({ row }) => (
        <span className='font-mono text-[10px] break-all'>
          {row.original.id}
        </span>
      ),
    },
    {
      accessorKey: 'statement',
      header: 'SQL 语句',
      cell: ({ row }) => (
        <button
          className='block w-full truncate text-start font-mono text-xs hover:underline'
          title={row.original.statement}
          onClick={() => openDetail(row.original, 'sql', 'execution')}
        >
          {row.original.statement || '—'}
        </button>
      ),
    },
    {
      accessorKey: 'sqlType',
      header: '类型',
      cell: ({ row }) => (
        <span className='text-xs font-medium'>
          {SQL_TYPE_LABEL[row.original.sqlType ?? ''] ??
            row.original.sqlType ??
            '—'}
        </span>
      ),
    },
    {
      accessorKey: 'tableName',
      header: '表',
      cell: ({ row }) => (
        <span className='font-mono text-xs'>
          {row.original.tableName || '—'}
        </span>
      ),
    },
    {
      accessorKey: 'riskLevel',
      header: '风险',
      cell: ({ row }) => <RiskBadge level={row.original.riskLevel} />,
    },
    {
      accessorKey: 'auditStatus',
      header: '审核',
      cell: ({ row }) => <AuditStatusBadge status={row.original.auditStatus} />,
    },
    {
      accessorKey: 'executionStatus',
      header: '执行',
      cell: ({ row }) => (
        <ExecStatusBadge status={row.original.executionStatus} />
      ),
    },
    {
      id: 'actions',
      header: '操作',
      cell: ({ row }) => (
        <Button
          variant='link'
          size='sm'
          className='h-auto p-0'
          onClick={() => openDetail(row.original, 'sql', 'execution')}
        >
          查看
        </Button>
      ),
    },
  ]

  const latestExecution = executions[0]

  return (
    <>
      <Header fixed />
      <Main>
        <div className='mb-4 flex items-start gap-2'>
          <Button variant='ghost' size='icon' asChild>
            <Link to='/changes/online'>
              <ArrowLeft />
            </Link>
          </Button>
          <div className='min-w-0 flex-1'>
            <div className='flex flex-wrap items-center gap-2'>
              <h1 className='text-2xl font-bold tracking-tight'>
                {task?.title || '变更详情'}
              </h1>
              {task && (
                <>
                  <span className='inline-flex items-center gap-1 text-xs text-muted-foreground'>
                    审核
                    <AuditStatusBadge status={task.auditStatus} />
                  </span>
                  {latestExecution && (
                    <span className='inline-flex items-center gap-1 text-xs text-muted-foreground'>
                      执行
                      <ExecStatusBadge status={latestExecution.status} />
                      {latestExecution.totalStatements > 0 && (
                        <span className='tabular-nums'>
                          {latestExecution.executedStatements}/
                          {latestExecution.totalStatements}
                        </span>
                      )}
                    </span>
                  )}
                </>
              )}
            </div>
            <p className='mt-1 text-xs text-muted-foreground'>
              任务 ID{' '}
              <span className='font-mono text-foreground'>{taskId}</span>
            </p>
          </div>
        </div>

        {task && (
          <ChangeOverview
            task={task}
            execution={latestExecution}
            totalStatements={total}
            auditing={auditing}
            ruleHits={ruleHits}
            ruleHitsLoading={ruleHitsLoading}
          />
        )}

        {task && (
          <div>
            <div className='mb-2 flex items-center gap-2'>
              <h2 className='text-sm font-medium'>SQL 明细</h2>
              <span className='text-xs text-muted-foreground'>
                {total} 条
              </span>
            </div>
            <SqlActionControls
              task={task}
              executions={executions}
              auditing={auditing}
              canWrite={canWrite}
              onAudit={reviewSql}
              onExecute={executeTask}
              onKill={killExecution}
            >
              {(actions) => (
                <DataTable
                  columns={columns}
                  data={rows}
                  total={total}
                  pageIndex={pageIndex}
                  pageSize={pageSize}
                  isLoading={isLoading}
                  keyword={keyword}
                  onKeywordChange={(value) => {
                    resetPage()
                    setKeyword(value)
                  }}
                  searchPlaceholder='搜索 SQL 语句 / 表名 / ID'
                  filters={DETAIL_FILTERS}
                  onFiltersChange={(next) => {
                    resetPage()
                    setFilters(next)
                  }}
                  emptyText='该任务还没有解析出明细'
                  tableClassName='text-xs'
                  actions={actions}
                  columnWidths={{
                    id: '13%',
                    statement: '35%',
                    sqlType: '7%',
                    tableName: '12%',
                    riskLevel: '8%',
                    auditStatus: '9%',
                    executionStatus: '9%',
                    actions: '7%',
                  }}
                  onPaginationChange={onPaginationChange}
                />
              )}
            </SqlActionControls>
          </div>
        )}
      </Main>

      <SqlDetailDialog
        open={!!activeDetail}
        onOpenChange={(open) => {
          if (!open) setDetailDialog(null)
        }}
        detail={activeDetail}
        mode={detailDialog?.mode ?? 'audit'}
        tab={detailDialog?.tab ?? 'sql'}
        onTabChange={(tab) => {
          setDetailDialog((current) =>
            current ? { ...current, tab } : current
          )
        }}
      />
    </>
  )
}

import { useEffect, useMemo, useState } from 'react'
import { type ColumnDef, type ColumnFiltersState } from '@tanstack/react-table'
import { ArrowLeft, FileCode, ShieldAlert } from 'lucide-react'
import { Button } from '@/components/ui/button'
import { toast } from 'sonner'
import { DataTable } from '@/components/data-table/data-table'
import { FormDialog } from '@/components/form-dialog'
import { useTablePagination } from '@/hooks/use-table-pagination'
import { cn } from '@/lib/utils'
import {
  SQL_TYPE_LABEL,
  listAuditRuleSQLs,
  type AuditRuleHit,
  type AuditTaskDetail,
} from '../api'
import {
  AUDIT_RULE_LEVEL_OPTIONS,
  ruleLevelClass,
  ruleLevelLabel,
  ruleMessageText,
} from '../audit-rule-utils'
import { AuditStatusBadge, ExecStatusBadge } from './badges'

/**
 * 全部规则命中浏览：几千条命中时只在这里按页渲染，
 * 搜索、级别筛选在已加载的聚合结果上完成，避免总览区撑开或卡顿。
 */
export function RuleHitsDialog({
  open,
  onOpenChange,
  auditTaskId,
  hits,
}: {
  open: boolean
  onOpenChange: (open: boolean) => void
  auditTaskId: string
  hits: AuditRuleHit[]
}) {
  const { pageSize, pageIndex, onPaginationChange, resetPage } =
    useTablePagination()
  const {
    pageSize: sqlPageSize,
    pageIndex: sqlPageIndex,
    onPaginationChange: onSqlPaginationChange,
    resetPage: resetSqlPage,
  } = useTablePagination()
  const [keyword, setKeyword] = useState('')
  const [filters, setFilters] = useState<ColumnFiltersState>([])
  const [selectedHit, setSelectedHit] = useState<AuditRuleHit | null>(null)
  const [sqlRows, setSqlRows] = useState<AuditTaskDetail[]>([])
  const [sqlTotal, setSqlTotal] = useState(0)
  const [sqlLoading, setSqlLoading] = useState(false)
  const [sqlKeyword, setSqlKeyword] = useState('')

  // 每次重新打开回到第一页并清空条件
  useEffect(() => {
    if (!open) return
    const timer = setTimeout(() => {
      setKeyword('')
      setFilters([])
      resetPage()
      setSelectedHit(null)
      setSqlKeyword('')
      setSqlRows([])
      setSqlTotal(0)
      resetSqlPage()
    }, 0)
    return () => clearTimeout(timer)
  }, [open, resetPage, resetSqlPage])

  useEffect(() => {
    if (!open || !selectedHit) return
    let alive = true
    const timer = setTimeout(async () => {
      setSqlLoading(true)
      try {
        const res = await listAuditRuleSQLs({
          auditTaskId,
          level: selectedHit.level,
          message: selectedHit.message,
          keyword: sqlKeyword.trim() || undefined,
          page: sqlPageIndex + 1,
          pageSize: sqlPageSize,
        })
        if (!alive) return
        setSqlRows(res.data)
        setSqlTotal(res.total)
      } catch (error) {
        if (alive) {
          toast.error(
            error instanceof Error ? error.message : '获取规则命中 SQL 失败'
          )
        }
      } finally {
        if (alive) setSqlLoading(false)
      }
    }, 0)
    return () => {
      alive = false
      clearTimeout(timer)
    }
  }, [open, selectedHit, auditTaskId, sqlKeyword, sqlPageIndex, sqlPageSize])

  function openRuleSQLs(hit: AuditRuleHit) {
    setSqlKeyword('')
    resetSqlPage()
    setSqlRows([])
    setSqlTotal(0)
    setSelectedHit(hit)
  }

  function backToRules() {
    setSelectedHit(null)
    setSqlKeyword('')
    resetSqlPage()
  }

  const levelValue = filters.find((filter) => filter.id === 'level')?.value
  const levelKey = Array.isArray(levelValue)
    ? levelValue.map(String).join(',')
    : levelValue
      ? String(levelValue)
      : ''
  const needle = keyword.trim().toLowerCase()

  const filtered = useMemo(() => {
    const levels = levelKey ? levelKey.split(',') : []
    return hits.filter((hit) => {
      if (levels.length > 0 && !levels.includes(hit.level)) return false
      if (
        needle &&
        !ruleMessageText(hit.message).toLowerCase().includes(needle)
      ) {
        return false
      }
      return true
    })
  }, [hits, levelKey, needle])

  const rows = filtered.slice(pageIndex * pageSize, (pageIndex + 1) * pageSize)

  const columns: ColumnDef<AuditRuleHit>[] = [
    {
      accessorKey: 'level',
      header: '级别',
      cell: ({ row }) => (
        <span
          className={cn(
            'inline-block rounded px-1.5 py-0.5 text-[10px] font-medium',
            ruleLevelClass(row.original.level)
          )}
        >
          {ruleLevelLabel(row.original.level)}
        </span>
      ),
    },
    {
      accessorKey: 'message',
      header: '规则说明',
      cell: ({ row }) => (
        <span className='break-words text-xs'>
          {ruleMessageText(row.original.message)}
        </span>
      ),
    },
    {
      accessorKey: 'count',
      header: '命中 SQL',
      cell: ({ row }) => (
        <Button
          variant='link'
          size='sm'
          className='h-auto p-0 tabular-nums'
          title='查看命中该规则的 SQL'
          onClick={() => openRuleSQLs(row.original)}
        >
          {row.original.count.toLocaleString()} 条
        </Button>
      ),
    },
  ]

  const sqlColumns: ColumnDef<AuditTaskDetail>[] = [
    {
      accessorKey: 'statement',
      header: 'SQL 语句',
      cell: ({ row }) => (
        <div className='max-h-24 overflow-auto whitespace-pre-wrap break-words font-mono text-[11px] leading-relaxed'>
          {row.original.statement || '—'}
        </div>
      ),
    },
    {
      accessorKey: 'sqlType',
      header: '类型',
      cell: ({ row }) => (
        <span className='text-xs'>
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
        <span className='text-xs text-muted-foreground'>
          {row.original.tableName || '—'}
        </span>
      ),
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
  ]

  return (
    <FormDialog
      open={open}
      onOpenChange={onOpenChange}
      title={selectedHit ? '规则命中 SQL' : '规则命中明细'}
      description={
        selectedHit
          ? `${ruleLevelLabel(selectedHit.level)} · ${ruleMessageText(selectedHit.message)} · 共 ${sqlTotal.toLocaleString()} 条 SQL`
          : `共 ${hits.length.toLocaleString()} 条规则命中，可按说明搜索、按级别筛选`
      }
      icon={selectedHit ? FileCode : ShieldAlert}
      size='xl'
      footer={<Button onClick={() => onOpenChange(false)}>关闭</Button>}
    >
      {selectedHit ? (
        <>
          <div className='mb-2 flex items-center justify-between gap-2'>
            <Button variant='ghost' size='sm' onClick={backToRules}>
              <ArrowLeft className='size-4' /> 返回规则列表
            </Button>
          </div>
          <DataTable
            columns={sqlColumns}
            data={sqlRows}
            total={sqlTotal}
            pageIndex={sqlPageIndex}
            pageSize={sqlPageSize}
            onPaginationChange={onSqlPaginationChange}
            isLoading={sqlLoading}
            keyword={sqlKeyword}
            onKeywordChange={(value) => {
              resetSqlPage()
              setSqlKeyword(value)
            }}
            searchPlaceholder='搜索 SQL 语句 / 表名'
            emptyText='没有匹配的 SQL'
            tableClassName='text-xs'
            columnWidths={{
              statement: '64%',
              sqlType: '8%',
              tableName: '10%',
              auditStatus: '9%',
              executionStatus: '9%',
            }}
          />
        </>
      ) : (
        <DataTable
          columns={columns}
          data={rows}
          total={filtered.length}
          pageIndex={pageIndex}
          pageSize={pageSize}
          onPaginationChange={onPaginationChange}
          keyword={keyword}
          onKeywordChange={(value) => {
            resetPage()
            setKeyword(value)
          }}
          searchPlaceholder='搜索规则说明'
          filters={[
            {
              columnId: 'level',
              title: '级别',
              options: AUDIT_RULE_LEVEL_OPTIONS,
            },
          ]}
          onFiltersChange={(next) => {
            resetPage()
            setFilters(next)
          }}
          emptyText='没有匹配的规则'
          tableClassName='text-xs'
          columnWidths={{
            level: '12%',
            message: '74%',
            count: '14%',
          }}
        />
      )}
    </FormDialog>
  )
}

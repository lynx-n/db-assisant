import { useEffect, useMemo, useState } from 'react'
import { type ColumnDef, type ColumnFiltersState } from '@tanstack/react-table'
import { BookOpen } from 'lucide-react'
import { toast } from 'sonner'
import { Button } from '@/components/ui/button'
import { DataTable } from '@/components/data-table/data-table'
import { FormDialog } from '@/components/form-dialog'
import { useTablePagination } from '@/hooks/use-table-pagination'
import { cn } from '@/lib/utils'
import { listAuditRules, type AuditRule } from '../api'
import {
  AUDIT_RULE_LEVEL_OPTIONS,
  normalizeRuleLevel,
  ruleLevelClass,
  ruleLevelLabel,
  ruleSeverityRank,
} from '../audit-rule-utils'

function filterValues(filters: ColumnFiltersState, id: string) {
  const value = filters.find((filter) => filter.id === id)?.value
  if (Array.isArray(value)) return value.map(String)
  return value ? [String(value)] : []
}

/**
 * 已启用审核规则浏览器。规则可到几百条，这里统一做成可搜索、可筛选、
 * 可分页的表格，而不是在弹窗里铺一个长列表。
 */
export function AuditRulesDialog({
  open,
  onOpenChange,
}: {
  open: boolean
  onOpenChange: (open: boolean) => void
}) {
  const { pageSize, pageIndex, onPaginationChange, resetPage } =
    useTablePagination()
  const [rules, setRules] = useState<AuditRule[]>([])
  const [loading, setLoading] = useState(false)
  const [keyword, setKeyword] = useState('')
  const [filters, setFilters] = useState<ColumnFiltersState>([])

  useEffect(() => {
    if (!open) return
    let alive = true
    const timer = setTimeout(async () => {
      setKeyword('')
      setFilters([])
      resetPage()
      setRules([])
      setLoading(true)
      try {
        const list = await listAuditRules({ enabled: true })
        if (alive) setRules(list)
      } catch (error) {
        if (alive) {
          toast.error(
            error instanceof Error ? error.message : '获取审核规则失败'
          )
        }
      } finally {
        if (alive) setLoading(false)
      }
    }, 0)
    return () => {
      alive = false
      clearTimeout(timer)
    }
  }, [open, resetPage])

  const levelValues = filterValues(filters, 'level')
  const categoryValues = filterValues(filters, 'category')
  const needle = keyword.trim().toLowerCase()

  const sortedRules = useMemo(() => {
    const filtered = rules.filter((rule) => {
      if (
        levelValues.length > 0 &&
        !levelValues.includes(normalizeRuleLevel(rule.level))
      ) {
        return false
      }
      if (
        categoryValues.length > 0 &&
        !categoryValues.includes(rule.category)
      ) {
        return false
      }
      if (needle) {
        const haystack = [
          rule.name,
          rule.id,
          rule.description,
          rule.handlerKey,
          rule.category,
        ]
          .filter(Boolean)
          .join(' ')
          .toLowerCase()
        if (!haystack.includes(needle)) return false
      }
      return true
    })
    return filtered.sort((a, b) => {
      const rank =
        ruleSeverityRank(a.level) - ruleSeverityRank(b.level)
      if (rank !== 0) return rank
      const categoryCompare = a.category.localeCompare(b.category, 'zh-CN')
      if (categoryCompare !== 0) return categoryCompare
      return a.name.localeCompare(b.name, 'zh-CN')
    })
  }, [rules, levelValues, categoryValues, needle])

  const categories = useMemo(
    () =>
      Array.from(new Set(rules.map((rule) => rule.category)))
        .filter(Boolean)
        .sort((a, b) => a.localeCompare(b, 'zh-CN')),
    [rules]
  )

  const rows = sortedRules.slice(
    pageIndex * pageSize,
    (pageIndex + 1) * pageSize
  )

  const columns: ColumnDef<AuditRule>[] = [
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
      accessorKey: 'name',
      header: '规则名称',
      cell: ({ row }) => (
        <div className='min-w-0'>
          <div
            className='truncate text-xs font-medium'
            title={row.original.name}
          >
            {row.original.name}
          </div>
          {row.original.description &&
            row.original.description !== row.original.name && (
              <div
                className='mt-0.5 truncate text-[11px] text-muted-foreground'
                title={row.original.description}
              >
                {row.original.description}
              </div>
            )}
        </div>
      ),
    },
    {
      accessorKey: 'category',
      header: '分类',
      cell: ({ row }) => (
        <span className='text-xs text-muted-foreground'>
          {row.original.category || '—'}
        </span>
      ),
    },
    {
      accessorKey: 'id',
      header: '规则标识',
      cell: ({ row }) => (
        <div className='min-w-0'>
          <div
            className='truncate font-mono text-[10px] text-muted-foreground'
            title={row.original.id}
          >
            {row.original.id}
          </div>
          {row.original.handlerKey && (
            <div
              className='mt-0.5 truncate font-mono text-[10px] text-muted-foreground/70'
              title={row.original.handlerKey}
            >
              {row.original.handlerKey}
            </div>
          )}
        </div>
      ),
    },
  ]

  const description = loading
    ? '正在加载已启用规则…'
    : `共 ${rules.length.toLocaleString()} 条已启用规则，可按名称、说明或标识搜索`

  return (
    <FormDialog
      open={open}
      onOpenChange={onOpenChange}
      title='审核规则'
      description={description}
      icon={BookOpen}
      size='2xl'
      bodyClassName='max-h-[75vh]'
      footer={<Button onClick={() => onOpenChange(false)}>关闭</Button>}
    >
      <DataTable
        columns={columns}
        data={rows}
        total={sortedRules.length}
        pageIndex={pageIndex}
        pageSize={pageSize}
        onPaginationChange={onPaginationChange}
        isLoading={loading}
        keyword={keyword}
        onKeywordChange={(value) => {
          resetPage()
          setKeyword(value)
        }}
        searchPlaceholder='搜索规则名称 / 说明 / 标识'
        filters={[
          {
            columnId: 'level',
            title: '级别',
            options: AUDIT_RULE_LEVEL_OPTIONS,
          },
          {
            columnId: 'category',
            title: '分类',
            options: categories.map((category) => ({
              label: category,
              value: category,
            })),
          },
        ]}
        onFiltersChange={(next) => {
          resetPage()
          setFilters(next)
        }}
        emptyText='没有匹配的规则'
        tableClassName='text-xs'
        columnWidths={{
          level: '9%',
          name: '45%',
          category: '14%',
          id: '32%',
        }}
      />
    </FormDialog>
  )
}

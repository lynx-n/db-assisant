import { useState } from 'react'
import { type ColumnFiltersState } from '@tanstack/react-table'
import { RefreshCw } from 'lucide-react'
import { Header } from '@/components/layout/header'
import { Main } from '@/components/layout/main'
import { DataTable } from '@/components/data-table/data-table'
import { Button } from '@/components/ui/button'
import { useIsAdmin } from '@/hooks/use-is-admin'
import { useListQuery } from '@/hooks/use-list-query'
import {
  listAdminAuditLogs,
  listTenantAuditLogs,
  type AuditLog,
} from './api'
import {
  AUDIT_LOG_COLUMN_WIDTHS,
  AUDIT_LOG_HIDDEN_COLUMNS,
  buildAuditLogColumns,
} from './columns/audit-log-columns'
import { AuditLogDetailDialog } from './components/audit-log-detail-dialog'

const RESULT_OPTIONS = [
  { label: '成功', value: 'success' },
  { label: '失败', value: 'failed' },
]

const PLANE_OPTIONS = [
  { label: '管理面', value: 'admin' },
  { label: '租户面', value: 'tenant' },
]

export function AuditLogs() {
  const isAdmin = useIsAdmin()
  const [keyword, setKeyword] = useState('')
  const [filters, setFilters] = useState<ColumnFiltersState>([])
  const [detail, setDetail] = useState<AuditLog | null>(null)

  const picked = (id: string) => {
    const value = filters.find((f) => f.id === id)?.value
    return Array.isArray(value) && value.length ? String(value[0]) : undefined
  }

  const { rows, total, isLoading, pageIndex, pageSize, onPaginationChange, resetPage, reload } =
    useListQuery<AuditLog>(
      ({ page, pageSize }) => {
        const params = {
          page,
          pageSize,
          keyword: keyword || undefined,
          result: picked('result'),
          plane: isAdmin ? picked('plane') : undefined,
        }
        return isAdmin
          ? listAdminAuditLogs(params)
          : listTenantAuditLogs(params)
      },
      [keyword, filters, isAdmin],
      '获取审计日志失败'
    )

  const columns = buildAuditLogColumns(isAdmin, setDetail)

  return (
    <>
      <Header fixed />
      <Main>
        <div className='mb-4'>
          <h1 className='text-2xl font-bold tracking-tight'>审计日志</h1>
          <p className='text-muted-foreground'>
            {isAdmin
              ? '管理面可查看全部审计事件；运行日志不入库，走结构化日志采集。'
              : '仅展示你有权访问的项目下的租户面操作日志。'}
          </p>
        </div>

        <DataTable
          columns={columns}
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
          searchPlaceholder='搜索操作人 / 操作 / 路径 / Trace'
          filters={
            isAdmin
              ? [
                  { columnId: 'plane', title: '平面', options: PLANE_OPTIONS },
                  { columnId: 'result', title: '结果', options: RESULT_OPTIONS },
                ]
              : [{ columnId: 'result', title: '结果', options: RESULT_OPTIONS }]
          }
          onFiltersChange={(next) => {
            resetPage()
            setFilters(next)
          }}
          defaultHiddenColumns={AUDIT_LOG_HIDDEN_COLUMNS}
          columnWidths={AUDIT_LOG_COLUMN_WIDTHS}
          emptyText='暂无审计日志'
          actions={
            <Button size='sm' variant='outline' onClick={() => reload()}>
              <RefreshCw /> 刷新
            </Button>
          }
          onPaginationChange={onPaginationChange}
        />
      </Main>

      <AuditLogDetailDialog
        key={detail?.id ?? 'none'}
        log={detail}
        onOpenChange={(open) => !open && setDetail(null)}
      />
    </>
  )
}

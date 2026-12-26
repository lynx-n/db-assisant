import { useMemo, useState } from 'react'
import { Cross2Icon } from '@radix-ui/react-icons'
import {
  type ColumnDef,
  type ColumnFiltersState,
  type PaginationState,
  flexRender,
  getCoreRowModel,
  getFilteredRowModel,
  getPaginationRowModel,
  useReactTable,
} from '@tanstack/react-table'
import { cn } from '@/lib/utils'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table'
import { DataTableFacetedFilter } from './faceted-filter'
import { DataTablePagination } from './pagination'
import { DataTableViewOptions } from './view-options'

type FacetFilter = {
  columnId: string
  title: string
  options: {
    label: string
    value: string
    icon?: React.ComponentType<{ className?: string }>
  }[]
}

type DataTableProps<TData, TValue> = {
  columns: ColumnDef<TData, TValue>[]
  data: TData[]
  /** 服务端分页时的总数；不传则按客户端分页 */
  total?: number
  pageIndex?: number
  pageSize?: number
  onPaginationChange?: (next: PaginationState) => void
  /** 服务端搜索关键词，受控 */
  keyword?: string
  onKeywordChange?: (value: string) => void
  searchPlaceholder?: string
  /** 与模板一致：虚线按钮 + 多选弹出的分面筛选 */
  filters?: FacetFilter[]
  onFiltersChange?: (filters: ColumnFiltersState) => void
  isLoading?: boolean
  emptyText?: string
  /** 工具栏左侧的额外控件（如实例下拉） */
  toolbarExtra?: React.ReactNode
  /** 工具栏右侧的主操作按钮 */
  actions?: React.ReactNode
  /** 默认隐藏的列 id（仍可在「列」菜单里打开） */
  defaultHiddenColumns?: string[]
  /**
   * 固定列宽（列 id -> 宽度，如 '18%' / '160px'）。
   * 传了就用 table-fixed + colgroup，翻页时列宽不再随内容跳动。
   */
  columnWidths?: Record<string, string>
  /** 表格本体额外样式，例如紧凑字号 */
  tableClassName?: string
  /**
   * 嵌入式小表：不渲染工具栏/分页，只保留表格本体。
   * 详情页里的"节点"这类固定几行的表用它，避免手写 <Table>。
   */
  minimal?: boolean
  /** 只隐藏工具栏（保留分页），用于已有自身上下文的工作台内嵌表 */
  hideToolbar?: boolean
}

export function DataTable<TData, TValue>({
  columns,
  data,
  total,
  pageIndex = 0,
  pageSize = 10,
  onPaginationChange,
  keyword = '',
  onKeywordChange,
  searchPlaceholder = 'Filter...',
  filters = [],
  onFiltersChange,
  isLoading,
  emptyText = '暂无数据',
  toolbarExtra,
  actions,
  defaultHiddenColumns = [],
  columnWidths,
  tableClassName,
  minimal = false,
  hideToolbar = false,
}: DataTableProps<TData, TValue>) {
  const serverSide = total !== undefined
  const [columnFilters, setColumnFilters] = useState<ColumnFiltersState>([])

  const pagination = useMemo<PaginationState>(
    () => ({ pageIndex, pageSize }),
    [pageIndex, pageSize]
  )

  const isFiltered = columnFilters.length > 0 || keyword.length > 0

  const table = useReactTable({
    data,
    columns,
    state: { pagination, columnFilters },
    initialState: {
      columnVisibility: Object.fromEntries(
        defaultHiddenColumns.map((id) => [id, false])
      ),
    },
    pageCount: serverSide
      ? Math.max(1, Math.ceil(total / pageSize))
      : undefined,
    manualPagination: serverSide,
    manualFiltering: serverSide,
    onPaginationChange: (updater) => {
      const next = typeof updater === 'function' ? updater(pagination) : updater
      onPaginationChange?.(next)
    },
    onColumnFiltersChange: (updater) => {
      const next =
        typeof updater === 'function' ? updater(columnFilters) : updater
      setColumnFilters(next)
      onFiltersChange?.(next)
    },
    getCoreRowModel: getCoreRowModel(),
    getFilteredRowModel: serverSide ? undefined : getFilteredRowModel(),
    getPaginationRowModel: serverSide ? undefined : getPaginationRowModel(),
  })

  const toolbar = (
    <div className='flex flex-wrap items-center justify-between gap-2'>
      <div className='flex flex-1 flex-col-reverse items-start gap-y-2 sm:flex-row sm:items-center sm:gap-x-2'>
        {onKeywordChange && (
          <Input
            placeholder={searchPlaceholder}
            value={keyword}
            onChange={(event) => onKeywordChange(event.target.value)}
            className='h-8 w-37.5 lg:w-62.5'
          />
        )}
        {toolbarExtra}
        <div className='flex gap-x-2'>
          {filters.map((filter) => {
            const column = table.getColumn(filter.columnId)
            if (!column) return null
            return (
              <DataTableFacetedFilter
                key={filter.columnId}
                column={column}
                title={filter.title}
                options={filter.options}
              />
            )
          })}
        </div>
        {isFiltered && (
          <Button
            variant='ghost'
            onClick={() => {
              table.resetColumnFilters()
              setColumnFilters([])
              onFiltersChange?.([])
              onKeywordChange?.('')
            }}
            className='h-8 px-2 lg:px-3'
          >
            重置
            <Cross2Icon className='ms-2 h-4 w-4' />
          </Button>
        )}
      </div>
      <div className='ml-auto flex flex-wrap items-center justify-end gap-2'>
        <DataTableViewOptions table={table} />
        {actions}
      </div>
    </div>
  )

  return (
    <div className='space-y-4'>
      {!minimal && !hideToolbar && toolbar}

      <div className='overflow-hidden rounded-md border'>
        <Table
          className={cn(
            columnWidths ? 'table-fixed' : undefined,
            tableClassName
          )}
        >
          {columnWidths && (
            <colgroup>
              {(() => {
                // 把声明的百分比当权重，未声明的列给默认权重，
                // 再归一化到 100%，避免"打开一个未声明宽度的列后宽度为 0"
                const cols = table.getVisibleLeafColumns()
                const weights = cols.map((column) => {
                  const raw = columnWidths[column.id]
                  const value = raw ? Number.parseFloat(raw) : Number.NaN
                  return Number.isFinite(value) && value > 0 ? value : 10
                })
                const total = weights.reduce((a, b) => a + b, 0) || 1
                return cols.map((column, i) => (
                  <col
                    key={column.id}
                    style={{ width: `${(weights[i] / total) * 100}%` }}
                  />
                ))
              })()}
            </colgroup>
          )}
          <TableHeader>
            {table.getHeaderGroups().map((headerGroup) => (
              <TableRow key={headerGroup.id}>
                {headerGroup.headers.map((header) => (
                  <TableHead key={header.id} colSpan={header.colSpan}>
                    {header.isPlaceholder
                      ? null
                      : flexRender(
                          header.column.columnDef.header,
                          header.getContext()
                        )}
                  </TableHead>
                ))}
              </TableRow>
            ))}
          </TableHeader>
          <TableBody>
            {isLoading ? (
              <TableRow>
                <TableCell
                  colSpan={columns.length}
                  className='h-24 text-center text-muted-foreground'
                >
                  加载中…
                </TableCell>
              </TableRow>
            ) : table.getRowModel().rows.length ? (
              table.getRowModel().rows.map((row) => (
                <TableRow key={row.id}>
                  {row.getVisibleCells().map((cell) => (
                    <TableCell key={cell.id}>
                      {flexRender(
                        cell.column.columnDef.cell,
                        cell.getContext()
                      )}
                    </TableCell>
                  ))}
                </TableRow>
              ))
            ) : (
              <TableRow>
                <TableCell
                  colSpan={columns.length}
                  className='h-24 text-center text-muted-foreground'
                >
                  {emptyText}
                </TableCell>
              </TableRow>
            )}
          </TableBody>
        </Table>
      </div>

      {!minimal && <DataTablePagination table={table} />}
    </div>
  )
}

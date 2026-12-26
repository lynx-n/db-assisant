import { useState } from 'react'
import { type ColumnDef, type ColumnFiltersState } from '@tanstack/react-table'
import { toast } from 'sonner'
import { Header } from '@/components/layout/header'
import { Main } from '@/components/layout/main'
import { DataTable } from '@/components/data-table/data-table'
import { Badge } from '@/components/ui/badge'
import { useListQuery } from '@/hooks/use-list-query'
import { fmtDateTime } from '@/lib/format'
import {
  listRoleBindings,
  removeScopedRole,
  type RoleBindingRow,
} from '@/api/rbac'
import { scopeLabel } from './scope'

const SCOPE_OPTIONS = [
  { label: '组织', value: 'organization' },
  { label: '项目', value: 'project' },
]

/** 授权总览：跨作用域查看并撤销角色绑定 */
export function GrantsPage() {
  const [keyword, setKeyword] = useState('')
  const [filters, setFilters] = useState<ColumnFiltersState>([])

  const picked = filters.find((f) => f.id === 'scopeType')?.value
  const scopeType =
    Array.isArray(picked) && picked.length ? String(picked[0]) : undefined

  const { rows, total, isLoading, pageIndex, pageSize, onPaginationChange, resetPage, reload } =
    useListQuery<RoleBindingRow>(
      ({ page, pageSize }) =>
        listRoleBindings({
          Page: page,
          PageSize: pageSize,
          Keyword: keyword || undefined,
          ScopeType: scopeType,
        }),
      [keyword, scopeType],
      '获取授权失败'
    )

  const columns: ColumnDef<RoleBindingRow>[] = [
    {
      accessorKey: 'username',
      header: '用户',
      cell: ({ row }) => (
        <span className='font-medium'>{row.original.username || '—'}</span>
      ),
    },
    {
      id: 'scopeType',
      header: '作用域',
      cell: ({ row }) => (
        <div className='flex items-center gap-1.5'>
          <Badge variant='outline' className='font-normal'>
            {scopeLabel(row.original.scopeType)}
          </Badge>
          <span>{row.original.scopeName || '—'}</span>
        </div>
      ),
    },
    {
      id: 'role',
      header: '角色',
      cell: ({ row }) => (
        <div>
          <div>{row.original.roleName}</div>
          <div className='font-mono text-xs text-muted-foreground'>
            {row.original.roleCode}
          </div>
        </div>
      ),
    },
    {
      accessorKey: 'createdAt',
      header: '授予时间',
      cell: ({ row }) => (
        <span className='text-xs text-muted-foreground'>
          {fmtDateTime(row.original.createdAt)}
        </span>
      ),
    },
    {
      id: 'actions',
      header: '',
      cell: ({ row }) => (
        <button
          className='text-sm text-destructive hover:underline'
          onClick={async () => {
            try {
              await removeScopedRole({
                UserId: row.original.userId,
                ScopeType: row.original.scopeType as
                  | 'organization'
                  | 'project',
                ScopeId: row.original.scopeId,
                RoleId: row.original.roleId,
              })
              toast.success('已撤销')
              reload()
            } catch (error) {
              toast.error(error instanceof Error ? error.message : '撤销失败')
            }
          }}
        >
          撤销
        </button>
      ),
    },
  ]

  return (
    <>
      <Header fixed />
      <Main>
        <div className='mb-4'>
          <h1 className='text-2xl font-bold tracking-tight'>授权总览</h1>
          <p className='text-muted-foreground'>
            所有作用域上的角色绑定，一处查看、一处撤销。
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
          searchPlaceholder='搜索用户 / 角色 / 作用域'
          emptyText='还没有授权记录'
          filters={[
            { columnId: 'scopeType', title: '作用域', options: SCOPE_OPTIONS },
          ]}
          onFiltersChange={(next) => {
            resetPage()
            setFilters(next)
          }}
          onPaginationChange={onPaginationChange}
        />
      </Main>
    </>
  )
}

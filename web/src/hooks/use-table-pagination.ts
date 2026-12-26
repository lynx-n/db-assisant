import { useCallback, useState } from 'react'
import {
  DEFAULT_PAGE_SIZE,
  readStoredPageSize,
  storePageSize,
} from '@/lib/table'

/**
 * 全站统一的表格分页状态：
 * - 页码从 1 开始（对外），DataTable 内部用 0 基
 * - 每页条数跨页面共享并持久化，避免各页默认值不一致
 */
export function useTablePagination(defaultSize: number = DEFAULT_PAGE_SIZE) {
  const [page, setPage] = useState(1)
  const [pageSize, setPageSizeState] = useState(
    () => readStoredPageSize() ?? defaultSize
  )

  const setPageSize = useCallback((size: number) => {
    setPageSizeState(size)
    storePageSize(size)
    setPage(1)
  }, [])

  const onPaginationChange = useCallback(
    (next: { pageIndex: number; pageSize: number }) => {
      if (next.pageSize !== pageSize) {
        setPageSize(next.pageSize)
        return
      }
      setPage(next.pageIndex + 1)
    },
    [pageSize, setPageSize]
  )

  const resetPage = useCallback(() => setPage(1), [])

  return {
    page,
    pageSize,
    pageIndex: page - 1,
    setPage,
    setPageSize,
    onPaginationChange,
    resetPage,
  }
}

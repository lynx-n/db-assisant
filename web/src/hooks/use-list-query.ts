import { useEffect, useRef, useState } from 'react'
import { toast } from 'sonner'
import { useTablePagination } from '@/hooks/use-table-pagination'
import type { PageResult } from '@/lib/request'
import { useProjectStore } from '@/stores/project-store'

/**
 * 列表页统一查询：分页 + 加载态 + 错误提示 + 手动刷新。
 *
 * fetch 每次渲染可以是新函数，内部用 ref 保存最新实现；
 * 真正触发请求的是 page / pageSize / tick / deps。
 */
export function useListQuery<T>(
  fetch: (query: { page: number; pageSize: number }) => Promise<PageResult<T>>,
  deps: unknown[],
  errorLabel = '加载列表失败'
) {
  const { page, pageSize, pageIndex, onPaginationChange, resetPage } =
    useTablePagination()
  const [rows, setRows] = useState<T[]>([])
  const [total, setTotal] = useState(0)
  const [isLoading, setIsLoading] = useState(false)
  const [tick, setTick] = useState(0)
  const projectId = useProjectStore((state) => state.project.current?.Id ?? 0)
  const fetchRef = useRef(fetch)
  // 每次渲染后同步最新实现，避免把 fetch 放进 effect 依赖
  useEffect(() => {
    fetchRef.current = fetch
  })

  useEffect(() => {
    let cancelled = false
    const timer = setTimeout(async () => {
      setIsLoading(true)
      try {
        const res = await fetchRef.current({ page, pageSize })
        if (cancelled) return
        setRows(res.data ?? [])
        setTotal(res.total ?? 0)
      } catch (error) {
        if (cancelled) return
        setRows([])
        setTotal(0)
        toast.error(error instanceof Error ? error.message : errorLabel)
      } finally {
        if (!cancelled) setIsLoading(false)
      }
    }, 200)
    return () => {
      cancelled = true
      clearTimeout(timer)
    }
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [page, pageSize, tick, projectId, ...deps])

  /** 主动刷新（新增/删除后调用） */
  const reload = () => setTick((t) => t + 1)

  return {
    rows,
    total,
    isLoading,
    page,
    pageSize,
    pageIndex,
    onPaginationChange,
    resetPage,
    reload,
  }
}

/** 全站表格分页的统一配置，所有列表页必须引用这里 */

export const PAGE_SIZE_OPTIONS = [10, 20, 50, 100] as const

export const DEFAULT_PAGE_SIZE = 10

const STORAGE_KEY = 'tablePageSize'

export function readStoredPageSize(): number | null {
  const raw = localStorage.getItem(STORAGE_KEY)
  if (!raw) return null
  const n = Number(raw)
  return (PAGE_SIZE_OPTIONS as readonly number[]).includes(n) ? n : null
}

export function storePageSize(size: number) {
  localStorage.setItem(STORAGE_KEY, String(size))
}

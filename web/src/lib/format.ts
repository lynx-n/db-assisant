/** 时间：统一 YYYY-MM-DD HH:mm:ss，空值显示 — */
export function fmtDateTime(value?: string | number | null) {
  if (value === undefined || value === null || value === '') return '—'
  if (typeof value === 'number') {
    const d = new Date(value * 1000)
    return Number.isNaN(d.getTime()) ? '—' : d.toLocaleString('zh-CN')
  }
  const s = String(value)
  if (s.startsWith('0001-') || s.startsWith('0000-')) return '—'
  return s.replace('T', ' ').slice(0, 19)
}

/** 体积：字节 → B/KB/MB/GB */
export function humanizeSize(value?: string | number | null) {
  if (value === undefined || value === null || value === '') return '—'
  const num = typeof value === 'number' ? value : Number(value)
  if (!Number.isFinite(num)) return String(value)
  if (num < 1024) return `${num} B`
  const units = ['KB', 'MB', 'GB', 'TB', 'PB']
  let size = num / 1024
  let i = 0
  while (size >= 1024 && i < units.length - 1) {
    size /= 1024
    i += 1
  }
  return `${size.toFixed(size >= 10 ? 0 : 1)} ${units[i]}`
}

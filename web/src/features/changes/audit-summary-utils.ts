export interface AuditSummaryStats {
  total: number
  passed: number
  rejected: number
  hits: number
  errors: number
  warnings: number
  notices: number
}

const AUDIT_SUMMARY_RE =
  /共\s*(\d+)\s*条 SQL：通过\s*(\d+)\s*条，未通过\s*(\d+)\s*条；命中规则\s*(\d+)\s*条（错误\s*(\d+)，警告\s*(\d+)，提示\s*(\d+)）/

/** 解析后端 RunAuditTask 生成的审核摘要。 */
export function parseAuditSummary(text?: string): AuditSummaryStats | null {
  if (!text) return null
  const matched = text.match(AUDIT_SUMMARY_RE)
  if (!matched) return null
  return {
    total: Number(matched[1]),
    passed: Number(matched[2]),
    rejected: Number(matched[3]),
    hits: Number(matched[4]),
    errors: Number(matched[5]),
    warnings: Number(matched[6]),
    notices: Number(matched[7]),
  }
}

export interface AuditRuleHitLike {
  level: string
  message: string
  count: number
}

export const AUDIT_RULE_PREVIEW_COUNT = 3

/** 规则配置里级别是小写 error/warn/notice，命中结果里是大写，这里统一 */
export function normalizeRuleLevel(level: string) {
  const value = (level || '').toLowerCase()
  if (value === 'error') return 'ERROR'
  if (value === 'warn' || value === 'warning') return 'WARNING'
  if (value === 'notice') return 'NOTICE'
  return (level || '').toUpperCase()
}

export function ruleSeverityRank(level: string) {
  const normalized = normalizeRuleLevel(level)
  if (normalized === 'ERROR') return 0
  if (normalized === 'WARNING') return 1
  if (normalized === 'NOTICE') return 2
  return 3
}

export function ruleLevelLabel(level: string) {
  switch (normalizeRuleLevel(level)) {
    case 'ERROR':
      return '错误'
    case 'WARNING':
      return '警告'
    case 'NOTICE':
      return '提示'
    default:
      return '信息'
  }
}

/** 后端偶尔把「规则名: 规则名」拼在一起，展示前去掉重复的一半 */
export function ruleMessageText(message: string) {
  const parts = message.split(': ')
  if (parts.length === 2 && parts[0].trim() === parts[1].trim()) {
    return parts[0]
  }
  return message
}

export function ruleLevelClass(level: string) {
  switch (normalizeRuleLevel(level)) {
    case 'ERROR':
      return 'bg-destructive/10 text-destructive'
    case 'WARNING':
      return 'bg-amber-500/10 text-amber-700 dark:text-amber-400'
    case 'NOTICE':
      return 'bg-sky-500/10 text-sky-700 dark:text-sky-400'
    default:
      return 'bg-muted text-muted-foreground'
  }
}

export const AUDIT_RULE_LEVEL_OPTIONS = [
  { label: '错误', value: 'ERROR' },
  { label: '警告', value: 'WARNING' },
  { label: '提示', value: 'NOTICE' },
]

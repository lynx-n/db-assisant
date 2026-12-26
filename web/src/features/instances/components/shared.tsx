import { Badge } from '@/components/ui/badge'
import { fmtDateTime, humanizeSize } from '@/lib/format'
import { cn } from '@/lib/utils'
import { DEFAULT_DB_TYPE } from '../constants'

const STATUS_MAP: Record<string, string> = {
  运行中: 'border-emerald-500/30 bg-emerald-500/10 text-emerald-700 dark:text-emerald-400',
  正常: 'border-emerald-500/30 bg-emerald-500/10 text-emerald-700 dark:text-emerald-400',
  active: 'border-emerald-500/30 bg-emerald-500/10 text-emerald-700 dark:text-emerald-400',
  running: 'border-emerald-500/30 bg-emerald-500/10 text-emerald-700 dark:text-emerald-400',
  异常: 'border-destructive/30 bg-destructive/10 text-destructive',
  已禁用: 'border-destructive/30 bg-destructive/10 text-destructive',
  已锁定: 'border-destructive/30 bg-destructive/10 text-destructive',
  error: 'border-destructive/30 bg-destructive/10 text-destructive',
  已停止: 'border-destructive/30 bg-destructive/10 text-destructive',
  维护中: 'border-amber-500/30 bg-amber-500/10 text-amber-700 dark:text-amber-400',
  修护中: 'border-amber-500/30 bg-amber-500/10 text-amber-700 dark:text-amber-400',
  maintenance: 'border-amber-500/30 bg-amber-500/10 text-amber-700 dark:text-amber-400',
  创建中: 'border-sky-500/30 bg-sky-500/10 text-sky-700 dark:text-sky-400',
  即将过期: 'border-amber-500/30 bg-amber-500/10 text-amber-700 dark:text-amber-400',
  已过期: 'border-destructive/30 bg-destructive/10 text-destructive',
  活跃: 'border-emerald-500/30 bg-emerald-500/10 text-emerald-700 dark:text-emerald-400',
  禁用: 'border-slate-500/30 bg-slate-500/10 text-slate-600 dark:text-slate-300',
  disabled: 'border-destructive/30 bg-destructive/10 text-destructive',
  locked: 'border-destructive/30 bg-destructive/10 text-destructive',
}

const STATUS_LABEL: Record<string, string> = {
  running: '运行中',
  active: '运行中',
  enabled: '运行中',
  error: '异常',
  maintenance: '维护中',
  creating: '创建中',
  stopped: '已停止',
  inactive: '未启用',
  disabled: '已禁用',
  locked: '已锁定',
}

export function StatusBadge({ status }: { status?: string }) {
  const value = status ?? ''
  const key = value.toLowerCase()
  return (
    <Badge variant='outline' className={cn('font-normal', STATUS_MAP[value])}>
      {STATUS_LABEL[key] ?? value ?? '未知'}
    </Badge>
  )
}

/** 账号类型码 → 中文 */
const ACCOUNT_TYPE_LABEL: Record<string, string> = {
  business_r: '业务只读',
  business_rw: '业务读写',
  sys: '系统账号',
  system: '系统账号',
}

export function accountTypeLabel(type?: string) {
  if (!type) return '—'
  return ACCOUNT_TYPE_LABEL[type.toLowerCase()] ?? type
}

const DB_TYPE_LABEL: Record<string, string> = {
  mysql: 'MySQL',
  postgresql: 'PostgreSQL',
  postgres: 'PostgreSQL',
  redis: 'Redis',
  mongodb: 'MongoDB',
}

const DB_TYPE_COLOR: Record<string, string> = {
  mysql: 'text-[#4479A1]',
  postgresql: 'text-[#336791]',
  postgres: 'text-[#336791]',
  redis: 'text-[#DC382D]',
  mongodb: 'text-[#4DB33D]',
}

const EXTRA_TYPE_LABEL: Record<string, string> = {
  clickhouse: 'ClickHouse',
  elasticsearch: 'Elasticsearch',
  oracle: 'Oracle',
  sqlserver: 'SQL Server',
}

const EXTRA_TYPE_COLOR: Record<string, string> = {
  clickhouse: 'text-[#FFCC01]',
  elasticsearch: 'text-[#005571] dark:text-[#5BA4CF]',
  oracle: 'text-[#C74634]',
  sqlserver: 'text-[#CC2927]',
}

export function DbTypeLabel({ dbType }: { dbType?: string }) {
  const key = (dbType ?? '').toLowerCase()
  return (
    <span className={cn('font-medium', DB_TYPE_COLOR[key] ?? EXTRA_TYPE_COLOR[key])}>
      {DB_TYPE_LABEL[key] ?? EXTRA_TYPE_LABEL[key] ?? dbType ?? '-'}
    </span>
  )
}

export const fmtTime = fmtDateTime
export { humanizeSize }

const CLOUD_PROVIDER_LABEL: Record<string, string> = {
  tencentcloud: '腾讯云',
  tencent: '腾讯云',
  aliyun: '阿里云',
  alibabacloud: '阿里云',
  volcengine: '火山引擎',
  aws: 'AWS',
  huaweicloud: '华为云',
}

export function CloudProviderLabel({ provider }: { provider?: string }) {
  const key = (provider ?? '').toLowerCase()
  return (
    <span className='text-muted-foreground'>
      {CLOUD_PROVIDER_LABEL[key] ?? provider ?? '—'}
    </span>
  )
}

const ROLE_LABEL: Record<string, string> = {
  master: '主节点',
  primary: '主节点',
  slave: '从节点',
  replica: '从节点',
  secondary: '从节点',
  主节点: '主节点',
  从节点: '从节点',
}

export function roleLabel(role?: string) {
  if (!role) return '—'
  return ROLE_LABEL[role.toLowerCase()] ?? role
}

export const DB_TYPE_OPTIONS = [
  { label: 'MySQL', value: DEFAULT_DB_TYPE },
  { label: 'PostgreSQL', value: 'PostgreSQL' },
  { label: 'Redis', value: 'Redis' },
  { label: 'MongoDB', value: 'MongoDB' },
  { label: 'ClickHouse', value: 'ClickHouse' },
  { label: 'Elasticsearch', value: 'Elasticsearch' },
  { label: 'Oracle', value: 'Oracle' },
]

export const STATUS_OPTIONS = [
  { label: '运行中', value: '运行中' },
  { label: '异常', value: '异常' },
  { label: '维护中', value: '维护中' },
]

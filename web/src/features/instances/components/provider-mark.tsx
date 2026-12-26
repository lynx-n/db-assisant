import { Cloud, CloudCog } from 'lucide-react'
import { cn } from '@/lib/utils'

/** 云厂商品牌色与图标；未登记的厂商用中性色兜底 */
const PROVIDER_META: Record<
  string,
  { gradient: string; icon: typeof Cloud; short: string }
> = {
  tencentcloud: {
    gradient: 'from-sky-500 to-blue-600',
    icon: Cloud,
    short: '腾讯云',
  },
  tencent: {
    gradient: 'from-sky-500 to-blue-600',
    icon: Cloud,
    short: '腾讯云',
  },
  aliyun: {
    gradient: 'from-orange-500 to-amber-600',
    icon: Cloud,
    short: '阿里云',
  },
  volcengine: {
    gradient: 'from-indigo-500 to-violet-600',
    icon: CloudCog,
    short: '火山引擎',
  },
  aws: {
    gradient: 'from-amber-500 to-orange-600',
    icon: Cloud,
    short: 'AWS',
  },
}

export function providerMeta(provider: string) {
  return (
    PROVIDER_META[provider] ?? {
      gradient: 'from-slate-500 to-slate-700',
      icon: Cloud,
      short: provider,
    }
  )
}

/**
 * 云厂商图标块。
 * - brand：渐变品牌色，用于卡片、汇总等大面积展示
 * - plain：中性底色，用于下拉行、触发器这类密集场景，避免色块太重
 */
export function ProviderMark({
  provider,
  size = 'md',
  variant = 'brand',
  className,
}: {
  provider: string
  size?: 'sm' | 'md'
  variant?: 'brand' | 'plain'
  className?: string
}) {
  const meta = providerMeta(provider)
  const Icon = meta.icon
  return (
    <span
      className={cn(
        'inline-flex shrink-0 items-center justify-center rounded-md',
        variant === 'brand'
          ? cn('bg-gradient-to-br text-white shadow-sm', meta.gradient)
          : 'bg-muted text-muted-foreground ring-1 ring-border',
        size === 'sm' ? 'size-6' : 'size-10',
        className
      )}
      aria-hidden
    >
      <Icon className={size === 'sm' ? 'size-3.5' : 'size-5'} />
    </span>
  )
}

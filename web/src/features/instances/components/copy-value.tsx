import { useState } from 'react'
import { Check, Copy } from 'lucide-react'
import { toast } from 'sonner'
import { cn } from '@/lib/utils'

/** 任意值 + 复制按钮；children 用于自定义展示（如 ip:port） */
export function CopyValue({
  value,
  className,
  children,
}: {
  value?: string
  className?: string
  children: React.ReactNode
}) {
  const [copied, setCopied] = useState(false)
  if (!value) return <span className='text-muted-foreground'>—</span>

  return (
    <span className={cn('group/copy inline-flex items-center gap-1', className)}>
      {children}
      <button
        type='button'
        onClick={async () => {
          try {
            await navigator.clipboard.writeText(value)
            setCopied(true)
            toast.success('已复制')
            setTimeout(() => setCopied(false), 1500)
          } catch {
            toast.error('复制失败')
          }
        }}
        title='复制'
        className='shrink-0 text-muted-foreground opacity-0 transition-opacity group-hover/copy:opacity-100 hover:text-foreground focus-visible:opacity-100'
      >
        {copied ? (
          <Check className='size-3 text-emerald-600' />
        ) : (
          <Copy className='size-3' />
        )}
      </button>
    </span>
  )
}

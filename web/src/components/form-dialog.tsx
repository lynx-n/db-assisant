import { type LucideIcon } from 'lucide-react'
import { cn } from '@/lib/utils'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'

const SIZES = {
  sm: 'sm:max-w-[425px]',
  md: 'sm:max-w-lg',
  lg: 'sm:max-w-2xl',
  xl: 'sm:max-w-4xl',
  '2xl': 'sm:max-w-6xl',
} as const

type FormDialogProps = {
  open: boolean
  onOpenChange: (open: boolean) => void
  title: React.ReactNode
  description?: React.ReactNode
  /** 标题左侧的图标块 */
  icon?: LucideIcon
  size?: keyof typeof SIZES
  /** 底部操作区；不传则不渲染底栏 */
  footer?: React.ReactNode
  children: React.ReactNode
  bodyClassName?: string
  /** 内容能否内部滚动；内容很短、要求"一屏不滚动"的弹窗可关掉 */
  scrollable?: boolean
}

/**
 * 统一的弹窗骨架：
 * 带图标与分隔线的标题区 + 可滚动内容区 + 固定底栏。
 * 所有业务弹窗都应使用它，保证间距、圆角、按钮位置一致。
 */
export function FormDialog({
  open,
  onOpenChange,
  title,
  description,
  icon: Icon,
  size = 'md',
  footer,
  children,
  bodyClassName,
  scrollable = true,
}: FormDialogProps) {
  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className={cn('gap-0 overflow-hidden p-0', SIZES[size])}>
        <DialogHeader className='gap-0 border-b bg-muted/40 px-6 py-4'>
          <div className='flex items-start gap-3'>
            {Icon && (
              <span className='mt-0.5 flex size-9 shrink-0 items-center justify-center rounded-lg bg-background shadow-xs ring-1 ring-border'>
                <Icon className='size-4 text-primary' />
              </span>
            )}
            <div className='min-w-0 flex-1'>
              <DialogTitle className='text-base leading-6 font-semibold tracking-tight'>
                {title}
              </DialogTitle>
              {description && (
                <DialogDescription className='mt-1 text-xs leading-relaxed'>
                  {description}
                </DialogDescription>
              )}
            </div>
          </div>
        </DialogHeader>

        <div
          className={cn(
            'px-6 py-5',
            scrollable && 'max-h-[65vh] overflow-y-auto',
            bodyClassName
          )}
        >
          {children}
        </div>

        {footer && (
          <div className='flex items-center justify-end gap-2 border-t bg-muted/40 px-6 py-3'>
            {footer}
          </div>
        )}
      </DialogContent>
    </Dialog>
  )
}

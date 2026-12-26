import { useState } from 'react'
import { Button } from '@/components/ui/button'
import {
  Popover,
  PopoverContent,
  PopoverTrigger,
} from '@/components/ui/popover'

/**
 * 无参数操作的内联二次确认：点按钮 → 弹气泡说明后果 → 确认执行。
 * 不打开运维弹窗，避免为了一个「重启」走一整张表单。
 */
export function OperationPopconfirm({
  trigger,
  title,
  description,
  confirmText = '确认执行',
  destructive,
  disabled,
  onConfirm,
}: {
  trigger: React.ReactNode
  title: string
  description: string
  confirmText?: string
  destructive?: boolean
  disabled?: boolean
  onConfirm: () => Promise<void> | void
}) {
  const [open, setOpen] = useState(false)
  const [pending, setPending] = useState(false)

  return (
    <Popover open={open} onOpenChange={setOpen}>
      <PopoverTrigger asChild disabled={disabled}>
        {trigger}
      </PopoverTrigger>
      <PopoverContent align='end' className='w-64 p-3'>
        <p className='text-sm font-medium'>{title}</p>
        <p className='mt-1 text-xs text-muted-foreground'>{description}</p>
        <div className='mt-3 flex justify-end gap-2'>
          <Button size='sm' variant='outline' onClick={() => setOpen(false)}>
            取消
          </Button>
          <Button
            size='sm'
            variant={destructive ? 'destructive' : 'default'}
            disabled={pending}
            onClick={async () => {
              setPending(true)
              try {
                await onConfirm()
                setOpen(false)
              } finally {
                setPending(false)
              }
            }}
          >
            {confirmText}
          </Button>
        </div>
      </PopoverContent>
    </Popover>
  )
}

import { useMemo, useState } from 'react'
import { Check, ChevronsUpDown, Search } from 'lucide-react'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import {
  Popover,
  PopoverContent,
  PopoverTrigger,
} from '@/components/ui/popover'
import { cn } from '@/lib/utils'
import type { Instance } from '../api'
import { ProviderMark } from './provider-mark'
import { StatusBadge } from './shared'

/**
 * 实例选择器：按实例名称 / IP / 实例 ID 搜索，列表中同时展示名称与 IP。
 * 与「创建实例」的规格下拉同一套交互，避免出现原生 Select 那种一长串选项。
 */
export function InstancePicker({
  instances,
  value,
  onChange,
  className,
  loading,
  error,
  onRetry,
}: {
  instances: Instance[]
  value: string
  onChange: (instanceId: string) => void
  className?: string
  loading?: boolean
  error?: string
  onRetry?: () => void
}) {
  const [open, setOpen] = useState(false)
  const [keyword, setKeyword] = useState('')

  const selected = instances.find((i) => String(i.instanceId) === String(value))

  const filtered = useMemo(() => {
    const k = keyword.trim().toLowerCase()
    if (!k) return instances
    return instances.filter((i) =>
      [i.instanceName, i.ip, i.instanceId, i.cloudInstanceId]
        .filter(Boolean)
        .some((v) => String(v).toLowerCase().includes(k))
    )
  }, [instances, keyword])

  return (
    <Popover
      open={open}
      onOpenChange={(next) => {
        setOpen(next)
        if (next) setKeyword('')
      }}
    >
      <PopoverTrigger asChild>
        <Button
          type='button'
          variant='outline'
          role='combobox'
          aria-expanded={open}
          className={cn('h-8 w-80 justify-between px-2 font-normal', className)}
        >
          {selected ? (
            <span className='flex min-w-0 items-center gap-1.5'>
              <span className='max-w-40 shrink-0 truncate text-sm'>
                {selected.instanceName}
              </span>
              <span className='min-w-0 max-w-56 truncate font-mono text-[11px] text-muted-foreground'>
                {selected.ip}
                {selected.port ? `:${selected.port}` : ''}
              </span>
            </span>
          ) : (
            <span className='text-muted-foreground'>选择实例</span>
          )}
          <ChevronsUpDown className='ms-1 size-4 shrink-0 opacity-50' />
        </Button>
      </PopoverTrigger>

      <PopoverContent
        align='start'
        className='w-(--radix-popover-trigger-width) p-0'
      >
        <div className='border-b p-2'>
          <div className='relative'>
            <Search className='absolute top-2 left-2 size-4 text-muted-foreground' />
            <Input
              autoFocus
              value={keyword}
              onChange={(e) => setKeyword(e.target.value)}
              placeholder='按实例名称 / IP / ID 筛选'
              className='h-8 pl-8'
            />
          </div>
        </div>
        <div className='max-h-72 overflow-y-auto p-1'>
          {loading && (
            <p className='py-6 text-center text-xs text-muted-foreground'>
              正在从实例管理加载实例…
            </p>
          )}
          {!loading && error && (
            <div className='flex flex-col items-center gap-2 py-5 text-center'>
              <p className='text-xs text-destructive'>{error}</p>
              {onRetry && (
                <Button
                  type='button'
                  variant='outline'
                  size='sm'
                  onClick={onRetry}
                >
                  重新加载
                </Button>
              )}
            </div>
          )}
          {!loading && !error && filtered.length === 0 && (
            <p className='py-6 text-center text-xs text-muted-foreground'>
              {instances.length === 0
                ? '实例管理里还没有实例'
                : '没有匹配的实例'}
            </p>
          )}
          {!loading &&
            !error &&
            filtered.map((i) => {
            const active = String(i.instanceId) === String(value)
            return (
              <button
                key={i.instanceId}
                type='button'
                onClick={() => {
                  onChange(String(i.instanceId))
                  setOpen(false)
                  setKeyword('')
                }}
                className={cn(
                  'flex w-full items-center gap-2 rounded-md px-2 py-1.5 text-start transition-colors',
                  active
                    ? 'bg-secondary text-secondary-foreground'
                    : 'hover:bg-muted'
                )}
              >
                <ProviderMark
                  provider={i.cloudProvider || 'unknown'}
                  size='sm'
                  variant='plain'
                />
                <span className='min-w-0 flex-1'>
                  <span className='flex items-center gap-2'>
                    <span className='truncate text-sm font-medium'>
                      {i.instanceName}
                    </span>
                    <StatusBadge status={i.status} />
                  </span>
                  <span className='mt-0.5 flex items-center gap-2 font-mono text-[11px] text-muted-foreground'>
                    <span className='max-w-56 truncate'>
                      {i.ip}
                      {i.port ? `:${i.port}` : ''}
                    </span>
                    <span className='truncate'>
                      {i.cloudInstanceId || i.instanceId}
                    </span>
                  </span>
                </span>
                {active && <Check className='size-4 shrink-0 text-primary' />}
              </button>
            )
          })}
        </div>
      </PopoverContent>
    </Popover>
  )
}

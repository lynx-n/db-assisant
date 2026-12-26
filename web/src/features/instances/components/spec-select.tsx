import { useState } from 'react'
import { Check, ChevronsUpDown, Cpu, MemoryStick, Search } from 'lucide-react'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import {
  Popover,
  PopoverContent,
  PopoverTrigger,
} from '@/components/ui/popover'
import { cn } from '@/lib/utils'
import { type ProvisionSpec } from '../api'

const memoryGB = (spec: ProvisionSpec) => Math.round(spec.memoryMB / 1000)

/**
 * 规格下拉选择器。
 *
 * 不用 Radix Select：规格选项会随云厂商重建，SelectValue 在选项卸载后会退回
 * placeholder；这里自己渲染触发器和选项文本，收起时只占一行。
 */
export function SpecSelect({
  specs,
  value,
  onChange,
  disabled,
}: {
  specs: ProvisionSpec[]
  value: string
  onChange: (spec: ProvisionSpec) => void
  disabled?: boolean
}) {
  const [open, setOpen] = useState(false)
  const [keyword, setKeyword] = useState('')
  const selected = specs.find((s) => s.key === value)
  const searchable = specs.length > 6

  const filtered = keyword
    ? specs.filter((s) =>
        `${s.displayName} ${s.key} ${s.cpu} ${memoryGB(s)}`
          .toLowerCase()
          .includes(keyword.trim().toLowerCase())
      )
    : specs

  return (
    <Popover open={open} onOpenChange={setOpen}>
      <PopoverTrigger asChild>
        <Button
          type='button'
          variant='outline'
          role='combobox'
          aria-expanded={open}
          disabled={disabled}
          className='h-9 w-full min-w-0 justify-between px-3 font-normal'
        >
          {selected ? (
            <span className='min-w-0 flex-1 truncate text-start'>
              <span className='font-medium'>{selected.displayName}</span>
              <span className='ms-2 text-xs text-muted-foreground'>
                {selected.cpu} 核 · {memoryGB(selected)} GB 内存
              </span>
            </span>
          ) : (
            <span className='text-muted-foreground'>选择规格</span>
          )}
          <ChevronsUpDown className='ms-2 size-4 shrink-0 opacity-50' />
        </Button>
      </PopoverTrigger>

      <PopoverContent align='start' className='w-(--radix-popover-trigger-width) p-0'>
        {searchable && (
          <div className='relative border-b p-2'>
            <Search className='absolute top-3.5 left-4 size-4 text-muted-foreground' />
            <Input
              autoFocus
              value={keyword}
              onChange={(e) => setKeyword(e.target.value)}
              placeholder='搜索规格'
              className='h-8 pl-8'
            />
          </div>
        )}
        <div className='max-h-72 overflow-y-auto p-1'>
          {filtered.length === 0 && (
            <p className='py-6 text-center text-xs text-muted-foreground'>
              没有匹配的规格
            </p>
          )}
          {filtered.map((s) => {
            const active = s.key === value
            return (
              <button
                key={s.key}
                type='button'
                onClick={() => {
                  onChange(s)
                  setOpen(false)
                  setKeyword('')
                }}
                className={cn(
                  'flex w-full items-center gap-2 rounded-md px-2 py-1.5 text-start text-sm transition-colors',
                  active ? 'bg-secondary text-secondary-foreground' : 'hover:bg-muted'
                )}
              >
                <span className='min-w-0 flex-1'>
                  <span className='flex items-baseline gap-2'>
                    <span className='font-medium'>{s.displayName}</span>
                    <span className='font-mono text-[10px] text-muted-foreground'>
                      {s.key}
                    </span>
                  </span>
                  <span className='mt-0.5 flex flex-wrap items-center gap-x-3 text-[11px] text-muted-foreground'>
                    <span className='inline-flex items-center gap-1'>
                      <Cpu className='size-3' /> {s.cpu} 核
                    </span>
                    <span className='inline-flex items-center gap-1'>
                      <MemoryStick className='size-3' /> {memoryGB(s)} GB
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

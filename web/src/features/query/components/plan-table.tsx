import { Route } from 'lucide-react'
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table'
import { Badge } from '@/components/ui/badge'
import type { ExecutionPlanItem } from '../api'

const COLS: { key: keyof ExecutionPlanItem; label: string }[] = [
  { key: 'id', label: 'id' },
  { key: 'select_type', label: 'select_type' },
  { key: 'table', label: 'table' },
  { key: 'type', label: 'type' },
  { key: 'possible_keys', label: 'possible_keys' },
  { key: 'key', label: 'key' },
  { key: 'key_len', label: 'key_len' },
  { key: 'rows', label: 'rows' },
  { key: 'filtered', label: 'filtered' },
  { key: 'Extra', label: 'Extra' },
]

export function PlanTable({ items }: { items: ExecutionPlanItem[] }) {
  if (!items.length) {
    return (
      <div className='flex h-full min-h-40 flex-col items-center justify-center gap-2 text-sm text-muted-foreground'>
        <Route className='size-5 opacity-40' />
        点击「执行计划」查看 SQL 的访问路径
      </div>
    )
  }

  return (
    <Table className='text-xs'>
      <TableHeader className='sticky top-0 z-10 bg-card'>
        <TableRow className='hover:bg-transparent'>
          {COLS.map((c) => (
            <TableHead
              key={c.key}
              className='h-8 whitespace-nowrap px-2 font-mono text-xs'
            >
              {c.label}
            </TableHead>
          ))}
        </TableRow>
      </TableHeader>
      <TableBody>
        {items.map((item, i) => (
          <TableRow key={i}>
            {COLS.map((c) => {
              const value = item[c.key]
              const isFullScan = c.key === 'type' && value === 'ALL'
              return (
                <TableCell key={c.key} className='px-2 py-1 font-mono'>
                  {isFullScan ? (
                    <Badge variant='destructive' className='font-normal'>
                      全表扫描
                    </Badge>
                  ) : value === null || value === undefined ? (
                    <span className='text-muted-foreground/60'>NULL</span>
                  ) : (
                    String(value)
                  )}
                </TableCell>
              )
            })}
          </TableRow>
        ))}
      </TableBody>
    </Table>
  )
}

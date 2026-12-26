import { Table2 } from 'lucide-react'
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table'
import type { QueryRow } from '../api'

export function ResultGrid({
  rows,
  emptyText = '执行后在此查看结果',
}: {
  rows: QueryRow[]
  emptyText?: string
}) {
  const columns = rows.length ? Object.keys(rows[0]) : []

  if (!rows.length) {
    return (
      <div className='flex h-full min-h-40 flex-col items-center justify-center gap-2 text-sm text-muted-foreground'>
        <Table2 className='size-5 opacity-40' />
        {emptyText}
      </div>
    )
  }

  return (
    <Table className='text-xs'>
      <TableHeader className='sticky top-0 z-10 bg-card'>
        <TableRow className='hover:bg-transparent'>
          <TableHead className='h-8 w-10 px-2 text-center text-xs'>#</TableHead>
          {columns.map((c) => (
            <TableHead key={c} className='h-8 whitespace-nowrap px-2 text-xs'>
              {c}
            </TableHead>
          ))}
        </TableRow>
      </TableHeader>
      <TableBody>
        {rows.map((row, i) => (
          <TableRow key={i}>
            <TableCell className='px-2 py-1 text-center text-muted-foreground'>
              {i + 1}
            </TableCell>
            {columns.map((c) => (
              <TableCell key={c} className='max-w-75 px-2 py-1 font-mono'>
                {row[c] === null || row[c] === undefined ? (
                  <span className='text-muted-foreground italic'>NULL</span>
                ) : (
                  String(row[c])
                )}
              </TableCell>
            ))}
          </TableRow>
        ))}
      </TableBody>
    </Table>
  )
}

import { useCallback, useEffect, useMemo, useState } from 'react'
import {
  ChevronDown,
  ChevronRight,
  Columns3,
  Database,
  KeyRound,
  Loader2,
  RefreshCw,
  Table2,
} from 'lucide-react'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { ScrollArea } from '@/components/ui/scroll-area'
import { cn } from '@/lib/utils'
import {
  fetchColumns,
  fetchIndexes,
  fetchSchemas,
  fetchTables,
  type ColumnMeta,
  type IndexMeta,
  type SchemaMeta,
  type TableMeta,
} from '../api'

type SchemaTreeProps = {
  instanceId: string
  selectedSchema: string
  selectedTable?: string
  onSelectSchema: (schema: string) => void
  onPickTable: (schema: string, table: string) => void
  onSelectTable?: (schema: string, table: string) => void
  onInsertColumn: (schema: string, table: string, column: string) => void
  schemaVersion: number
  onRefresh: () => void
}

type TableInfo = {
  columns?: ColumnMeta[]
  indexes?: IndexMeta[]
}

const tableKey = (schema: string, table: string) => `${schema}.${table}`

export function SchemaTree({
  instanceId,
  selectedSchema,
  selectedTable,
  onSelectSchema,
  onPickTable,
  onSelectTable,
  onInsertColumn,
  schemaVersion,
  onRefresh,
}: SchemaTreeProps) {
  const [schemas, setSchemas] = useState<SchemaMeta[]>([])
  const [expandedSchemas, setExpandedSchemas] = useState<Set<string>>(new Set())
  const [expandedTables, setExpandedTables] = useState<Set<string>>(new Set())
  const [tables, setTables] = useState<Record<string, TableMeta[]>>({})
  const [info, setInfo] = useState<Record<string, TableInfo>>({})
  const [loadingSchema, setLoadingSchema] = useState(true)
  const [keyword, setKeyword] = useState('')

  useEffect(() => {
    let alive = true
    fetchSchemas(instanceId)
      .then((list) => {
        if (alive) setSchemas(list ?? [])
      })
      .catch(() => alive && setSchemas([]))
      .finally(() => {
        if (!alive) return
        setTables({})
        setInfo({})
        setExpandedSchemas(new Set())
        setExpandedTables(new Set())
        setLoadingSchema(false)
      })
    return () => {
      alive = false
    }
  }, [instanceId, schemaVersion])

  const loadTables = useCallback(
    async (schema: string) => {
      if (tables[schema]) return
      try {
        const list = await fetchTables(instanceId, schema)
        setTables((prev) => ({ ...prev, [schema]: list ?? [] }))
      } catch {
        setTables((prev) => ({ ...prev, [schema]: [] }))
      }
    },
    [instanceId, tables]
  )

  const toggleSchema = useCallback(
    async (schema: string) => {
      const next = new Set(expandedSchemas)
      if (next.has(schema)) {
        next.delete(schema)
        setExpandedSchemas(next)
        return
      }
      next.add(schema)
      setExpandedSchemas(next)
      onSelectSchema(schema)
      await loadTables(schema)
    },
    [expandedSchemas, loadTables, onSelectSchema]
  )

  const loadTableInfo = useCallback(
    async (schema: string, table: string) => {
      const key = tableKey(schema, table)
      if (info[key]) return
      setInfo((prev) => ({ ...prev, [key]: {} }))
      const [columns, indexes] = await Promise.all([
        fetchColumns(instanceId, schema, table).catch(() => []),
        fetchIndexes(instanceId, schema, table).catch(() => []),
      ])
      setInfo((prev) => ({
        ...prev,
        [key]: { columns: columns ?? [], indexes: indexes ?? [] },
      }))
    },
    [info, instanceId]
  )

  const toggleTable = useCallback(
    async (schema: string, table: string) => {
      const key = tableKey(schema, table)
      onSelectSchema(schema)
      onSelectTable?.(schema, table)
      const next = new Set(expandedTables)
      if (next.has(key)) {
        next.delete(key)
        setExpandedTables(next)
        return
      }
      next.add(key)
      setExpandedTables(next)
      await loadTableInfo(schema, table)
    },
    [expandedTables, loadTableInfo, onSelectSchema, onSelectTable]
  )

  const visible = useMemo(
    () =>
      keyword
        ? schemas.filter((s) =>
            s.schemaName.toLowerCase().includes(keyword.toLowerCase())
          )
        : schemas,
    [keyword, schemas]
  )

  return (
    <div className='flex h-full min-h-0 flex-col overflow-hidden rounded-md border bg-card'>
      <div className='flex items-center gap-1 border-b p-2'>
        <Input
          value={keyword}
          onChange={(e) => setKeyword(e.target.value)}
          placeholder='搜索数据库'
          className='h-8 flex-1'
        />
        <Button
          type='button'
          variant='ghost'
          size='icon'
          className='size-7 shrink-0'
          title='刷新库表'
          onClick={onRefresh}
          disabled={loadingSchema}
        >
          <RefreshCw
            className={loadingSchema ? 'size-3.5 animate-spin' : 'size-3.5'}
          />
        </Button>
      </div>
      <ScrollArea className='min-h-0 flex-1'>
        <div className='p-1 pb-2 text-sm'>
          {loadingSchema && (
            <p className='flex items-center justify-center gap-2 py-6 text-xs text-muted-foreground'>
              <Loader2 className='size-3.5 animate-spin' /> 加载中
            </p>
          )}
          {!loadingSchema && visible.length === 0 && (
            <p className='py-6 text-center text-xs text-muted-foreground'>
              暂无数据库
            </p>
          )}

          {visible.map((s) => {
            const open = expandedSchemas.has(s.schemaName)
            const list = tables[s.schemaName]
            return (
              <div key={s.schemaName}>
                <button
                  onClick={() => void toggleSchema(s.schemaName)}
                  className={cn(
                    'flex w-full items-center gap-1 rounded px-1.5 py-1.5 text-start hover:bg-muted',
                    selectedSchema === s.schemaName && 'bg-muted'
                  )}
                >
                  {open ? (
                    <ChevronDown className='size-3.5 shrink-0' />
                  ) : (
                    <ChevronRight className='size-3.5 shrink-0' />
                  )}
                  <Database className='size-3.5 shrink-0 text-primary/70' />
                  <span className='truncate font-medium'>{s.schemaName}</span>
                </button>

                {open && (
                  <div className='ms-2 border-s ps-1'>
                    {!list && (
                      <p className='px-2 py-1 text-xs text-muted-foreground'>
                        加载中…
                      </p>
                    )}
                    {list?.length === 0 && (
                      <p className='px-2 py-1 text-xs text-muted-foreground'>无表</p>
                    )}
                    {list?.map((t) => {
                      const key = tableKey(s.schemaName, t.tableName)
                      const tOpen = expandedTables.has(key)
                      const detail = info[key]
                      return (
                        <div key={t.tableName}>
                          <div
                            className={cn(
                              'flex items-center rounded hover:bg-muted',
                              selectedTable === t.tableName &&
                                selectedSchema === s.schemaName &&
                                'bg-muted'
                            )}
                          >
                            <button
                              onClick={() => void toggleTable(s.schemaName, t.tableName)}
                              className='flex flex-1 items-center gap-1 px-1 py-1 text-start'
                              title={t.tableComment || t.tableName}
                            >
                              {tOpen ? (
                                <ChevronDown className='size-3.5 shrink-0' />
                              ) : (
                                <ChevronRight className='size-3.5 shrink-0' />
                              )}
                              <Table2 className='size-3.5 shrink-0 text-muted-foreground' />
                              <span className='truncate'>{t.tableName}</span>
                            </button>
                            <button
                              onClick={() => {
                                onSelectSchema(s.schemaName)
                                onPickTable(s.schemaName, t.tableName)
                              }}
                              className='px-1.5 text-[10px] text-muted-foreground hover:text-primary'
                              title='插入 SELECT 语句'
                            >
                              SELECT
                            </button>
                          </div>

                          {tOpen && (
                            <div className='ms-3 border-s ps-1'>
                              {!detail ? (
                                <p className='flex items-center gap-1 px-2 py-1 text-xs text-muted-foreground'>
                                  <Loader2 className='size-3 animate-spin' /> 读取结构…
                                </p>
                              ) : (
                                <>
                                  <GroupHeader
                                    icon={Columns3}
                                    label='列'
                                    count={detail.columns?.length ?? 0}
                                  />
                                  {detail.columns?.map((c) => (
                                    <button
                                      key={c.columnName}
                                      onClick={() =>
                                        onInsertColumn(
                                          s.schemaName,
                                          t.tableName,
                                          c.columnName
                                        )
                                      }
                                      className='flex w-full items-center gap-1.5 rounded px-1.5 py-1 text-start hover:bg-muted'
                                      title={`${c.columnName} ${c.columnType}${
                                        c.isNullable === 'NO' ? ' NOT NULL' : ''
                                      }${c.columnComment ? ` — ${c.columnComment}` : ''}`}
                                    >
                                      <span className='size-1 shrink-0 rounded-full bg-muted-foreground/40' />
                                      <span className='min-w-0 flex-1 truncate font-mono text-xs'>
                                        {c.columnName}
                                      </span>
                                      <span
                                        className='max-w-[55%] shrink-0 truncate text-end font-mono text-[10px] text-muted-foreground'
                                        title={c.columnType}
                                      >
                                        {c.columnType}
                                      </span>
                                    </button>
                                  ))}

                                  <GroupHeader
                                    icon={KeyRound}
                                    label='索引'
                                    count={groupIndexes(detail.indexes ?? []).length}
                                  />
                                  {groupIndexes(detail.indexes ?? []).map((idx) => (
                                    <div
                                      key={idx.name}
                                      className='flex items-center gap-1.5 px-1.5 py-0.5'
                                      title={`${idx.name}: ${idx.columns.join(', ')}`}
                                    >
                                      <KeyRound
                                        className={cn(
                                          'size-3 shrink-0',
                                          idx.unique
                                            ? 'text-amber-500'
                                            : 'text-muted-foreground/60'
                                        )}
                                      />
                                      <span className='min-w-0 shrink-0 truncate font-mono text-xs'>
                                        {idx.name}
                                      </span>
                                      <span
                                        className='min-w-0 flex-1 truncate text-[10px] text-muted-foreground'
                                        title={idx.columns.join(', ')}
                                      >
                                        ({idx.columns.join(', ')})
                                      </span>
                                      {idx.unique && (
                                        <span className='ms-auto shrink-0 text-[10px] text-amber-600 dark:text-amber-400'>
                                          UNIQUE
                                        </span>
                                      )}
                                    </div>
                                  ))}
                                </>
                              )}
                            </div>
                          )}
                        </div>
                      )
                    })}
                  </div>
                )}
              </div>
            )
          })}
        </div>
      </ScrollArea>
    </div>
  )
}

function GroupHeader({
  icon: Icon,
  label,
  count,
}: {
  icon: typeof Columns3
  label: string
  count: number
}) {
  return (
    <div className='mt-1 flex items-center gap-1 px-1.5 py-0.5 text-[11px] font-medium text-muted-foreground'>
      <Icon className='size-3' />
      {label}
      <span className='text-[10px] opacity-70'>({count})</span>
    </div>
  )
}

function groupIndexes(indexes: IndexMeta[]) {
  const map = new Map<string, { name: string; columns: string[]; unique: boolean }>()
  indexes.forEach((i) => {
    const entry = map.get(i.indexName) ?? {
      name: i.indexName,
      columns: [],
      unique: i.nonUnique === '0',
    }
    if (i.columnName) entry.columns.push(i.columnName)
    map.set(i.indexName, entry)
  })
  return [...map.values()]
}

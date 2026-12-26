import { lazy, Suspense, useCallback, useEffect, useRef, useState } from 'react'
import {
  CheckCircle2,
  CircleSlash,
  Copy,
  Database,
  Eraser,
  Loader2,
  Play,
  Route,
  Save,
  Sparkles,
  Square,
  Wand2,
} from 'lucide-react'
import { toast } from 'sonner'
import { format } from 'sql-formatter'
import { Header } from '@/components/layout/header'
import { FormDialog } from '@/components/form-dialog'
import { Main } from '@/components/layout/main'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { Separator } from '@/components/ui/separator'
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs'
import { useTheme } from '@/context/theme-provider'
import { listAllInstances, type Instance } from '@/features/instances/api'
import { InstancePicker } from '@/features/instances/components/instance-picker'
import { type ColumnDef } from '@tanstack/react-table'
import { DataTable } from '@/components/data-table/data-table'
import {
  executeQuery,
  explainQuery,
  fetchSchemas,
  getQueryHistory,
  saveSql,
  type ExecutionPlanItem,
  type QueryHistoryItem,
  type QueryResult,
} from './api'
import { fmtDateTime } from '@/lib/format'
import { useTablePagination } from '@/hooks/use-table-pagination'
import { SchemaTree } from './components/schema-tree'
import { ResultGrid } from './components/result-grid'
import { PlanTable } from './components/plan-table'
import { AISQLDialog } from './components/ai-sql-dialog'

const MonacoEditor = lazy(() => import('./editor'))

const DEFAULT_SQL = '-- Ctrl/Cmd + Enter 执行，Ctrl/Cmd + Shift + F 格式化\nSELECT 1 AS demo;\n'

/** 历史列表只显示 月-日 时:分，完整时间放 title */
function shortDateTime(value?: string) {
  if (!value) return '—'
  return value.slice(5, 16).replace('T', ' ')
}

export function QueryConsole() {
  const { theme } = useTheme()
  const [instances, setInstances] = useState<Instance[]>([])
  const [instancesLoading, setInstancesLoading] = useState(false)
  const [instancesError, setInstancesError] = useState('')
  const [instanceId, setInstanceId] = useState('')
  const [schemas, setSchemas] = useState<string[]>([])
  const [schemaName, setSchemaName] = useState('')
  const [sql, setSql] = useState(DEFAULT_SQL)
  const [tab, setTab] = useState('result')
  const [running, setRunning] = useState(false)
  const [explaining, setExplaining] = useState(false)
  const [queryError, setQueryError] = useState('')
  const [result, setResult] = useState<QueryResult | null>(null)
  const [plan, setPlan] = useState<ExecutionPlanItem[]>([])
  const [history, setHistory] = useState<QueryHistoryItem[]>([])
  const [historyTotal, setHistoryTotal] = useState(0)
  const {
    page: historyPage,
    pageSize: historyPageSize,
    pageIndex: historyPageIndex,
    onPaginationChange: onHistoryPagination,
  } = useTablePagination()
  const [saveOpen, setSaveOpen] = useState(false)
  const [aiOpen, setAiOpen] = useState(false)
  const [saveTitle, setSaveTitle] = useState('')
  const [treeVersion, setTreeVersion] = useState(0)
  const [selectedTable, setSelectedTable] = useState('')
  const [treeWidth, setTreeWidth] = useState(() => {
    const saved = Number(localStorage.getItem('queryTreeWidth'))
    return Number.isFinite(saved) && saved >= 220 && saved <= 620 ? saved : 340
  })
  const abortRef = useRef<AbortController | null>(null)
  const editorRef = useRef<import('monaco-editor').editor.IStandaloneCodeEditor | null>(
    null
  )

  const startResize = useCallback(
    (event: React.PointerEvent<HTMLDivElement>) => {
      event.preventDefault()
      const startX = event.clientX
      const startWidth = treeWidth
      let latest = startWidth
      const onMove = (e: PointerEvent) => {
        latest = Math.min(620, Math.max(220, startWidth + (e.clientX - startX)))
        setTreeWidth(latest)
      }
      const onUp = () => {
        window.removeEventListener('pointermove', onMove)
        window.removeEventListener('pointerup', onUp)
        localStorage.setItem('queryTreeWidth', String(latest))
      }
      window.addEventListener('pointermove', onMove)
      window.addEventListener('pointerup', onUp)
    },
    [treeWidth]
  )

  /** 点击列名，在当前光标处插入 */
  const insertColumn = useCallback((_schema: string, _table: string, column: string) => {
    const ed = editorRef.current
    const pos = ed?.getPosition()
    if (!ed || !pos) {
      setSql((prev) => `${prev}${column}`)
      return
    }
    ed.executeEdits('insert-column', [
      {
        range: {
          startLineNumber: pos.lineNumber,
          startColumn: pos.column,
          endLineNumber: pos.lineNumber,
          endColumn: pos.column,
        },
        text: column,
        forceMoveMarkers: true,
      },
    ])
    ed.focus()
  }, [])

  const handleSchemaChange = useCallback((next: string) => {
    setSchemaName(next)
    setSelectedTable('')
  }, [])

  const applyAISQL = useCallback((text: string, mode: 'replace' | 'insert') => {
    if (mode === 'replace') {
      setSql(text)
      editorRef.current?.focus()
      return
    }
    const ed = editorRef.current
    const pos = ed?.getPosition()
    if (!ed || !pos) {
      setSql((prev) => `${prev.trimEnd()}\n${text}`)
      return
    }
    ed.executeEdits('insert-ai-sql', [
      {
        range: {
          startLineNumber: pos.lineNumber,
          startColumn: pos.column,
          endLineNumber: pos.lineNumber,
          endColumn: pos.column,
        },
        text: `\n${text}\n`,
        forceMoveMarkers: true,
      },
    ])
    ed.focus()
  }, [])

  const effectiveInstanceId =
    instanceId || (instances[0] ? String(instances[0].instanceId) : '')
  const effectiveInstanceName = instances.find(
    (item) => String(item.instanceId) === effectiveInstanceId
  )?.instanceName

  const loadInstances = useCallback(async () => {
    setInstancesLoading(true)
    setInstancesError('')
    try {
      setInstances(await listAllInstances())
    } catch (error) {
      const message =
        error instanceof Error ? error.message : '获取实例列表失败'
      setInstances([])
      setInstancesError(message)
      toast.error(message)
    } finally {
      setInstancesLoading(false)
    }
  }, [])

  useEffect(() => {
    const timer = setTimeout(() => void loadInstances(), 0)
    return () => clearTimeout(timer)
  }, [loadInstances])

  useEffect(() => {
    if (!effectiveInstanceId) return
    let alive = true
    fetchSchemas(effectiveInstanceId)
      .then((list) => {
        if (!alive) return
        const names = (list ?? []).map((s) => s.schemaName)
        setSchemas(names)
        setSchemaName((prev) => (prev && names.includes(prev) ? prev : (names[0] ?? '')))
      })
      .catch(() => alive && setSchemas([]))
    return () => {
      alive = false
    }
  }, [effectiveInstanceId])

  const run = useCallback(async () => {
    if (!effectiveInstanceId || !schemaName) {
      toast.error('请先选择实例与数据库')
      return
    }
    if (!sql.trim()) {
      toast.error('请输入 SQL')
      return
    }
    const controller = new AbortController()
    abortRef.current = controller
    setRunning(true)
    setQueryError('')
    setTab('result')
    try {
      const res = await executeQuery(
        { instanceId: effectiveInstanceId, schemaName, sql, timeout: 60000 },
        controller.signal
      )
      setResult(res)
    } catch (error) {
      const message = error instanceof Error ? error.message : ''
      if (/cancel|canceled|aborted/i.test(message)) {
        toast.warning('查询已停止')
      } else {
        setResult(null)
        setQueryError(message || '执行失败')
      }
    } finally {
      abortRef.current = null
      setRunning(false)
    }
  }, [effectiveInstanceId, schemaName, sql])

  const stop = () => {
    abortRef.current?.abort()
  }

  async function explain() {
    if (!effectiveInstanceId || !schemaName) {
      toast.error('请先选择实例与数据库')
      return
    }
    if (!sql.trim()) {
      toast.error('请输入 SQL')
      return
    }
    setExplaining(true)
    try {
      const items = await explainQuery({
        instanceId: effectiveInstanceId,
        schemaName,
        sql,
      })
      setPlan(items ?? [])
      setTab('plan')
    } catch (error) {
      toast.error(error instanceof Error ? error.message : '获取执行计划失败')
    } finally {
      setExplaining(false)
    }
  }

  function formatSql() {
    try {
      setSql(format(sql, { language: 'mysql', keywordCase: 'upper' }))
      toast.success('已格式化')
    } catch {
      toast.error('SQL 无法解析，未格式化')
    }
  }

  const loadHistory = useCallback(
    async () => {
      if (!effectiveInstanceId) return
      try {
        const res = await getQueryHistory({
          instanceId: effectiveInstanceId,
          page: historyPage,
          pageSize: historyPageSize,
        })
        setHistory(res.records ?? [])
        setHistoryTotal(res.total ?? 0)
      } catch {
        setHistory([])
        setHistoryTotal(0)
      }
    },
    [effectiveInstanceId, historyPage, historyPageSize]
  )

  useEffect(() => {
    if (tab !== 'history') return
    const timer = setTimeout(() => void loadHistory(), 0)
    return () => clearTimeout(timer)
  }, [tab, loadHistory])

  async function submitSave() {
    if (!saveTitle.trim()) {
      toast.error('请输入标题')
      return
    }
    try {
      await saveSql({
        title: saveTitle,
        content: sql,
        scope: 'all',
        instanceId: effectiveInstanceId,
        schemaName,
      })
      toast.success('SQL 已保存')
      setSaveOpen(false)
      setSaveTitle('')
    } catch (error) {
      toast.error(error instanceof Error ? error.message : '保存失败')
    }
  }

  const historyColumns: ColumnDef<QueryHistoryItem>[] = [
    {
      accessorKey: 'status',
      header: '状态',
      cell: ({ row }) => {
        const ok = row.original.status === 'success'
        return (
          <Badge
            variant={ok ? 'secondary' : 'destructive'}
            className='gap-1 px-1.5 py-0 text-[10px] font-normal'
          >
            {ok ? <CheckCircle2 className='size-3' /> : <CircleSlash className='size-3' />}
            {ok ? '成功' : '失败'}
          </Badge>
        )
      },
    },
    {
      accessorKey: 'createTime',
      header: '时间',
      cell: ({ row }) => (
        <span
          className='whitespace-nowrap text-xs text-muted-foreground'
          title={fmtDateTime(row.original.createTime)}
        >
          {shortDateTime(row.original.createTime)}
        </span>
      ),
    },
    {
      accessorKey: 'schemaName',
      header: '数据库',
      cell: ({ row }) => (
        <span className='font-mono text-xs'>{row.original.schemaName || '—'}</span>
      ),
    },
    {
      accessorKey: 'executeTime',
      header: '耗时',
      cell: ({ row }) => (
        <span className='tabular-nums text-xs'>
          {(row.original.executeTime ?? 0).toFixed(3)}s
        </span>
      ),
    },
    {
      accessorKey: 'sql',
      header: 'SQL',
      cell: ({ row }) => (
        <button
          className='block w-full truncate text-start font-mono text-xs hover:underline'
          title={row.original.sql}
          onClick={() => setSql(row.original.sql)}
        >
          {row.original.sql}
        </button>
      ),
    },
    {
      id: 'actions',
      header: '操作',
      cell: ({ row }) => (
        <Button
          variant='ghost'
          size='sm'
          className='h-6 px-1.5'
          title='复制 SQL'
          onClick={(e) => {
            e.stopPropagation()
            void navigator.clipboard
              .writeText(row.original.sql)
              .then(() => toast.success('SQL 已复制'))
              .catch(() => toast.error('复制失败'))
          }}
        >
          <Copy className='size-3' />
        </Button>
      ),
    },
  ]

  const rows = result?.result ?? []

  return (
    <>
      <Header fixed />
      <Main fluid className='flex h-[calc(100svh-5rem)] flex-col overflow-hidden py-4'>
        <div className='mb-3 flex shrink-0 flex-wrap items-end justify-between gap-2'>
          <div>
            <h1 className='text-2xl font-bold tracking-tight'>数据查询</h1>
            <p className='mt-0.5 text-xs text-muted-foreground'>
              连接实例数据库，实时执行 SQL 并查看结果与执行计划。
            </p>
          </div>
        </div>

        {/* 顶部工具栏：连接 + 动作 */}
        <div className='flex shrink-0 flex-wrap items-center gap-2 rounded-md border bg-card px-3 py-2'>
          <InstancePicker
            instances={instances}
            value={effectiveInstanceId}
            className='h-8 w-72'
            loading={instancesLoading}
            error={instancesError}
            onRetry={() => void loadInstances()}
            onChange={(value) => {
              setInstanceId(value)
              setSchemaName('')
              setSelectedTable('')
            }}
          />
          <div className='flex items-center gap-1.5'>
            <Database className='size-4 text-muted-foreground' />
            <Select value={schemaName} onValueChange={handleSchemaChange}>
              <SelectTrigger className='h-8 w-44'>
                <SelectValue placeholder='选择数据库' />
              </SelectTrigger>
              <SelectContent>
                {schemas.map((s) => (
                  <SelectItem key={s} value={s}>
                    {s}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
          </div>

          <Separator orientation='vertical' className='mx-1 h-6' />

          <Button
            size='sm'
            onClick={() => void run()}
            disabled={running}
            title='Ctrl/Cmd + Enter 执行'
          >
            {running ? <Loader2 className='animate-spin' /> : <Play />}
            执行
          </Button>
          <Button
            size='sm'
            variant='outline'
            onClick={stop}
            disabled={!running}
            title='中断当前查询请求'
          >
            <Square /> 停止
          </Button>
          <Button
            size='sm'
            variant='outline'
            onClick={() => void explain()}
            disabled={explaining || running}
          >
            {explaining ? <Loader2 className='animate-spin' /> : <Route />}
            执行计划
          </Button>
          <Button size='sm' variant='outline' onClick={formatSql}>
            <Wand2 /> 格式化
          </Button>
          <Button size='sm' variant='ghost' onClick={() => setSql('')}>
            <Eraser /> 清空
          </Button>

          <div className='ms-auto flex items-center gap-1.5'>
            <Button
              size='sm'
              variant='outline'
              onClick={() => {
                setSaveTitle('')
                setSaveOpen(true)
              }}
            >
              <Save /> 保存
            </Button>
          </div>
        </div>

        <div className='mt-3 flex min-h-0 flex-1 flex-col gap-3 lg:flex-row'>
          <div className='h-64 min-h-0 shrink-0 lg:h-full' style={{ width: treeWidth }}>
            <SchemaTree
              instanceId={effectiveInstanceId}
              selectedSchema={schemaName}
              selectedTable={selectedTable}
              onSelectSchema={handleSchemaChange}
              onPickTable={(schema, table) => {
                setSchemaName(schema)
                setSelectedTable(table)
                setSql(
                  (prev) =>
                    `${prev.replace(/\s+$/, '')}\nSELECT * FROM ${table} LIMIT 100;`
                )
              }}
              onSelectTable={(schema, table) => {
                setSchemaName(schema)
                setSelectedTable(table)
              }}
              onInsertColumn={insertColumn}
              schemaVersion={treeVersion}
              onRefresh={() => setTreeVersion((v) => v + 1)}
            />
          </div>

          <div
            role='separator'
            aria-orientation='vertical'
            onPointerDown={startResize}
            className='hidden w-1 cursor-col-resize items-center justify-center rounded bg-transparent hover:bg-border lg:flex'
            title='拖动调整宽度'
          />

          <section className='flex min-h-0 min-w-0 flex-1 flex-col gap-3'>
            <div className='shrink-0 overflow-hidden rounded-md border bg-card'>
              <div className='flex items-center justify-between gap-2 border-b px-3 py-1.5 text-xs text-muted-foreground'>
                <span className='min-w-0 truncate font-mono'>
                  {schemaName || '未选择数据库'} · SQL 编辑器
                </span>
                <div className='flex shrink-0 items-center gap-2'>
                  {running && (
                    <span className='flex items-center gap-1 text-primary'>
                      <Loader2 className='size-3 animate-spin' /> 执行中…
                    </span>
                  )}
                  <Button
                    type='button'
                    size='sm'
                    variant='outline'
                    className='h-6 gap-1 px-2 text-xs'
                    onClick={() => setAiOpen(true)}
                    disabled={!effectiveInstanceId || !schemaName}
                    title={
                      !schemaName
                        ? '请先选择实例与数据库'
                        : '用中文描述，生成 SQL'
                    }
                  >
                    <Sparkles className='size-3.5' /> AI 生成
                  </Button>
                </div>
              </div>
              <Suspense
                fallback={
                  <div className='flex h-60 items-center justify-center text-sm text-muted-foreground'>
                    <Loader2 className='me-2 size-4 animate-spin' /> 编辑器加载中…
                  </div>
                }
              >
                <MonacoEditor
                  height='240px'
                  language='sql'
                  theme={theme === 'dark' ? 'vs-dark' : 'light'}
                  value={sql}
                  onChange={(v) => setSql(v ?? '')}
                  onMount={(editor, monaco) => {
                    editorRef.current = editor
                    editor.addCommand(
                      monaco.KeyMod.CtrlCmd | monaco.KeyCode.Enter,
                      () => void run()
                    )
                    editor.addCommand(
                      monaco.KeyMod.CtrlCmd | monaco.KeyMod.Shift | monaco.KeyCode.KeyF,
                      () => formatSql()
                    )
                  }}
                  options={{
                    minimap: { enabled: false },
                    fontSize: 13,
                    scrollBeyondLastLine: false,
                    automaticLayout: true,
                    tabSize: 2,
                    lineNumbersMinChars: 3,
                    padding: { top: 8 },
                  }}
                />
              </Suspense>
            </div>

            <Tabs
              value={tab}
              onValueChange={setTab}
              className='flex min-h-0 flex-1 flex-col'
            >
              <div className='flex shrink-0 items-center justify-between'>
                <TabsList>
                  <TabsTrigger value='result'>
                    结果
                    {rows.length > 0 && (
                      <Badge variant='secondary' className='ms-1 px-1 py-0 text-[10px]'>
                        {rows.length}
                      </Badge>
                    )}
                  </TabsTrigger>
                  <TabsTrigger value='plan'>执行计划</TabsTrigger>
                  <TabsTrigger value='history'>
                    历史
                    {historyTotal > 0 && (
                      <Badge variant='secondary' className='ms-1 px-1 py-0 text-[10px]'>
                        {historyTotal}
                      </Badge>
                    )}
                  </TabsTrigger>
                </TabsList>
                {tab === 'result' && (
                  <span
                    className={
                      queryError
                        ? 'text-xs text-destructive'
                        : 'text-xs text-muted-foreground'
                    }
                  >
                    {queryError
                      ? '执行失败'
                      : result
                        ? `${rows.length} 行 · ${((result.executeTime ?? 0) * 1000).toFixed(
                            1
                          )} ms`
                        : '尚未执行'}
                  </span>
                )}
              </div>

              <TabsContent value='result' className='mt-2 min-h-0 flex-1'>
                <div className='flex h-full min-h-0 flex-col overflow-hidden rounded-md border bg-card'>
                  {queryError ? (
                    <div className='flex h-full items-start gap-2 overflow-auto p-4 text-xs text-destructive'>
                      <CircleSlash className='mt-0.5 size-4 shrink-0' />
                      <pre className='min-w-0 whitespace-pre-wrap break-words font-mono'>
                        {queryError}
                      </pre>
                    </div>
                  ) : (
                    <>
                      {result?.message && (
                        <div className='shrink-0 border-b bg-muted/40 px-3 py-1.5 text-xs text-muted-foreground'>
                          {result.message}
                        </div>
                      )}
                      <div className='min-h-0 flex-1 overflow-auto'>
                        <ResultGrid
                          rows={rows}
                          emptyText={
                            result
                              ? '查询没有返回结果集'
                              : '执行后在此查看结果'
                          }
                        />
                      </div>
                    </>
                  )}
                </div>
              </TabsContent>

              <TabsContent value='plan' className='mt-2 min-h-0 flex-1'>
                <div className='h-full overflow-auto rounded-md border bg-card'>
                  <PlanTable items={plan} />
                </div>
              </TabsContent>

              <TabsContent value='history' className='mt-2 min-h-0 flex-1'>
                <DataTable
                  columns={historyColumns}
                  data={history}
                  total={historyTotal}
                  pageIndex={historyPageIndex}
                  pageSize={historyPageSize}
                  emptyText='暂无查询历史'
                  hideToolbar
                  tableClassName='text-xs'
                  columnWidths={{
                    status: '8%',
                    createTime: '13%',
                    schemaName: '10%',
                    executeTime: '8%',
                    sql: '53%',
                    actions: '8%',
                  }}
                  onPaginationChange={onHistoryPagination}
                />
              </TabsContent>
            </Tabs>
          </section>
        </div>
      </Main>

      <FormDialog
        open={saveOpen}
        onOpenChange={setSaveOpen}
        title='保存 SQL'
        description='保存后可在收藏列表中复用。'
        icon={Save}
        size='sm'
        footer={
          <>
            <Button variant='outline' onClick={() => setSaveOpen(false)}>
              取消
            </Button>
            <Button onClick={() => void submitSave()}>保存</Button>
          </>
        }
      >
        <div className='grid gap-2'>
          <Label>标题</Label>
          <Input
            value={saveTitle}
            onChange={(e) => setSaveTitle(e.target.value)}
            placeholder='如：用户表慢查询排查'
          />
        </div>
      </FormDialog>

      <AISQLDialog
        open={aiOpen}
        onOpenChange={setAiOpen}
        instanceId={effectiveInstanceId}
        instanceName={effectiveInstanceName}
        schemaName={schemaName}
        tableName={selectedTable}
        onUseSql={applyAISQL}
      />
    </>
  )
}

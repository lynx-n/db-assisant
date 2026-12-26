import {
  lazy,
  Suspense,
  useCallback,
  useEffect,
  useRef,
  useState,
} from 'react'
import { useNavigate } from '@tanstack/react-router'
import {
  AlignLeft,
  FileText,
  Loader2,
  RefreshCw,
  Upload,
  Wand2,
  X,
} from 'lucide-react'
import { format } from 'sql-formatter'
import { toast } from 'sonner'
import { Button } from '@/components/ui/button'
import { Checkbox } from '@/components/ui/checkbox'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import {
  Tabs,
  TabsContent,
  TabsList,
  TabsTrigger,
} from '@/components/ui/tabs'
import { Textarea } from '@/components/ui/textarea'
import { FormDialog } from '@/components/form-dialog'
import { useTheme } from '@/context/theme-provider'
import { humanizeSize } from '@/lib/format'
import { InstancePicker } from '@/features/instances/components/instance-picker'
import {
  listAllInstances,
  listSchemas,
  type Instance,
  type Schema,
} from '@/features/instances/api'
import {
  createAuditTask,
  runAuditTask,
  stashAuditTask,
} from '../api'

const MonacoEditor = lazy(() => import('@/features/query/editor'))

const MAX_FILE_SIZE = 100 * 1024 * 1024

function isSqlFile(file: File) {
  return /\.(sql|txt)$/i.test(file.name)
}

/**
 * 新建 SQL 变更（工单式）：
 * 左侧写/传 SQL，右侧选目标与填写工单信息，提交后按需自动跑规则审核。
 */
export function ChangeCreateDialog({
  open,
  onOpenChange,
  onSuccess,
}: {
  open: boolean
  onOpenChange: (open: boolean) => void
  onSuccess: () => void
}) {
  const navigate = useNavigate()
  const { theme } = useTheme()

  const [mode, setMode] = useState<'editor' | 'file'>('file')
  const [sql, setSql] = useState('')
  const [file, setFile] = useState<File | null>(null)
  const [dragActive, setDragActive] = useState(false)

  const [instances, setInstances] = useState<Instance[]>([])
  const [instancesLoading, setInstancesLoading] = useState(false)
  const [instancesError, setInstancesError] = useState('')
  const [instanceId, setInstanceId] = useState('')
  const [schemas, setSchemas] = useState<Schema[]>([])
  const [schemasLoading, setSchemasLoading] = useState(false)
  const [schemasError, setSchemasError] = useState('')

  const [title, setTitle] = useState('')
  const [remark, setRemark] = useState('')
  const [schemaName, setSchemaName] = useState('')
  const [autoAudit, setAutoAudit] = useState(true)
  const [submitting, setSubmitting] = useState(false)

  const schemaRequest = useRef(0)
  const submitRef = useRef<() => void>(() => undefined)

  // 实例来自实例管理接口 /instance/list
  const loadInstances = useCallback(async () => {
    setInstancesLoading(true)
    setInstancesError('')
    try {
      setInstances(await listAllInstances())
    } catch (error) {
      setInstances([])
      setInstancesError(
        error instanceof Error ? error.message : '获取实例列表失败'
      )
    } finally {
      setInstancesLoading(false)
    }
  }, [])

  // Schema 来自实例管理接口 /schema/list（按所选实例实时查询）
  const loadSchemas = useCallback(async (id: string) => {
    const ticket = ++schemaRequest.current
    setSchemasLoading(true)
    setSchemasError('')
    try {
      const result = await listSchemas({
        page: 1,
        pageSize: 100,
        instanceId: id,
      })
      if (ticket !== schemaRequest.current) return
      setSchemas(result.data)
    } catch (error) {
      if (ticket !== schemaRequest.current) return
      setSchemas([])
      setSchemasError(
        error instanceof Error ? error.message : '获取数据库列表失败'
      )
    } finally {
      if (ticket === schemaRequest.current) setSchemasLoading(false)
    }
  }, [])

  // 每次打开重置工单
  useEffect(() => {
    if (!open) return
    const timer = setTimeout(() => {
      setMode('file')
      setSql('')
      setFile(null)
      setTitle('')
      setRemark('')
      setInstanceId('')
      setSchemaName('')
      setSchemas([])
      setSchemasError('')
      setAutoAudit(true)
      void loadInstances()
    }, 0)
    return () => clearTimeout(timer)
  }, [open, loadInstances])

  // 选定实例后加载它的数据库
  useEffect(() => {
    if (!open || !instanceId) return
    const timer = setTimeout(() => {
      void loadSchemas(instanceId)
    }, 0)
    return () => clearTimeout(timer)
  }, [open, instanceId, loadSchemas])

  const instance = instances.find((i) => String(i.instanceId) === instanceId)
  const hasSql = mode === 'file' ? !!file : sql.trim().length > 0
  const ready = hasSql && !!instanceId && !!schemaName
  const instanceAbnormal = !!instance && instance.status !== 'running'

  function pickFile(next: File | null) {
    if (!next) {
      setFile(null)
      return
    }
    if (!isSqlFile(next)) {
      toast.error('仅支持 .sql 或 .txt 文件')
      return
    }
    if (next.size > MAX_FILE_SIZE) {
      toast.error('文件不能超过 100MB')
      return
    }
    setFile(next)
    if (!title.trim()) {
      setTitle(next.name.replace(/\.(sql|txt)$/i, ''))
    }
  }

  function formatSql() {
    // 与实例方言保持一致，避免在 PostgreSQL/Oracle 上按 MySQL 规则格式化
    const dbType = (instance?.dbType ?? 'MySQL').toLowerCase()
    const language =
      dbType === 'postgresql' || dbType === 'postgres'
        ? 'postgresql'
        : dbType === 'oracle'
          ? 'plsql'
          : dbType === 'sqlserver'
            ? 'transactsql'
            : 'mysql'
    try {
      setSql(format(sql, { language, keywordCase: 'upper' }))
    } catch {
      toast.error('SQL 格式化失败，请检查语法')
    }
  }

  async function submit() {
    if (!ready || submitting) return
    const form = new FormData()
    if (mode === 'file' && file) {
      form.append('file', file)
    } else {
      const now = new Date()
      const pad = (n: number) => String(n).padStart(2, '0')
      const stamp = `${now.getFullYear()}${pad(now.getMonth() + 1)}${pad(
        now.getDate()
      )}${pad(now.getHours())}${pad(now.getMinutes())}`
      form.append(
        'file',
        new File([sql], `在线SQL-${stamp}.sql`, { type: 'text/plain' })
      )
    }
    form.append(
      'title',
      title.trim() ||
        (mode === 'file' && file
          ? file.name.replace(/\.(sql|txt)$/i, '')
          : '在线 SQL 变更')
    )
    form.append('instanceId', instanceId)
    form.append('dbType', instance?.dbType ?? 'MySQL')
    form.append('schemaName', schemaName)
    form.append('remark', remark.trim())

    setSubmitting(true)
    try {
      const created = await createAuditTask(form)
      let finalTask = created
      let auditFailed = ''
      if (autoAudit && created?.id) {
        try {
          finalTask = await runAuditTask(created.id)
        } catch (error) {
          auditFailed =
            error instanceof Error ? error.message : '自动审核失败'
        }
      }
      if (created?.id) {
        stashAuditTask(finalTask)
        onOpenChange(false)
        onSuccess()
        if (auditFailed) {
          toast.warning(`变更已创建，但自动审核失败：${auditFailed}`)
        } else {
          toast.success(
            autoAudit ? '变更已提交并完成规则审核' : '变更任务已创建'
          )
        }
        void navigate({
          to: '/changes/online/$id',
          params: { id: String(created.id) },
        })
      } else {
        toast.error('创建失败：未返回任务 ID')
      }
    } catch (error) {
      toast.error(error instanceof Error ? error.message : '创建失败')
    } finally {
      setSubmitting(false)
    }
  }
  useEffect(() => {
    submitRef.current = () => void submit()
  })

  return (
    <FormDialog
      open={open}
      onOpenChange={onOpenChange}
      title='新建 SQL 变更'
      description='在线编写或上传 SQL，选定实例与数据库；提交后可自动运行规则审核。'
      icon={Upload}
      size='2xl'
      scrollable={false}
      footer={
        <>
          <Button
            type='button'
            variant='outline'
            onClick={() => onOpenChange(false)}
          >
            取消
          </Button>
          <Button onClick={() => void submit()} disabled={submitting || !ready}>
            {submitting
              ? '提交中…'
              : autoAudit
                ? '提交并预审'
                : '提交'}
          </Button>
        </>
      }
    >
      <div className='grid gap-5 md:grid-cols-[minmax(0,1fr)_300px]'>
        {/* 左：SQL */}
        <div className='min-w-0'>
          <Tabs
            value={mode}
            onValueChange={(v) => setMode(v as 'editor' | 'file')}
            className='gap-2'
          >
            <div className='flex items-center justify-between gap-2'>
              <TabsList>
                <TabsTrigger value='file'>上传文件</TabsTrigger>
                <TabsTrigger value='editor'>在线编辑</TabsTrigger>
              </TabsList>
              {mode === 'editor' && (
                <Button
                  type='button'
                  size='sm'
                  variant='ghost'
                  onClick={formatSql}
                  disabled={!sql.trim()}
                >
                  <Wand2 className='size-3.5' /> 格式化
                </Button>
              )}
            </div>

            <TabsContent value='editor' className='mt-0'>
              <div className='h-[360px] overflow-hidden rounded-md border'>
                <Suspense
                  fallback={
                    <div className='flex h-[360px] items-center justify-center text-sm text-muted-foreground'>
                      <Loader2 className='mr-2 size-4 animate-spin' />
                      编辑器加载中…
                    </div>
                  }
                >
                  <MonacoEditor
                    height='360px'
                    language='sql'
                    theme={theme === 'dark' ? 'vs-dark' : 'light'}
                    value={sql}
                    onChange={(v) => setSql(v ?? '')}
                    onMount={(editor, monaco) => {
                      editor.addCommand(
                        monaco.KeyMod.CtrlCmd | monaco.KeyCode.Enter,
                        () => submitRef.current()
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
                      wordWrap: 'on',
                    }}
                  />
                </Suspense>
              </div>
              <p className='mt-1.5 text-[11px] text-muted-foreground'>
                多条语句用分号分隔，按实例方言解析；Ctrl/⌘ + Enter 提交
              </p>
            </TabsContent>

            <TabsContent value='file' className='mt-0'>
              {file ? (
                <div className='flex h-[360px] flex-col items-center justify-center gap-3 rounded-md border'>
                  <FileText className='size-8 text-muted-foreground' />
                  <div className='text-center'>
                    <p className='text-sm font-medium'>{file.name}</p>
                    <p className='text-xs text-muted-foreground'>
                      {humanizeSize(file.size)}
                    </p>
                  </div>
                  <Button
                    type='button'
                    variant='outline'
                    size='sm'
                    onClick={() => setFile(null)}
                  >
                    <X className='size-3.5' /> 移除文件
                  </Button>
                </div>
              ) : (
                <label
                  onDragOver={(e) => {
                    e.preventDefault()
                    setDragActive(true)
                  }}
                  onDragLeave={() => setDragActive(false)}
                  onDrop={(e) => {
                    e.preventDefault()
                    setDragActive(false)
                    pickFile(e.dataTransfer.files?.[0] ?? null)
                  }}
                  className={
                    dragActive
                      ? 'flex h-[360px] cursor-pointer flex-col items-center justify-center gap-2 rounded-md border-2 border-dashed border-primary bg-primary/5 text-sm'
                      : 'flex h-[360px] cursor-pointer flex-col items-center justify-center gap-2 rounded-md border border-dashed text-sm text-muted-foreground transition-colors hover:bg-muted/40'
                  }
                >
                  <Upload className='size-6' />
                  <span>点击选择或拖拽 .sql / .txt 文件到此处</span>
                  <span className='text-[11px] text-muted-foreground'>
                    最大 100MB
                  </span>
                  <input
                    type='file'
                    accept='.sql,.txt,text/plain'
                    className='hidden'
                    onChange={(e) =>
                      pickFile(e.target.files?.[0] ?? null)
                    }
                  />
                </label>
              )}
              <p className='mt-1.5 text-[11px] text-muted-foreground'>
                上传后由服务端按实例方言解析为逐条 SQL
              </p>
            </TabsContent>
          </Tabs>
        </div>

        {/* 右：工单信息 */}
        <div className='grid content-start gap-3'>
          <div className='grid gap-1.5'>
            <div className='flex items-center justify-between'>
              <Label>目标实例</Label>
              <Button
                type='button'
                variant='ghost'
                size='icon'
                className='size-6'
                title='刷新实例'
                onClick={() => void loadInstances()}
                disabled={instancesLoading}
              >
                <RefreshCw
                  className={
                    instancesLoading ? 'size-3.5 animate-spin' : 'size-3.5'
                  }
                />
              </Button>
            </div>
            <InstancePicker
              instances={instances}
              value={instanceId}
              className='h-9 w-full'
              loading={instancesLoading}
              error={instancesError}
              onRetry={() => void loadInstances()}
              onChange={(value) => {
                setInstanceId(value)
                setSchemaName('')
                setSchemas([])
              }}
            />
            <InstanceMeta
              instance={instance}
              loading={instancesLoading}
              error={instancesError}
              empty={instances.length === 0}
            />
          </div>

          <div className='grid gap-1.5'>
            <div className='flex items-center justify-between'>
              <Label>数据库（Schema）</Label>
              <Button
                type='button'
                variant='ghost'
                size='icon'
                className='size-6'
                title='刷新数据库'
                onClick={() => instanceId && void loadSchemas(instanceId)}
                disabled={!instanceId || schemasLoading}
              >
                <RefreshCw
                  className={
                    schemasLoading ? 'size-3.5 animate-spin' : 'size-3.5'
                  }
                />
              </Button>
            </div>
            <Select
              value={schemaName}
              onValueChange={setSchemaName}
              disabled={!instanceId || schemasLoading}
            >
              <SelectTrigger className='h-9 w-full'>
                <SelectValue
                  placeholder={
                    !instanceId
                      ? '先选择实例'
                      : schemasLoading
                        ? '加载中…'
                        : '选择数据库'
                  }
                />
              </SelectTrigger>
              <SelectContent>
                {schemas.map((schema) => (
                  <SelectItem key={schema.id} value={schema.schemaName}>
                    {schema.schemaName}
                    {schema.charset ? (
                      <span className='ms-2 font-mono text-[10px] text-muted-foreground'>
                        {schema.charset}
                      </span>
                    ) : null}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
            {schemasError && (
              <p className='text-xs text-destructive'>{schemasError}</p>
            )}
            {!schemasLoading &&
              !schemasError &&
              instanceId &&
              schemas.length === 0 && (
                <p className='text-xs text-muted-foreground'>
                  该实例暂无数据库，请先到「数据库管理」同步元数据。
                </p>
              )}
          </div>

          <div className='grid gap-1.5'>
            <Label htmlFor='change-title'>变更标题</Label>
            <Input
              id='change-title'
              className='h-9'
              maxLength={200}
              value={title}
              onChange={(e) => setTitle(e.target.value)}
              placeholder={
                mode === 'file' && file
                  ? '留空使用文件名'
                  : '如 订单表加索引'
              }
            />
          </div>

          <div className='grid gap-1.5'>
            <Label htmlFor='change-remark'>变更说明</Label>
            <Textarea
              id='change-remark'
              rows={3}
              maxLength={500}
              value={remark}
              onChange={(e) => setRemark(e.target.value)}
              placeholder='变更原因、发布窗口、工单号等（可选）'
            />
          </div>

          <label className='flex items-start gap-2 rounded-md border p-2'>
            <Checkbox
              checked={autoAudit}
              onCheckedChange={(v) => setAutoAudit(v === true)}
              className='mt-0.5'
            />
            <span>
              <span className='block text-sm'>提交后立即运行审核规则</span>
              <span className='block text-[11px] text-muted-foreground'>
                失败可在详情页手动重新审核
              </span>
            </span>
          </label>

          {instanceAbnormal && (
            <p className='flex items-start gap-1.5 rounded-md bg-amber-50 px-2 py-1.5 text-[11px] text-amber-700 dark:bg-amber-950/40 dark:text-amber-400'>
              <AlignLeft className='mt-0.5 size-3 shrink-0' />
              实例当前状态为「{instance?.status}」，解析可继续，但执行前需恢复实例。
            </p>
          )}
        </div>
      </div>
    </FormDialog>
  )
}

function InstanceMeta({
  instance,
  loading,
  error,
  empty,
}: {
  instance?: Instance
  loading: boolean
  error: string
  empty: boolean
}) {
  if (loading) {
    return (
      <p className='text-xs text-muted-foreground'>正在从实例管理加载实例…</p>
    )
  }
  if (error) {
    return <p className='text-xs text-destructive'>{error}</p>
  }
  if (empty) {
    return (
      <p className='text-xs text-muted-foreground'>
        还没有可用实例，请先在「实例管理」纳管或创建实例。
      </p>
    )
  }
  if (!instance) return null
  return (
    <p className='text-xs text-muted-foreground'>
      {instance.dbType} · {instance.ip}:{instance.port} ·{' '}
      {instance.cloudProvider || '未知云'}
      {instance.deploymentMode
        ? ` · ${instance.deploymentMode === 'SHARD' ? '分片集' : '副本集'}`
        : ''}
    </p>
  )
}

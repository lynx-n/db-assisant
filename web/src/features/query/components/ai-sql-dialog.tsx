import { useEffect, useRef, useState } from 'react'
import {
  CircleAlert,
  Copy,
  CornerDownLeft,
  Database,
  Loader2,
  RefreshCw,
  Sparkles,
} from 'lucide-react'
import { toast } from 'sonner'
import { FormDialog } from '@/components/form-dialog'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Label } from '@/components/ui/label'
import { Textarea } from '@/components/ui/textarea'
import { generateAISQL, type AISqlResult } from '../api'

type UseMode = 'replace' | 'insert'

/**
 * 中文转 SQL：只把当前库的表结构交给模型，生成结果先停留在预览区，
 * 由用户决定替换/插入，绝不自动执行。
 */
export function AISQLDialog({
  open,
  onOpenChange,
  instanceId,
  instanceName,
  schemaName,
  tableName,
  onUseSql,
}: {
  open: boolean
  onOpenChange: (open: boolean) => void
  instanceId: string
  instanceName?: string
  schemaName: string
  tableName?: string
  onUseSql: (sql: string, mode: UseMode) => void
}) {
  const [question, setQuestion] = useState('')
  const [result, setResult] = useState<AISqlResult | null>(null)
  const [error, setError] = useState('')
  const [loading, setLoading] = useState(false)
  const abortRef = useRef<AbortController | null>(null)

  useEffect(() => {
    if (!open) return
    const timer = setTimeout(() => {
      setQuestion('')
      setResult(null)
      setError('')
      setLoading(false)
    }, 0)
    return () => clearTimeout(timer)
  }, [open])

  useEffect(() => {
    return () => {
      abortRef.current?.abort()
      abortRef.current = null
    }
  }, [])

  function handleOpenChange(next: boolean) {
    if (!next) {
      abortRef.current?.abort()
      abortRef.current = null
      setLoading(false)
    }
    onOpenChange(next)
  }

  async function generate() {
    const text = question.trim()
    if (!text || loading) return
    abortRef.current?.abort()
    const controller = new AbortController()
    abortRef.current = controller
    setLoading(true)
    setError('')
    setResult(null)
    try {
      const res = await generateAISQL(
        {
          instanceId,
          schemaName,
          question: text,
          tableName: tableName || undefined,
        },
        controller.signal
      )
      if (!controller.signal.aborted) setResult(res)
    } catch (err) {
      if (!controller.signal.aborted) {
        setError(err instanceof Error ? err.message : '生成 SQL 失败')
      }
    } finally {
      if (abortRef.current === controller) {
        abortRef.current = null
        setLoading(false)
      }
    }
  }

  function applyGeneratedSQL(mode: UseMode) {
    if (!result?.sql) return
    onUseSql(result.sql, mode)
    handleOpenChange(false)
  }

  async function copySQL() {
    if (!result?.sql) return
    try {
      await navigator.clipboard.writeText(result.sql)
      toast.success('SQL 已复制')
    } catch {
      toast.error('复制失败')
    }
  }

  const contextTable = (tableName || '').trim()

  return (
    <FormDialog
      open={open}
      onOpenChange={handleOpenChange}
      title='AI 生成 SQL'
      description='根据当前库的表结构生成只读 SELECT。生成结果不会自动执行。'
      icon={Sparkles}
      size='xl'
      footer={
        result ? (
          <>
            <Button
              type='button'
              variant='outline'
              onClick={() => handleOpenChange(false)}
            >
              关闭
            </Button>
            <Button
              type='button'
              variant='outline'
              onClick={() => applyGeneratedSQL('insert')}
            >
              <CornerDownLeft /> 插入到光标
            </Button>
            <Button type='button' onClick={() => applyGeneratedSQL('replace')}>
              替换编辑器 SQL
            </Button>
          </>
        ) : (
          <>
            <Button
              type='button'
              variant='outline'
              onClick={() => handleOpenChange(false)}
            >
              取消
            </Button>
            <Button
              type='button'
              onClick={() => void generate()}
              disabled={loading || !question.trim()}
            >
              {loading ? (
                <Loader2 className='animate-spin' />
              ) : (
                <Sparkles />
              )}
              {loading ? '生成中…' : '生成 SQL'}
            </Button>
          </>
        )
      }
    >
      <div className='grid gap-4'>
        <div className='flex flex-wrap items-center gap-2 rounded-md border bg-muted/30 px-3 py-2 text-xs'>
          <Database className='size-3.5 shrink-0 text-muted-foreground' />
          <span className='min-w-0 truncate font-medium'>
            {instanceName || instanceId}
          </span>
          <span className='text-muted-foreground'>/</span>
          <span className='font-mono'>{schemaName}</span>
          {contextTable ? (
            <Badge variant='secondary' className='font-normal'>
              优先表 {contextTable}
            </Badge>
          ) : (
            <span className='text-muted-foreground'>当前库全部表</span>
          )}
          <span className='ms-auto text-muted-foreground'>
            仅发送表结构，不发送业务数据
          </span>
        </div>

        <div className='grid gap-2'>
          <Label htmlFor='ai-sql-question'>描述你想查什么</Label>
          <Textarea
            id='ai-sql-question'
            autoFocus
            value={question}
            onChange={(event) => setQuestion(event.target.value)}
            onKeyDown={(event) => {
              if ((event.metaKey || event.ctrlKey) && event.key === 'Enter') {
                event.preventDefault()
                void generate()
              }
            }}
            maxLength={1000}
            rows={3}
            placeholder='例如：查最近 7 天每个订单状态的金额合计'
            disabled={loading}
          />
          <p className='text-xs text-muted-foreground'>
            用自然语言描述查询目标，Ctrl/Cmd + Enter 生成。
          </p>
        </div>

        {error && (
          <div className='flex items-start gap-2 rounded-md border border-destructive/30 bg-destructive/5 px-3 py-2 text-xs text-destructive'>
            <CircleAlert className='mt-0.5 size-4 shrink-0' />
            <span className='min-w-0 break-words'>{error}</span>
          </div>
        )}

        {loading && (
          <div className='flex items-center gap-2 rounded-md border bg-muted/20 px-3 py-3 text-xs text-muted-foreground'>
            <Loader2 className='size-4 animate-spin' />
            正在读取表结构并生成 SQL…
          </div>
        )}

        {result && !loading && (
          <div className='grid gap-2'>
            <div className='flex flex-wrap items-center justify-between gap-2'>
              <div className='flex items-center gap-2'>
                <span className='text-sm font-medium'>生成的 SQL</span>
                {result.model && (
                  <span className='font-mono text-[11px] text-muted-foreground'>
                    {result.model}
                  </span>
                )}
              </div>
              <div className='flex items-center gap-1'>
                <Button
                  type='button'
                  variant='ghost'
                  size='sm'
                  className='h-7 px-2 text-xs'
                  onClick={() => void generate()}
                  disabled={loading}
                >
                  <RefreshCw className='size-3.5' /> 重新生成
                </Button>
                <Button
                  type='button'
                  variant='ghost'
                  size='sm'
                  className='h-7 px-2 text-xs'
                  onClick={() => void copySQL()}
                >
                  <Copy className='size-3.5' /> 复制
                </Button>
              </div>
            </div>
            <pre className='max-h-64 overflow-auto whitespace-pre-wrap break-words rounded-md border bg-muted/30 p-3 font-mono text-xs leading-relaxed'>
              {result.sql}
            </pre>
            {result.explanation && (
              <p className='text-xs leading-relaxed text-muted-foreground'>
                {result.explanation}
              </p>
            )}
            {result.tables && result.tables.length > 0 && (
              <div className='flex flex-wrap items-center gap-1.5 text-xs text-muted-foreground'>
                <span>引用表</span>
                {result.tables.map((table) => (
                  <Badge
                    key={table}
                    variant='secondary'
                    className='font-mono text-[10px] font-normal'
                  >
                    {table}
                  </Badge>
                ))}
              </div>
            )}
            {result.warning && (
              <div className='rounded-md border border-amber-500/30 bg-amber-500/10 px-3 py-2 text-xs text-amber-700 dark:text-amber-400'>
                {result.warning}
              </div>
            )}
            <p className='text-[11px] text-muted-foreground'>
              AI 生成的 SQL 可能不准确，请确认表、字段和查询范围后再执行。
            </p>
          </div>
        )}
      </div>
    </FormDialog>
  )
}

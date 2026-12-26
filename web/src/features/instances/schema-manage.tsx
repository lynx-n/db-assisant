import { useEffect, useState } from 'react'
import { useSearch } from '@tanstack/react-router'
import { Database, Plus } from 'lucide-react'
import { toast } from 'sonner'
import { z } from 'zod'
import { useForm } from 'react-hook-form'
import { zodResolver } from '@hookform/resolvers/zod'
import { Header } from '@/components/layout/header'
import { Main } from '@/components/layout/main'
import { ConfirmDialog } from '@/components/confirm-dialog'
import { FormDialog } from '@/components/form-dialog'
import { DataTable } from '@/components/data-table/data-table'
import { Button } from '@/components/ui/button'
import {
  Form,
  FormControl,
  FormField,
  FormItem,
  FormLabel,
  FormMessage,
} from '@/components/ui/form'
import { Input } from '@/components/ui/input'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { usePermission } from '@/hooks/use-permission'
import { useListQuery } from '@/hooks/use-list-query'
import {
  createSchema,
  deleteSchema,
  listAllInstances,
  listSchemas,
  type Instance,
  type Schema,
} from './api'
import type { PageResult } from '@/lib/request'
import {
  SCHEMA_HIDDEN_COLUMNS,
  buildSchemaColumns,
} from './columns/schema-columns'
import { InstancePicker } from './components/instance-picker'

const CHARSET_OPTIONS = [
  { label: 'utf8mb4', value: 'utf8mb4' },
  { label: 'latin1', value: 'latin1' },
]

const COLLATION_OPTIONS = [
  { label: 'utf8mb4_general_ci', value: 'utf8mb4_general_ci' },
  { label: 'utf8mb4_0900_ai_ci', value: 'utf8mb4_0900_ai_ci' },
  { label: 'latin1_swedish_ci', value: 'latin1_swedish_ci' },
]

export function SchemaManage() {
  // 支持从实例详情页带 ?instanceId= 直接定位
  const search = useSearch({ strict: false }) as { instanceId?: string | number }
  // 纯数字的雪花 ID 会被解析成 number，这里统一转成字符串再比较
  const initialInstanceId =
    search.instanceId != null ? String(search.instanceId) : ''
  const [instances, setInstances] = useState<Instance[]>([])
  const [pickedInstanceId, setInstanceId] = useState(initialInstanceId)
  const instanceId =
    pickedInstanceId || (instances[0] ? String(instances[0].instanceId) : '')
  const [keyword, setKeyword] = useState('')
  const [dialogOpen, setDialogOpen] = useState(false)
  const [deleteTarget, setDeleteTarget] = useState<Schema | null>(null)
  const { has } = usePermission()

  useEffect(() => {
    listAllInstances()
      .then(setInstances)
      .catch((error: unknown) => {
        toast.error(
          error instanceof Error ? error.message : '获取实例列表失败'
        )
      })
  }, [])

  const { rows, total, isLoading, pageIndex, pageSize, onPaginationChange, resetPage, reload } =
    useListQuery<Schema>(
      async ({ page, pageSize }) => {
        if (!instanceId) {
          return { data: [], total: 0, page: 1, pageSize: 10 } as PageResult<Schema>
        }
        return listSchemas({
          instanceId,
          page,
          pageSize,
          schemaName: keyword || undefined,
        })
      },
      [instanceId, keyword],
      '获取 Schema 列表失败'
    )

  const columns = buildSchemaColumns(has('schema:write'), setDeleteTarget)

  return (
    <>
      <Header fixed />
      <Main>
        <div className='mb-4'>
          <h1 className='text-2xl font-bold tracking-tight'>数据库（Schema）</h1>
          <p className='text-muted-foreground'>
            选择实例后管理其 Schema；实例选择器支持按名称、IP 或 ID 筛选。
          </p>
        </div>

        <DataTable
          columns={columns}
          data={rows}
          total={total}
          pageIndex={pageIndex}
          pageSize={pageSize}
          isLoading={isLoading}
          defaultHiddenColumns={SCHEMA_HIDDEN_COLUMNS}
          columnWidths={{
            schemaName: '32%',
            charset: '14%',
            tables: '10%',
            size: '16%',
            createdTime: '20%',
            actions: '8%',
          }}
          keyword={keyword}
          onKeywordChange={(v) => {
            resetPage()
            setKeyword(v)
          }}
          searchPlaceholder='搜索 Schema 名称'
          emptyText={instanceId ? '该实例下暂无 Schema' : '请先选择实例'}
          toolbarExtra={
            <InstancePicker
              instances={instances}
              value={instanceId}
              onChange={(v) => {
                resetPage()
                setInstanceId(v)
              }}
            />
          }
          actions={
            has('schema:write') ? (
              <Button
                size='sm'
                disabled={!instanceId}
                onClick={() => setDialogOpen(true)}
              >
                <Plus /> 新建 Schema
              </Button>
            ) : null
          }
          onPaginationChange={onPaginationChange}
        />
      </Main>

      <CreateSchemaDialog
        open={dialogOpen}
        onOpenChange={setDialogOpen}
        instanceId={instanceId}
        onSuccess={reload}
      />

      <ConfirmDialog
        open={!!deleteTarget}
        onOpenChange={(open) => !open && setDeleteTarget(null)}
        title='删除 Schema'
        desc={`确定要删除 ${deleteTarget?.schemaName ?? ''} 吗？此操作不可撤销。`}
        confirmText='删除'
        destructive
        handleConfirm={async () => {
          if (!deleteTarget) return
          try {
            await deleteSchema(deleteTarget.id)
            toast.success('已删除')
            setDeleteTarget(null)
            reload()
          } catch (error) {
            toast.error(error instanceof Error ? error.message : '删除失败')
          }
        }}
      />
    </>
  )
}

const formSchema = z.object({
  schemaName: z.string().min(1, '请输入 Schema 名称'),
  charset: z.string().min(1),
  collation: z.string().min(1),
})

function CreateSchemaDialog({
  open,
  onOpenChange,
  instanceId,
  onSuccess,
}: {
  open: boolean
  onOpenChange: (open: boolean) => void
  instanceId: string
  onSuccess: () => void
}) {
  const [submitting, setSubmitting] = useState(false)
  const form = useForm<z.infer<typeof formSchema>>({
    resolver: zodResolver(formSchema),
    defaultValues: {
      schemaName: '',
      charset: 'utf8mb4',
      collation: 'utf8mb4_general_ci',
    },
  })

  async function onSubmit(values: z.infer<typeof formSchema>) {
    setSubmitting(true)
    try {
      await createSchema({ instanceId, ...values })
      toast.success('Schema 创建成功')
      form.reset()
      onOpenChange(false)
      onSuccess()
    } catch (error) {
      toast.error(error instanceof Error ? error.message : 'Schema 创建失败')
    } finally {
      setSubmitting(false)
    }
  }

  return (
    <FormDialog
      open={open}
      onOpenChange={onOpenChange}
      title='新建 Schema'
      description='在所选实例上创建新的 Schema。'
      icon={Database}
      size='sm'
      footer={
        <>
          <Button type='button' variant='outline' onClick={() => onOpenChange(false)}>
            取消
          </Button>
          <Button type='submit' form='schema-form' disabled={submitting}>
            确认
          </Button>
        </>
      }
    >
      <Form {...form}>
        <form
          id='schema-form'
          onSubmit={form.handleSubmit(onSubmit)}
          className='grid gap-4'
        >
            <FormField
              control={form.control}
              name='schemaName'
              render={({ field }) => (
                <FormItem>
                  <FormLabel>名称</FormLabel>
                  <FormControl>
                    <Input placeholder='如 app_prod' {...field} />
                  </FormControl>
                  <FormMessage />
                </FormItem>
              )}
            />
            <FormField
              control={form.control}
              name='charset'
              render={({ field }) => (
                <FormItem>
                  <FormLabel>字符集</FormLabel>
                  <Select value={field.value} onValueChange={field.onChange}>
                    <FormControl>
                      <SelectTrigger className='w-full'>
                        <SelectValue />
                      </SelectTrigger>
                    </FormControl>
                    <SelectContent>
                      {CHARSET_OPTIONS.map((o) => (
                        <SelectItem key={o.value} value={o.value}>
                          {o.label}
                        </SelectItem>
                      ))}
                    </SelectContent>
                  </Select>
                  <FormMessage />
                </FormItem>
              )}
            />
            <FormField
              control={form.control}
              name='collation'
              render={({ field }) => (
                <FormItem>
                  <FormLabel>排序规则</FormLabel>
                  <Select value={field.value} onValueChange={field.onChange}>
                    <FormControl>
                      <SelectTrigger className='w-full'>
                        <SelectValue />
                      </SelectTrigger>
                    </FormControl>
                    <SelectContent>
                      {COLLATION_OPTIONS.map((o) => (
                        <SelectItem key={o.value} value={o.value}>
                          {o.label}
                        </SelectItem>
                      ))}
                    </SelectContent>
                  </Select>
                  <FormMessage />
                </FormItem>
              )}
            />
        </form>
      </Form>
    </FormDialog>
  )
}

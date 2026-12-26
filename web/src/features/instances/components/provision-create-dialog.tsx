import { useEffect, useMemo, useState } from 'react'
import { Cloud, Loader2 } from 'lucide-react'
import { toast } from 'sonner'
import { z } from 'zod'
import { useForm, useWatch } from 'react-hook-form'
import { zodResolver } from '@hookform/resolvers/zod'
import { FormDialog } from '@/components/form-dialog'
import { Button } from '@/components/ui/button'
import {
  Form,
  FormControl,
  FormField,
  FormItem,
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
import {
  CHARGE_TYPE_OPTIONS,
  DEFAULT_ADMIN_ACCOUNT,
  DEFAULT_DB_TYPE,
  DEFAULT_MYSQL_ENGINE_VERSION,
  DEFAULT_MYSQL_PORT,
  DEFAULT_MONGODB_ENGINE_VERSION,
  DEFAULT_MONGODB_PORT,
  MONGO_MONGOS_COUNTS,
  MONGO_NODE_COUNTS,
  MONGO_SHARD_COUNTS,
  DEFAULT_PERIOD_MONTHS,
  PERIOD_OPTIONS,
  PROVISION_DB_TYPE_OPTIONS,
} from '../constants'
import {
  createProvision,
  getProvisionOptions,
  type ProvisionOptions,
  type ProvisionProvider,
  type ProvisionSpec,
  type ProvisionTask,
} from '../api'
import { ProviderMark } from './provider-mark'
import { SpecSelect } from './spec-select'

const STORAGE_MIN = 50
const STORAGE_MAX = 32000

const formSchema = z.object({
  cloudProvider: z.string().min(1, '请选择云厂商'),
  dbType: z.string().min(1, '请选择数据库类型'),
  region: z.string().min(1, '请选择地域'),
  spec: z.string().min(1, '请选择规格'),
  storageGB: z
    .number({ message: '请输入存储大小' })
    .int('存储必须是整数')
    .min(STORAGE_MIN, `存储不能小于 ${STORAGE_MIN}GB`)
    .max(STORAGE_MAX, `存储不能大于 ${STORAGE_MAX}GB`),
  chargeType: z.string().min(1, '请选择计费方式'),
  periodMonths: z.number().int().min(1),
  deploymentMode: z.string(),
  shardCount: z.number().int().min(1),
  nodeCount: z.number().int().min(3),
  mongosCount: z.number().int().min(0),
  engineVersion: z.string().min(1, '请选择引擎版本'),
  instanceName: z
    .string()
    .min(1, '请输入实例名称')
    .max(60, '实例名称不超过 60 个字符')
    .regex(
      /^[a-zA-Z][a-zA-Z0-9-]*$/,
      '以字母开头，只能包含字母、数字和连字符'
    ),
})

type FormValues = z.infer<typeof formSchema>

export function ProvisionCreateDialog({
  open,
  onOpenChange,
  onStarted,
}: {
  open: boolean
  onOpenChange: (open: boolean) => void
  onStarted: (task: ProvisionTask) => void
}) {
  const [options, setOptions] = useState<ProvisionOptions | null>(null)
  const [loading, setLoading] = useState(true)
  const [submitting, setSubmitting] = useState(false)
  const form = useForm<FormValues>({
    resolver: zodResolver(formSchema),
    defaultValues: {
      cloudProvider: '',
      dbType: DEFAULT_DB_TYPE,
      region: '',
      spec: '',
      storageGB: 100,
      chargeType: '按量付费',
      periodMonths: DEFAULT_PERIOD_MONTHS,
      deploymentMode: 'REPLSET',
      shardCount: 2,
      nodeCount: 3,
      mongosCount: 3,
      engineVersion: DEFAULT_MYSQL_ENGINE_VERSION,
      instanceName: '',
    },
  })

  const providers = useMemo(() => options?.providers ?? [], [options])
  const watchedProvider = useWatch({
    control: form.control,
    name: 'cloudProvider',
  })
  const watchedRegion = useWatch({ control: form.control, name: 'region' })
  const watchedDbType = useWatch({ control: form.control, name: 'dbType' })
  const watchedSpec = useWatch({ control: form.control, name: 'spec' })
  const watchedStorage = useWatch({ control: form.control, name: 'storageGB' })
  const watchedCharge = useWatch({ control: form.control, name: 'chargeType' })
  const watchedPeriod = useWatch({ control: form.control, name: 'periodMonths' })
  const watchedDeployment = useWatch({
    control: form.control,
    name: 'deploymentMode',
  })
  const isMongo = watchedDbType === 'MongoDB'
  const watchedShard = useWatch({ control: form.control, name: 'shardCount' })
  const watchedNode = useWatch({ control: form.control, name: 'nodeCount' })
  const watchedMongos = useWatch({ control: form.control, name: 'mongosCount' })
  const watchedEngine = useWatch({
    control: form.control,
    name: 'engineVersion',
  })

  // 新契约：providers 按「云厂商 + 数据库类型」成对返回
  const dbTypes = useMemo(() => {
    const present = new Set(providers.map((p) => p.dbType))
    const ordered = PROVISION_DB_TYPE_OPTIONS.filter((o) =>
      present.has(o.value)
    ).map((o) => ({ ...o }))
    for (const p of providers) {
      if (!ordered.some((o) => o.value === p.dbType)) {
        ordered.push({ label: p.dbType, value: p.dbType })
      }
    }
    return ordered
  }, [providers])
  const dbTypeProviders = useMemo(
    () => providers.filter((p) => p.dbType === watchedDbType),
    [providers, watchedDbType]
  )
  const selectedProvider: ProvisionProvider | undefined = useMemo(
    () =>
      dbTypeProviders.find((p) => p.provider === watchedProvider) ??
      dbTypeProviders[0],
    [dbTypeProviders, watchedProvider]
  )
  const selectedSpec = useMemo(
    () => selectedProvider?.specs.find((s) => s.key === watchedSpec),
    [selectedProvider, watchedSpec]
  )
  const engineVersionOptions = useMemo(() => {
    const entries = Object.entries(selectedProvider?.engineVersions ?? {})
    return entries
      .map(([key, cap]) => ({ key, label: cap.displayName || key }))
      .sort((a, b) => a.key.localeCompare(b.key, undefined, { numeric: true }))
  }, [selectedProvider])
  const deploymentModeOptions = useMemo(() => {
    const entries = Object.entries(selectedProvider?.deploymentModes ?? {})
    return entries.map(([value, cap]) => ({
      value,
      label: cap.displayName || value,
      desc: cap.description || '',
    }))
  }, [selectedProvider])
  const hasDeploymentModes = deploymentModeOptions.length > 0
  const dbPort =
    watchedDbType === 'MongoDB' ? DEFAULT_MONGODB_PORT : DEFAULT_MYSQL_PORT
  const dbAdmin =
    watchedDbType === 'MongoDB' ? 'mongouser' : DEFAULT_ADMIN_ACCOUNT

  function defaultEngineVersion(provider: ProvisionProvider) {
    const entries = Object.entries(provider.engineVersions ?? {})
    return (
      entries.find(([, cap]) => cap.default)?.[0] ||
      provider.defaultEngineVersion ||
      entries[0]?.[0] ||
      (provider.dbType === 'MongoDB'
        ? DEFAULT_MONGODB_ENGINE_VERSION
        : DEFAULT_MYSQL_ENGINE_VERSION)
    )
  }

  function defaultDeploymentMode(provider: ProvisionProvider) {
    const entries = Object.entries(provider.deploymentModes ?? {})
    return (
      entries.find(([, cap]) => cap.default)?.[0] ||
      entries[0]?.[0] ||
      'REPLSET'
    )
  }

  function applyProvider(provider: ProvisionProvider) {
    const spec =
      provider.specs.find((s) => s.key === provider.defaultSpec) ??
      provider.specs[0]
    const current = form.getValues()
    const nextEngine = defaultEngineVersion(provider)
    // 一次性 reset：逐字段 setValue 时 Radix Select 会拿到中间态，地域会被清空
    form.reset({
      cloudProvider: provider.provider,
      dbType: provider.dbType,
      region: provider.defaultRegion,
      spec: spec?.key ?? '',
      storageGB: spec?.volumeGB ?? 100,
      engineVersion: nextEngine,
      deploymentMode: defaultDeploymentMode(provider),
      chargeType: current.chargeType ?? '按量付费',
      periodMonths: current.periodMonths ?? DEFAULT_PERIOD_MONTHS,
      shardCount: current.shardCount || 2,
      nodeCount: current.nodeCount || 3,
      mongosCount: current.mongosCount || 3,
      instanceName: current.instanceName,
    })
    // 选项集合同一轮变化时 Radix Select 可能拿不到新值，下一轮再写一次
    setTimeout(() => {
      form.setValue('engineVersion', nextEngine, { shouldValidate: true })
    }, 0)
  }

  function applyProviderById(providerId: string) {
    const provider = dbTypeProviders.find((p) => p.provider === providerId)
    if (provider) applyProvider(provider)
  }

  function applyDbType(dbType: string) {
    const current = form.getValues()
    const provider =
      providers.find(
        (p) => p.dbType === dbType && p.provider === current.cloudProvider
      ) ?? providers.find((p) => p.dbType === dbType)
    if (provider) applyProvider(provider)
  }

  function applySpec(spec: ProvisionSpec) {
    form.setValue('spec', spec.key, { shouldValidate: true })
    form.setValue('storageGB', spec.volumeGB, { shouldValidate: true })
  }

  useEffect(() => {
    let alive = true
    getProvisionOptions()
      .then((data) => {
        if (!alive) return
        setOptions(data)
        // 以前的默认是 MySQL，选项契约变成成对返回后仍优先选 MySQL
        const preferred = PROVISION_DB_TYPE_OPTIONS.find((o) =>
          data.providers.some((p) => p.dbType === o.value)
        )?.value
        const first =
          data.providers.find((p) => p.dbType === preferred) ??
          data.providers[0]
        if (first) applyProvider(first)
      })
      .catch((error: unknown) => {
        if (!alive) return
        toast.error(
          error instanceof Error ? error.message : '获取云厂商配置失败'
        )
      })
      .finally(() => {
        if (alive) setLoading(false)
      })
    return () => {
      alive = false
    }
    // applyProvider 只依赖 form，稳定
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [form])

  async function onSubmit(values: FormValues) {
    setSubmitting(true)
    try {
      const task = await createProvision({
        cloudProvider: values.cloudProvider,
        region: values.region,
        zone: selectedProvider?.defaultZone,
        dbType: values.dbType,
        spec: values.spec,
        engineVersion: values.engineVersion,
        instanceName: values.instanceName,
        storageGB: values.storageGB,
        chargeType: values.chargeType,
        periodMonths:
          values.chargeType === '包年包月' ? values.periodMonths : undefined,
        ...(values.dbType === 'MongoDB'
          ? {
              topology: {
                mode: values.deploymentMode,
                groups:
                  values.deploymentMode === 'SHARD'
                    ? {
                        replica: { count: values.nodeCount },
                        shard: { count: values.shardCount },
                        mongos: { count: values.mongosCount },
                        config: { count: 3 },
                      }
                    : { replica: { count: values.nodeCount } },
              },
            }
          : {}),
        port: values.dbType === 'MongoDB' ? DEFAULT_MONGODB_PORT : DEFAULT_MYSQL_PORT,
        count: 1,
        clientToken: crypto.randomUUID(),
      })
      toast.success('创建任务已提交')
      form.reset()
      onOpenChange(false)
      onStarted(task)
    } catch (error) {
      toast.error(error instanceof Error ? error.message : '创建实例失败')
    } finally {
      setSubmitting(false)
    }
  }

  const canSubmit = !submitting && !loading && providers.length > 0

  return (
    <FormDialog
      open={open}
      onOpenChange={onOpenChange}
      title='创建实例'
      description='统一按行填写；MongoDB 需要额外选择副本集或分片集拓扑。'
      icon={Cloud}
      size='lg'
      scrollable={false}
      footer={
        <>
          <Button type='button' variant='outline' onClick={() => onOpenChange(false)}>
            取消
          </Button>
          <Button type='submit' form='provision-form' disabled={!canSubmit}>
            {submitting ? (
              <>
                <Loader2 className='animate-spin' /> 提交中…
              </>
            ) : (
              '创建实例'
            )}
          </Button>
        </>
      }
    >
      {loading ? (
        <div className='flex items-center justify-center py-14 text-sm text-muted-foreground'>
          <Loader2 className='mr-2 size-4 animate-spin' />
          正在读取云厂商配置…
        </div>
      ) : providers.length === 0 ? (
        <div className='rounded-md border border-dashed p-6 text-center text-sm text-muted-foreground'>
          还没有可用的云厂商配置，请先在配置管理中添加
          <span className='mx-1 font-mono text-xs'>cloud_provider_*</span>
          配置。
        </div>
      ) : (
        <Form {...form}>
          <form
            id='provision-form'
            onSubmit={form.handleSubmit(onSubmit)}
            className='grid gap-2'
          >
            <Row label='云厂商'>
              <FormField
                control={form.control}
                name='cloudProvider'
                render={({ field }) => (
                  <FormItem className='min-w-0 flex-1'>
                    <Select value={field.value} onValueChange={applyProviderById}>
                      <FormControl>
                        <SelectTrigger className='h-9 w-full'>
                          <SelectValue placeholder='选择云厂商' />
                        </SelectTrigger>
                      </FormControl>
                      <SelectContent>
                        {dbTypeProviders.map((p) => (
                          <SelectItem key={p.provider} value={p.provider}>
                            <ProviderMark provider={p.provider} size='sm' />
                            <span className='ms-2'>{p.displayName}</span>
                            <span className='ms-2 font-mono text-[10px] text-muted-foreground'>
                              {p.defaultRegion}
                            </span>
                          </SelectItem>
                        ))}
                      </SelectContent>
                    </Select>
                    <FormMessage />
                  </FormItem>
                )}
              />
            </Row>

            <Row label='数据库'>
              <FormField
                control={form.control}
                name='dbType'
                render={({ field }) => (
                  <FormItem className='min-w-0 flex-1'>
                    <Select
                      value={field.value}
                      onValueChange={(value) => {
                        field.onChange(value)
                        applyDbType(value)
                      }}
                    >
                      <FormControl>
                        <SelectTrigger className='h-9 w-full'>
                          <SelectValue />
                        </SelectTrigger>
                      </FormControl>
                      <SelectContent>
                        {dbTypes.map((option) => (
                          <SelectItem key={option.value} value={option.value}>
                            {option.label}
                          </SelectItem>
                        ))}
                      </SelectContent>
                    </Select>
                    <FormMessage />
                  </FormItem>
                )}
              />
            </Row>

            <Row label='地域'>
              <FormField
                control={form.control}
                name='region'
                render={({ field }) => (
                  <FormItem className='min-w-0 flex-1'>
                    <Select value={field.value} onValueChange={field.onChange}>
                      <FormControl>
                        <SelectTrigger className='h-9 w-full'>
                          <SelectValue placeholder='选择地域' />
                        </SelectTrigger>
                      </FormControl>
                      <SelectContent>
                        {(selectedProvider?.regions ?? []).map((r) => (
                          <SelectItem key={r} value={r}>
                            {r}
                          </SelectItem>
                        ))}
                      </SelectContent>
                    </Select>
                    <FormMessage />
                  </FormItem>
                )}
              />
              <Help>可用区 {selectedProvider?.defaultZone || '自动'}</Help>
            </Row>

            {hasDeploymentModes && (
              <>
                <Row label='部署形态'>
                  <FormField
                    control={form.control}
                    name='deploymentMode'
                    render={({ field }) => (
                      <FormItem className='min-w-0 flex-1'>
                        <Select
                          value={field.value}
                          onValueChange={field.onChange}
                        >
                          <FormControl>
                            <SelectTrigger className='h-9 w-full'>
                              <SelectValue />
                            </SelectTrigger>
                          </FormControl>
                          <SelectContent>
                            {deploymentModeOptions.map((option) => (
                              <SelectItem key={option.value} value={option.value}>
                                {option.label}
                                {option.desc ? ` · ${option.desc}` : ''}
                              </SelectItem>
                            ))}
                          </SelectContent>
                        </Select>
                        <FormMessage />
                      </FormItem>
                    )}
                  />
                </Row>

                <Row label='拓扑'>
                  <FormField
                    control={form.control}
                    name='nodeCount'
                    render={({ field }) => (
                      <FormItem className='w-36'>
                        <Select
                          value={String(field.value)}
                          onValueChange={(v) => field.onChange(Number(v))}
                        >
                          <FormControl>
                            <SelectTrigger className='h-9 w-full'>
                              <SelectValue />
                            </SelectTrigger>
                          </FormControl>
                          <SelectContent>
                            {MONGO_NODE_COUNTS.map((n) => (
                              <SelectItem key={n} value={String(n)}>
                                每副本集 {n} 节点
                              </SelectItem>
                            ))}
                          </SelectContent>
                        </Select>
                        <FormMessage />
                      </FormItem>
                    )}
                  />
                  {watchedDeployment === 'SHARD' && (
                    <>
                      <FormField
                        control={form.control}
                        name='shardCount'
                        render={({ field }) => (
                          <FormItem className='w-32'>
                            <Select
                              value={String(field.value)}
                              onValueChange={(v) => field.onChange(Number(v))}
                            >
                              <FormControl>
                                <SelectTrigger className='h-9 w-full'>
                                  <SelectValue />
                                </SelectTrigger>
                              </FormControl>
                              <SelectContent>
                                {MONGO_SHARD_COUNTS.map((n) => (
                                  <SelectItem key={n} value={String(n)}>
                                    {n} 个分片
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
                        name='mongosCount'
                        render={({ field }) => (
                          <FormItem className='w-36'>
                            <Select
                              value={String(field.value)}
                              onValueChange={(v) => field.onChange(Number(v))}
                            >
                              <FormControl>
                                <SelectTrigger className='h-9 w-full'>
                                  <SelectValue />
                                </SelectTrigger>
                              </FormControl>
                              <SelectContent>
                                {MONGO_MONGOS_COUNTS.map((n) => (
                                  <SelectItem key={n} value={String(n)}>
                                    {n} 个 Mongos
                                  </SelectItem>
                                ))}
                              </SelectContent>
                            </Select>
                            <FormMessage />
                          </FormItem>
                        )}
                      />
                    </>
                  )}
                </Row>
              </>
            )}

            <Row label='规格'>
              <FormField
                control={form.control}
                name='spec'
                render={() => (
                  <FormItem className='min-w-0 flex-1'>
                    <SpecSelect
                      specs={selectedProvider?.specs ?? []}
                      value={watchedSpec}
                      onChange={applySpec}
                      disabled={!selectedProvider}
                    />
                    <p className='text-[11px] text-muted-foreground'>
                      只决定 CPU 与内存；磁盘在下方单独设置
                    </p>
                    <FormMessage />
                  </FormItem>
                )}
              />
            </Row>

            <Row label='存储'>
                <FormField
                  control={form.control}
                  name='storageGB'
                  render={({ field }) => (
                    <FormItem className='min-w-0 flex-1'>
                      <div className='relative'>
                        <Input
                          type='number'
                          min={STORAGE_MIN}
                          max={STORAGE_MAX}
                          step={10}
                          className='h-9 pe-10'
                          value={Number.isFinite(field.value) ? field.value : ''}
                          onChange={(e) =>
                            field.onChange(e.target.valueAsNumber)
                          }
                          onBlur={field.onBlur}
                          name={field.name}
                        />
                        <span className='pointer-events-none absolute inset-y-0 end-3 flex items-center text-xs text-muted-foreground'>
                          GB
                        </span>
                      </div>
                      <FormMessage />
                    </FormItem>
                  )}
                />
              <Help>
                规格默认 {selectedSpec?.volumeGB ?? '—'} GB，范围 {STORAGE_MIN}–
                {STORAGE_MAX} GB{isMongo ? '；分片集按分片数成倍占用' : ''}
              </Help>
            </Row>


            <Row label='计费方式'>
              <FormField
                control={form.control}
                name='chargeType'
                render={({ field }) => (
                  <FormItem className='min-w-0 flex-1'>
                    <Select value={field.value} onValueChange={field.onChange}>
                      <FormControl>
                        <SelectTrigger className='h-9 w-full'>
                          <SelectValue />
                        </SelectTrigger>
                      </FormControl>
                      <SelectContent>
                        {CHARGE_TYPE_OPTIONS.map((option) => (
                          <SelectItem key={option.value} value={option.value}>
                            {option.label}
                          </SelectItem>
                        ))}
                      </SelectContent>
                    </Select>
                    <FormMessage />
                  </FormItem>
                )}
              />
              {watchedCharge === '包年包月' && (
              <FormField
                control={form.control}
                name='periodMonths'
                render={({ field }) => (
                  <FormItem className='w-40'>
                    <Select
                      value={String(field.value)}
                      onValueChange={(v) => field.onChange(Number(v))}
                      disabled={watchedCharge !== '包年包月'}
                    >
                      <FormControl>
                        <SelectTrigger className='h-9 w-full'>
                          <SelectValue
                            placeholder={
                              watchedCharge === '包年包月' ? '购买时长' : '按量计费无需时长'
                            }
                          />
                        </SelectTrigger>
                      </FormControl>
                      <SelectContent>
                        {PERIOD_OPTIONS.map((option) => (
                          <SelectItem
                            key={option.months}
                            value={String(option.months)}
                          >
                            {option.label}
                          </SelectItem>
                        ))}
                      </SelectContent>
                    </Select>
                    <FormMessage />
                  </FormItem>
                )}
              />
              )}
            </Row>

            <Row label='实例名称'>
              <FormField
                control={form.control}
                name='instanceName'
                render={({ field }) => (
                  <FormItem className='min-w-0 flex-1'>
                    <FormControl>
                      <Input
                        className='h-9'
                        placeholder={
                          isMongo ? '如 mongo-shard-01' : '如 mysql-prod-01'
                        }
                        autoComplete='off'
                        {...field}
                      />
                    </FormControl>
                    <FormMessage />
                  </FormItem>
                )}
              />
            </Row>

            <Row label='引擎版本'>
              <FormField
                control={form.control}
                name='engineVersion'
                render={({ field }) => (
                  <FormItem className='min-w-0 flex-1'>
                    <Select value={field.value} onValueChange={field.onChange}>
                      <FormControl>
                        <SelectTrigger className='h-9 w-full'>
                          <SelectValue />
                        </SelectTrigger>
                      </FormControl>
                      <SelectContent>
                        {engineVersionOptions.map((option) => (
                          <SelectItem key={option.key} value={option.key}>
                            {option.label}
                          </SelectItem>
                        ))}
                      </SelectContent>
                    </Select>
                    <FormMessage />
                  </FormItem>
                )}
              />
            </Row>

            <div className='mt-1 flex flex-wrap items-center gap-x-3 gap-y-1 rounded-md bg-muted/50 px-3 py-2 text-[11px] text-muted-foreground'>
              <ProviderMark provider={watchedProvider || 'unknown'} size='sm' />
              <span className='font-medium text-foreground'>
                {selectedProvider?.displayName ?? '未选择云厂商'}
              </span>
              <span>{watchedRegion || '—'}</span>
              <span>{selectedSpec?.displayName ?? '—'}</span>
              {isMongo ? (
                <span>
                  {deploymentModeOptions.find(
                    (o) => o.value === watchedDeployment
                  )?.label ?? ''}
                  {watchedDeployment === 'SHARD'
                    ? ` ${watchedShard}×${watchedNode} · Mongos ${watchedMongos}`
                    : ` ${watchedNode} 节点`}
                </span>
              ) : (
                <span>{watchedStorage} GB 存储</span>
              )}
              <span>{watchedDbType} {watchedEngine}</span>
              <span>
                {watchedCharge}
                {watchedCharge === '包年包月'
                  ? ` · ${watchedPeriod} 个月`
                  : ''}
              </span>
              <span className='ms-auto'>
                {dbAdmin} · {dbPort}
              </span>
            </div>
          </form>
        </Form>
      )}
    </FormDialog>
  )
}

function Row({
  label,
  children,
}: {
  label: string
  children: React.ReactNode
}) {
  return (
    <div className='flex flex-wrap items-start gap-x-3 gap-y-1'>
      <span className='w-24 shrink-0 pt-2 text-sm text-muted-foreground'>
        {label}
      </span>
      {children}
    </div>
  )
}

function Help({ children }: { children: React.ReactNode }) {
  return (
    <p className='w-full ps-24 text-[11px] text-muted-foreground sm:w-auto sm:flex-1 sm:ps-0 sm:pt-2'>
      {children}
    </p>
  )
}

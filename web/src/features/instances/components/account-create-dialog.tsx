import { useEffect, useState } from 'react'
import { UserPlus } from 'lucide-react'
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
import { createAccount } from '../api'

const formSchema = z
  .object({
    scope: z.enum(['schema', 'global']),
    accountType: z.string().min(1, '请选择账号类型'),
  username: z
    .string()
    .trim()
    .min(3, '用户名至少 3 个字符')
    .max(32, '用户名最多 32 个字符'),
    host: z.string().trim().min(1, '请输入 Host'),
    schemaName: z.string().trim().optional(),
    encryptionPlugin: z.string().optional(),
    password: z.string().optional(),
  })
  .superRefine((values, ctx) => {
    if (values.scope === 'schema' && !values.schemaName) {
      ctx.addIssue({
        code: 'custom',
        path: ['schemaName'],
        message: '请输入归属 Schema',
      })
    }
  })

type FormValues = z.infer<typeof formSchema>

const TYPE_OPTIONS = {
  business: [
    { value: 'business_r', label: '业务只读' },
    { value: 'business_rw', label: '业务读写' },
  ],
  sys: [
    { value: 'db_query', label: '查询账号（db_query）' },
    { value: 'db_change', label: '变更账号（db_change）' },
  ],
} as const

export function AccountCreateDialog({
  open,
  onOpenChange,
  instanceId,
  category,
  onCreated,
}: {
  open: boolean
  onOpenChange: (open: boolean) => void
  instanceId: string
  category: 'business' | 'sys'
  onCreated: (password: string) => void
}) {
  const [submitting, setSubmitting] = useState(false)
  const options = TYPE_OPTIONS[category]
  const defaultType = options[0].value
  const form = useForm<FormValues>({
    resolver: zodResolver(formSchema),
    defaultValues: {
      scope: 'schema',
      accountType: defaultType,
      username: '',
      host: '%',
      schemaName: '',
      encryptionPlugin: 'mysql_native_password',
      password: '',
    },
  })
  const scope = useWatch({ control: form.control, name: 'scope' })

  useEffect(() => {
    form.setValue('accountType', defaultType)
  }, [defaultType, form])

  async function onSubmit(values: FormValues) {
    setSubmitting(true)
    try {
      const password = await createAccount({
        instanceId,
        accountCategory: category,
        accountType: values.accountType,
        username: values.username,
        host: values.host,
        schemaName: values.scope === 'global' ? '' : values.schemaName,
        encryptionPlugin: values.encryptionPlugin,
        password: values.password || undefined,
      })
      toast.success('账号创建成功')
      form.reset()
      onOpenChange(false)
      onCreated(password)
    } catch (error) {
      toast.error(error instanceof Error ? error.message : '创建账号失败')
    } finally {
      setSubmitting(false)
    }
  }

  return (
    <FormDialog
      open={open}
      onOpenChange={onOpenChange}
      title='新建账号'
      description={`${category === 'business' ? '业务账号' : '系统账号'}会创建在所选实例上，密码只展示一次。`}
      icon={UserPlus}
      size='md'
      footer={
        <>
          <Button
            type='button'
            variant='outline'
            onClick={() => onOpenChange(false)}
          >
            取消
          </Button>
          <Button type='submit' form='account-form' disabled={submitting}>
            创建
          </Button>
        </>
      }
    >
      <Form {...form}>
        <form
          id='account-form'
          onSubmit={form.handleSubmit(onSubmit)}
          className='grid gap-4'
        >
          {category === 'business' && (
            <FormField
              control={form.control}
              name='scope'
              render={({ field }) => (
                <FormItem>
                  <FormLabel>作用域</FormLabel>
                  <div className='grid grid-cols-2 gap-2'>
                    <Button
                      type='button'
                      variant={field.value === 'schema' ? 'default' : 'outline'}
                      onClick={() => field.onChange('schema')}
                    >
                      指定 Schema
                    </Button>
                    <Button
                      type='button'
                      variant={field.value === 'global' ? 'default' : 'outline'}
                      onClick={() => field.onChange('global')}
                    >
                      全局账号
                    </Button>
                  </div>
                  <p className='text-xs text-muted-foreground'>
                    全局账号不绑定 Schema，只授予全局权限。
                  </p>
                  <FormMessage />
                </FormItem>
              )}
            />
          )}
          <FormField
            control={form.control}
            name='accountType'
            render={({ field }) => (
              <FormItem>
                <FormLabel>账号类型</FormLabel>
                <Select value={field.value} onValueChange={field.onChange}>
                  <FormControl>
                    <SelectTrigger className='w-full'>
                      <SelectValue />
                    </SelectTrigger>
                  </FormControl>
                  <SelectContent>
                    {options.map((option) => (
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
          <FormField
            control={form.control}
            name='username'
            render={({ field }) => (
              <FormItem>
                <FormLabel>用户名</FormLabel>
                <FormControl>
                  <Input
                    autoComplete='off'
                    placeholder='如 app_ro'
                    {...field}
                  />
                </FormControl>
                <FormMessage />
              </FormItem>
            )}
          />
          <FormField
            control={form.control}
            name='host'
            render={({ field }) => (
              <FormItem>
                <FormLabel>Host</FormLabel>
                <FormControl>
                  <Input placeholder='默认 %' {...field} />
                </FormControl>
                <FormMessage />
              </FormItem>
            )}
          />
          {scope === 'schema' && (
            <FormField
              control={form.control}
              name='schemaName'
              render={({ field }) => (
                <FormItem>
                  <FormLabel>归属 Schema</FormLabel>
                  <FormControl>
                    <Input placeholder='如 db_master' {...field} />
                  </FormControl>
                  <FormMessage />
                </FormItem>
              )}
            />
          )}
          <FormField
            control={form.control}
            name='encryptionPlugin'
            render={({ field }) => (
              <FormItem>
                <FormLabel>认证插件</FormLabel>
                <Select value={field.value} onValueChange={field.onChange}>
                  <FormControl>
                    <SelectTrigger className='w-full'>
                      <SelectValue />
                    </SelectTrigger>
                  </FormControl>
                  <SelectContent>
                    <SelectItem value='mysql_native_password'>
                      mysql_native_password
                    </SelectItem>
                    <SelectItem value='caching_sha2_password'>
                      caching_sha2_password
                    </SelectItem>
                  </SelectContent>
                </Select>
                <FormMessage />
              </FormItem>
            )}
          />
          <FormField
            control={form.control}
            name='password'
            render={({ field }) => (
              <FormItem>
                <FormLabel>初始密码（留空自动生成）</FormLabel>
                <FormControl>
                  <Input
                    type='password'
                    autoComplete='new-password'
                    {...field}
                  />
                </FormControl>
                <FormMessage />
              </FormItem>
            )}
          />
        </form>
      </Form>
    </FormDialog>
  )
}

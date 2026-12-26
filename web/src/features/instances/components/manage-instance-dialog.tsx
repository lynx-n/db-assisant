import { useState } from 'react'
import { Plus } from 'lucide-react'
import { toast } from 'sonner'
import { z } from 'zod'
import { useForm } from 'react-hook-form'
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
import { createInstance } from '../api'
import { DEFAULT_DB_TYPE, DEFAULT_MYSQL_PORT } from '../constants'
import { DB_TYPE_OPTIONS } from './shared'

const formSchema = z.object({
  dbType: z.string().min(1, '请选择数据库类型'),
  instanceName: z.string().min(1, '请输入实例名称'),
  ip: z.string().min(1, '请输入实例 IP'),
  port: z.string().regex(/^\d+$/, '端口必须是数字'),
  adminAccount: z.string().min(1, '请输入用户名'),
  adminPassword: z.string().min(1, '请输入密码'),
})

type FormValues = z.infer<typeof formSchema>

export function ManageInstanceDialog({
  open,
  onOpenChange,
  onSuccess,
}: {
  open: boolean
  onOpenChange: (open: boolean) => void
  onSuccess: () => void
}) {
  const [submitting, setSubmitting] = useState(false)
  const form = useForm<FormValues>({
    resolver: zodResolver(formSchema),
    defaultValues: {
      dbType: DEFAULT_DB_TYPE,
      instanceName: '',
      ip: '',
      port: String(DEFAULT_MYSQL_PORT),
      adminAccount: '',
      adminPassword: '',
    },
  })

  async function onSubmit(values: FormValues) {
    setSubmitting(true)
    try {
      await createInstance({
        dbType: values.dbType,
        instanceName: values.instanceName,
        ip: values.ip,
        port: Number(values.port),
        adminAccount: values.adminAccount,
        adminPassword: values.adminPassword,
      })
      toast.success('实例纳管成功')
      form.reset()
      onOpenChange(false)
      onSuccess()
    } catch (error) {
      toast.error(error instanceof Error ? error.message : '纳管失败')
    } finally {
      setSubmitting(false)
    }
  }

  return (
    <FormDialog
      open={open}
      onOpenChange={onOpenChange}
      title='纳管实例'
      description='填写实例连接信息，纳管后可在实例列表中查看。'
      icon={Plus}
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
          <Button
            type='submit'
            form='instance-form'
            disabled={submitting}
          >
            提交
          </Button>
        </>
      }
    >
      <Form {...form}>
        <form
          id='instance-form'
          onSubmit={form.handleSubmit(onSubmit)}
          className='grid gap-4'
        >
          <FormField
            control={form.control}
            name='dbType'
            render={({ field }) => (
              <FormItem>
                <FormLabel>数据库类型</FormLabel>
                <Select value={field.value} onValueChange={field.onChange}>
                  <FormControl>
                    <SelectTrigger className='w-full'>
                      <SelectValue />
                    </SelectTrigger>
                  </FormControl>
                  <SelectContent>
                    {DB_TYPE_OPTIONS.map((o) => (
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
            name='instanceName'
            render={({ field }) => (
              <FormItem>
                <FormLabel>实例名称</FormLabel>
                <FormControl>
                  <Input placeholder='如 mysql-prod-01' {...field} />
                </FormControl>
                <FormMessage />
              </FormItem>
            )}
          />
          <FormField
            control={form.control}
            name='ip'
            render={({ field }) => (
              <FormItem>
                <FormLabel>实例 IP</FormLabel>
                <FormControl>
                  <Input placeholder='10.0.0.1' {...field} />
                </FormControl>
                <FormMessage />
              </FormItem>
            )}
          />
          <FormField
            control={form.control}
            name='port'
            render={({ field }) => (
              <FormItem>
                <FormLabel>端口</FormLabel>
                <FormControl>
                  <Input type='number' {...field} />
                </FormControl>
                <FormMessage />
              </FormItem>
            )}
          />
          <FormField
            control={form.control}
            name='adminAccount'
            render={({ field }) => (
              <FormItem>
                <FormLabel>用户名</FormLabel>
                <FormControl>
                  <Input autoComplete='off' {...field} />
                </FormControl>
                <FormMessage />
              </FormItem>
            )}
          />
          <FormField
            control={form.control}
            name='adminPassword'
            render={({ field }) => (
              <FormItem>
                <FormLabel>密码</FormLabel>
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

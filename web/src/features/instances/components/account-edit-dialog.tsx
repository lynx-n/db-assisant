import { useState } from 'react'
import { KeyRound } from 'lucide-react'
import { toast } from 'sonner'
import { z } from 'zod'
import { useForm } from 'react-hook-form'
import { zodResolver } from '@hookform/resolvers/zod'
import { FormDialog } from '@/components/form-dialog'
import { Button } from '@/components/ui/button'
import {
  Form,
  FormControl,
  FormDescription,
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
import { updateAccount, type Account } from '../api'

const formSchema = z.object({
  password: z
    .string()
    .optional()
    .refine((value) => !value || (value.length >= 8 && value.length <= 64), {
      message: '密码长度必须为 8-64 个字符',
    }),
  lifecycle: z.enum(['active', 'disabled']),
})

type FormValues = z.infer<typeof formSchema>

function currentLifecycle(account: Account | null): 'active' | 'disabled' {
  if (!account) return 'active'
  const value = (account.lifecycle || '').toLowerCase()
  if (value === 'disabled' || value === '禁用' || value === 'locked') {
    return 'disabled'
  }
  return 'active'
}

export function AccountEditDialog({
  account,
  onOpenChange,
  onSuccess,
}: {
  account: Account | null
  onOpenChange: (open: boolean) => void
  onSuccess: () => void
}) {
  const [submitting, setSubmitting] = useState(false)
  const form = useForm<FormValues>({
    resolver: zodResolver(formSchema),
    defaultValues: {
      password: '',
      lifecycle: currentLifecycle(account),
    },
  })

  async function onSubmit(values: FormValues) {
    if (!account) return
    setSubmitting(true)
    try {
      await updateAccount({
        id: account.id,
        password: values.password || undefined,
        lifecycle: values.lifecycle,
      })
      toast.success('账号已更新')
      form.reset({ password: '', lifecycle: values.lifecycle })
      onOpenChange(false)
      onSuccess()
    } catch (error) {
      toast.error(error instanceof Error ? error.message : '更新账号失败')
    } finally {
      setSubmitting(false)
    }
  }

  return (
    <FormDialog
      open={!!account}
      onOpenChange={onOpenChange}
      title='重置密码 / 启停账号'
      description={`${account?.username ?? ''}@${account?.host ?? ''}`}
      icon={KeyRound}
      size='sm'
      footer={
        <>
          <Button variant='outline' onClick={() => onOpenChange(false)}>
            取消
          </Button>
          <Button type='submit' form='account-edit-form' disabled={submitting}>
            保存
          </Button>
        </>
      }
    >
      <Form {...form}>
        <form
          id='account-edit-form'
          onSubmit={form.handleSubmit(onSubmit)}
          className='grid gap-4'
        >
          <FormField
            control={form.control}
            name='password'
            render={({ field }) => (
              <FormItem>
                <FormLabel>新密码</FormLabel>
                <FormControl>
                  <Input
                    type='password'
                    autoComplete='new-password'
                    placeholder='留空则不修改'
                    {...field}
                  />
                </FormControl>
                <FormDescription>
                  留空表示只修改启停状态；填写则同时重置密码。
                </FormDescription>
                <FormMessage />
              </FormItem>
            )}
          />
          <FormField
            control={form.control}
            name='lifecycle'
            render={({ field }) => (
              <FormItem>
                <FormLabel>账号状态</FormLabel>
                <Select value={field.value} onValueChange={field.onChange}>
                  <FormControl>
                    <SelectTrigger className='w-full'>
                      <SelectValue />
                    </SelectTrigger>
                  </FormControl>
                  <SelectContent>
                    <SelectItem value='active'>启用</SelectItem>
                    <SelectItem value='disabled'>禁用</SelectItem>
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

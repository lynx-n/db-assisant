import { useState } from 'react'
import { useForm } from 'react-hook-form'
import { zodResolver } from '@hookform/resolvers/zod'
import { KeyRound } from 'lucide-react'
import { toast } from 'sonner'
import { z } from 'zod'
import { updateUser, type UserRow } from '@/api/rbac'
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
import { FormDialog } from '@/components/form-dialog'

const schema = z.object({
  password: z.string().min(6, '密码至少 6 位'),
  confirm: z.string().min(6, '请再次输入'),
})

export function ResetPasswordDialog({
  user,
  onOpenChange,
}: {
  user: UserRow | null
  onOpenChange: (open: boolean) => void
}) {
  const [submitting, setSubmitting] = useState(false)
  const form = useForm<z.infer<typeof schema>>({
    resolver: zodResolver(schema),
    defaultValues: { password: '', confirm: '' },
  })

  async function onSubmit(values: z.infer<typeof schema>) {
    if (values.password !== values.confirm) {
      form.setError('confirm', { message: '两次输入不一致' })
      return
    }
    if (!user) return
    setSubmitting(true)
    try {
      await updateUser({ id: user.id, password: values.password })
      toast.success('密码已重置')
      form.reset()
      onOpenChange(false)
    } catch (error) {
      toast.error(error instanceof Error ? error.message : '重置失败')
    } finally {
      setSubmitting(false)
    }
  }

  return (
    <FormDialog
      open={!!user}
      onOpenChange={onOpenChange}
      title={`重置密码：${user?.username ?? ''}`}
      description='重置后请把新密码通过安全渠道告知用户。'
      icon={KeyRound}
      size='sm'
      footer={
        <>
          <Button type='button' variant='outline' onClick={() => onOpenChange(false)}>
            取消
          </Button>
          <Button type='submit' form='reset-pwd-form' disabled={submitting}>
            重置
          </Button>
        </>
      }
    >
      <Form {...form}>
        <form id='reset-pwd-form' onSubmit={form.handleSubmit(onSubmit)} className='grid gap-4'>
          <FormField
            control={form.control}
            name='password'
            render={({ field }) => (
              <FormItem>
                <FormLabel>新密码</FormLabel>
                <FormControl>
                  <Input type='password' autoComplete='new-password' {...field} />
                </FormControl>
                <FormMessage />
              </FormItem>
            )}
          />
          <FormField
            control={form.control}
            name='confirm'
            render={({ field }) => (
              <FormItem>
                <FormLabel>确认新密码</FormLabel>
                <FormControl>
                  <Input type='password' autoComplete='new-password' {...field} />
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

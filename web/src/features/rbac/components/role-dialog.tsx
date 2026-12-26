import { useState } from 'react'
import { useForm } from 'react-hook-form'
import { zodResolver } from '@hookform/resolvers/zod'
import { ShieldCheck } from 'lucide-react'
import { toast } from 'sonner'
import { z } from 'zod'
import { createRole, updateRole, type Role } from '@/api/rbac'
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
import { FormDialog } from '@/components/form-dialog'

const roleSchema = z.object({
  Name: z.string().trim().min(1, '请输入角色名称'),
  Code: z.string().trim().min(1, '请输入角色编码'),
  Scope: z.string().min(1),
  Description: z.string().optional(),
})

export function RoleDialog({
  open,
  onOpenChange,
  role,
  onSuccess,
}: {
  open: boolean
  onOpenChange: (open: boolean) => void
  role: Role | null
  onSuccess: () => void
}) {
  const [submitting, setSubmitting] = useState(false)
  const form = useForm<z.infer<typeof roleSchema>>({
    resolver: zodResolver(roleSchema),
    defaultValues: {
      Name: role?.name ?? '',
      Code: role?.code ?? '',
      Scope: role?.scope || 'organization',
      Description: role?.description ?? '',
    },
  })

  async function onSubmit(values: z.infer<typeof roleSchema>) {
    setSubmitting(true)
    try {
      if (role) {
        await updateRole({ Id: role.id, IsActive: role.isActive ?? 1, ...values })
        toast.success('角色已更新')
      } else {
        await createRole(values)
        toast.success('角色已创建')
      }
      onOpenChange(false)
      onSuccess()
    } catch (error) {
      toast.error(error instanceof Error ? error.message : '保存失败')
    } finally {
      setSubmitting(false)
    }
  }

  return (
    <FormDialog
      open={open}
      onOpenChange={onOpenChange}
      title={role ? '编辑角色' : '新建角色'}
      description='作用域决定这个角色能授予在组织还是项目上。'
      icon={ShieldCheck}
      size='sm'
      footer={
        <>
          <Button type='button' variant='outline' onClick={() => onOpenChange(false)}>
            取消
          </Button>
          <Button type='submit' form='role-form' disabled={submitting}>
            保存
          </Button>
        </>
      }
    >
      <Form {...form}>
        <form id='role-form' onSubmit={form.handleSubmit(onSubmit)} className='grid gap-4'>
          <FormField
            control={form.control}
            name='Name'
            render={({ field }) => (
              <FormItem>
                <FormLabel>名称</FormLabel>
                <FormControl>
                  <Input placeholder='如 项目开发者' {...field} />
                </FormControl>
                <FormMessage />
              </FormItem>
            )}
          />
          <FormField
            control={form.control}
            name='Code'
            render={({ field }) => (
              <FormItem>
                <FormLabel>编码</FormLabel>
                <FormControl>
                  <Input placeholder='如 project_developer' disabled={!!role} {...field} />
                </FormControl>
                <FormMessage />
              </FormItem>
            )}
          />
          <FormField
            control={form.control}
            name='Scope'
            render={({ field }) => (
              <FormItem>
                <FormLabel>作用域</FormLabel>
                <Select value={field.value} onValueChange={field.onChange}>
                  <FormControl>
                    <SelectTrigger className='w-full'>
                      <SelectValue />
                    </SelectTrigger>
                  </FormControl>
                  <SelectContent>
                    <SelectItem value='organization'>organization（组织）</SelectItem>
                    <SelectItem value='project'>project（项目）</SelectItem>
                  </SelectContent>
                </Select>
                <FormMessage />
              </FormItem>
            )}
          />
          <FormField
            control={form.control}
            name='Description'
            render={({ field }) => (
              <FormItem>
                <FormLabel>描述</FormLabel>
                <FormControl>
                  <Input placeholder='可选' {...field} />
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

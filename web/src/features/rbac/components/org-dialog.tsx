import { useEffect, useState } from 'react'
import { useForm } from 'react-hook-form'
import { zodResolver } from '@hookform/resolvers/zod'
import { Network } from 'lucide-react'
import { toast } from 'sonner'
import { z } from 'zod'
import {
  createOrganization,
  updateOrganization,
  type OrganizationInput,
} from '@/api/rbac'
import { listOrganizations, type Organization } from '@/api/project'
import { useAuthStore } from '@/stores/auth-store'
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
import { orgKindLabel } from '../scope'

const ORG_KINDS = ['group', 'company', 'department', 'team', 'business_unit']

const schema = z.object({
  Name: z.string().trim().min(1, '请输入名称'),
  Code: z.string().trim().min(1, '请输入编码'),
  OrgKind: z.string().optional(),
  ParentId: z.string().optional(),
  Description: z.string().optional(),
})

export function OrgDialog({
  open,
  onOpenChange,
  org,
  onSuccess,
}: {
  open: boolean
  onOpenChange: (open: boolean) => void
  org: Organization | null
  onSuccess: () => void
}) {
  const [submitting, setSubmitting] = useState(false)
  const [parents, setParents] = useState<Organization[]>([])
  const currentUserId = useAuthStore((s) => s.auth.user?.id)
  const form = useForm<z.infer<typeof schema>>({
    resolver: zodResolver(schema),
    defaultValues: {
      Name: org?.Name ?? '',
      Code: org?.Code ?? '',
      OrgKind: org?.OrgKind ?? 'department',
      ParentId:
        org?.ParentId && org.ParentId !== 9999 ? String(org.ParentId) : '',
      Description: org?.Description ?? '',
    },
  })

  useEffect(() => {
    const timer = setTimeout(async () => {
      try {
        const res = await listOrganizations({ Page: 1, PageSize: 200 })
        setParents(res.data ?? [])
      } catch {
        setParents([])
      }
    }, 0)
    return () => clearTimeout(timer)
  }, [])

  async function onSubmit(values: z.infer<typeof schema>) {
    setSubmitting(true)
    try {
      const payload: OrganizationInput = {
        Name: values.Name,
        Code: values.Code,
        OrgKind: values.OrgKind,
        ParentId: values.ParentId ? Number(values.ParentId) : undefined,
        Description: values.Description,
      }
      if (org) {
        await updateOrganization({ Id: org.Id, ...payload })
        toast.success('已更新')
      } else {
        await createOrganization({ ...payload, CreatorId: currentUserId ?? 0 })
        toast.success('已创建')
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
      title={org ? '编辑组织' : '新建组织'}
      description='不选上级即为顶级组织；组织可多层嵌套。'
      icon={Network}
      size='sm'
      footer={
        <>
          <Button type='button' variant='outline' onClick={() => onOpenChange(false)}>
            取消
          </Button>
          <Button type='submit' form='org-form' disabled={submitting}>
            保存
          </Button>
        </>
      }
    >
      <Form {...form}>
        <form id='org-form' onSubmit={form.handleSubmit(onSubmit)} className='grid gap-4'>
          <FormField
            control={form.control}
            name='Name'
            render={({ field }) => (
              <FormItem>
                <FormLabel>名称</FormLabel>
                <FormControl>
                  <Input placeholder='如 数据平台部' {...field} />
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
                  <Input placeholder='如 DEPT-DATA' disabled={!!org} {...field} />
                </FormControl>
                <FormMessage />
              </FormItem>
            )}
          />
          <FormField
            control={form.control}
            name='OrgKind'
            render={({ field }) => (
              <FormItem>
                <FormLabel>组织形态</FormLabel>
                <Select
                  value={field.value || 'department'}
                  onValueChange={field.onChange}
                >
                  <FormControl>
                    <SelectTrigger className='w-full'>
                      <SelectValue />
                    </SelectTrigger>
                  </FormControl>
                  <SelectContent>
                    {ORG_KINDS.map((k) => (
                      <SelectItem key={k} value={k}>
                        {orgKindLabel(k)}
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
            name='ParentId'
            render={({ field }) => (
              <FormItem>
                <FormLabel>上级</FormLabel>
                <Select
                  value={field.value || 'none'}
                  onValueChange={(v) => field.onChange(v === 'none' ? '' : v)}
                >
                  <FormControl>
                    <SelectTrigger className='w-full'>
                      <SelectValue placeholder='无（顶级组织）' />
                    </SelectTrigger>
                  </FormControl>
                  <SelectContent>
                    <SelectItem value='none'>无（顶级组织）</SelectItem>
                    {parents
                      .filter((p) => p.Id !== org?.Id)
                      .map((p) => (
                        <SelectItem key={p.Id} value={String(p.Id)}>
                          {p.Name}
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

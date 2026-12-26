import { useState } from 'react'
import { useForm } from 'react-hook-form'
import { zodResolver } from '@hookform/resolvers/zod'
import { FolderKanban } from 'lucide-react'
import { toast } from 'sonner'
import { z } from 'zod'
import {
  PROJECT_STATUS_LABEL,
  createProject,
  updateProject,
  type Organization,
  type Project,
} from '@/api/project'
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

const STATUS_OPTIONS = Object.entries(PROJECT_STATUS_LABEL).map(
  ([value, label]) => ({ value, label })
)

const projectSchema = z.object({
  Name: z.string().trim().min(1, '请输入项目名称'),
  Code: z.string().trim().min(1, '请输入项目编码'),
  OrganizationId: z.string().min(1, '请选择归属组织'),
  Status: z.string().min(1),
  Description: z.string().optional(),
  StartDate: z.string().optional(),
  EndDate: z.string().optional(),
})

export function ProjectDialog({
  open,
  onOpenChange,
  project,
  orgs,
  onSuccess,
}: {
  open: boolean
  onOpenChange: (open: boolean) => void
  project: Project | null
  orgs: Organization[]
  onSuccess: () => void
}) {
  const [submitting, setSubmitting] = useState(false)
  const form = useForm<z.infer<typeof projectSchema>>({
    resolver: zodResolver(projectSchema),
    defaultValues: {
      Name: project?.name ?? '',
      Code: project?.code ?? '',
      OrganizationId: project ? String(project.organizationId) : '',
      Status: project?.status ?? 'active',
      Description: project?.description ?? '',
      StartDate: project?.startDate?.slice(0, 10) ?? '',
      EndDate: project?.endDate?.slice(0, 10) ?? '',
    },
  })

  async function onSubmit(values: z.infer<typeof projectSchema>) {
    setSubmitting(true)
    try {
      if (project) {
        await updateProject({
          Id: project.id,
          Name: values.Name,
          OrganizationId: Number(values.OrganizationId),
          Status: values.Status,
          Description: values.Description,
          StartDate: values.StartDate || undefined,
          EndDate: values.EndDate || undefined,
        })
        toast.success('项目已更新')
      } else {
        await createProject({
          Name: values.Name,
          Code: values.Code,
          OrganizationId: Number(values.OrganizationId),
          Status: values.Status,
          Description: values.Description,
          StartDate: values.StartDate || undefined,
          EndDate: values.EndDate || undefined,
        })
        toast.success('项目已创建')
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
      title={project ? '编辑项目' : '新建项目'}
      description='项目归属一个组织，编码全局唯一；状态用于归档管理。'
      icon={FolderKanban}
      size='md'
    >
        <Form {...form}>
          <form
            onSubmit={form.handleSubmit(onSubmit)}
            className='grid gap-3 sm:grid-cols-2'
          >
            <FormField
              control={form.control}
              name='Name'
              render={({ field }) => (
                <FormItem>
                  <FormLabel>名称</FormLabel>
                  <FormControl>
                    <Input placeholder='如 订单中台' {...field} />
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
                    <Input
                      placeholder='如 PRJ-ORDER'
                      disabled={!!project}
                      {...field}
                    />
                  </FormControl>
                  <FormMessage />
                </FormItem>
              )}
            />
            <FormField
              control={form.control}
              name='OrganizationId'
              render={({ field }) => (
                <FormItem>
                  <FormLabel>归属组织</FormLabel>
                  <Select value={field.value} onValueChange={field.onChange}>
                    <FormControl>
                      <SelectTrigger className='w-full'>
                        <SelectValue placeholder='选择组织' />
                      </SelectTrigger>
                    </FormControl>
                    <SelectContent>
                      {orgs.map((o) => (
                        <SelectItem key={o.Id} value={String(o.Id)}>
                          {o.Name} · {orgKindLabel(o.OrgKind)}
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
              name='Status'
              render={({ field }) => (
                <FormItem>
                  <FormLabel>状态</FormLabel>
                  <Select value={field.value} onValueChange={field.onChange}>
                    <FormControl>
                      <SelectTrigger className='w-full'>
                        <SelectValue />
                      </SelectTrigger>
                    </FormControl>
                    <SelectContent>
                      {STATUS_OPTIONS.map((o) => (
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
              name='StartDate'
              render={({ field }) => (
                <FormItem>
                  <FormLabel>开始日期</FormLabel>
                  <FormControl>
                    <Input type='date' {...field} />
                  </FormControl>
                  <FormMessage />
                </FormItem>
              )}
            />
            <FormField
              control={form.control}
              name='EndDate'
              render={({ field }) => (
                <FormItem>
                  <FormLabel>结束日期</FormLabel>
                  <FormControl>
                    <Input type='date' {...field} />
                  </FormControl>
                  <FormMessage />
                </FormItem>
              )}
            />
            <FormField
              control={form.control}
              name='Description'
              render={({ field }) => (
                <FormItem >
                  <FormLabel>描述</FormLabel>
                  <FormControl>
                    <Input placeholder='可选' {...field} />
                  </FormControl>
                  <FormMessage />
                </FormItem>
              )}
            />
            <div className='mt-4 flex justify-end gap-2'>
              <Button
                type='button'
                variant='outline'
                onClick={() => onOpenChange(false)}
              >
                取消
              </Button>
              <Button type='submit' disabled={submitting}>
                保存
              </Button>
            </div>
          </form>
        </Form>
      </FormDialog>

  )
}

import { ShieldCheck } from 'lucide-react'
import { FormDialog } from '@/components/form-dialog'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Label } from '@/components/ui/label'
import { Separator } from '@/components/ui/separator'
import type { AccountPrivileges } from '../api'

export function AccountPrivilegesDialog({
  open,
  privileges,
  onOpenChange,
}: {
  open: boolean
  privileges: AccountPrivileges | null
  onOpenChange: (open: boolean) => void
}) {
  return (
    <FormDialog
      open={open}
      onOpenChange={onOpenChange}
      title='账号权限'
      description='只读展示当前账号已授予的权限。'
      icon={ShieldCheck}
      size='md'
      footer={<Button onClick={() => onOpenChange(false)}>关闭</Button>}
    >
      <div className='space-y-4'>
        <div>
          <Label className='text-xs text-muted-foreground'>全局权限</Label>
          <div className='mt-2 flex flex-wrap gap-1'>
            {privileges?.globalPrivileges?.length ? (
              privileges.globalPrivileges.map((p) => (
                <Badge key={p} variant='secondary'>
                  {p}
                </Badge>
              ))
            ) : (
              <span className='text-sm text-muted-foreground'>无全局权限</span>
            )}
          </div>
        </div>
        <Separator />
        <div>
          <Label className='text-xs text-muted-foreground'>Schema 权限</Label>
          <div className='mt-2 flex flex-wrap gap-1'>
            {privileges?.schemaPrivileges?.length ? (
              privileges.schemaPrivileges.map((p) => (
                <Badge key={p} variant='outline'>
                  {p}
                </Badge>
              ))
            ) : (
              <span className='text-sm text-muted-foreground'>无 Schema 权限</span>
            )}
          </div>
        </div>
      </div>
    </FormDialog>
  )
}

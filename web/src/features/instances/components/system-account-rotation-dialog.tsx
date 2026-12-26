import { useState } from 'react'
import { TimerReset } from 'lucide-react'
import { toast } from 'sonner'
import { FormDialog } from '@/components/form-dialog'
import { Button } from '@/components/ui/button'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { fmtDateTime } from '@/lib/format'
import { updateAccountRotation, type Account } from '../api'

const ROTATION_OPTIONS = [
  { value: 1, label: '1 个月' },
  { value: 3, label: '3 个月' },
  { value: 6, label: '6 个月' },
  { value: 12, label: '1 年' },
  { value: 24, label: '2 年' },
  { value: 36, label: '3 年' },
]

export function SystemAccountRotationDialog({
  account,
  onOpenChange,
  onSuccess,
}: {
  account: Account
  onOpenChange: (open: boolean) => void
  onSuccess: () => void
}) {
  const [months, setMonths] = useState(account.passwordRotationMonths || 6)
  const [submitting, setSubmitting] = useState(false)

  async function save() {
    setSubmitting(true)
    try {
      await updateAccountRotation({ id: account.id, rotationMonths: months })
      toast.success('改密策略已更新')
      onOpenChange(false)
      onSuccess()
    } catch (error) {
      toast.error(error instanceof Error ? error.message : '更新失败')
    } finally {
      setSubmitting(false)
    }
  }

  return (
    <FormDialog
      open
      onOpenChange={onOpenChange}
      title='系统账号改密策略'
      description={`${account.username}@${account.host} · 到期后后台自动修改密码，平台同步更新存储密码。`}
      icon={TimerReset}
      size='sm'
      footer={
        <>
          <Button variant='outline' onClick={() => onOpenChange(false)}>
            取消
          </Button>
          <Button onClick={() => void save()} disabled={submitting}>
            {submitting ? '保存中…' : '保存'}
          </Button>
        </>
      }
    >
      <div className='grid gap-4'>
        <div>
          <p className='mb-2 text-sm font-medium'>轮换周期</p>
          <Select
            value={String(months)}
            onValueChange={(value) => setMonths(Number(value))}
          >
            <SelectTrigger className='w-full'>
              <SelectValue />
            </SelectTrigger>
            <SelectContent>
              {ROTATION_OPTIONS.map((option) => (
                <SelectItem key={option.value} value={String(option.value)}>
                  {option.label}
                </SelectItem>
              ))}
            </SelectContent>
          </Select>
          <p className='mt-2 text-xs text-muted-foreground'>
            下次改密 = 最近一次密码修改时间 + 轮换周期。
          </p>
        </div>
        <div className='grid grid-cols-2 gap-3 text-xs'>
          <div>
            <p className='text-muted-foreground'>上次改密</p>
            <p className='mt-1 font-mono'>
              {account.passwordUpdatedAt
                ? fmtDateTime(account.passwordUpdatedAt)
                : '—'}
            </p>
          </div>
          <div>
            <p className='text-muted-foreground'>下次改密</p>
            <p className='mt-1 font-mono'>
              {account.passwordNextRotationAt
                ? fmtDateTime(account.passwordNextRotationAt)
                : '—'}
            </p>
          </div>
        </div>
        {account.rotationError && (
          <p className='rounded-md border border-destructive/30 bg-destructive/5 p-2 text-xs text-destructive'>
            最近一次自动改密失败：{account.rotationError}
          </p>
        )}
      </div>
    </FormDialog>
  )
}

import { Copy, KeyRound } from 'lucide-react'
import { toast } from 'sonner'
import { FormDialog } from '@/components/form-dialog'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'

export function AccountPasswordDialog({
  password,
  onClose,
}: {
  password: string
  onClose: () => void
}) {
  async function copy() {
    try {
      await navigator.clipboard.writeText(password)
      toast.success('密码已复制')
    } catch {
      toast.error('复制失败，请手动选择复制')
    }
  }

  return (
    <FormDialog
      open={!!password}
      onOpenChange={(open) => !open && onClose()}
      title='账号已创建'
      description='密码只展示一次，请立即保存或交给使用方。'
      icon={KeyRound}
      size='sm'
      footer={<Button onClick={onClose}>我已保存</Button>}
    >
      <div className='flex items-center gap-2'>
        <Input readOnly value={password} className='font-mono' />
        <Button type='button' variant='outline' size='icon' onClick={() => void copy()}>
          <Copy className='size-4' />
        </Button>
      </div>
    </FormDialog>
  )
}

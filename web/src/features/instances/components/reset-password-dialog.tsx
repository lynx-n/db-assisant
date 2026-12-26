import { useEffect, useState } from 'react'
import { Check, Copy, KeyRound, RefreshCw } from 'lucide-react'
import { toast } from 'sonner'
import { FormDialog } from '@/components/form-dialog'
import { Button } from '@/components/ui/button'
import { cn } from '@/lib/utils'
import {
  getInstanceOperation,
  submitInstanceOperation,
  type Instance,
} from '../api'

const UPPER = 'ABCDEFGHJKLMNPQRSTUVWXYZ'
const LOWER = 'abcdefghijkmnopqrstuvwxyz'
const DIGIT = '23456789'
const SYMBOL = '!@#$%^&*'
const ALL = UPPER + LOWER + DIGIT + SYMBOL
const LENGTH = 20

/** 生成满足后端校验（8–64 位、无控制字符）的随机密码 */
function generatePassword() {
  const pick = (chars: string) => {
    const buf = new Uint32Array(1)
    crypto.getRandomValues(buf)
    return chars[buf[0] % chars.length]
  }
  const required = [pick(UPPER), pick(LOWER), pick(DIGIT), pick(SYMBOL)]
  const rest = Array.from({ length: LENGTH - required.length }, () => pick(ALL))
  const chars = [...required, ...rest]
  // Fisher–Yates，避免必选字符固定在前四位
  for (let i = chars.length - 1; i > 0; i--) {
    const buf = new Uint32Array(1)
    crypto.getRandomValues(buf)
    const j = buf[0] % (i + 1)
    ;[chars[i], chars[j]] = [chars[j], chars[i]]
  }
  return chars.join('')
}

/**
 * 重置 root 密码：系统生成密码，只在这里展示一次，用户不需要输入。
 * 关闭后无法再次查看，只能重新生成并重置。
 */
export function ResetPasswordDialog({
  open,
  onOpenChange,
  instance,
  onSettled,
}: {
  open: boolean
  onOpenChange: (open: boolean) => void
  instance: Instance
  onSettled: () => void
}) {
  const [password, setPassword] = useState('')
  const [submitting, setSubmitting] = useState(false)
  const [submitted, setSubmitted] = useState(false)
  const [copied, setCopied] = useState(false)

  useEffect(() => {
    if (!open) return
    // 延迟一帧再生成，避免在 effect 内同步 setState
    const timer = setTimeout(() => {
      setPassword(generatePassword())
      setSubmitted(false)
      setCopied(false)
    }, 0)
    return () => clearTimeout(timer)
  }, [open])

  async function submit() {
    setSubmitting(true)
    try {
      const op = await submitInstanceOperation(instance.instanceId, {
        type: 'reset_root_password',
        password,
      })
      setSubmitted(true)
      toast.success('密码重置已提交，请在关闭前保存新密码')
      void poll(op.operationId)
    } catch (error) {
      toast.error(error instanceof Error ? error.message : '提交失败')
    } finally {
      setSubmitting(false)
    }
  }

  async function poll(operationId: string) {
    const timer = window.setInterval(async () => {
      try {
        const next = await getInstanceOperation(operationId)
        if (next.status === 'SUCCEEDED') {
          window.clearInterval(timer)
          toast.success(next.message || '密码已重置')
          onSettled()
        } else if (next.status === 'FAILED') {
          window.clearInterval(timer)
          toast.error(next.error || '密码重置失败')
        }
      } catch {
        // 下次继续
      }
    }, 2000)
  }

  async function copy() {
    try {
      await navigator.clipboard.writeText(password)
      setCopied(true)
      toast.success('已复制')
      setTimeout(() => setCopied(false), 1500)
    } catch {
      toast.error('复制失败')
    }
  }

  return (
    <FormDialog
      open={open}
      onOpenChange={(next) => {
        if (!next) {
          // 关闭即丢弃，保证"只展示一次"
          setPassword('')
          setSubmitted(false)
        }
        onOpenChange(next)
      }}
      title='重置 root 密码'
      description='系统自动生成新密码，关闭后将无法再次查看，请先复制保存。'
      icon={KeyRound}
      size='sm'
      footer={
        submitted ? (
          <Button onClick={() => onOpenChange(false)}>我已保存，关闭</Button>
        ) : (
          <>
            <Button
              type='button'
              variant='outline'
              onClick={() => setPassword(generatePassword())}
              disabled={submitting}
            >
              <RefreshCw /> 换一个
            </Button>
            <Button onClick={() => void submit()} disabled={submitting || !password}>
              {submitting ? '提交中…' : '提交重置'}
            </Button>
          </>
        )
      }
    >
      <div className='grid gap-3'>
        <div className='rounded-md border bg-muted/40 p-3'>
          <p className='text-[11px] text-muted-foreground'>
            {submitted ? '新密码（已提交，仅显示这一次）' : '新密码（提交后生效）'}
          </p>
          <div className='mt-1 flex items-center gap-2'>
            <code className='min-w-0 flex-1 font-mono text-sm break-all'>
              {password}
            </code>
            <Button
              type='button'
              size='sm'
              variant='outline'
              className='shrink-0'
              onClick={() => void copy()}
              disabled={!password}
            >
              {copied ? <Check /> : <Copy />} 复制
            </Button>
          </div>
        </div>
        <p
          className={cn(
            'text-xs',
            submitted ? 'font-medium text-emerald-600' : 'text-muted-foreground'
          )}
        >
          {submitted
            ? '任务已提交，云端执行完成后旧密码立即失效。'
            : '提交后旧密码立即失效，应用侧需要同步更新连接配置。'}
        </p>
      </div>
    </FormDialog>
  )
}

import { useCallback, useRef, useState } from 'react'
import { toast } from 'sonner'
import {
  getInstanceOperation,
  submitInstanceOperation,
  type InstanceOperationInput,
} from '../api'

/**
 * 直接执行运维操作（不弹运维面板）：
 * 提交 → toast 已提交 → 后台轮询 → 终态再 toast 一次 → 回调刷新。
 */
export function useOperationRunner(instanceId: string, onSettled?: () => void) {
  const [runningType, setRunningType] = useState<string | null>(null)
  const timers = useRef<number[]>([])

  const poll = useCallback(
    (operationId: string, label: string) => {
      const timer = window.setInterval(async () => {
        try {
          const next = await getInstanceOperation(operationId)
          if (next.status === 'SUCCEEDED') {
            window.clearInterval(timer)
            setRunningType(null)
            toast.success(next.message || `${label} 执行成功`)
            onSettled?.()
          } else if (next.status === 'FAILED') {
            window.clearInterval(timer)
            setRunningType(null)
            toast.error(next.error || `${label} 执行失败`)
            onSettled?.()
          }
        } catch {
          // 下次轮询继续
        }
      }, 2000)
      timers.current.push(timer)
    },
    [onSettled]
  )

  const run = useCallback(
    async (body: InstanceOperationInput) => {
      try {
        setRunningType(body.type)
        const op = await submitInstanceOperation(instanceId, body)
        toast.success('操作已提交，后台执行中')
        poll(op.operationId, body.type)
      } catch (error) {
        setRunningType(null)
        toast.error(error instanceof Error ? error.message : '提交失败')
      }
    },
    [instanceId, poll]
  )

  return { run, runningType, busy: runningType !== null }
}

import { useCallback, useEffect, useRef, useState } from 'react'
import { listProvisionTasks, type ProvisionTaskSummary } from '../api'
import { useProjectStore } from '@/stores/project-store'

/**
 * 后台创建任务监控。
 *
 * - 首次加载和手动 refresh 拉取 active 任务
 * - 有 active 任务时每 5 秒轮询
 * - 任务数量减少（有任务结束）时延迟回调，让 Persist 先落库再刷新实例列表
 */
export function useProvisionTasks(onTasksSettled: () => void) {
  const [tasks, setTasks] = useState<ProvisionTaskSummary[]>([])
  const previousCountRef = useRef(0)
  const projectId = useProjectStore((state) => state.project.current?.Id ?? 0)
  const onTasksSettledRef = useRef(onTasksSettled)

  useEffect(() => {
    onTasksSettledRef.current = onTasksSettled
  })

  const refresh = useCallback(async () => {
    try {
      setTasks(await listProvisionTasks({ status: 'active', limit: 20 }))
    } catch {
      // 后台轮询失败不打扰用户；下一次会自动重试。
    }
  }, [])

  useEffect(() => {
    const timer = window.setTimeout(() => void refresh(), 0)
    return () => window.clearTimeout(timer)
  }, [refresh, projectId])

  useEffect(() => {
    if (tasks.length === 0) return
    const timer = window.setInterval(() => void refresh(), 5000)
    return () => window.clearInterval(timer)
  }, [tasks.length, refresh])

  useEffect(() => {
    const previous = previousCountRef.current
    previousCountRef.current = tasks.length
    if (tasks.length < previous) {
      const timer = window.setTimeout(() => onTasksSettledRef.current(), 600)
      return () => window.clearTimeout(timer)
    }
  }, [tasks.length])

  return { tasks, refresh }
}

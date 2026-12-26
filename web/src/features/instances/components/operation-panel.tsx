import { useState } from 'react'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import type { Instance, InstanceOperationInput, InstanceOperationType } from '../api'

const BACKUP_METHODS = [
  { value: 'physical', label: '物理备份' },
  { value: 'logical', label: '逻辑备份' },
  { value: 'snapshot', label: '快照备份' },
]

const SLAVES = [
  { value: 'first', label: '第一备机' },
  { value: 'second', label: '第二备机' },
  { value: 'third', label: '第三备机' },
]

/**
 * 参数化运维操作的内联面板（不弹窗）：
 * 变配、重置密码、改名、安全组、备份、主从倒换。
 */
export function OperationPanel({
  type,
  instance,
  initialDstSlave,
  onCancel,
  onSubmit,
}: {
  type: InstanceOperationType
  instance: Instance
  /** 从某个从节点点「从升主」时预选备机 */
  initialDstSlave?: string
  onCancel: () => void
  onSubmit: (body: InstanceOperationInput) => void
}) {
  const [cpu, setCpu] = useState(instance.cpu ?? 2)
  const [memoryGB, setMemoryGB] = useState(instance.memory ?? 4)
  const [storageGB, setStorageGB] = useState(instance.storageGb ?? 100)
  const [password, setPassword] = useState('')
  const [passwordConfirm, setPasswordConfirm] = useState('')
  const [instanceName, setInstanceName] = useState(instance.instanceName ?? '')
  const [securityGroups, setSecurityGroups] = useState(
    instance.securityGroupId ?? ''
  )
  const [backupMethod, setBackupMethod] = useState('physical')
  const [backupName, setBackupName] = useState('')
  const [dstSlave, setDstSlave] = useState(initialDstSlave ?? 'first')
  const [error, setError] = useState('')

  function submit() {
    setError('')
    const body: InstanceOperationInput = { type }
    if (type === 'scale') {
      if (!cpu || !memoryGB || !storageGB) return setError('请填写完整规格')
      if (instance.storageGb && storageGB < instance.storageGb) {
        return setError('磁盘不支持缩容')
      }
      body.cpu = cpu
      body.memoryMB = memoryGB * 1024
      body.storageGB = storageGB
    }
    if (type === 'reset_root_password') {
      if (password.length < 8) return setError('密码至少 8 位')
      if (password !== passwordConfirm) return setError('两次输入不一致')
      body.password = password
    }
    if (type === 'rename') {
      if (!instanceName.trim()) return setError('实例名不能为空')
      body.instanceName = instanceName.trim()
    }
    if (type === 'security_groups') {
      const ids = securityGroups
        .split(/[,，\s]+/)
        .map((s) => s.trim())
        .filter(Boolean)
      const invalid = ids.find((id) => !id.startsWith('sg-'))
      if (invalid) return setError(`安全组 ID 必须以 sg- 开头：${invalid}`)
      body.securityGroupIds = ids
    }
    if (type === 'backup') {
      body.backupMethod = backupMethod
      if (backupName.trim()) body.backupName = backupName.trim()
    }
    if (type === 'switch_master_slave') body.dstSlave = dstSlave
    onSubmit(body)
  }

  return (
    <div className='rounded-lg border bg-card p-3'>
      <div className='flex items-center justify-between gap-2'>
        <p className='text-sm font-medium'>参数</p>
        <span className='text-[11px] text-muted-foreground'>
          提交后在后台执行，结果会在右上角提示
        </span>
      </div>

      <div className='mt-3 grid gap-3 sm:grid-cols-3'>
        {type === 'scale' && (
          <>
            <Field label='CPU（核）'>
              <Input
                type='number'
                value={cpu}
                onChange={(e) => setCpu(e.target.valueAsNumber)}
              />
            </Field>
            <Field label='内存（GB）'>
              <Input
                type='number'
                value={memoryGB}
                onChange={(e) => setMemoryGB(e.target.valueAsNumber)}
              />
            </Field>
            <Field label='磁盘（GB）'>
              <Input
                type='number'
                step={10}
                value={storageGB}
                onChange={(e) => setStorageGB(e.target.valueAsNumber)}
              />
            </Field>
          </>
        )}

        {type === 'reset_root_password' && (
          <>
            <Field label='新密码'>
              <Input
                type='password'
                value={password}
                onChange={(e) => setPassword(e.target.value)}
              />
            </Field>
            <Field label='确认新密码'>
              <Input
                type='password'
                value={passwordConfirm}
                onChange={(e) => setPasswordConfirm(e.target.value)}
              />
            </Field>
          </>
        )}

        {type === 'rename' && (
          <Field label='新实例名' className='sm:col-span-2'>
            <Input
              value={instanceName}
              onChange={(e) => setInstanceName(e.target.value)}
            />
          </Field>
        )}

        {type === 'security_groups' && (
          <Field label='安全组 ID（逗号分隔）' className='sm:col-span-2'>
            <Input
              value={securityGroups}
              onChange={(e) => setSecurityGroups(e.target.value)}
            />
          </Field>
        )}

        {type === 'backup' && (
          <>
            <Field label='备份方式'>
              <Select value={backupMethod} onValueChange={setBackupMethod}>
                <SelectTrigger className='w-full'>
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  {BACKUP_METHODS.map((o) => (
                    <SelectItem key={o.value} value={o.value}>
                      {o.label}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
            </Field>
            <Field label='备份名称（可选）' className='sm:col-span-2'>
              <Input
                value={backupName}
                onChange={(e) => setBackupName(e.target.value)}
                placeholder='留空由云端生成'
              />
            </Field>
          </>
        )}

        {type === 'switch_master_slave' && (
          <Field label='目标备机'>
            <Select value={dstSlave} onValueChange={setDstSlave}>
              <SelectTrigger className='w-full'>
                <SelectValue />
              </SelectTrigger>
              <SelectContent>
                {SLAVES.map((o) => (
                  <SelectItem key={o.value} value={o.value}>
                    {o.label}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
          </Field>
        )}
      </div>

      {error && <p className='mt-2 text-xs text-destructive'>{error}</p>}

      <div className='mt-3 flex justify-end gap-2'>
        <Button size='sm' variant='outline' onClick={onCancel}>
          取消
        </Button>
        <Button size='sm' onClick={submit}>
          提交
        </Button>
      </div>
    </div>
  )
}

function Field({
  label,
  className,
  children,
}: {
  label: string
  className?: string
  children: React.ReactNode
}) {
  return (
    <div className={className}>
      <Label className='text-xs text-muted-foreground'>{label}</Label>
      <div className='mt-1'>{children}</div>
    </div>
  )
}

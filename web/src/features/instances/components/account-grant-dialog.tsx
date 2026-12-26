import { useEffect, useState } from 'react'
import { Loader2, ShieldCheck } from 'lucide-react'
import { toast } from 'sonner'
import { FormDialog } from '@/components/form-dialog'
import { Button } from '@/components/ui/button'
import { Checkbox } from '@/components/ui/checkbox'
import { Label } from '@/components/ui/label'
import { Separator } from '@/components/ui/separator'
import {
  getAccountPrivileges,
  grantAccountPrivileges,
  type Account,
} from '../api'

const GLOBAL_PRIVILEGES = [
  'SELECT',
  'INSERT',
  'UPDATE',
  'DELETE',
  'CREATE',
  'DROP',
  'ALTER',
  'INDEX',
  'CREATE VIEW',
  'SHOW VIEW',
  'CREATE ROUTINE',
  'ALTER ROUTINE',
  'EVENT',
  'TRIGGER',
  'PROCESS',
  'GRANT OPTION',
]

const READ_ONLY_GLOBAL_PRIVILEGES = ['SELECT', 'PROCESS']
const READ_ONLY_SCHEMA_PRIVILEGES = ['SELECT', 'SHOW VIEW']

const SCHEMA_PRIVILEGES = [
  'SELECT',
  'INSERT',
  'UPDATE',
  'DELETE',
  'CREATE',
  'DROP',
  'ALTER',
  'INDEX',
  'CREATE VIEW',
  'SHOW VIEW',
  'CREATE ROUTINE',
  'ALTER ROUTINE',
  'EVENT',
  'TRIGGER',
]

export function AccountGrantDialog({
  account,
  instanceId,
  onOpenChange,
  onSuccess,
}: {
  account: Account | null
  instanceId: string
  onOpenChange: (open: boolean) => void
  onSuccess: () => void
}) {
  const [globalPrivileges, setGlobalPrivileges] = useState<string[]>([])
  const [schemaPrivileges, setSchemaPrivileges] = useState<string[]>([])
  const [submitting, setSubmitting] = useState(false)
  const [loading, setLoading] = useState(!!account)
  const readOnly = account?.accountType === 'business_r'
  const globalOptions = readOnly
    ? GLOBAL_PRIVILEGES.filter((p) => READ_ONLY_GLOBAL_PRIVILEGES.includes(p))
    : GLOBAL_PRIVILEGES
  const schemaOptions = readOnly
    ? SCHEMA_PRIVILEGES.filter((p) => READ_ONLY_SCHEMA_PRIVILEGES.includes(p))
    : SCHEMA_PRIVILEGES

  useEffect(() => {
    if (!account) return
    getAccountPrivileges({
      instanceId,
      username: account.username,
      host: account.host,
      schemaName: account.schemaName,
    })
      .then((p) => {
        const global = p.globalPrivileges ?? []
        const schema = p.schemaPrivileges ?? []
        setGlobalPrivileges(
          readOnly
            ? global.filter((item) => READ_ONLY_GLOBAL_PRIVILEGES.includes(item))
            : global
        )
        setSchemaPrivileges(
          readOnly
            ? schema.filter((item) => READ_ONLY_SCHEMA_PRIVILEGES.includes(item))
            : schema
        )
      })
      .catch(() => {
        setGlobalPrivileges([])
        setSchemaPrivileges([])
      })
      .finally(() => setLoading(false))
  }, [account, instanceId, readOnly])

  function toggle(
    list: string[],
    setList: (value: string[]) => void,
    value: string
  ) {
    setList(
      list.includes(value) ? list.filter((item) => item !== value) : [...list, value]
    )
  }

  async function submit() {
    if (!account) return
    setSubmitting(true)
    try {
      await grantAccountPrivileges({
        instanceId,
        username: account.username,
        host: account.host,
        schemaName: account.schemaName,
        globalPrivileges: readOnly
          ? globalPrivileges.filter((item) =>
              READ_ONLY_GLOBAL_PRIVILEGES.includes(item)
            )
          : globalPrivileges,
        schemaPrivileges: readOnly
          ? schemaPrivileges.filter((item) =>
              READ_ONLY_SCHEMA_PRIVILEGES.includes(item)
            )
          : schemaPrivileges,
      })
      toast.success('授权成功')
      onOpenChange(false)
      onSuccess()
    } catch (error) {
      toast.error(error instanceof Error ? error.message : '授权失败')
    } finally {
      setSubmitting(false)
    }
  }

  return (
    <FormDialog
      open={!!account}
      onOpenChange={onOpenChange}
      title={`${account?.username ?? ''} - 权限授权`}
      description='提交后覆盖该账号当前权限；请按最小权限原则勾选。'
      icon={ShieldCheck}
      size='lg'
      footer={
        <>
          <Button variant='outline' onClick={() => onOpenChange(false)}>
            取消
          </Button>
          <Button
            onClick={() => void submit()}
            disabled={submitting || loading}
          >
            {loading ? (
              <>
                <Loader2 className='animate-spin' /> 加载中
              </>
            ) : (
              '提交'
            )}
          </Button>
        </>
      }
    >
      <div className='space-y-4'>
        {loading && (
          <p className='flex items-center gap-2 text-sm text-muted-foreground'>
            <Loader2 className='size-4 animate-spin' /> 正在加载当前权限…
          </p>
        )}
        {readOnly && (
          <div className='rounded-md border border-amber-500/30 bg-amber-500/5 p-3 text-xs text-amber-800 dark:text-amber-300'>
            业务只读账号仅允许只读权限：全局 SELECT / PROCESS，Schema SELECT / SHOW VIEW。
          </div>
        )}
        <div>
          <Label className='text-xs text-muted-foreground'>全局权限</Label>
          <div className='mt-2 grid grid-cols-2 gap-1 sm:grid-cols-3'>
            {globalOptions.map((privilege) => (
              <label
                key={privilege}
                className='flex cursor-pointer items-center gap-2 text-sm'
              >
                <Checkbox
                  checked={globalPrivileges.includes(privilege)}
                  disabled={loading}
                  onCheckedChange={() =>
                    toggle(globalPrivileges, setGlobalPrivileges, privilege)
                  }
                />
                {privilege}
              </label>
            ))}
          </div>
        </div>
        <Separator />
        <div>
          <Label className='text-xs text-muted-foreground'>
            Schema 权限
            {account?.schemaName ? `（${account.schemaName}）` : ''}
          </Label>
          {account?.schemaName ? (
            <div className='mt-2 grid grid-cols-2 gap-1 sm:grid-cols-3'>
              {schemaOptions.map((privilege) => (
                <label
                  key={privilege}
                  className='flex cursor-pointer items-center gap-2 text-sm'
                >
                  <Checkbox
                    checked={schemaPrivileges.includes(privilege)}
                    disabled={loading}
                    onCheckedChange={() =>
                      toggle(
                        schemaPrivileges,
                        setSchemaPrivileges,
                        privilege
                      )
                    }
                  />
                  {privilege}
                </label>
              ))}
            </div>
          ) : (
            <p className='mt-2 text-sm text-muted-foreground'>
              该账号没有归属 Schema，只能授予全局权限。
            </p>
          )}
        </div>
      </div>
    </FormDialog>
  )
}

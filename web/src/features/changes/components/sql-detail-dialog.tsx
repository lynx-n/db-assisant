import { Copy, FileCode } from 'lucide-react'
import { toast } from 'sonner'
import { fmtDateTime } from '@/lib/format'
import { Button } from '@/components/ui/button'
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs'
import { FormDialog } from '@/components/form-dialog'
import { SQL_TYPE_LABEL, type AuditTaskDetail } from '../api'
import { AuditStatusBadge, ExecStatusBadge, RiskBadge } from './badges'

export type SqlDetailTab = 'sql' | 'audit' | 'execution'
export type SqlDetailMode = 'audit' | 'execution'

export function SqlDetailDialog({
  open,
  onOpenChange,
  detail,
  mode,
  tab,
  onTabChange,
}: {
  open: boolean
  onOpenChange: (open: boolean) => void
  detail: AuditTaskDetail | null
  mode: SqlDetailMode
  tab: SqlDetailTab
  onTabChange: (tab: SqlDetailTab) => void
}) {
  function copySql() {
    if (!detail) return
    void navigator.clipboard
      .writeText(detail.statement)
      .then(() => toast.success('SQL 已复制'))
      .catch(() => toast.error('复制失败'))
  }

  return (
    <FormDialog
      open={open}
      onOpenChange={onOpenChange}
      title='SQL 详情'
      description={
        mode === 'execution'
          ? '查看 SQL 语句、审核结果和执行结果'
          : '查看 SQL 语句和审核结果'
      }
      icon={FileCode}
      size='xl'
      footer={<Button onClick={() => onOpenChange(false)}>关闭</Button>}
    >
      {detail && (
        <Tabs
          value={tab}
          onValueChange={(value) => onTabChange(value as SqlDetailTab)}
        >
          <TabsList className='w-full'>
            <TabsTrigger value='sql'>SQL 语句</TabsTrigger>
            <TabsTrigger value='audit'>审核结果</TabsTrigger>
            {mode === 'execution' && (
              <TabsTrigger value='execution'>执行结果</TabsTrigger>
            )}
          </TabsList>

          <TabsContent value='sql' className='space-y-3 pt-2'>
            <div className='flex flex-wrap items-center gap-2 text-xs'>
              <span className='rounded border px-2 py-1 text-muted-foreground'>
                {SQL_TYPE_LABEL[detail.sqlType ?? ''] ?? detail.sqlType ?? '—'}
              </span>
              {detail.tableName && (
                <span className='text-muted-foreground'>
                  表{' '}
                  <span className='font-mono text-foreground'>
                    {detail.tableName}
                  </span>
                </span>
              )}
              {detail.databaseName && (
                <span className='text-muted-foreground'>
                  数据库{' '}
                  <span className='font-mono text-foreground'>
                    {detail.databaseName}
                  </span>
                </span>
              )}
              <RiskBadge level={detail.riskLevel} />
            </div>
            <div className='flex justify-end'>
              <Button variant='outline' size='sm' onClick={copySql}>
                <Copy /> 复制 SQL
              </Button>
            </div>
            <pre className='max-h-100 overflow-auto rounded-md bg-muted p-3 font-mono text-xs whitespace-pre-wrap'>
              {detail.statement || '—'}
            </pre>
          </TabsContent>

          <TabsContent value='audit' className='space-y-3 pt-2'>
            <div className='flex flex-wrap items-center gap-2 text-xs'>
              <AuditStatusBadge status={detail.auditStatus} />
              <RiskBadge level={detail.riskLevel} />
              {detail.auditedBy && (
                <span className='text-muted-foreground'>
                  审核人：{detail.auditedBy}
                </span>
              )}
              {detail.auditedTime && (
                <span className='text-muted-foreground'>
                  审核时间：{fmtDateTime(detail.auditedTime)}
                </span>
              )}
            </div>
            <pre className='max-h-100 overflow-auto rounded-md bg-muted p-3 font-mono text-xs whitespace-pre-wrap'>
              {detail.auditResult ||
                (detail.auditStatus === 'PENDING'
                  ? '尚未审核'
                  : '未命中审核规则')}
            </pre>
          </TabsContent>

          {mode === 'execution' && (
            <TabsContent value='execution' className='space-y-3 pt-2'>
              <div className='flex flex-wrap items-center gap-2 text-xs'>
                <ExecStatusBadge status={detail.executionStatus} />
                <span className='text-muted-foreground'>
                  执行任务：
                  <span className='font-mono text-foreground'>
                    {detail.executionTaskId || '—'}
                  </span>
                </span>
              </div>
              <dl className='grid gap-3 text-xs sm:grid-cols-2'>
                <div>
                  <dt className='text-muted-foreground'>执行人</dt>
                  <dd className='mt-1'>{detail.executedBy || '—'}</dd>
                </div>
                <div>
                  <dt className='text-muted-foreground'>执行时间</dt>
                  <dd className='mt-1'>{fmtDateTime(detail.executedTime)}</dd>
                </div>
                <div>
                  <dt className='text-muted-foreground'>耗时</dt>
                  <dd className='mt-1'>
                    {detail.executionTime != null
                      ? `${detail.executionTime} ms`
                      : '—'}
                  </dd>
                </div>
              </dl>
              <pre className='max-h-100 overflow-auto rounded-md bg-muted p-3 font-mono text-xs whitespace-pre-wrap'>
                {detail.executionResult ||
                  (detail.executionStatus === 'PENDING'
                    ? '尚未执行'
                    : detail.executionStatus === 'RUNNING'
                      ? '执行中，暂无结果'
                      : '暂无执行结果')}
              </pre>
            </TabsContent>
          )}
        </Tabs>
      )}
    </FormDialog>
  )
}

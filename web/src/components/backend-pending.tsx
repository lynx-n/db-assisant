import {
  Database,
  PlugZap,
  type LucideIcon,
  Wrench,
} from 'lucide-react'
import { Header } from '@/components/layout/header'
import { Main } from '@/components/layout/main'
import { Badge } from '@/components/ui/badge'
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from '@/components/ui/card'

type BackendPendingProps = {
  title: string
  description: string
  icon?: LucideIcon
  /** 该页将展示的内容，逐条列出，避免只写"待开发" */
  planned: string[]
  /** 后端需要补的接口 */
  endpoints?: string[]
}

export function BackendPending({
  title,
  description,
  icon: Icon = Database,
  planned,
  endpoints = [],
}: BackendPendingProps) {
  return (
    <>
      <Header fixed />
      <Main>
        <div className='mb-4'>
          <h1 className='text-2xl font-bold tracking-tight'>{title}</h1>
          <p className='text-muted-foreground'>{description}</p>
        </div>

        <Card className='border-dashed'>
          <CardHeader>
            <div className='flex size-10 items-center justify-center rounded-lg bg-muted'>
              <Icon className='size-5 text-muted-foreground' />
            </div>
            <CardTitle className='mt-2 text-base'>后端接口待接入</CardTitle>
            <CardDescription>
              本页不再使用模拟数据，接入接口后即可展示真实数据。
            </CardDescription>
          </CardHeader>
          <CardContent className='space-y-5'>
            <div>
              <p className='mb-2 flex items-center gap-1.5 text-xs font-medium text-muted-foreground'>
                <Wrench className='size-3.5' /> 页面将提供
              </p>
              <ul className='grid gap-1.5 sm:grid-cols-2'>
                {planned.map((item) => (
                  <li key={item} className='flex items-start gap-2 text-sm'>
                    <span className='mt-1.5 size-1 shrink-0 rounded-full bg-primary' />
                    {item}
                  </li>
                ))}
              </ul>
            </div>

            {endpoints.length > 0 && (
              <div>
                <p className='mb-2 flex items-center gap-1.5 text-xs font-medium text-muted-foreground'>
                  <PlugZap className='size-3.5' /> 需要的后端端点
                </p>
                <div className='flex flex-wrap gap-1.5'>
                  {endpoints.map((e) => (
                    <Badge
                      key={e}
                      variant='outline'
                      className='font-mono text-xs font-normal'
                    >
                      {e}
                    </Badge>
                  ))}
                </div>
              </div>
            )}
          </CardContent>
        </Card>
      </Main>
    </>
  )
}

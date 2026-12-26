import { Header } from '@/components/layout/header'
import { Main } from '@/components/layout/main'
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from '@/components/ui/card'

type PagePlaceholderProps = {
  title: string
  description?: string
  /** true 表示该页后端接口尚未提供，交付的是 UI 壳 */
  shell?: boolean
}

export function PagePlaceholder({
  title,
  description,
  shell,
}: PagePlaceholderProps) {
  return (
    <>
      <Header fixed />
      <Main>
        <Card>
          <CardHeader>
            <CardTitle>{title}</CardTitle>
            <CardDescription>
              {description ?? '页面骨架已就位，业务实现待迁移。'}
            </CardDescription>
          </CardHeader>
          <CardContent className='text-sm text-muted-foreground'>
            {shell
              ? 'TODO(backend)：后端接口待接入，本页不提供假数据。'
              : 'TODO(rewrite)：按设计文档对应阶段实现。'}
          </CardContent>
        </Card>
      </Main>
    </>
  )
}

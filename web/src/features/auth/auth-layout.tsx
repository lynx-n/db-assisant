import { Activity, Database, ShieldCheck, Zap } from 'lucide-react'
import { Logo } from '@/assets/logo'

type AuthLayoutProps = {
  children: React.ReactNode
}

const FEATURES = [
  {
    icon: Database,
    title: '实例与数据库统一纳管',
    desc: 'MySQL / PostgreSQL / Redis / MongoDB 多引擎，一屏掌握。',
  },
  {
    icon: Zap,
    title: '在线变更与查询控制台',
    desc: 'SQL 审核、GH-OST 变更加固，查询即所得。',
  },
  {
    icon: Activity,
    title: '巡检与智能诊断',
    desc: '慢日志、会话、空间、健康度，问题定位到根因。',
  },
  {
    icon: ShieldCheck,
    title: '租户级 RBAC',
    desc: '租户 → 项目 → 角色 → 权限，最小授权可追溯。',
  },
]

export function AuthLayout({ children }: AuthLayoutProps) {
  return (
    <div className='grid min-h-svh lg:grid-cols-[1.1fr_1fr]'>
      {/* 品牌说明页 */}
      <div className='relative hidden overflow-hidden bg-zinc-950 lg:flex lg:flex-col lg:justify-between lg:p-12'>
        <div
          aria-hidden
          className='pointer-events-none absolute inset-0 opacity-[0.08]'
          style={{
            backgroundImage:
              'linear-gradient(to right, white 1px, transparent 1px), linear-gradient(to bottom, white 1px, transparent 1px)',
            backgroundSize: '44px 44px',
          }}
        />
        <div
          aria-hidden
          className='pointer-events-none absolute -top-32 -left-24 size-96 rounded-full bg-primary/30 blur-3xl'
        />
        <div
          aria-hidden
          className='pointer-events-none absolute -right-24 bottom-0 size-80 rounded-full bg-sky-500/20 blur-3xl'
        />

        <div className='relative flex items-center gap-3'>
          <div className='flex size-10 items-center justify-center rounded-xl bg-white/10 ring-1 ring-white/15 backdrop-blur'>
            <Logo className='size-6 text-white' />
          </div>
          <div className='text-white'>
            <div className='text-sm font-semibold tracking-wide'>数据库助手</div>
            <div className='text-xs text-white/60'>DB DevOps Platform</div>
          </div>
        </div>

        <div className='relative space-y-8'>
          <div className='space-y-3'>
            <h1 className='text-3xl font-semibold text-white'>
              把数据库运维
              <span className='bg-gradient-to-r from-sky-400 to-primary bg-clip-text text-transparent'>
                变成可交付的流程
              </span>
            </h1>
            <p className='max-w-md text-sm text-white/60'>
              从实例纳管到变更审批、从查询审计到健康巡检，一个平台覆盖日常 DBA 工作流。
            </p>
          </div>

          <ul className='grid max-w-md gap-4'>
            {FEATURES.map((f) => (
              <li key={f.title} className='flex gap-3'>
                <div className='mt-0.5 flex size-8 shrink-0 items-center justify-center rounded-lg bg-white/10 ring-1 ring-white/10'>
                  <f.icon className='size-4 text-sky-300' />
                </div>
                <div>
                  <div className='text-sm font-medium text-white'>{f.title}</div>
                  <div className='text-xs text-white/50'>{f.desc}</div>
                </div>
              </li>
            ))}
          </ul>
        </div>

        <div className='relative flex items-center gap-2 text-xs text-white/40'>
          <span className='inline-flex size-1.5 rounded-full bg-emerald-400' />
          服务状态正常
        </div>
      </div>

      {/* 表单区 */}
      <div className='flex flex-col'>
        <div className='flex items-center gap-3 p-6 lg:hidden'>
          <Logo className='size-6' />
          <span className='text-sm font-semibold'>数据库助手</span>
        </div>
        <div className='flex flex-1 items-center justify-center px-6 pb-10'>
          <div className='w-full max-w-sm'>{children}</div>
        </div>
        <div className='px-6 pb-6 text-center text-xs text-muted-foreground'>
          © {new Date().getFullYear()} 数据库助手 · 仅授权人员可访问
        </div>
      </div>
    </div>
  )
}

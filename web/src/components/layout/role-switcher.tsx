import { Check, ShieldCheck, User } from 'lucide-react'
import { useAuthStore, type ViewRole } from '@/stores/auth-store'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'

const ROLES: { value: ViewRole; label: string; desc: string; icon: typeof ShieldCheck }[] = [
  {
    value: 'admin',
    label: '管理员视角',
    desc: '可见全部菜单与操作',
    icon: ShieldCheck,
  },
  {
    value: 'user',
    label: '普通用户视角',
    desc: '隐藏权限与系统设置，只读浏览',
    icon: User,
  },
]

export function RoleSwitcher() {
  const viewRole = useAuthStore((s) => s.auth.viewRole)
  const setViewRole = useAuthStore((s) => s.auth.setViewRole)
  const current = ROLES.find((r) => r.value === viewRole) ?? ROLES[0]

  return (
    <DropdownMenu modal={false}>
      <DropdownMenuTrigger asChild>
        <Button variant='ghost' size='sm' className='h-8 gap-2'>
          <current.icon className='size-4' />
          <span className='hidden sm:inline'>{current.label}</span>
          <Badge variant='secondary' className='rounded-sm px-1.5 font-normal'>
            {viewRole === 'admin' ? '管理员' : '用户'}
          </Badge>
        </Button>
      </DropdownMenuTrigger>
      <DropdownMenuContent align='end' className='w-64'>
        <DropdownMenuLabel className='text-xs font-normal text-muted-foreground'>
          切换权限视角（本地生效，不影响后端鉴权）
        </DropdownMenuLabel>
        <DropdownMenuSeparator />
        {ROLES.map((role) => (
          <DropdownMenuItem
            key={role.value}
            onClick={() => setViewRole(role.value)}
            className='gap-2'
          >
            <role.icon className='size-4' />
            <div className='flex-1'>
              <div className='text-sm'>{role.label}</div>
              <div className='text-xs text-muted-foreground'>{role.desc}</div>
            </div>
            {viewRole === role.value && <Check className='size-4' />}
          </DropdownMenuItem>
        ))}
      </DropdownMenuContent>
    </DropdownMenu>
  )
}

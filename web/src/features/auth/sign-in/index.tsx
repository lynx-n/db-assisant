import { useSearch } from '@tanstack/react-router'
import { AuthLayout } from '../auth-layout'
import { UserAuthForm } from './components/user-auth-form'

export function SignIn() {
  const { redirect } = useSearch({ from: '/(auth)/sign-in' })

  return (
    <AuthLayout>
      <div className='mb-6 space-y-2'>
        <h2 className='text-xl font-semibold tracking-tight'>登录</h2>
        <p className='text-sm text-muted-foreground'>
          使用你的账号进入数据库助手。
        </p>
      </div>
      <UserAuthForm redirectTo={redirect} />
    </AuthLayout>
  )
}

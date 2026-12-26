import { api } from '@/lib/request'
import type { AuthUser } from '@/stores/auth-store'

export interface LoginPayload {
  username: string
  password: string
}

export interface LoginResult {
  token: string
  refreshToken?: string
  user: AuthUser
}

export const useMockAuth = import.meta.env.VITE_USE_MOCK_AUTH === 'true'

interface LoginResponse {
  userId?: number
  username?: string
  displayName?: string
  role?: string
  email?: string
  token?: string
  accessToken?: string
  access_token?: string
  refreshToken?: string
}

/**
 * 登录。后端：POST /tenant/api/v1/auth/login（auth-service，:8084）
 * 实际响应：{ code, msg, data: { userId, username, token, refreshToken } }
 */
export async function login(payload: LoginPayload): Promise<LoginResult> {
  if (useMockAuth) {
    await new Promise((r) => setTimeout(r, 300))
    return {
      token: 'mock-token',
      user: {
        id: 1,
        username: payload.username,
        name: '陈思远',
        role: 'admin',
      },
    }
  }

  let data: LoginResponse
  try {
    data = await api.post<LoginResponse>('/tenant/api/v1/auth/login', payload)
  } catch (error) {
    // IAM 返回的是英文原文，转成用户能看懂的提示
    const message = error instanceof Error ? error.message : ''
    if (/invalid credentials/i.test(message)) {
      throw new Error('用户名或密码错误', { cause: error })
    }
    if (/record not found|not found/i.test(message)) {
      throw new Error('账号不存在', { cause: error })
    }
    throw error instanceof Error ? error : new Error('登录失败', { cause: error })
  }

  const token = data?.token ?? data?.accessToken ?? data?.access_token ?? ''
  if (!token) {
    throw new Error('登录响应缺少 token')
  }

  return {
    token,
    refreshToken: data?.refreshToken,
    user: {
      id: data?.userId,
      username: data?.username ?? payload.username,
      name: data?.displayName || data?.username || payload.username,
      role: data?.role ?? 'admin',
      email: data?.email,
    },
  }
}

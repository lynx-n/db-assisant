import { create } from 'zustand'

const TOKEN_KEY = 'token'
const USER_KEY = 'user'
const VIEW_ROLE_KEY = 'viewRole'

/** 当前以哪种权限视角浏览：管理员 / 普通用户 */
export type ViewRole = 'admin' | 'user'

export interface AuthUser {
  id?: number
  username: string
  name: string
  role: string
  email?: string
}

interface AuthState {
  auth: {
    user: AuthUser | null
    setUser: (user: AuthUser | null) => void
    accessToken: string
    setAccessToken: (accessToken: string) => void
    resetAccessToken: () => void
    viewRole: ViewRole
    setViewRole: (role: ViewRole) => void
    /** 服务端下发的权限码（/auth/me）；为空表示尚未加载 */
    permissions: string[]
    setPermissions: (codes: string[]) => void
    reset: () => void
  }
}

function readViewRole(): ViewRole {
  return localStorage.getItem(VIEW_ROLE_KEY) === 'user' ? 'user' : 'admin'
}

function readUser(): AuthUser | null {
  const raw = localStorage.getItem(USER_KEY)
  if (!raw) return null
  try {
    return JSON.parse(raw) as AuthUser
  } catch {
    return null
  }
}

export const useAuthStore = create<AuthState>()((set) => ({
  auth: {
    user: readUser(),
    setUser: (user) => {
      if (user) localStorage.setItem(USER_KEY, JSON.stringify(user))
      else localStorage.removeItem(USER_KEY)
      set((state) => ({ ...state, auth: { ...state.auth, user } }))
    },
    accessToken: localStorage.getItem(TOKEN_KEY) ?? '',
    setAccessToken: (accessToken) => {
      // 空字符串视为登出
      if (accessToken) localStorage.setItem(TOKEN_KEY, accessToken)
      else localStorage.removeItem(TOKEN_KEY)
      set((state) => ({ ...state, auth: { ...state.auth, accessToken } }))
    },
    resetAccessToken: () => {
      localStorage.removeItem(TOKEN_KEY)
      set((state) => ({ ...state, auth: { ...state.auth, accessToken: '' } }))
    },
    viewRole: readViewRole(),
    permissions: [],
    setPermissions: (permissions) =>
      set((state) => ({ ...state, auth: { ...state.auth, permissions } })),
    setViewRole: (viewRole) => {
      localStorage.setItem(VIEW_ROLE_KEY, viewRole)
      set((state) => ({ ...state, auth: { ...state.auth, viewRole } }))
    },
    reset: () => {
      localStorage.removeItem(TOKEN_KEY)
      localStorage.removeItem(USER_KEY)
      localStorage.removeItem(VIEW_ROLE_KEY)
      set((state) => ({
        ...state,
        auth: {
          ...state.auth,
          user: null,
          accessToken: '',
          viewRole: 'admin',
          permissions: [],
        },
      }))
    },
  },
}))

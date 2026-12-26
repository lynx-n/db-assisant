import { api } from '@/lib/request'

/** 与 Go 侧 models.MeResponse 对齐（roles/permissions 的 JSON 键混用大小写） */
export interface MeRole {
  id: number
  name: string
  code: string
  scope?: string
  type?: string
}

export interface MePermission {
  Id?: number
  Code?: string
  Name?: string
  Resource?: string
  Action?: string
  Module?: string
}

export interface MePayload {
  user: {
    id: number
    username: string
    email?: string
    phone?: string
    displayName?: string
    avatarUrl?: string
    status?: number
  }
  roles: MeRole[] | null
  permissions: MePermission[] | null
  permissionCodes: string[] | null
}

export const getMe = () => api.get<MePayload>('/tenant/api/v1/auth/me')

export const logout = () => api.post<unknown>('/tenant/api/v1/auth/logout')

import axios, { type AxiosRequestConfig } from 'axios'

/** 后端统一响应信封（Go 侧 code 为 0 或 200 表示成功） */
export interface ApiEnvelope<T = unknown> {
  code: number
  msg?: string
  message?: string
  data: T
}

/**
 * 单实例请求器。
 * 代理规则见 vite.config.ts，baseURL 留空走同源。
 */
export const request = axios.create({
  baseURL: '',
  timeout: 10000,
  headers: { 'Content-Type': 'application/json' },
})

request.interceptors.request.use((config) => {
  const token = localStorage.getItem('token')
  const refreshToken = localStorage.getItem('refreshToken')
  if (token) {
    config.headers.Authorization = `Bearer ${token}`
    // IAM 约定：业务服务读 Access_token / Refresh_token
    config.headers.Access_token = token
    if (refreshToken) config.headers.Refresh_token = refreshToken
  }
  // 项目作用域由前端当前项目切换器决定；后端会校验它是否在 IAM 授权范围内。
  const rawProject = localStorage.getItem('currentProject')
  if (rawProject) {
    try {
      const project = JSON.parse(rawProject) as { Id?: number }
      if (project.Id) config.headers['X-Project-Id'] = String(project.Id)
    } catch {
      // 本地项目缓存损坏时忽略，后端会按用户全部作用域处理。
    }
  }
  return config
})

request.interceptors.response.use(
  (response) => {
    // IAM 每次请求都会滑动续期，把新签发的 token 落回本地
    const rotatedAccess = response.headers['access_token']
    const rotatedRefresh = response.headers['refresh_token']
    if (typeof rotatedAccess === 'string' && rotatedAccess) {
      localStorage.setItem('token', rotatedAccess)
    }
    if (typeof rotatedRefresh === 'string' && rotatedRefresh) {
      localStorage.setItem('refreshToken', rotatedRefresh)
    }

    const body = response.data as ApiEnvelope
    if (body && typeof body === 'object' && 'code' in body) {
      if (body.code === 200 || body.code === 0) return response
      return Promise.reject(
        new Error(body.msg ?? body.message ?? '接口返回错误')
      )
    }
    return response
  },
  (error) => {
    const status = error.response?.status
    if (status === 401) {
      localStorage.removeItem('token')
      localStorage.removeItem('refreshToken')
      localStorage.removeItem('user')
      if (!location.pathname.startsWith('/sign-in')) {
        location.href = `/sign-in?redirect=${encodeURIComponent(
          location.pathname + location.search
        )}`
      }
    }
    const message =
      error.response?.data?.message ??
      error.response?.data?.msg ??
      error.message ??
      '请求异常，请稍后重试'
    return Promise.reject(new Error(message))
  }
)

/** 取信封中的 data；后端若无信封则原样返回 */
async function unwrap<T>(
  promise: Promise<{ data: ApiEnvelope<T> | T }>
): Promise<T> {
  const { data } = await promise
  if (data && typeof data === 'object' && 'code' in (data as ApiEnvelope)) {
    return (data as ApiEnvelope<T>).data
  }
  return data as T
}

export interface PageResult<T> {
  data: T[]
  page: number
  pageSize: number
  total: number
}

/** 后端分页信封：{ code, msg, data, pagination: { page, pageSize, total } } */
export async function paginated<T>(
  promise: Promise<{ data: ApiEnvelope<T[]> & { pagination?: PageInfo } }>
): Promise<PageResult<T>> {
  const { data: body } = await promise
  if (body && typeof body === 'object' && 'code' in body) {
    if (body.code !== 200 && body.code !== 0) {
      throw new Error(body.msg ?? body.message ?? '接口返回错误')
    }
    const rows = Array.isArray(body.data) ? body.data : []
    return {
      data: rows,
      page: body.pagination?.page ?? 1,
      pageSize: body.pagination?.pageSize ?? rows.length,
      total: body.pagination?.total ?? rows.length,
    }
  }
  const rows = Array.isArray(body) ? (body as T[]) : []
  return { data: rows, page: 1, pageSize: rows.length, total: rows.length }
}

interface PageInfo {
  page: number
  pageSize: number
  total: number
}

export const api = {
  get: <T>(url: string, params?: unknown, config?: AxiosRequestConfig) =>
    unwrap<T>(request.get(url, { params, ...config })),
  post: <T>(url: string, body?: unknown, config?: AxiosRequestConfig) =>
    unwrap<T>(request.post(url, body, config)),
  put: <T>(url: string, body?: unknown, config?: AxiosRequestConfig) =>
    unwrap<T>(request.put(url, body, config)),
  delete: <T>(url: string, body?: unknown, config?: AxiosRequestConfig) =>
    unwrap<T>(request.delete(url, { data: body, ...config })),
  /** 分页列表（POST）：返回 data 数组 + 后端 pagination */
  page: <T>(url: string, body?: unknown) =>
    paginated<T>(request.post(url, body)),
  /** 分页列表（GET，参数走 query）：返回 data 数组 + 后端 pagination */
  pageGet: <T>(url: string, params?: unknown) =>
    paginated<T>(request.get(url, { params })),
}

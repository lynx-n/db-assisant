import { api, type PageResult } from '@/lib/request'
import type { Organization } from './project'

// ---------- 组织 / 租户 ----------

export interface OrganizationInput {
  Name: string
  Code: string
  /** group / company / department / team / business_unit */
  OrgKind?: string
  ParentId?: number
  Description?: string
  Status?: number
  SortOrder?: number
  /** 后端 CreateOrganizationRequest 要求 CreatorId 必填 */
  CreatorId?: number
}

export const createOrganization = (body: OrganizationInput) =>
  api.post<Organization>('/tenant/api/v1/auth/organization', body)

export const updateOrganization = (body: Partial<OrganizationInput> & { Id: number }) =>
  api.put<Organization>('/tenant/api/v1/auth/organization', body)

export const deleteOrganization = (id: number) =>
  api.delete<unknown>(`/tenant/api/v1/auth/organization/${id}`)

// ---------- 角色 ----------

export interface Role {
  id: number
  name: string
  code: string
  description?: string
  type?: string
  scope?: string
  isDefault?: number
  isActive?: number
}

/** 注意：角色列表的 query 键是小写 page/pageSize/name（后端 form tag 与前缀不一致） */
export interface RoleInput {
  Name: string
  Code: string
  Description?: string
  /** global / organization / project */
  Scope: string
  Type?: string
}

export const createRole = (body: RoleInput) =>
  api.post<Role>('/tenant/api/v1/auth/role', body)

export const updateRole = (
  body: RoleInput & { Id: number; IsActive?: number }
) => api.put<unknown>('/tenant/api/v1/auth/role', body)

export const deleteRole = (roleId: number) =>
  api.delete<unknown>(`/tenant/api/v1/auth/role/${roleId}`)

export interface RoleBindingRow {
  id: number
  userId: number
  username: string
  scopeType: string
  scopeId: number
  scopeName: string
  roleId: number
  roleName: string
  roleCode: string
  grantedBy: number
  createdAt?: string
}

/** 授权总览：所有作用域上的角色绑定 */
export const listRoleBindings = (query: {
  Page: number
  PageSize: number
  ScopeType?: string
  Keyword?: string
}): Promise<PageResult<RoleBindingRow>> =>
  api.pageGet<RoleBindingRow>('/tenant/api/v1/auth/role/binding', query)

export const listRoles = (query: {
  Page: number
  PageSize: number
  Name?: string
}): Promise<PageResult<Role>> =>
  api.pageGet<Role>('/tenant/api/v1/auth/role', {
    page: query.Page,
    pageSize: query.PageSize,
    name: query.Name,
  })

// ---------- 权限 ----------

export interface Permission {
  Id: number
  Code: string
  Name: string
  Description?: string
  Resource: string
  Action: string
  Module: string
  IsSystem?: number
}

export const listPermissions = (query: {
  Page: number
  PageSize: number
  Module?: string
}): Promise<PageResult<Permission>> =>
  api.pageGet<Permission>('/tenant/api/v1/auth/permission', query)

// ---------- 角色-权限 ----------

export const listRolePermissions = (query: {
  RoleId: number
  Page?: number
  PageSize?: number
}): Promise<PageResult<Permission>> =>
  api.pageGet<Permission>('/tenant/api/v1/auth/role/permission', {
    Page: 1,
    PageSize: 500,
    ...query,
  })

/** 增量授予（忽略已存在） */
export const assignRolePermissions = (body: {
  RoleId: number
  PermissionIds: number[]
}) => api.post<unknown>('/tenant/api/v1/auth/role/permission', body)

/** 替换角色权限集合（后端事务：先清空再插入） */
export const replaceRolePermissions = (body: {
  RoleId: number
  PermissionIds: number[]
}) => api.put<unknown>('/tenant/api/v1/auth/role/permission', body)

export const removeRolePermission = (body: {
  RoleId: number
  PermissionId: number
}) => api.delete<unknown>('/tenant/api/v1/auth/role/permission', body)

// ---------- 用户 ----------

export interface UserRow {
  id: number
  username: string
  email?: string
  phone?: string
  displayName?: string
  status?: number
  createdTime?: string
}

export interface CreateUserInput {
  username: string
  password: string
  email?: string
  phone?: string
}

export const createUser = (body: CreateUserInput) =>
  api.post<UserRow>('/tenant/api/v1/user', body)

export const updateUser = (body: {
  id: number
  username?: string
  password?: string
  email?: string
  phone?: string
  status?: number
}) => api.put<unknown>('/tenant/api/v1/user', body)

export const deleteUser = (id: number) =>
  api.delete<unknown>(`/tenant/api/v1/user/${id}`)

export const listUsers = (body: {
  page: number
  pageSize: number
  username?: string
}): Promise<PageResult<UserRow>> =>
  api.page<UserRow>('/tenant/api/v1/user/list', body)

// ---------- 用户-角色 ----------

export const listUserRoles = (query: {
  UserId: number
  Page?: number
  PageSize?: number
}): Promise<PageResult<Role>> =>
  api.pageGet<Role>('/tenant/api/v1/auth/user/role', {
    Page: 1,
    PageSize: 200,
    ...query,
  })

/** 注意：后端 AssignUserRoleRequest 的 JSON 键是 MenuIds（历史遗留） */
// ---------- 作用域角色（标准企业模型，t_db_user_organization_roles） ----------

export interface ScopeBinding {
  /** tenant / organization / project */
  scopeType: string
  scopeId: number
  scopeName: string
  roles: Role[]
  permissionCodes: string[]
}

export interface OrgMember {
  userId: number
  username: string
  displayName?: string
  roles: Role[]
}

/** 组织节点（租户/组织）下的成员 */
export const listOrgMembers = (organizationId: number) =>
  api.get<OrgMember[]>(
    `/tenant/api/v1/auth/organization/${organizationId}/members`
  )

/** 项目成员 */
export const listProjectMembers = (projectId: number) =>
  api.get<OrgMember[]>(`/tenant/api/v1/auth/project/${projectId}/members`)

/** 查看某用户在各界面的角色与权限 */
export const listUserScopes = (userId: number) =>
  api.get<ScopeBinding[]>('/tenant/api/v1/auth/user/role/scopes', {
    UserId: userId,
  })

/** 在组织节点上授予角色（服务端按 role.scope 校验） */
export const assignScopedRole = (body: {
  UserId: number
  ScopeType: 'tenant' | 'organization' | 'project'
  ScopeId: number
  RoleIds: number[]
}) => api.post<unknown>('/tenant/api/v1/auth/user/role/scoped', body)

export const removeScopedRole = (body: {
  UserId: number
  ScopeType: 'tenant' | 'organization' | 'project'
  ScopeId: number
  RoleId: number
}) => api.delete<unknown>('/tenant/api/v1/auth/user/role/scoped', body)

export const assignUserRoles = (body: { UserId: number; RoleIds: number[] }) =>
  api.post<unknown>('/tenant/api/v1/auth/user/role', {
    UserId: body.UserId,
    MenuIds: body.RoleIds,
  })

export const removeUserRole = (body: { UserId: number; RoleId: number }) =>
  api.delete<unknown>('/tenant/api/v1/auth/user/role', body)

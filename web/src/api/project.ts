import { api, type PageResult } from '@/lib/request'

/** 组织树节点：tenant（租户）/ org（组织）。项目不在树里。 */
export interface Organization {
  Id: number
  Uuid?: string
  Name: string
  Code: string
  Description?: string
  /** 组织形态：group / company / department / team / business_unit */
  OrgKind?: string
  ParentId?: number
  Depth?: number
  Status?: number
  ChildOrganizations?: Organization[]
}

export interface OrganizationQuery {
  Page: number
  PageSize: number
  Name?: string
  Code?: string
  ParentId?: number
  /** 只返回顶级组织（depth = 0） */
  RootOnly?: boolean
}

export const listOrganizations = (
  query: OrganizationQuery
): Promise<PageResult<Organization>> =>
  api.pageGet<Organization>('/tenant/api/v1/auth/organization', query)

// ---------------- 项目（独立表 t_db_project） ----------------

export interface Project {
  id: number
  tenantId: number
  organizationId: number
  name: string
  code: string
  description?: string
  /** planning / active / archived */
  status: string
  isPublic: number
  managerId?: number
  creatorId: number
  startDate?: string
  endDate?: string
  createdTime?: string
  updatedTime?: string
}

export interface ProjectQuery {
  Page: number
  PageSize: number
  Name?: string
  Status?: string
  OrganizationId?: number
  TenantId?: number
}

export interface ProjectInput {
  OrganizationId: number
  Name: string
  Code: string
  Description?: string
  Status?: string
  IsPublic?: number
  ManagerId?: number
  StartDate?: string
  EndDate?: string
}

export const listProjects = (query: ProjectQuery): Promise<PageResult<Project>> =>
  api.pageGet<Project>('/tenant/api/v1/auth/project', query)

export const createProject = (body: ProjectInput) =>
  api.post<Project>('/tenant/api/v1/auth/project', body)

export const updateProject = (body: Partial<ProjectInput> & { Id: number }) =>
  api.put<unknown>('/tenant/api/v1/auth/project', body)

export const deleteProject = (id: number) =>
  api.delete<unknown>(`/tenant/api/v1/auth/project/${id}`)

export const listProjectMembers = (id: number) =>
  api.get<unknown>(`/tenant/api/v1/auth/project/${id}/members`)

export const PROJECT_STATUS_LABEL: Record<string, string> = {
  planning: '规划中',
  active: '进行中',
  archived: '已归档',
}

import { api, type PageResult } from '@/lib/request'

/** 与 Go 侧 internal/instance-service/models 对齐 */

export interface Instance {
  id: number
  instanceId: string
  dbType: string
  ip: string
  port: number
  version: string
  instanceName: string
  status: string
  createdTime?: string
  updatedTime?: string
  spec?: string
  memory?: number
  host?: string
  zone?: string
  network?: string
  charset?: string
  storageType?: string
  chargeType?: string
  expireTime?: string
  adminAccount?: string
  adminPassword?: string
  cloudProvider?: string
  description?: string
  cloudInstanceId?: string
  deploymentMode?: string
  topology?: InstanceTopology
  shardCount?: number
  nodeCount?: number
  mongosCount?: number
  cloudAccount?: string
  source?: string
  provisionTaskId?: string
  region?: string
  vpcId?: string
  subnetId?: string
  securityGroupId?: string
  storageGb?: number
  cpu?: number
}

export interface InstanceNode {
  id: number
  instanceId: string
  nodeName: string
  ip: string
  port: number
  role: string
  status: string
  disk: number
  version: string
}

export interface InstanceDetail {
  instance: Instance | null
  instanceNodes: InstanceNode[]
}

export interface Schema {
  id: string
  instanceId: string
  schemaName: string
  charset: string
  collation: string
  tables: number
  size: string
  createdTime: string
  updatedTime: string
}

export interface Account {
  id: string
  username: string
  host: string
  schemaName: string
  accountType: string
  accountCategory: string
  encryptionPlugin: string
  lifecycle: string
  instanceId: string
  createdAt?: string
  updatedAt?: string
  passwordUpdatedAt?: string
  passwordRotationMonths?: number
  passwordNextRotationAt?: string
  rotationError?: string
}

export interface AccountPrivileges {
  globalPrivileges: string[]
  schemaPrivileges: string[]
}

export interface InstanceQuery {
  page: number
  pageSize: number
  instanceName?: string
  keyword?: string
  dbType?: string
  status?: string
  ip?: string
  version?: string
  instanceIds?: string[]
}

// ---- 实例 ----

export const listInstances = (body: InstanceQuery): Promise<PageResult<Instance>> =>
  api.page<Instance>('/tenant/api/v1/instance/list', body)

/** 全量实例（用于下拉选择）：逐页取到 total，单页上限 100 */
export async function listAllInstances(): Promise<Instance[]> {
  const all: Instance[] = []
  for (let page = 1; page <= 50; page++) {
    const res = await listInstances({ page, pageSize: 100 })
    all.push(...res.data)
    if (res.data.length === 0 || all.length >= res.total) break
  }
  return all
}

export const getInstanceDetail = (instanceId: string) =>
  api.get<InstanceDetail>(`/tenant/api/v1/instance/${instanceId}`)

// ---- 实例创建（多云 Step 流水线） ----

export type ProvisionTaskStatus =
  | 'PENDING'
  | 'RUNNING'
  | 'SUCCEEDED'
  | 'FAILED'
  | 'ROLLBACK_FAILED'
  | 'INTERRUPTED'

export type ProvisionStepStatus =
  | 'PENDING'
  | 'RUNNING'
  | 'SUCCEEDED'
  | 'FAILED'
  | 'SKIPPED'

export interface ProvisionSpec {
  key: string
  displayName: string
  memoryMB: number
  cpu: number
  volumeGB: number
  engineVersion: string
}

export interface InstanceTopologyGroup {
  count: number
  cpu?: number
  memoryMB?: number
  volumeGB?: number
}

export interface InstanceTopology {
  mode?: string
  groups?: Record<string, InstanceTopologyGroup>
  options?: Record<string, unknown>
}

export interface ProvisionNetwork {
  region: string
  zone: string
  vpcId: string
  subnetId: string
  securityGroupId: string
}

export interface EngineVersionCapability {
  displayName?: string
  default?: boolean
}

export interface DeploymentModeCapability {
  displayName?: string
  description?: string
  default?: boolean
  requiredGroups?: string[]
}

export interface ProvisionProvider {
  provider: string
  dbType: string
  displayName: string
  regions: string[]
  defaultRegion: string
  defaultZone: string
  defaultSpec: string
  defaultEngineVersion: string
  engineVersions: Record<string, EngineVersionCapability>
  specs: ProvisionSpec[]
  deploymentModes: Record<string, DeploymentModeCapability>
  network: ProvisionNetwork
}

export interface ProvisionOptions {
  providers: ProvisionProvider[]
}

export interface ProvisionStep {
  seq: number
  name: string
  title: string
  status: ProvisionStepStatus
  error?: string
  reason?: string
  startedAt?: string
  finishedAt?: string
}

export interface ProvisionTask {
  taskId: string
  instanceId: string
  cloudProvider: string
  dbType: string
  spec: string
  status: ProvisionTaskStatus
  currentStep: string
  error?: string
  steps: ProvisionStep[]
  createdAt: string
  finishedAt?: string
}

export interface ProvisionTaskSummary {
  taskId: string
  instanceId: string
  cloudProvider: string
  dbType: string
  spec: string
  status: ProvisionTaskStatus
  currentStep: string
  error?: string
  createdAt: string
  finishedAt?: string
}

export interface ProvisionRequest {
  cloudProvider: string
  dbType: string
  spec: string
  instanceName: string
  engineVersion?: string
  /** MongoDB 专用：REPLSET / SHARD */
  deploymentMode?: string
  topology?: InstanceTopology
  shardCount?: number
  nodeCount?: number
  mongosCount?: number
  storageGB?: number
  /** 计费方式：按量付费 / 包年包月 */
  chargeType?: string
  periodMonths?: number
  count?: number
  port?: number
  adminPassword?: string
  region?: string
  zone?: string
  clientToken?: string
}

export const getProvisionOptions = () =>
  api.get<ProvisionOptions>('/tenant/api/v1/instance/provision/options')

export const createProvision = (body: ProvisionRequest) =>
  api.post<ProvisionTask>('/tenant/api/v1/instance/provision', body)

export const getProvisionTask = (taskId: string) =>
  api.get<ProvisionTask>(
    `/tenant/api/v1/instance/provision/${encodeURIComponent(taskId)}`
  )

export const listProvisionTasks = (params: {
  status?: 'active' | 'failed' | 'succeeded' | 'all'
  limit?: number
} = {}) => {
  const query = new URLSearchParams()
  if (params.status) query.set('status', params.status)
  if (params.limit) query.set('limit', String(params.limit))
  const suffix = query.toString()
  return api.get<ProvisionTaskSummary[]>(
    `/tenant/api/v1/instance/provision/tasks${suffix ? `?${suffix}` : ''}`
  )
}

export const createInstance = (body: Partial<Instance>) =>
  api.post<Instance>('/tenant/api/v1/instance', body)

export const updateInstance = (instanceId: string, body: Partial<Instance>) =>
  api.put<Instance>(`/tenant/api/v1/instance/${instanceId}`, body)

export const deleteInstance = (instanceId: string) =>
  api.delete<unknown>(`/tenant/api/v1/instance/${instanceId}`)

export const syncInstance = (instanceId: string) =>
  api.post<Instance>(
    `/tenant/api/v1/instance/${encodeURIComponent(instanceId)}/sync`
  )

// ---- schema ----

export const listSchemas = (body: {
  page: number
  pageSize: number
  instanceId?: string
  schemaName?: string
}): Promise<PageResult<Schema>> =>
  api.page<Schema>('/tenant/api/v1/schema/list', body)

export const createSchema = (body: {
  instanceId: string
  schemaName: string
  charset: string
  collation: string
}) => api.post<Schema>('/tenant/api/v1/schema', body)

export const deleteSchema = (id: string) =>
  api.delete<unknown>(`/tenant/api/v1/schema/${id}`)

// ---- account ----

export const listAccounts = (body: {
  instanceId: string
  accountCategory: string
  accountType?: string
  page: number
  pageSize: number
}): Promise<PageResult<Account>> =>
  api.page<Account>('/tenant/api/v1/account/list', body)

export const createAccount = (body: Record<string, unknown>) =>
  api.post<string>('/tenant/api/v1/account', body)

export const updateAccount = (body: {
  id: string
  password?: string
  lifecycle?: string
}) => api.put<unknown>('/tenant/api/v1/account', body)

export const deleteAccount = (id: string) =>
  api.delete<unknown>(`/tenant/api/v1/account/${id}`)

export const updateAccountRotation = (body: {
  id: string
  rotationMonths: number
}) => api.put<unknown>('/tenant/api/v1/account/rotation', body)

export const rotateSystemAccount = (id: string) =>
  api.post<unknown>(`/tenant/api/v1/account/${encodeURIComponent(id)}/rotate`)

export const getAccountPrivileges = (params: {
  instanceId: string
  username: string
  host: string
  schemaName?: string
}) => api.get<AccountPrivileges>('/tenant/api/v1/meta/privilege', params)

export const grantAccountPrivileges = (body: Record<string, unknown>) =>
  api.post<unknown>('/tenant/api/v1/account/grant', body)

export type InstanceOperationType =
  | 'restart'
  | 'scale'
  | 'switch_master_slave'
  | 'reset_root_password'
  | 'stop'
  | 'start'
  | 'backup'
  | 'rename'
  | 'security_groups'

export interface InstanceOperationOption {
  type: InstanceOperationType
  label: string
  description: string
  dangerous: boolean
}

export interface InstanceOperationStep {
  seq: number
  name: string
  title: string
  status: 'PENDING' | 'RUNNING' | 'SUCCEEDED' | 'FAILED' | 'SKIPPED'
  error?: string
  startedAt?: string
  finishedAt?: string
}

export interface InstanceOperation {
  id: number
  operationId: string
  instanceId: string
  projectId: number
  operationType: InstanceOperationType
  status: 'PENDING' | 'RUNNING' | 'SUCCEEDED' | 'FAILED'
  paramsJson?: string
  asyncRequestId?: string
  backupId?: number
  message?: string
  error?: string
  operator: string
  createdAt: string
  startedAt?: string
  finishedAt?: string
  steps?: InstanceOperationStep[]
}

export interface InstanceOperationInput {
  type: InstanceOperationType
  cpu?: number
  memoryMB?: number
  storageGB?: number
  password?: string
  instanceName?: string
  securityGroupIds?: string[]
  dstSlave?: string
  backupMethod?: string
  backupName?: string
}

export const listInstanceOperationOptions = () =>
  api.get<InstanceOperationOption[]>(
    '/tenant/api/v1/instance-operation/options'
  )

export const submitInstanceOperation = (
  instanceId: string,
  body: InstanceOperationInput
) =>
  api.post<InstanceOperation>(
    `/tenant/api/v1/instance/${instanceId}/operation`,
    body
  )

export const listInstanceOperations = (
  instanceId: string,
  params: { page: number; pageSize: number }
) =>
  api.pageGet<InstanceOperation>(
    `/tenant/api/v1/instance/${instanceId}/operations`,
    params
  )

export const getInstanceOperation = (operationId: string) =>
  api.get<InstanceOperation>(
    `/tenant/api/v1/instance-operation/${operationId}`
  )

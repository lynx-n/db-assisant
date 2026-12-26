import { api } from '@/lib/request'

export interface SchemaMeta {
  schemaName: string
  defaultCharacterSet_name?: string
  defaultCollationName?: string
  schemaSize?: string
}

export interface TableMeta {
  tableName: string
  tableComment?: string
  tableRows?: string
  dataLength?: string
}

export interface ColumnMeta {
  columnName: string
  columnType: string
  columnComment?: string
  isNullable?: string
  columnDefault?: string | null
  columnKey?: string
  extra?: string
}

export interface IndexMeta {
  indexName: string
  columnName: string
  nonUnique?: string
  indexType?: string
}

export type QueryRow = Record<string, unknown>

export interface QueryResult {
  result: QueryRow[] | null
  executeTime: number
  message: string
}

export interface QueryHistoryItem {
  id: string
  instanceId: string
  schemaName: string
  sql: string
  status: string
  result: string
  executeTime: number
  createTime: string
}

export interface QueryHistoryResult {
  total: number
  records: QueryHistoryItem[] | null
}

export interface AISqlResult {
  sql: string
  explanation?: string
  tables?: string[]
  warning?: string
  model?: string
}

export const META_TYPE = {
  schema: 'schema',
  table: 'table',
  column: 'column',
} as const

export const fetchSchemas = (instanceId: string) =>
  api.post<SchemaMeta[]>(`/tenant/api/v1/meta/${META_TYPE.schema}`, {
    instanceId,
  })

export const fetchTables = (instanceId: string, schemaName: string) =>
  api.post<TableMeta[]>(`/tenant/api/v1/meta/${META_TYPE.table}`, {
    instanceId,
    schemaName,
  })

export const fetchIndexes = (
  instanceId: string,
  schemaName: string,
  tableName: string
) =>
  api.post<IndexMeta[]>(`/tenant/api/v1/meta/index`, {
    instanceId,
    schemaName,
    tableName,
  })

export const fetchColumns = (
  instanceId: string,
  schemaName: string,
  tableName: string
) =>
  api.post<ColumnMeta[]>(`/tenant/api/v1/meta/${META_TYPE.column}`, {
    instanceId,
    schemaName,
    tableName,
  })

export const executeQuery = (
  body: {
    instanceId: string
    schemaName: string
    sql: string
    timeout?: number
  },
  signal?: AbortSignal
) => api.post<QueryResult>('/tenant/api/v1/query/execute', body, { signal })

export const getQueryHistory = (params: {
  instanceId: string
  schemaName?: string
  page: number
  pageSize: number
}) => api.get<QueryHistoryResult>('/tenant/api/v1/query/history', params)

/** 根据中文需求与当前库表结构生成只读 SQL */
export const generateAISQL = (
  body: {
    instanceId: string
    schemaName: string
    question: string
    tableName?: string
  },
  signal?: AbortSignal
) =>
  api.post<AISqlResult>('/tenant/api/v1/query/ai/generate', body, {
    timeout: 60000,
    signal,
  })

export interface ExecutionPlanItem {
  id?: string
  select_type?: string
  table?: string
  partitions?: string | null
  type?: string
  possible_keys?: string | null
  key?: string | null
  key_len?: string | null
  ref?: string | null
  rows?: string | number
  filtered?: string | number
  Extra?: string | null
}

export const explainQuery = (body: {
  instanceId: string
  schemaName: string
  sql: string
}) => api.post<ExecutionPlanItem[]>('/tenant/api/v1/query/explain', body)

export const saveSql = (body: {
  title: string
  content: string
  scope: string
  instanceId?: string
  schemaName?: string
}) => api.post<unknown>('/tenant/api/v1/query/sql/save', body)

export const listSavedSql = (params: { page: number; pageSize: number }) =>
  api.get<unknown>('/tenant/api/v1/query/sql/list', params)

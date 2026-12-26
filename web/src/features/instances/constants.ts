export const DEFAULT_DB_TYPE = 'MySQL'
export const DEFAULT_MYSQL_PORT = 3306
export const DEFAULT_MYSQL_ENGINE_VERSION = '8.0'
export const DEFAULT_ADMIN_ACCOUNT = 'root'

/** 运维操作中文名（接口不可用时兜底） */
export const OPERATION_LABEL: Record<string, string> = {
  restart: '重启实例',
  scale: '变配/扩容',
  switch_master_slave: '主从倒换',
  reset_root_password: '更新 root 密码',
  stop: '停止实例',
  start: '启动实例',
  backup: '手动备份',
  rename: '修改实例名',
  security_groups: '调整安全组',
}


export const DEFAULT_MONGODB_PORT = 27017
export const DEFAULT_MONGODB_ENGINE_VERSION = '6.0'
export const MONGODB_ENGINE_VERSIONS = ['4.4', '5.0', '6.0', '7.0', '8.0']
export const PROVISION_DB_TYPE_OPTIONS = [
  { label: 'MySQL', value: 'MySQL' },
  { label: 'MongoDB', value: 'MongoDB' },
]

/** MongoDB 部署形态 */
export const DEPLOYMENT_MODE_OPTIONS = [
  {
    value: 'REPLSET',
    label: '副本集',
    desc: '3 节点起，主从自动切换，适合大多数业务',
  },
  {
    value: 'SHARD',
    label: '分片集',
    desc: '多分片水平扩展，额外需要 Mongos 路由节点',
  },
] as const

export const MONGO_NODE_COUNTS = [3, 5, 7]
export const MONGO_SHARD_COUNTS = [2, 3, 4, 6]
export const MONGO_MONGOS_COUNTS = [3, 4, 6]

export const DEPLOYMENT_LABEL: Record<string, string> = {
  REPLSET: '副本集',
  SHARD: '分片集',
}

/** 计费方式 */
export const CHARGE_TYPE_OPTIONS = [
  { value: '按量付费', label: '按量付费' },
  { value: '包年包月', label: '包年包月' },
] as const

/**
 * 包年包月时长：与腾讯云 CreateDBInstance 的 Period 官方取值一致
 * （1–12 个月、24、36 个月），单位月。
 */
export const PERIOD_OPTIONS = [
  { months: 1, label: '1 个月' },
  { months: 2, label: '2 个月' },
  { months: 3, label: '3 个月' },
  { months: 4, label: '4 个月' },
  { months: 5, label: '5 个月' },
  { months: 6, label: '6 个月' },
  { months: 7, label: '7 个月' },
  { months: 8, label: '8 个月' },
  { months: 9, label: '9 个月' },
  { months: 10, label: '10 个月' },
  { months: 11, label: '11 个月' },
  { months: 12, label: '12 个月（1 年）' },
  { months: 24, label: '24 个月（2 年）' },
  { months: 36, label: '36 个月（3 年）' },
] as const

export const DEFAULT_PERIOD_MONTHS = 1

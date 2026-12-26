import request from './request';

// 基础路径
const BASE_URL = '/tenant/api/v1/meta';

/**
 * 通用元数据请求函数
 * @param {string} type - 元数据类型，如'schemas', 'tables', 'columns'等
 * @param {Object} params - 请求参数
 * @returns {Promise} - 返回Promise对象
 */
export function fetchMetaData(type, params) {
  return request({
    url: `${BASE_URL}/${type}`,
    method: 'post',
    data: params
  });
}

// 元数据类型常量
export const META_TYPES = {
  SCHEMAS: 'schema',
  TABLES: 'table',
  COLUMNS: 'column',
  INDEXES: 'index',
  FUNCTIONS: 'function',
  VIEWS: 'view',
  TRIGGERS: 'trigger',
  PROCEDURES: 'procedure'
};

/**
 * 获取数据库模式列表
 * @param {Object} params - 请求参数
 * @param {string} params.connectId - 连接ID
 * @returns {Promise} - 返回Promise对象
 */
export function getSchemas(params) {
  return fetchMetaData(META_TYPES.SCHEMAS, params);
}

/**
 * 获取表列表
 * @param {Object} params - 请求参数
 * @param {string} params.connectId - 连接ID
 * @param {string} params.schemaName - 模式名称
 * @returns {Promise} - 返回Promise对象
 */
export function getTables(params) {
  return fetchMetaData(META_TYPES.TABLES, params);
}

/**
 * 获取列信息
 * @param {Object} params - 请求参数
 * @param {string} params.connectId - 连接ID
 * @param {string} params.schemaName - 模式名称
 * @param {string} params.tableName - 表名称
 * @returns {Promise} - 返回Promise对象
 */
export function getColumns(params) {
  return fetchMetaData(META_TYPES.COLUMNS, params);
}

/**
 * 获取索引信息
 * @param {Object} params - 请求参数
 * @param {string} params.connectId - 连接ID
 * @param {string} params.schemaName - 模式名称
 * @param {string} params.tableName - 表名称
 * @returns {Promise} - 返回Promise对象
 */
export function getIndexes(params) {
  return fetchMetaData(META_TYPES.INDEXES, params);
}

/**
 * 获取函数列表
 * @param {Object} params - 请求参数
 * @param {string} params.connectId - 连接ID
 * @param {string} params.schemaName - 模式名称
 * @returns {Promise} - 返回Promise对象
 */
export function getFunctions(params) {
  return fetchMetaData(META_TYPES.FUNCTIONS, params);
}

/**
 * 获取视图列表
 * @param {Object} params - 请求参数
 * @param {string} params.connectId - 连接ID
 * @param {string} params.schemaName - 模式名称
 * @returns {Promise} - 返回Promise对象
 */
export function getViews(params) {
  return fetchMetaData(META_TYPES.VIEWS, params);
}

/**
 * 获取触发器列表
 * @param {Object} params - 请求参数
 * @param {string} params.connectId - 连接ID
 * @param {string} params.schemaName - 模式名称
 * @returns {Promise} - 返回Promise对象
 */
export function getTriggers(params) {
  return fetchMetaData(META_TYPES.TRIGGERS, params);
}

/**
 * 获取存储过程列表
 * @param {Object} params - 请求参数
 * @param {string} params.connectId - 连接ID
 * @param {string} params.schemaName - 模式名称
 * @returns {Promise} - 返回Promise对象
 */
export function getProcedures(params) {
  return fetchMetaData(META_TYPES.PROCEDURES, params);
}

// 元数据API对象
export default {
  fetchMetaData,
  META_TYPES,
  getSchemas,
  getTables,
  getColumns,
  getIndexes,
  getFunctions,
  getViews,
  getTriggers,
  getProcedures
};
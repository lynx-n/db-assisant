import { getServiceRequest } from './request';

// 创建查询服务专用的请求实例
const queryRequest = getServiceRequest('query');

/**
 * 执行SQL查询
 * @param {Object} data - 包含查询信息的对象
 * @param {string} data.instanceId - 实例ID
 * @param {string} data.database - 数据库名称
 * @param {string} data.sql - 要执行的SQL语句
 * @param {number} data.timeout - 查询超时时间（毫秒），可选
 * @returns {Promise<any>} - 包含查询结果的Promise
 */
export const executeQuery = async (data) => {
  try {
    const response = await queryRequest({
      url: '/tenant/api/v1/query/execute',
      method: 'post',
      data
    });
    return response;
  } catch (error) {
    console.error('执行SQL查询失败:', error);
    throw error;
  }
};

/**
 * 获取查询执行计划
 * @param {Object} data - 包含查询信息的对象
 * @param {string} data.instanceId - 实例ID
 * @param {string} data.database - 数据库名称
 * @param {string} data.sql - 要分析的SQL语句
 * @returns {Promise<any>} - 包含执行计划的Promise
 */
export const getExecutionPlan = async (data) => {
  try {
    const response = await queryRequest({
      url: '/tenant/api/v1/query/explain',
      method: 'post',
      data
    });
    return response;
  } catch (error) {
    console.error('获取查询执行计划失败:', error);
    throw error;
  }
};

/**
 * 终止查询会话
 * @param {Object} data - 包含会话信息的对象
 * @param {string} data.instanceId - 实例ID
 * @param {string} data.sessionId - 会话ID
 * @returns {Promise<any>} - 包含终止结果的Promise
 */
export const killSession = async (data) => {
  try {
    const response = await queryRequest({
      url: '/tenant/api/v1/query/kill',
      method: 'post',
      data
    });
    return response;
  } catch (error) {
    console.error('终止查询会话失败:', error);
    throw error;
  }
};

/**
 * 获取查询历史记录
 * @param {Object} params - 查询参数
 * @param {string} params.instanceId - 实例ID
 * @param {number} params.page - 页码
 * @param {number} params.pageSize - 每页记录数
 * @param {string} params.startTime - 开始时间，可选
 * @param {string} params.endTime - 结束时间，可选
 * @param {string} params.keyword - 关键词搜索，可选
 * @returns {Promise<any>} - 包含历史记录的Promise
 */
export const getQueryHistory = async (params) => {
  try {
    const response = await queryRequest({
      url: '/tenant/api/v1/query/history',
      method: 'get',
      params
    });
    return response;
  } catch (error) {
    console.error('获取查询历史记录失败:', error);
    throw error;
  }
};

/**
 * 保存SQL查询
 * @param {Object} data - 保存的SQL信息
 * @param {string} data.title - SQL标题
 * @param {string} data.content - SQL内容
 * @param {string} data.scope - 适用范围('current'或'all')
 * @param {string} data.instanceId - 实例ID，如果scope为'current'则必须
 * @param {string} data.database - 数据库名称，如果scope为'current'则必须
 * @returns {Promise<any>} - 包含保存结果的Promise
 */
export const saveSql = async (data) => {
  try {
    const response = await queryRequest({
      url: '/tenant/api/v1/query/sql/save',
      method: 'post',
      data
    });
    return response;
  } catch (error) {
    console.error('保存SQL失败:', error);
    throw error;
  }
};

/**
 * 获取已保存的SQL列表
 * @param {Object} params - 查询参数
 * @param {string} params.instanceId - 实例ID，可选
 * @param {string} params.database - 数据库名称，可选
 * @returns {Promise<any>} - 包含已保存SQL列表的Promise
 */
export const getSavedSqlList = async (params = {}) => {
  try {
    const response = await queryRequest({
      url: '/tenant/api/v1/query/sql/list',
      method: 'get',
      params
    });
    return response;
  } catch (error) {
    console.error('获取已保存SQL列表失败:', error);
    throw error;
  }
};

/**
 * 更新已保存的SQL
 * @param {Object} data - 更新的SQL信息
 * @param {string} data.id - SQL ID
 * @param {string} data.title - SQL标题
 * @param {string} data.content - SQL内容
 * @param {string} data.scope - 适用范围('current'或'all')
 * @returns {Promise<any>} - 包含更新结果的Promise
 */
export const updateSavedSql = async (data) => {
  try {
    const response = await queryRequest({
      url: '/tenant/api/v1/query/sql/update',
      method: 'post',
      data
    });
    return response;
  } catch (error) {
    console.error('更新SQL失败:', error);
    throw error;
  }
};

/**
 * 删除已保存的SQL
 * @param {Object} data - 要删除的SQL信息
 * @param {string} data.id - SQL ID
 * @returns {Promise<any>} - 包含删除结果的Promise
 */
export const deleteSavedSql = async (data) => {
  try {
    const response = await queryRequest({
      url: '/tenant/api/v1/query/sql/delete',
      method: 'post',
      data
    });
    return response;
  } catch (error) {
    console.error('删除SQL失败:', error);
    throw error;
  }
};

/**
 * 添加查询历史记录
 * @param {Object} data - 查询历史信息
 * @param {string} data.instanceId - 实例ID
 * @param {string} data.schemaName - 数据库名称
 * @param {string} data.sql - SQL语句
 * @param {string} data.result - 查询结果描述
 * @param {string} data.status - 查询状态(success/error)
 * @param {number} data.executeTime - 执行时间(秒)
 * @returns {Promise<any>} - 包含添加结果的Promise
 */
export const addQueryHistory = async (data) => {
  try {
    const response = await queryRequest({
      url: '/tenant/api/v1/query/history/add',
      method: 'post',
      data
    });
    return response;
  } catch (error) {
    console.error('添加查询历史记录失败:', error);
    throw error;
  }
};

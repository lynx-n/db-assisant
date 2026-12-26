import request from './request';

/**
 * 获取变更任务列表
 * @param {Object} params 查询参数
 * @param {string} params.type 脚本类型
 * @param {string} params.status 审核状态
 * @param {string} params.createdBy 创建人
 * @param {string} params.startDate 开始日期
 * @param {string} params.endDate 结束日期
 * @param {number} params.pageNum 页码
 * @param {number} params.pageSize 每页数量
 * @returns {Promise} 包含变更任务列表的Promise
 */
export function listAuditTasks(params) {
  return request({
    url: '/tenant/api/v1/change/audit/task',
    method: 'get',
    params
  });
}

/**
 * 创建审核任务
 * @param {Object} formData 表单数据
 * @param {string} formData.instanceId 实例ID
 * @param {File} formData.file 文件
 * @returns {Promise} 包含创建结果的Promise
 */
export function createAuditTask(formData) {
  return request({
    url: '/tenant/api/v1/change/audit/task',
    method: 'post',
    data: formData,
    headers: {
      'Content-Type': 'multipart/form-data'
    }
  });
}

/**
 * 创建SQL变更
 * @param {Object} data 变更数据
 * @param {string} data.name 变更名称
 * @param {string} data.content SQL内容
 * @returns {Promise} 包含创建结果的Promise
 */
export function createSqlChange(data) {
  return request({
    url: '/tenant/api/v1/change/sql',
    method: 'post',
    data
  });
}


/**
 * 审核变更
 * @param {Object} data 审核数据
 * @param {string} data.id 变更ID
 * @param {string} data.status 审核状态
 * @param {string} data.auditResult 审核结果
 * @returns {Promise} 包含审核结果的Promise
 */
export function auditChange(data) {
  return request({
    url: '/tenant/api/v1/change/audit',
    method: 'post',
    data
  });
}

/**
 * 删除变更
 * @param {string} id 变更ID
 * @returns {Promise} 包含删除结果的Promise
 */
export function deleteAuditTask(id) {
  return request({
    url: `/tenant/api/v1/change/audit/task/${id}`,
    method: 'delete'
  });
}

/**
 * 获取审核任务详情列表（SQL执行列表）
 * @param {Object} params 查询参数
 * @param {number} params.auditTaskId 审核任务ID
 * @param {number} params.page 页码
 * @param {number} params.pageSize 每页数量
 * @returns {Promise} 包含审核任务详情列表的Promise
 */
export function listAuditTaskDetail(params) {
  return request({
    url: '/tenant/api/v1/change/audit/task/detail',
    method: 'get',
    params
  });
}
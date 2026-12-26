import request from './request';

/**
 * 获取账号列表
 * @param {Object} params 查询参数
 * @param {string} params.instanceId 实例ID
 * @param {string} params.accountType 账号类型
 * @param {string} params.AccountCategory 账号类别
 * @param {number} params.page 页码
 * @param {number} params.pageSize 每页数量
 * @returns {Promise} 包含账号列表的Promise
 */
export function listAccount(params) {
  return request({
    url: '/tenant/api/v1/account/list',
    method: 'post',
    data: params
  });
}

/**
 * 创建账号
 * @param {Object} data 账号数据
 * @returns {Promise} 包含创建结果的Promise
 */
export function createAccount(data) {
  return request({
    url: '/tenant/api/v1/account',
    method: 'post',
    data
  });
}

/**
 * 更新账号
 * @param {Object} data 账号数据
 * @returns {Promise} 包含更新结果的Promise
 */
export function updateAccount(data) {
  return request({
    url: '/tenant/api/v1/account/update',
    method: 'post',
    data
  });
}

/**
 * 删除账号
 * @param {string} id 账号ID
 * @returns {Promise} 包含删除结果的Promise
 */
export function deleteAccount(id) {
  return request({
    url: '/tenant/api/v1/account/delete',
    method: 'post',
    data: { id }
  });
}


export function listAccountPrivileges(params) {
  return request({
    url: '/tenant/api/v1/meta/privilege',
    method: 'GET',
    params: params
  });
}

export function grantAccountPrivileges(data) {
  return request({
    url: '/tenant/api/v1/account/grant',
    method: 'post',
    data: data
  });
}
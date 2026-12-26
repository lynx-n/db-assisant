import request from './request';

/**
 * 获取实例列表数据
 * @param {Object} params - 查询参数
 * @returns {Promise<any>} - 包含实例列表数据的 Promise
 */
export const listInstance = async (params = {}) => {
  try {
    const response = await request({ url: '/tenant/api/v1/instance/list', method: 'post', data:params });
    return response;
  } catch (error) {
    console.error('获取实例列表失败:', error);
    throw error;
  }
}


export function getMetaInfo(params) {
  return request({
    url: '/tenant/api/v1/meta',
    method: 'get',
    params: params
  });
}
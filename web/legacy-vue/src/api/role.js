import request from './request';

// 获取角色列表
// params 应包含 projectId，以及可选的分页、关键字等查询参数
export function listRoles(params) {
  const { projectId, ...query } = params;
  return request({
    url: `/tenant/api/v1/auth/role`,
    method: 'get',
    params: query
  });
}

// 创建角色
export function createRole(data) {
  return request({
    url: `/tenant/api/v1/auth/role`,
    method: 'post',
    data
  });
}

// 更新角色
export function updateRole(data) {
  return request({
    url: `/tenant/api/v1/auth/role`,
    method: 'put',
    data
  });
}

// 更新角色状态（启用/禁用）
export function updateRoleStatus(roleId, statusData) {
  // 若后端采用同一PUT接口，通过传递status字段更新
  return request({
    url: `/tenant/api/v1/auth/role`,
    method: 'put',
    data: { id: roleId, ...statusData }
  });
}

// 删除角色
export function deleteRole(roleId) {
  return request({
    url: `/tenant/api/v1/auth/role/${roleId}`,
    method: 'delete'
  });
}

// 获取权限列表
export function getPermissions(tenantId) {
  return request({
    url: `/api/permissions?tenantId=${tenantId}`,
    method: 'get'
  });
}

// 更新角色权限
export function updateRolePermissions(roleId, permissions) {
  return request({
    url: `/tenant/api/v1/auth/role/${roleId}/permissions`,
    method: 'post',
    data: { permissions }
  });
}

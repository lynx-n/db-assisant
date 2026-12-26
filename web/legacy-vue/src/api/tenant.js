import request from "./request";

// 获取租户列表
export function getTenants(params) {
  // 实际API调用
  return request({
    url: "/tenant/api/v1/auth/tenant",
    method: "get",
    params,
  });
}

// 创建租户
export function createTenant(data) {
  return request({
    url: "/tenant/api/v1/auth/tenant",
    method: "post",
    data,
  });
}

// 更新租户
export function updateTenant(data) {
  return request({
    url: `/tenant/api/v1/auth/tenant`,
    method: "put",
    data,
  });
}

// 删除租户
export function deleteTenant(tenantId) {
  return request({
    url: `/tenant/api/v1/auth/tenant/${tenantId}`,
    method: "delete",
  });
}

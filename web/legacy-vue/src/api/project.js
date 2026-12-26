import request from "./request";

// 获取项目列表
export function getProjects(params) {
  return request({
    url: "/tenant/api/v1/auth/project",
    method: "get",
    params: params,
  });
}

// 创建项目
export function createProject(data) {
  return request({
    url: "/tenant/api/v1/auth/project",
    method: "post",
    data,
  });
}

// 更新项目
export function updateProject(data) {
  return request({
    url: `/tenant/api/v1/auth/project/${data.id}`,
    method: "put",
    data,
  });
}

// 删除项目
export function deleteProject(id) {
  return request({
    url: `/tenant/api/v1/auth/project/${id}`,
    method: "delete",
  });
}

import request from "./request";

export function listUsers() {
  return request({
    url: "/tenant/api/v1/auth/user/list",
    method: "post",
  });
}

export function updateUser(userId, userData) {
  return request({
    url: `/tenant/api/v1/auth/user/update/${userId}`,
    method: "put",
    data: userData,
  });
}

export function createUser(userData) {
  return request({
    url: "/tenant/api/v1/auth/user/create",
    method: "post",
    data: userData,
  });
}

export function deleteUser(userId) {
  return request({
    url: `/tenant/api/v1/auth/user/delete/${userId}`,
    method: "delete",
  });
}

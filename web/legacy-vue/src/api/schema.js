import request from './request';

export const listSchema = (params) => {
  return request({
    url: `/tenant/api/v1/schema/list`,
    method: 'post',
    data:params
  });
};

export const createSchema = (params) => {
  return request({
    url: `/tenant/api/v1/schema`,
    method: 'post',
    data: params
  });
};
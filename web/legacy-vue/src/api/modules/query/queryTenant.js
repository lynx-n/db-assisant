import { tenantRequest } from "../../core/http";

const baseURL = "/tenant/api/v1";

export const executeQuery = (data) =>
  tenantRequest.post(`${baseURL}/query/execute`, data);
export const getExecutionPlan = (data) =>
  tenantRequest.post(`${baseURL}/query/explain`, data);
export const killSession = (data) =>
  tenantRequest.post(`${baseURL}/query/kill`, data);
export const getQueryHistory = (params) =>
  tenantRequest.get(`${baseURL}/query/history`, { params });
export const saveSql = (data) =>
  tenantRequest.post(`${baseURL}/query/sql/save`, data);
export const getSavedSqlList = (params = {}) =>
  tenantRequest.get(`${baseURL}/query/sql/list`, { params });
export const updateSavedSql = (data) =>
  tenantRequest.post(`${baseURL}/query/sql/update`, data);
export const deleteSavedSql = (data) =>
  tenantRequest.post(`${baseURL}/query/sql/delete`, data);
export const addQueryHistory = (data) =>
  tenantRequest.post(`${baseURL}/query/history/add`, data);

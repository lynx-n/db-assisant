import request from './request';
import { 
  sessionsMockData, 
  sessionDetailMock, 
  spacesMockData, 
  spaceDetailMock,
  spaceOptimizeSuggestionsMock,
  slowLogsMockData,
  slowLogDetailMock,
  slowLogOptimizeMock
} from '../mock/diagnosisMock';

// 判断是否使用模拟数据
const useMockData = true;

// 会话管理相关API
export function listSessions(params) {
  if (useMockData) {
    return Promise.resolve(sessionsMockData);
  }
  return request({
    url: '/api/diagnosis/sessions',
    method: 'get',
    params
  });
}

export function getSessionDetail(id) {
  if (useMockData) {
    return Promise.resolve(sessionDetailMock);
  }
  return request({
    url: `/api/diagnosis/sessions/${id}`,
    method: 'get'
  });
}

export function terminateSession(id) {
  if (useMockData) {
    return Promise.resolve({ success: true, message: '会话已成功终止' });
  }
  return request({
    url: `/api/diagnosis/sessions/${id}/terminate`,
    method: 'post'
  });
}

// 添加killSession作为terminateSession的别名，兼容SessionManage.vue中的导入
export const killSession = terminateSession;

// 空间管理相关API
export function listSpaceData(params) {
  if (useMockData) {
    return Promise.resolve(spacesMockData);
  }
  return request({
    url: '/api/diagnosis/spaces',
    method: 'get',
    params
  });
}

export function getSpaceDetail(id) {
  if (useMockData) {
    return Promise.resolve(spaceDetailMock);
  }
  return request({
    url: `/api/diagnosis/spaces/${id}`,
    method: 'get'
  });
}

export function getSpaceOptimizeSuggestions(id) {
  if (useMockData) {
    return Promise.resolve(spaceOptimizeSuggestionsMock);
  }
  return request({
    url: `/api/diagnosis/spaces/${id}/optimize`,
    method: 'get'
  });
}

// 慢日志管理相关API
export function listSlowLogs(params) {
  if (useMockData) {
    return Promise.resolve(slowLogsMockData);
  }
  return request({
    url: '/api/diagnosis/slow-logs',
    method: 'get',
    params
  });
}

export function getSlowLogDetail(id) {
  if (useMockData) {
    return Promise.resolve(slowLogDetailMock);
  }
  return request({
    url: `/api/diagnosis/slow-logs/${id}`,
    method: 'get'
  });
}

export function getSlowLogOptimizeSuggestions(id) {
  if (useMockData) {
    return Promise.resolve(slowLogOptimizeMock);
  }
  return request({
    url: `/api/diagnosis/slow-logs/${id}/optimize`,
    method: 'get'
  });
}

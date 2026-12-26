import axios from 'axios';
import { getToken } from '@/utils/auth';

// 创建不同侧实例
const createInstance = (baseURL) => {
  const instance = axios.create({
    baseURL,
    timeout: 15000,
    headers: { 'Content-Type': 'application/json' }
  });

  // 请求拦截器
  instance.interceptors.request.use(
    config => {
      // 自动添加token
      const token = getToken();
      if (token) {
        config.headers.Authorization = `Bearer ${token}`;
      }
      return config;
    },
    error => Promise.reject(error)
  );

  // 响应拦截器
  instance.interceptors.response.use(
    response => {
      // 统一处理业务成功响应
      if (response.data.code === 0) {
        return response.data.data;
      }
      return Promise.reject(response.data);
    },
    error => {
      // 统一处理HTTP错误
      const errorMsg = error.response?.data?.message || 
                      error.message || 
                      '请求异常，请稍后重试';
      
      // 特殊状态码处理
      if (error.response?.status === 401) {
        console.error('认证过期，需要重新登录');
        // 这里可触发登出逻辑
      }
      
      return Promise.reject({
        code: error.response?.status || -1,
        message: errorMsg
      });
    }
  );

  return instance;
};

// 核心请求方法
const createRequest = (instance) => ({
  get: (url, params, config) => 
    instance.get(url, { params, ...config }),
  
  post: (url, data, config) => 
    instance.post(url, data, config),
  
  put: (url, data, config) => 
    instance.put(url, data, config),
  
  delete: (url, data, config) => 
    instance.delete(url, { data, ...config }),
  
  // 其他方法...
});

// 创建不同侧的请求对象
export const tenantRequest = createRequest(
  createInstance(import.meta.env.VITE_TENANT_API_BASE)
);

export const adminRequest = createRequest(
  createInstance(import.meta.env.VITE_ADMIN_API_BASE)
);
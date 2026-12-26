import axios from 'axios';
import apiConfig from '../config/api.config';

/**
 * 创建请求实例
 * @param {string} serviceType - 服务类型，对应 apiConfig 中的键名
 * @returns {AxiosInstance} - axios 实例
 */
const createRequest = (serviceType = 'default') => {
  const env = process.env.NODE_ENV || 'development';
  const baseURL = apiConfig[env][serviceType] || apiConfig[env].default;
  
  return axios.create({
    baseURL,
    timeout: 10000, // 请求超时时间
    headers: {
      'Content-Type': 'application/json'
    }
  });
};

// 创建默认 axios 实例
const request = createRequest();

// 请求拦截器
request.interceptors.request.use(
  config => {
    // 可以在这里添加认证信息，如 token
    // const token = localStorage.getItem('token');
    // if (token) {
    //   config.headers['Authorization'] = `Bearer ${token}`;
    // }
    return config;
  },
  error => {
    console.error('请求错误:', error);
    return Promise.reject(error);
  }
);

// 响应拦截器
request.interceptors.response.use(
  response => {
    const res = response.data;
    // 根据后端返回的状态码判断请求是否成功
    if (res.code !== 200 && res.code !== 0) {
      console.error('接口返回错误:', res.msg || '未知错误');
      return Promise.reject(new Error(res.msg || '未知错误'));
    } else {
      return res;
    }
  },
  error => {
    console.error('响应错误:', error);
    return Promise.reject(error);
  }
);

export default request;

/**
 * 获取指定服务类型的请求实例
 * @param {string} serviceType - 服务类型
 * @returns {AxiosInstance} - axios 实例
 */
export const getServiceRequest = (serviceType) => {
  const serviceRequest = createRequest(serviceType);
  
  // 添加请求拦截器
  serviceRequest.interceptors.request.use(
    config => {
      // 可以在这里添加认证信息，如 token
      // const token = localStorage.getItem('token');
      // if (token) {
      //   config.headers['Authorization'] = `Bearer ${token}`;
      // }
      return config;
    },
    error => {
      console.error('请求错误:', error);
      return Promise.reject(error);
    }
  );

  // 添加响应拦截器
  serviceRequest.interceptors.response.use(
    response => {
      const res = response.data;
      // 根据后端返回的状态码判断请求是否成功
      if (res.code !== 200 && res.code !== 0) {
        console.error('接口返回错误:', res.msg || '未知错误');
        return Promise.reject(new Error(res.msg || '未知错误'));
      } else {
        return res;
      }
    },
    error => {
      console.error('响应错误:', error);
      return Promise.reject(error);
    }
  );
  
  return serviceRequest;
};

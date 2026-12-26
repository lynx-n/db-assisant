/**
 * API服务配置
 * 不同服务的域名配置
 */
const apiConfig = {
  // 开发环境配置 - 使用相对路径，通过 Vite 代理转发
  development: {
    // 默认API服务
    default: '',
    // 查询服务
    query: '',
    // 其他服务可以在这里添加
    // user: '',
    // admin: '',
  },
  // 生产环境配置
  production: {
    default: '',
    query: '',
    // 其他服务可以在这里添加
  }
};

export default apiConfig;

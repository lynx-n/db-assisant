import { createApp } from 'vue'
import App from './App.vue'
import Antd from 'ant-design-vue'
import 'ant-design-vue/dist/reset.css'
import { createRouter, createWebHistory } from 'vue-router'
import './style.css'

const router = createRouter({
  history: createWebHistory(),
  routes: [
    {
      path: '/',
      redirect: '/login'
    },
    {
      path: '/login',
      name: 'Login',
      component: () => import('./views/Login.vue'),
      meta: { title: '登录', requiresAuth: false }
    },
    {
      path: '/instance',
      redirect: '/instance/list'
    },
    {
      path: '/instance/list',
      name: 'InstanceList',
      component: () => import('./views/instance/InstanceList.vue'),
      meta: { title: '实例列表', requiresAuth: true }
    },
    {
      path: '/instance/:id',
      name: 'InstanceDetail',
      component: () => import('./views/instance/InstanceDetail.vue'),
      meta: { title: '实例详情', requiresAuth: true }
    },
    {
      path: '/instance/schema',
      name: 'SchemaManage',
      component: () => import('./views/instance/SchemaManage.vue'),
      meta: { title: '模式管理', requiresAuth: true }
    },
    {
      path: '/instance/account',
      name: 'AccountManage',
      component: () => import('./views/instance/AccountManage.vue'),
      meta: { title: '账号管理', requiresAuth: true }
    },
    {
      path: '/query/console',
      name: 'QueryConsole',
      component: () => import('./views/query/QueryConsole.vue'),
      meta: { title: '查询控制台', requiresAuth: true }
    },
    {
      path: '/db-change/online',
      name: 'OnlineChange',
      component: () => import('./views/db-change/OnlineChange.vue'),
      meta: { title: '在线变更', requiresAuth: true }
    },
    {
      path: '/db-change/ghost',
      name: 'GhostChange',
      component: () => import('./views/db-change/GhostChange.vue'),
      meta: { title: 'GH-OST变更', requiresAuth: true }
    },
    {
      path: '/db-change/online/detail/:id',
      name: 'ChangeDetail',
      component: () => import('./views/db-change/ChangeDetail.vue'),
      meta: { title: '变更详情', requiresAuth: true }
    },
    {
        path: '/db-change/ghost/detail/:id',
        name: 'GhostChangeDetail',
        component: () => import('./views/db-change/GhostChangeDetail.vue'),
        meta: { title: 'GH-OST变更详情', requiresAuth: true }
    },
    {
        path: '/health-inspection',
        name: 'HealthInspection',
        component: () => import('./views/health-inspection/HealthInspection.vue'),
        meta: { title: '健康巡检', requiresAuth: true }
    },
    {
        path: '/health-inspection/report/:id',
        name: 'HealthInspectionReport',
        component: () => import('./views/health-inspection/ReportDetail.vue'),
        meta: { title: '巡检报告详情', requiresAuth: true }
    },
    {
        path: '/system/config',
        name: 'SystemConfig',
        component: () => import('./views/system/SystemConfig.vue'),
        meta: { title: '系统配置', requiresAuth: true }
    },
    {
        path: '/permission/tenant',
        name: 'TenantManage',
        component: () => import('./views/permission/TenantManage.vue'),
        meta: { title: '租户管理', requiresAuth: true }
    },
    {
        path: '/permission/project',
        name: 'ProjectManage',
        component: () => import('./views/permission/ProjectManage.vue'),
        meta: { title: '项目管理', requiresAuth: true }
    },
    {
        path: '/permission/role',
        name: 'RoleManage',
        component: () => import('./views/permission/RoleManage.vue'),
        meta: { title: '角色管理', requiresAuth: true }
    },
    {
        path: '/permission/user',
        name: 'UserManage',
        component: () => import('./views/permission/UserManage.vue'),
        meta: { title: '用户管理', requiresAuth: true }
    },
    {
        path: '/permission/resource',
        name: 'ResourcePermission',
        component: () => import('./views/permission/ResourcePermission.vue'),
        meta: { title: '资源权限', requiresAuth: true }
    },
    {
        path: '/diagnosis/session',
        name: 'SessionManage',
        component: () => import('./views/diagnosis/SessionManage.vue'),
        meta: { title: '会话管理', requiresAuth: true }
    },
    {
        path: '/diagnosis/space',
        name: 'SpaceManage',
        component: () => import('./views/diagnosis/SpaceManage.vue'),
        meta: { title: '空间管理', requiresAuth: true }
    },
    {
        path: '/diagnosis/slow-log',
        name: 'SlowLogManage',
        component: () => import('./views/diagnosis/SlowLogManage.vue'),
        meta: { title: '慢日志管理', requiresAuth: true }
    }
  ]
})

// 添加路由守卫
router.beforeEach((to, from, next) => {
  // 设置页面标题
  document.title = to.meta && to.meta.title ? `${to.meta.title} - 数据库助手` : '数据库助手';
  
  // 检查路由是否需要登录
  const requiresAuth = to.matched.some(record => record.meta.requiresAuth !== false);
  const isAuthenticated = localStorage.getItem('token');
  
  // 如果需要登录但没有登录，重定向到登录页
  if (requiresAuth && !isAuthenticated) {
    next({ name: 'Login', query: { redirect: to.fullPath } });
  } 
  // 如果已经登录但访问登录页，重定向到首页
  else if (to.name === 'Login' && isAuthenticated) {
    next({ name: 'InstanceList' });
  }
  else {
    next();
  }
});

const app = createApp(App)
app.use(Antd)
app.use(router)
app.mount('#app')

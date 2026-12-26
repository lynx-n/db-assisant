export default {
  path: '/permission',
  name: 'Permission',
  component: () => import('@/layouts/MainLayout.vue'),
  meta: {
    title: '权限管理',
    icon: 'safety-certificate'
  },
  children: [
    {
      path: 'tenant',
      name: 'TenantManage',
      component: () => import('@/views/permission/TenantManage.vue'),
      meta: {
        title: '租户管理'
      }
    },
    {
      path: 'project',
      name: 'ProjectManage',
      component: () => import('@/views/permission/ProjectManage.vue'),
      meta: {
        title: '项目管理'
      }
    },
    {
      path: 'role',
      name: 'RoleManage',
      component: () => import('@/views/permission/RoleManage.vue'),
      meta: {
        title: '角色管理'
      }
    },
    {
      path: 'user',
      name: 'UserManage',
      component: () => import('@/views/permission/UserManage.vue'),
      meta: {
        title: '用户管理'
      }
    },
    {
      path: 'resource',
      name: 'ResourceManage',
      component: () => import('@/views/permission/ResourceManage.vue'),
      meta: {
        title: '资源权限'
      }
    }
  ]
}

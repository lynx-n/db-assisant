<template>
  <a-layout class="main-layout" style="min-height: 100vh" v-if="isReady">
    <a-layout-sider v-model:collapsed="collapsed" collapsible :class="{ 'ant-layout-sider-light': true }" style="background: #fff" :trigger="null" :collapsed-width="64">
      <div class="logo">
        <img src="../assets/logo.svg" alt="Logo" class="logo-img" />
        <span v-show="!collapsed" class="logo-text" style="color: #1890ff">DevOps 平台</span>
      </div>
      <a-menu
        v-model:selectedKeys="selectedKeys"
        v-model:openKeys="openKeys"
        mode="inline"
        :style="{ height: '100%', borderRight: 0 }"
        @select="onMenuSelect"
      >
        <a-sub-menu key="instance">
          <template #title>
            <database-outlined />
            <span>实例管理</span>
          </template>
          <a-menu-item key="instance-list">
            <router-link to="/instance/list">实例管理</router-link>
          </a-menu-item>
          <a-menu-item key="schema-manage">
            <router-link to="/instance/schema">数据库管理</router-link>
          </a-menu-item>
          <a-menu-item key="account-manage">
            <router-link to="/instance/account">账号管理</router-link>
          </a-menu-item>
        </a-sub-menu>
        <a-sub-menu key="db-change">
          <template #title>
            <ordered-list-outlined />
            <span>变更管理</span>
          </template>
          <a-menu-item key="online-change">
            <router-link to="/db-change/online">在线变更</router-link>
          </a-menu-item>
          <a-menu-item key="ghost-change">
            <router-link to="/db-change/ghost">GH-OST变更</router-link>
          </a-menu-item>
        </a-sub-menu>
        <a-sub-menu key="db-query">
          <template #title>
            <search-outlined />
            <span>数据查询</span>
          </template>
          <a-menu-item key="db-query">
            <router-link to="/query/console">查询控制台</router-link>
          </a-menu-item>
        </a-sub-menu>
        <a-sub-menu>
          <template #title>
            <download-outlined />
            <span>数据提取</span>
          </template>
          <a-menu-item key="dhealth-inspectio">
            <router-link to="/health-inspection">数据提取</router-link>
          </a-menu-item>
        </a-sub-menu>
        <a-sub-menu key="health-inspection">
          <template #title>
            <sync-outlined />
            <span>健康巡检</span>
          </template>
          <a-menu-item key="instance-inspection">
            <router-link to="/health-inspection">实例巡检</router-link>
          </a-menu-item>
        </a-sub-menu>
        <a-sub-menu key="intelligent-diagnosis">
          <template #title>
            <medicine-box-outlined />
            <span>智能诊断</span>
          </template>
          <a-menu-item key="session-manage">
            <router-link to="/diagnosis/session">会话管理</router-link>
          </a-menu-item>
          <a-menu-item key="space-manage">
            <router-link to="/diagnosis/space">空间管理</router-link>
          </a-menu-item>
          <a-menu-item key="slow-log-manage">
            <router-link to="/diagnosis/slow-log">慢日志管理</router-link>
          </a-menu-item>
        </a-sub-menu>
        <a-menu-item key="6">
          <alert-outlined />
          <span>监控告警</span>
        </a-menu-item>
        <a-sub-menu key="permission">
          <template #title>
            <safety-certificate-outlined />
            <span>权限管理</span>
          </template>
          <a-menu-item key="tenant-manage">
            <router-link to="/permission/tenant">租户管理</router-link>
          </a-menu-item>
          <a-menu-item key="project-manage">
            <router-link to="/permission/project">项目管理</router-link>
          </a-menu-item>
          <a-menu-item key="role-manage">
            <router-link to="/permission/role">角色管理</router-link>
          </a-menu-item>
          <a-menu-item key="user-manage">
            <router-link to="/permission/user">用户管理</router-link>
          </a-menu-item>
          <a-menu-item key="permission-manage">
            <router-link to="/permission/resource">资源权限</router-link>
          </a-menu-item>
        </a-sub-menu>
        <a-sub-menu key="system">
          <template #title>
            <setting-outlined />
            <span>系统设置</span>
          </template>
          <a-menu-item key="system-config">
            <router-link to="/system/config">系统配置</router-link>
          </a-menu-item>
        </a-sub-menu>
      </a-menu>
    </a-layout-sider>
    <a-layout>
      <a-layout-header class="main-header" style="height: 48px; line-height: 48px; padding: 0 16px;">
        <div class="header-content" style="height: 100%;">
          <div class="header-left">
            <div class="menu-fold-btn" @click="toggleCollapsed">
              <menu-unfold-outlined v-if="collapsed" />
              <menu-fold-outlined v-else />
            </div>
            <div class="header-item">
              <div class="header-item-icon"><global-outlined /></div>
              <a-select
                v-model:value="selectedRegion"
                style="width: 180px"
                :bordered="false"
                :dropdown-match-select-width="false"
                :dropdown-style="{ minWidth: '180px' }"
                class="header-select"
              >
                <a-select-option value="1">上海数据中心</a-select-option>
                <a-select-option value="2">北京数据中心</a-select-option>
                <a-select-option value="3">广州数据中心</a-select-option>
              </a-select>
            </div>
            
            <div class="header-divider"></div>
            
            <div class="header-item">
              <div class="header-item-icon"><team-outlined /></div>
              <a-select
                v-model:value="selectedTenant"
                style="width: 120px"
                :bordered="false"
                :dropdown-match-select-width="false"
                class="header-select"
              >
                <a-select-option value="1">租户面</a-select-option>
                <a-select-option value="2">管理面</a-select-option>
              </a-select>
            </div>
            
            <div class="header-divider"></div>
            
            <div class="header-item">
              <div class="header-item-icon"><apartment-outlined /></div>
              <a-tree-select
                v-model:value="selectedTeam"
                style="width: 200px"
                :dropdown-style="{ maxHeight: '400px', overflow: 'auto', minWidth: '300px' }"
                :tree-data="treeData"
                :field-names="{ children: 'children', label: 'title', value: 'value' }"
                placeholder="选择部门"
                :bordered="false"
                show-search
                :tree-line="true"
                :tree-default-expanded-keys="['dev', 'dev-1', 'dev-2', 'ops']"
                tree-default-expand-all
                :dropdown-match-select-width="false"
                class="header-select"
              >
                <template #title="{ value, title }">
                  <span>{{ getFullPath(value) }}</span>
                </template>
              </a-tree-select>
            </div>
          </div>
          <div class="header-right">
            <a-badge dot>
              <a-button type="text" shape="circle" class="notification-btn">
                <template #icon><bell-outlined /></template>
              </a-button>
            </a-badge>
            <a-dropdown>
              <div class="user-profile">
                <a-avatar style="background-color: #1890ff">陈</a-avatar>
                <span class="user-name">陈思远</span>
              </div>
              <template #overlay>
                <a-menu>
                  <a-menu-item key="profile">
                    <user-outlined />
                    <span>个人信息</span>
                  </a-menu-item>
                  <a-menu-item key="settings">
                    <setting-outlined />
                    <span>账号设置</span>
                  </a-menu-item>
                  <a-menu-divider />
                  <a-menu-item key="logout" @click="handleLogout" class="logout-button">
                    <transition name="icon-rotate" mode="out-in">
                      <logout-outlined :style="{ fontSize: '16px' }" />
                    </transition>
                    <span>退出登录</span>
                  </a-menu-item>
                </a-menu>
              </template>
            </a-dropdown>
          </div>
        </div>
      </a-layout-header>
      <a-layout-content style="margin: 16px; padding: 16px; background: #fff;">
        <router-view></router-view>
      </a-layout-content>
    </a-layout>
  </a-layout>
</template>

<script setup>
import { ref, h, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { message } from 'ant-design-vue'
import {
  DatabaseOutlined,
  SyncOutlined,
  SearchOutlined,
  DownloadOutlined,
  MonitorOutlined,
  AlertOutlined,
  SettingOutlined,
  GlobalOutlined,
  TeamOutlined,
  ApartmentOutlined,
  BellOutlined,
  UserOutlined,
  LogoutOutlined,
  MenuFoldOutlined,
  SafetyCertificateOutlined,
  MenuUnfoldOutlined,
  EditOutlined,
  OrderedListOutlined,
  MedicineBoxOutlined
} from '@ant-design/icons-vue'

// 注册图标组件
const icons = {
  DatabaseOutlined,
  SyncOutlined,
  SearchOutlined,
  DownloadOutlined,
  MonitorOutlined,
  AlertOutlined,
  SettingOutlined,
  GlobalOutlined,
  TeamOutlined,
  ApartmentOutlined,
  BellOutlined,
  UserOutlined,
  LogoutOutlined,
  MenuFoldOutlined,
  MenuUnfoldOutlined,
  EditOutlined,
  MedicineBoxOutlined
}

const collapsed = ref(false)
const selectedKeys = ref(['instance-list'])
const openKeys = ref(['instance'])
const selectedRegion = ref('1')
const selectedTenant = ref('1')
const selectedTeam = ref('dev-1')
const router = useRouter()

// 添加isReady状态，控制布局组件的显示
const isReady = ref(false)

// 组件挂载后将isReady设置为true
onMounted(() => {
  // 添加小延时，确保在DOM更新后再显示布局
  setTimeout(() => {
    isReady.value = true
  }, 50)
  
  // 监听登录状态变化事件
  window.addEventListener('login-state-changed', () => {
    isReady.value = true
  })
})

const onMenuSelect = ({ item, key, selectedKeys }) => {
  // 处理菜单选择
}

// 切换菜单折叠状态
const toggleCollapsed = () => {
  collapsed.value = !collapsed.value
}

// 处理退出登录
const handleLogout = () => {
  // 清除本地存储的登录信息
  localStorage.removeItem('token')
  localStorage.removeItem('user')
  
  // 触发登录状态变化事件
  window.dispatchEvent(new Event('login-state-changed'))
  
  // 显示退出成功提示
  message.success('退出登录成功')
  
  // 添加小延时，确保状态更新完成
  setTimeout(() => {
    // 重定向到登录页面
    router.push('/login')
  }, 100)
}

// 获取部门全路径
const getFullPath = (value) => {
  const findPath = (data, targetValue, path = []) => {
    for (const node of data) {
      const currentPath = [...path, node.title]
      if (node.value === targetValue) {
        return currentPath.join(' / ')
      }
      if (node.children) {
        const result = findPath(node.children, targetValue, currentPath)
        if (result) return result
      }
    }
    return null
  }
  return findPath(treeData, value) || value
}

const treeData = [
  {
    title: '研发中心',
    value: 'dev',
    children: [
      {
        title: '研发一部',
        value: 'dev-1',
        children: [
          {
            title: '前端组',
            value: 'dev-1-1'
          },
          {
            title: '后端组',
            value: 'dev-1-2'
          }
        ]
      },
      {
        title: '研发二部',
        value: 'dev-2',
        children: [
          {
            title: '云平台组',
            value: 'dev-2-1'
          },
          {
            title: '安全组',
            value: 'dev-2-2'
          }
        ]
      }
    ]
  },
  {
    title: '运维中心',
    value: 'ops',
    children: [
      {
        title: '运维一部',
        value: 'ops-1'
      },
      {
        title: '运维二部',
        value: 'ops-2'
      }
    ]
  }
]
</script>

<style scoped>
.main-layout :deep(.ant-layout-content) {
  padding: 16px;
  background: #fff;
}

.main-layout :deep(.ant-layout-sider) {
  box-shadow: 2px 0 8px 0 rgba(29, 35, 41, 0.05);
}

.main-layout :deep(.ant-menu-item),
.main-layout :deep(.ant-menu-submenu-title) {
  height: 40px !important;
  line-height: 40px !important;
  font-size: 13px;
}

.menu-fold-btn {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 40px;
  height: 40px;
  cursor: pointer;
  transition: all 0.3s;
  color: #595959;
  font-size: 16px;
  margin-right: 12px;
  border-radius: 4px;
}

.menu-fold-btn:hover {
  background-color: rgba(0, 0, 0, 0.04);
  color: #1890ff;
}

.logo {
  height: 49px;
  padding: 0 16px;
  display: flex;
  align-items: center;
  overflow: hidden;
  transition: all 0.3s;
  border-bottom: 1px solid #f0f0f0;
  margin-bottom: 8px;
}

:deep(.ant-menu-item) {
  a {
    color: rgba(0, 0, 0, 0.85);
    text-decoration: none;
    
    &:hover {
      color: #1890ff;
    }
  }

  &.ant-menu-item-selected a {
    color: #1890ff;
  }

  .logo-img {
    height: 32px;
    width: 32px;
    flex-shrink: 0;
  }

  .logo-text {
    display: flex;
    align-items: baseline;
    margin-left: 12px;
    white-space: nowrap;

    .logo-text-main {
      font-size: 18px;
      font-weight: 600;
      color: #1890ff;
      letter-spacing: 0.5px;
    }

    .logo-text-sub {
      font-size: 14px;
      color: rgba(0, 0, 0, 0.65);
      margin-left: 4px;
    }
  }
}
.main-header {
  background: #fff;
  padding: 0;
  box-shadow: 0 1px 4px rgba(0, 21, 41, 0.04);
  z-index: 10;
  transition: all 0.2s;
}

.main-header :deep(.ant-avatar) {
  width: 28px;
  height: 28px;
  line-height: 28px;
}

.main-header :deep(.anticon) {
  font-size: 14px;
}

.main-header :deep(.ant-dropdown-trigger) {
  font-size: 13px;
  padding: 0 12px;
  height: 48px;
  line-height: 48px;
  display: inline-flex;
  align-items: center;
  color: rgba(0, 0, 0, 0.65);
}

.main-header :deep(.ant-dropdown-trigger:hover) {
  background: rgba(0, 0, 0, 0.025);
}

.header-content {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 0 16px;
  height: 100%;
}

.header-left {
  display: flex;
  align-items: center;
  gap: 16px;
}

.header-right {
  display: flex;
  align-items: center;
  gap: 16px;
}

.header-item {
  display: flex;
  align-items: center;
  height: 64px;
  padding: 0 8px;
  position: relative;
  transition: all 0.3s;
}

.header-item:hover {
  background-color: rgba(0, 0, 0, 0.02);
}

.header-item-icon {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 28px;
  height: 28px;
  border-radius: 6px;
  background-color: #f0f7ff;
  color: #1890ff;
  margin-right: 8px;
}

.header-divider {
  height: 24px;
  width: 1px;
  background-color: #f0f0f0;
  margin: 0 12px;
}

.header-select {
  font-weight: 500;
}

:deep(.ant-select-selector) {
  padding-left: 0 !important;
  display: flex;
  align-items: center;
}

:deep(.ant-select-selection-search) {
  display: flex;
  align-items: center;
}

:deep(.ant-select:hover .ant-select-selector),
:deep(.ant-tree-select:hover .ant-select-selector) {
  background-color: transparent;
}

.notification-btn {
  font-size: 18px;
}

.user-profile {
  display: flex;
  align-items: center;
  gap: 8px;
  cursor: pointer;
  padding: 4px 8px;
  border-radius: 4px;
  transition: all 0.3s;
}

.user-profile:hover {
  background-color: rgba(0, 0, 0, 0.02);
}

.user-name {
  font-weight: 500;
  margin-left: 8px;
}

/* 退出登录按钮动画 */
.logout-button {
  position: relative;
  overflow: hidden;
  transition: all 0.3s;
}

.logout-button:hover {
  background-color: rgba(255, 77, 79, 0.1) !important;
  color: #ff4d4f !important;
}

/* 图标旋转动画 */
.icon-rotate-enter-active,
.icon-rotate-leave-active {
  transition: all 0.3s;
}

.icon-rotate-enter-from,
.icon-rotate-leave-to {
  opacity: 0;
  transform: rotate(180deg);
}

/* 点击效果 */
.logout-button:active {
  transform: scale(0.98);
}

/* 水波纹效果 */
.logout-button::after {
  content: '';
  position: absolute;
  top: 50%;
  left: 50%;
  width: 5px;
  height: 5px;
  background: rgba(255, 77, 79, 0.3);
  opacity: 0;
  border-radius: 100%;
  transform: scale(1, 1) translate(-50%, -50%);
  transform-origin: 50% 50%;
}

.logout-button:focus:not(:active)::after {
  animation: logout-ripple 0.6s ease-out;
}

@keyframes logout-ripple {
  0% {
    transform: scale(0, 0);
    opacity: 0.5;
  }
  100% {
    transform: scale(20, 20);
    opacity: 0;
  }
}
</style>

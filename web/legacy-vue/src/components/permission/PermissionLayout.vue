<template>
  <div class="permission-layout">
    <div class="permission-sidebar" :class="{ collapsed: sidebarCollapsed }">
      <div class="sidebar-header">
        <h3>{{ title }}</h3>
        <a-button 
          type="text"
          class="collapse-btn"
          @click="toggleSidebar"
        >
          <menu-fold-outlined v-if="!sidebarCollapsed" />
          <menu-unfold-outlined v-else />
        </a-button>
      </div>
      <div class="tree-container">
        <slot name="sidebar"></slot>
      </div>
    </div>
    <div class="permission-content" :class="{ 'full-width': sidebarCollapsed }">
      <slot name="content"></slot>
    </div>
  </div>
</template>

<script setup>
import { ref } from 'vue';
import { MenuFoldOutlined, MenuUnfoldOutlined } from '@ant-design/icons-vue';

// 属性定义
const props = defineProps({
  title: {
    type: String,
    default: '权限管理'
  }
});

// 侧边栏折叠状态
const sidebarCollapsed = ref(false);

// 切换侧边栏
const toggleSidebar = () => {
  sidebarCollapsed.value = !sidebarCollapsed.value;
};
</script>

<style scoped>
.permission-layout {
  display: flex;
  height: 100%;
  min-height: calc(100vh - 120px);
  background-color: #fff;
  border-radius: 2px;
  box-shadow: 0 1px 3px rgba(0, 0, 0, 0.05);
  overflow: hidden;
}

.permission-sidebar {
  width: 240px;
  border-right: 1px solid #f0f0f0;
  transition: width 0.2s;
  overflow: hidden;
  display: flex;
  flex-direction: column;
}

.permission-sidebar.collapsed {
  width: 50px;
}

.sidebar-header {
  padding: 10px;
  border-bottom: 1px solid #f0f0f0;
  display: flex;
  justify-content: space-between;
  align-items: center;
  background-color: #fafafa;
}

.sidebar-header h3 {
  margin: 0;
  font-size: 14px;
  font-weight: 500;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.collapse-btn {
  padding: 2px;
  border: none;
  font-size: 12px;
}

.tree-container {
  padding: 8px;
  overflow-y: auto;
  flex: 1;
}

.permission-content {
  flex: 1;
  padding: 12px;
  overflow-y: auto;
  background-color: #fff;
  transition: all 0.2s;
}

.permission-content.full-width {
  flex: 1;
}

/* 紧凑的树样式 */
:deep(.ant-tree) {
  font-size: 13px;
}

:deep(.ant-tree-treenode) {
  padding: 2px 0;
}

:deep(.ant-tree-node-content-wrapper) {
  padding: 0 4px;
}

/* 紧凑的表单样式 */
:deep(.ant-form-item) {
  margin-bottom: 12px;
}

:deep(.ant-form-item-label) {
  padding-bottom: 4px;
}

:deep(.ant-btn) {
  height: 28px;
  padding: 0 10px;
  font-size: 13px;
}

:deep(.ant-input), :deep(.ant-select) {
  font-size: 13px;
}

/* 响应式调整 */
@media (max-width: 768px) {
  .permission-sidebar {
    width: 200px;
  }
}

@media (max-width: 576px) {
  .permission-layout {
    flex-direction: column;
  }
  
  .permission-sidebar {
    width: 100%;
    height: auto;
    max-height: 300px;
    border-right: none;
    border-bottom: 1px solid #f0f0f0;
  }
  
  .permission-sidebar.collapsed {
    width: 100%;
    max-height: 40px;
  }
}
</style>

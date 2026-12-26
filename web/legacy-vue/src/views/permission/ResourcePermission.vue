<template>
  <div class="resource-permission-container">
    <div class="page-header">
      <div class="selector-area">
        <a-select
          v-model:value="selectedTenant"
          style="width: 200px; margin-right: 16px;"
          placeholder="选择租户"
          @change="handleTenantChange"
        >
          <a-select-option v-for="tenant in tenantOptions" :key="tenant.id" :value="tenant.id">
            {{ tenant.name }}
          </a-select-option>
        </a-select>
        <a-select
          v-model:value="selectedProduct"
          style="width: 200px;"
          placeholder="选择产品"
          @change="handleProductChange"
          :disabled="!selectedTenant"
        >
          <a-select-option v-for="product in productOptions" :key="product.id" :value="product.id">
            {{ product.name }}
          </a-select-option>
        </a-select>
      </div>
    </div>

    <div class="resource-layout">
      <!-- 左侧资源分类导航 -->
      <div class="resource-category-sidebar">
        <div class="sidebar-search">
          <a-input-search
            v-model:value="categorySearchKeyword"
            placeholder="搜索分类"
            size="small"
            @search="handleCategorySearch"
            allow-clear
          />
        </div>
        <a-tree
          class="category-tree"
          :tree-data="categoryTreeData"
          :selectedKeys="selectedCategoryKeys"
          @select="onCategorySelect"
          :show-icon="true"
        >
          <template #title="{ title, count }">
            <span>{{ title }} <span class="category-count">({{ count }})</span></span>
          </template>
          <template #icon>
            <folder-outlined style="color: #1890ff" />
          </template>
        </a-tree>
      </div>

      <!-- 中间接口资源列表 -->
      <div class="resource-list-content">
        <div class="resource-filter-area">
          <div class="filter-left">
            <span class="current-context">当前上下文: {{ currentContext }}</span>
          </div>
          <div class="filter-right">
            <a-select
              v-model:value="statusFilter"
              style="width: 120px; margin-right: 10px;"
              placeholder="状态筛选"
            >
              <a-select-option value="all">全部</a-select-option>
              <a-select-option value="enabled">启用</a-select-option>
              <a-select-option value="disabled">禁用</a-select-option>
            </a-select>
            <a-input-search
              v-model:value="resourceSearchKeyword"
              placeholder="搜索接口"
              size="small"
              style="width: 200px; margin-right: 10px;"
              @search="handleResourceSearch"
              allow-clear
            />
            <a-button size="small" @click="batchEnable" :disabled="selectedRowKeys.length === 0">批量启用</a-button>
            <a-button size="small" @click="batchDisable" :disabled="selectedRowKeys.length === 0" style="margin-left: 8px;">批量禁用</a-button>
          </div>
        </div>
        <a-table
          :columns="resourceColumns"
          :data-source="resourceList"
          :loading="loading"
          :pagination="pagination"
          @change="handleTableChange"
          size="small"
          row-key="id"
          :row-selection="{ selectedRowKeys: selectedRowKeys, onChange: onSelectChange }"
        >
          <template #bodyCell="{ column, record }">
            <template v-if="column.key === 'path'">
              <a @click="showResourceDetail(record)">{{ record.path }}</a>
            </template>
            <template v-if="column.key === 'method'">
              <span :class="getMethodClass(record.method)">{{ record.method }}</span>
            </template>
            <template v-if="column.key === 'permission'">
              <a-tag v-for="perm in record.permissions" :key="perm">{{ perm }}</a-tag>
            </template>
            <template v-if="column.key === 'product'">
              {{ record.product }} > {{ record.subProduct }}
            </template>
            <template v-if="column.key === 'status'">
              <a-switch
                :checked="record.status === 'enabled'"
                checked-children="启用"
                un-checked-children="禁用"
                @change="toggleResourceStatus(record)"
              />
            </template>
            <template v-if="column.key === 'usage'">
              <div class="usage-bar-wrapper">
                <div class="usage-bar" :style="{ width: getUsagePercentage(record.usage) + '%' }"></div>
                <span class="usage-text">{{ record.usage }}/天</span>
              </div>
            </template>
            <template v-if="column.key === 'lastCalled'">
              {{ formatRelativeTime(record.lastCalled) }}
            </template>
            <template v-if="column.key === 'action'">
              <a-space>
                <a-button type="link" size="small" @click="editResource(record)">编辑</a-button>
                <a-button type="link" size="small" @click="copyResource(record)">复制</a-button>
                <a-button type="link" size="small" danger @click="deleteResource(record)">删除</a-button>
              </a-space>
            </template>
          </template>
        </a-table>
      </div>

      <!-- 右侧接口详情面板 -->
      <div class="resource-detail-sidebar" v-if="currentResource">
        <div class="detail-header">
          <h3>{{ currentResource.path }} - 详情</h3>
          <a-button size="small" @click="closeDetailPanel">关闭</a-button>
        </div>
        
        <div class="detail-section">
          <h4>基础信息</h4>
          <a-descriptions size="small" bordered>
            <a-descriptions-item label="接口路径">{{ currentResource.path }}</a-descriptions-item>
            <a-descriptions-item label="HTTP方法">
              <span :class="getMethodClass(currentResource.method)">{{ currentResource.method }}</span>
            </a-descriptions-item>
            <a-descriptions-item label="所属分类">{{ currentResource.categoryPath }}</a-descriptions-item>
            <a-descriptions-item label="创建时间">{{ currentResource.createdAt }}</a-descriptions-item>
            <a-descriptions-item label="更新时间">{{ currentResource.updatedAt }}</a-descriptions-item>
            <a-descriptions-item label="状态">
              <a-switch
                :checked="currentResource.status === 'enabled'"
                checked-children="启用"
                un-checked-children="禁用"
                @change="toggleResourceStatus(currentResource)"
              />
            </a-descriptions-item>
          </a-descriptions>
        </div>
        
        <div class="detail-section">
          <h4>权限配置</h4>
          <div class="permission-search-add">
            <a-input-search
              v-model:value="permissionSearch"
              placeholder="搜索权限"
              size="small"
              style="width: 100%; margin-bottom: 10px;"
              allow-clear
            />
            <a-button size="small" type="primary" @click="addPermission">添加权限</a-button>
          </div>
          <div class="permission-matrix">
            <a-table
              :columns="permissionColumns"
              :data-source="currentResourcePermissionList"
              size="small"
              :pagination="false"
              row-key="roleId"
            >
              <template #bodyCell="{ column, record }">
                <template v-if="column.key === 'inherited'">
                  <a-tag :color="record.inherited ? 'green' : 'default'">{{ record.inherited ? '继承' : '自定义' }}</a-tag>
                </template>
              </template>
            </a-table>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script>
import { ref, onMounted, defineComponent } from 'vue';
import { listResourcePermissions, updateResourcePermissions, getResourceActions, listTenants } from '../../api/permission';
import { FolderOutlined } from '@ant-design/icons-vue';

export default defineComponent({
  components: {
    FolderOutlined
  },
  data() {
    return {
      loading: false,
      selectedTenant: null,
      selectedProduct: null,
      tenantOptions: [],
      productOptions: [
        { id: 1, name: '产品 A' },
        { id: 2, name: '产品 B' },
        { id: 3, name: '产品 C' }
      ],
      categorySearchKeyword: '',
      resourceSearchKeyword: '',
      statusFilter: 'all',
      categoryTreeData: [
        {
          key: 'user-mgmt',
          title: '用户管理',
          count: 8,
          children: [
            { key: 'user-create', title: '创建', count: 2, isLeaf: true },
            { key: 'user-query', title: '查询', count: 3, isLeaf: true },
            { key: 'user-update', title: '更新', count: 2, isLeaf: true },
            { key: 'user-delete', title: '删除', count: 1, isLeaf: true }
          ]
        },
        {
          key: 'order-mgmt',
          title: '订单管理',
          count: 6,
          children: [
            { key: 'order-create', title: '创建', count: 2, isLeaf: true },
            { key: 'order-query', title: '查询', count: 3, isLeaf: true },
            { key: 'order-update', title: '更新', count: 1, isLeaf: true }
          ]
        },
        {
          key: 'inventory-mgmt',
          title: '库存管理',
          count: 4,
          children: [
            { key: 'inventory-query', title: '查询', count: 2, isLeaf: true },
            { key: 'inventory-update', title: '更新', count: 2, isLeaf: true }
          ]
        }
      ],
      selectedCategoryKeys: [],
      resourceList: [
        { id: 1, path: '/api/v1/users', method: 'GET', permissions: ['user:view'], product: '产品A', subProduct: '子产品B', status: 'enabled', usage: 1245, lastCalled: '2023-07-15 14:23', categoryPath: '用户管理 > 查询' },
        { id: 2, path: '/api/v1/users', method: 'POST', permissions: ['user:create'], product: '产品A', subProduct: '子产品B', status: 'enabled', usage: 356, lastCalled: '2023-07-15 10:15', categoryPath: '用户管理 > 创建' },
        { id: 3, path: '/api/v1/users/{id}', method: 'PUT', permissions: ['user:edit'], product: '产品A', subProduct: '子产品B', status: 'enabled', usage: 127, lastCalled: '2023-07-14 16:42', categoryPath: '用户管理 > 更新' },
        { id: 4, path: '/api/v1/users/{id}', method: 'DELETE', permissions: ['user:delete'], product: '产品A', subProduct: '子产品B', status: 'disabled', usage: 5, lastCalled: '2023-07-10 09:18', categoryPath: '用户管理 > 删除' },
        { id: 5, path: '/api/v1/orders', method: 'GET', permissions: ['order:view'], product: '产品A', subProduct: '子产品C', status: 'enabled', usage: 853, lastCalled: '2023-07-15 13:57', categoryPath: '订单管理 > 查询' },
        { id: 6, path: '/api/v1/orders', method: 'POST', permissions: ['order:create'], product: '产品A', subProduct: '子产品C', status: 'enabled', usage: 241, lastCalled: '2023-07-15 11:23', categoryPath: '订单管理 > 创建' }
      ],
      pagination: {
        current: 1,
        pageSize: 10,
        total: 6,
        showSizeChanger: true,
        showTotal: total => `共 ${total} 条记录`
      },
      selectedRowKeys: [],
      resourceColumns: [
        { title: '接口路径', dataIndex: 'path', key: 'path' },
        { title: 'HTTP方法', dataIndex: 'method', key: 'method', width: 100 },
        { title: '权限标识', dataIndex: 'permissions', key: 'permission' },
        { title: '所属产品', dataIndex: 'product', key: 'product' },
        { title: '状态', dataIndex: 'status', key: 'status', width: 100 },
        { title: '调用量', dataIndex: 'usage', key: 'usage', width: 120 },
        { title: '最后调用', dataIndex: 'lastCalled', key: 'lastCalled', width: 150 },
        { title: '操作', key: 'action', width: 150 }
      ],
      currentResource: null,
      permissionSearch: '',
      currentResourcePermissionList: [
        { roleId: 1, roleName: '管理员', permission: 'user:view', inherited: true },
        { roleId: 2, roleName: '编辑者', permission: 'user:edit', inherited: false }
      ],
      permissionColumns: [
        { title: '角色名称', dataIndex: 'roleName', key: 'roleName' },
        { title: '权限', dataIndex: 'permission', key: 'permission' },
        { title: '继承状态', dataIndex: 'inherited', key: 'inherited' }
      ]
    };
  },
  computed: {
    currentContext() {
      const tenant = this.tenantOptions.find(t => t.id === this.selectedTenant);
      const product = this.productOptions.find(p => p.id === this.selectedProduct);
      return `${tenant ? tenant.name : '未选择租户'} > ${product ? product.name : '未选择产品'}`;
    },
    getMethodClass() {
      return (method) => {
        const classes = {
          'GET': 'method-get',
          'POST': 'method-post',
          'PUT': 'method-put',
          'DELETE': 'method-delete'
        };
        return classes[method] || '';
      };
    },
    getUsagePercentage() {
      return (usage) => {
        const maxUsage = 2000; // 假设最大调用量为2000，可以根据实际情况调整
        return Math.min((usage / maxUsage) * 100, 100);
      };
    },
    formatRelativeTime() {
      return (time) => {
        // 这里应该是计算相对时间的逻辑，暂时直接返回
        return time;
      };
    }
  },
  methods: {
    handleTenantChange() {
      this.selectedProduct = null;
      this.loadResources();
    },
    handleProductChange() {
      this.loadResources();
    },
    handleCategorySearch() {
      // 搜索分类逻辑
    },
    handleResourceSearch() {
      this.pagination.current = 1;
      this.loadResources();
    },
    onCategorySelect(selectedKeys) {
      this.selectedCategoryKeys = selectedKeys;
      this.loadResources();
    },
    handleTableChange(pagination) {
      this.pagination = pagination;
      this.loadResources();
    },
    onSelectChange(selectedRowKeys) {
      this.selectedRowKeys = selectedRowKeys;
    },
    loadResources() {
      // 加载资源列表逻辑
    },
    showResourceDetail(record) {
      this.currentResource = { ...record };
    },
    closeDetailPanel() {
      this.currentResource = null;
    },
    toggleResourceStatus(record) {
      const newStatus = record.status === 'enabled' ? 'disabled' : 'enabled';
      record.status = newStatus;
      this.$message.success(`接口已${newStatus === 'enabled' ? '启用' : '禁用'}`);
    },
    batchEnable() {
      this.selectedRowKeys.forEach(key => {
        const resource = this.resourceList.find(r => r.id === key);
        if (resource) {
          resource.status = 'enabled';
        }
      });
      this.$message.success('批量启用成功');
    },
    batchDisable() {
      this.selectedRowKeys.forEach(key => {
        const resource = this.resourceList.find(r => r.id === key);
        if (resource) {
          resource.status = 'disabled';
        }
      });
      this.$message.success('批量禁用成功');
    },
    editResource(record) {
      // 编辑资源逻辑
      this.$message.info(`正在编辑 ${record.path}`);
    },
    copyResource(record) {
      // 复制资源逻辑
      this.$message.info(`已复制 ${record.path}`);
    },
    deleteResource(record) {
      // 删除资源逻辑
      this.$message.success(`已删除 ${record.path}`);
      this.loadResources();
    },
    addPermission() {
      // 添加权限逻辑
      this.$message.info('添加权限功能待实现');
    }
  },
  mounted() {
    // 加载租户选项
    listTenants()
      .then(response => {
        this.tenantOptions = response.list.map(tenant => ({
          id: tenant.id,
          name: tenant.name
        }));
        
        if (this.tenantOptions.length > 0) {
          this.selectedTenant = this.tenantOptions[0].id;
        }
      })
      .catch(error => {
        this.$message.error('加载租户列表失败：' + (error.message || '未知错误'));
      });
  }
});
</script>

<style scoped>
.resource-permission-container {
  padding: 16px;
}

.page-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 12px;
  background-color: #f5f5f5;
  padding: 10px;
  border-radius: 4px;
}

.selector-area {
  display: flex;
  align-items: center;
}

.selector-area a-select {
  border-radius: 4px;
  height: 28px;
  margin-right: 10px;
}

.selector-area a-select :deep(.ant-select-selector) {
  padding-left: 8px !important;
}

.resource-layout {
  display: flex;
  height: calc(100vh - 120px);
  background-color: #fff;
  border-radius: 4px;
  overflow: hidden;
  box-shadow: 0 1px 2px rgba(0, 0, 0, 0.05);
}

.resource-category-sidebar {
  width: 240px;
  border-right: 1px solid #e8e8e8;
  display: flex;
  flex-direction: column;
  background-color: #fafafa;
}

.sidebar-search {
  padding: 10px;
  border-bottom: 1px solid #e8e8e8;
}

.sidebar-search a-input-search {
  height: 28px;
}

.category-tree {
  flex: 1;
  overflow-y: auto;
  padding: 10px;
}

.category-tree :deep(.ant-tree-node-content-wrapper) {
  padding: 2px 5px;
  line-height: 24px;
}

.category-count {
  color: #999;
  font-size: 12px;
}

.resource-list-content {
  flex: 1;
  display: flex;
  flex-direction: column;
}

.resource-filter-area {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 10px;
  border-bottom: 1px solid #e8e8e8;
  background-color: #fafafa;
}

.filter-left {
  display: flex;
  align-items: center;
}

.current-context {
  font-size: 13px;
  color: #666;
}

.filter-right {
  display: flex;
  align-items: center;
}

.filter-right a-button {
  height: 28px;
  font-size: 13px;
  padding: 0 10px;
}

a-table {
  flex: 1;
  overflow-y: auto;
  font-size: 13px;
  width: 100%;
}

a-table :deep(.ant-table-thead > tr > th) {
  padding: 8px;
  text-align: left;
  background-color: #fafafa;
  position: sticky;
  top: 0;
  z-index: 1;
}

a-table :deep(.ant-table-tbody > tr > td) {
  padding: 6px 8px;
  text-align: left;
}

.method-get {
  color: #52c41a;
  font-weight: 500;
}

.method-post {
  color: #1890ff;
  font-weight: 500;
}

.method-put {
  color: #fa8c16;
  font-weight: 500;
}

.method-delete {
  color: #f5222d;
  font-weight: 500;
}

.usage-bar-wrapper {
  display: flex;
  align-items: center;
}

.usage-bar {
  height: 6px;
  background-color: #1890ff;
  border-radius: 3px;
  margin-right: 6px;
}

.usage-text {
  font-size: 12px;
  color: #666;
}

.resource-detail-sidebar {
  width: 320px;
  border-left: 1px solid #e8e8e8;
  display: flex;
  flex-direction: column;
  background-color: #fafafa;
  padding: 10px;
  overflow-y: auto;
}

.detail-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 12px;
  border-bottom: 1px solid #e8e8e8;
  padding-bottom: 8px;
}

.detail-header h3 {
  margin: 0;
  font-size: 14px;
  font-weight: 500;
}

.detail-section {
  margin-bottom: 16px;
}

.detail-section h4 {
  font-size: 13px;
  margin-bottom: 8px;
  color: #666;
}

.permission-search-add {
  display: flex;
  justify-content: space-between;
  margin-bottom: 10px;
}

.permission-search-add a-button {
  height: 28px;
  font-size: 13px;
  padding: 0 10px;
}

.permission-matrix {
  overflow-x: auto;
}

.permission-matrix a-table {
  background-color: #fff;
}
</style>

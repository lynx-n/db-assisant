<template>
  <div class="role-manage-container">
    <div class="page-header-flex">
      <div class="header-actions">
        <a-button
          type="primary"
          size="small"
          @click="showCreateModal"
          :disabled="!selectedProject"
        >
          <plus-outlined /> 添加角色
        </a-button>
      </div>
      <div class="selector-area-flex">
        <a-select
          v-model:value="selectedTenant"
          style="width: 200px; margin-right: 16px"
          placeholder="选择租户"
          @change="handleTenantChange"
        >
          <a-select-option
            v-for="tenant in tenantOptions"
            :key="tenant.id"
            :value="tenant.id"
          >
            {{ tenant.name }}
          </a-select-option>
        </a-select>
        <a-select
          v-model:value="selectedProject"
          style="width: 200px; margin-right: 16px"
          placeholder="选择产品"
          @change="handleProjectChange"
          :disabled="!selectedTenant"
        >
          <a-select-option
            v-for="project in projectOptions"
            :key="project.id"
            :value="project.id"
          >
            {{ project.name }}
          </a-select-option>
        </a-select>
        <a-input-search
          v-model:value="searchKeyword"
          placeholder="搜索角色"
          size="small"
          @search="handleSearch"
          allow-clear
          style="width: 200px"
        />
      </div>
    </div>

    <div class="role-content-area">
      <a-table
        :columns="columns"
        :data-source="roleList"
        :loading="loading"
        :pagination="pagination"
        @change="handleTableChange"
        size="small"
        row-key="id"
      >
        <template #bodyCell="{ column, record }">
          <template v-if="column.key === 'status'">
            <a-tag :color="record.status === 1 ? 'green' : 'red'">
              {{ record.status === 1 ? "已启用" : "已禁用" }}
            </a-tag>
          </template>
          <template v-if="column.key === 'action'">
            <a-space>
              <a-button
                type="link"
                size="small"
                @click="openDrawer(record, 'menu')"
                >编辑</a-button
              >
              <a-popconfirm
                :title="
                  record.status === 1
                    ? '确定要禁用此角色吗?'
                    : '确定要启用此角色吗?'
                "
                @confirm="toggleRoleStatus(record)"
                ok-text="确定"
                cancel-text="取消"
              >
                <a-button
                  type="link"
                  size="small"
                  :danger="record.status === 1"
                >
                  {{ record.status === 1 ? "禁用" : "启用" }}
                </a-button>
              </a-popconfirm>
            </a-space>
          </template>
        </template>
      </a-table>
    </div>

    <!-- 创建/编辑角色弹窗 -->
    <a-modal
      v-model:visible="modalVisible"
      :title="modalMode === 'create' ? '添加角色' : '编辑角色'"
      @ok="handleModalOk"
      @cancel="handleModalCancel"
      :confirm-loading="modalLoading"
    >
      <a-form :model="formState" :rules="rules" ref="formRef" layout="vertical">
        <a-form-item name="tenantId" label="所属租户">
          <a-select
            v-model:value="formState.tenantId"
            placeholder="请选择所属租户"
            :disabled="modalMode === 'edit'"
          >
            <a-select-option
              v-for="tenant in tenantOptions"
              :key="tenant.id"
              :value="tenant.id"
            >
              {{ tenant.name }}
            </a-select-option>
          </a-select>
        </a-form-item>
        <a-form-item name="name" label="角色名称">
          <a-input
            v-model:value="formState.name"
            placeholder="请输入角色名称"
          />
        </a-form-item>
        <a-form-item name="code" label="角色编码">
          <a-input
            v-model:value="formState.code"
            placeholder="请输入角色编码"
          />
        </a-form-item>
        <a-form-item name="description" label="角色描述">
          <a-textarea
            v-model:value="formState.description"
            placeholder="请输入角色描述"
            :rows="3"
          />
        </a-form-item>
      </a-form>
    </a-modal>

    <!-- 权限设置抽屉 -->
    <a-drawer
      v-model:visible="drawerVisible"
      :title="currentRole ? currentRole.name + ' - 角色配置' : '角色配置'"
      placement="right"
      :width="600"
      @close="handleDrawerClose"
    >
      <div class="permission-config-container" v-if="currentRole">
        <h3>{{ currentRole.name }} - 权限设置</h3>
        <a-tabs v-model:activeKey="activeDrawerTab" type="card">
          <a-tab-pane key="info" tab="基本信息">
            <a-form
              :model="formState"
              :rules="rules"
              ref="editFormRef"
              layout="vertical"
              style="padding-right: 16px"
            >
              <a-form-item name="name" label="角色名称">
                <a-input
                  v-model:value="formState.name"
                  placeholder="请输入角色名称"
                />
              </a-form-item>
              <a-form-item name="code" label="角色编码">
                <a-input
                  v-model:value="formState.code"
                  placeholder="请输入角色编码"
                />
              </a-form-item>
              <a-form-item name="description" label="角色描述">
                <a-textarea
                  v-model:value="formState.description"
                  placeholder="请输入角色描述"
                  :rows="3"
                />
              </a-form-item>
            </a-form>
          </a-tab-pane>
          <a-tab-pane key="menu" tab="菜单权限">
            <div class="permission-tree-wrapper">
              <a-tree
                v-model:checkedKeys="checkedMenuPermissions"
                :tree-data="menuPermissionTree"
                checkable
                :defaultExpandAll="true"
                :height="400"
              />
            </div>
          </a-tab-pane>
          <a-tab-pane key="resource" tab="资源权限">
            <div class="permission-tree-wrapper">
              <a-tree
                v-model:checkedKeys="checkedResourcePermissions"
                :tree-data="resourcePermissionTree"
                checkable
                :defaultExpandAll="true"
                :height="400"
              />
            </div>
          </a-tab-pane>
        </a-tabs>
        <div class="drawer-footer">
          <a-button @click="handleDrawerClose" style="margin-right: 8px"
            >取消</a-button
          >
          <a-button
            type="primary"
            @click="handleDrawerSave"
            :loading="drawerLoading"
            >保存</a-button
          >
        </div>
      </div>
    </a-drawer>
  </div>
</template>

<script setup>
import { ref, reactive, computed, onMounted } from "vue";
import { getPermissionTree, getRolePermissions } from "../../api/permission";
import {
  listRoles,
  createRole,
  updateRole,
  updateRoleStatus,
} from "../../api/role";
import { getTenants } from "../../api/tenant";
import { PlusOutlined } from "@ant-design/icons-vue";
import { message } from "ant-design-vue";

const loading = ref(false);
const modalVisible = ref(false);
const modalLoading = ref(false);
const modalMode = ref("create");
const drawerVisible = ref(false);
const drawerLoading = ref(false);
const searchKeyword = ref("");
const tenantOptions = ref([]);
const roleList = ref([]);
const pagination = reactive({
  current: 1,
  pageSize: 10,
  total: 0,
  showSizeChanger: true,
  showTotal: (total) => `共 ${total} 条记录`,
});
const formState = reactive({});
const rules = {
  tenantId: [{ required: true, message: "请选择所属租户", trigger: "change" }],
  name: [{ required: true, message: "请输入角色名称", trigger: "blur" }],
  code: [{ required: true, message: "请输入角色编码", trigger: "blur" }],
};
const currentRole = ref(null);
const checkedMenuPermissions = ref([]);
const checkedResourcePermissions = ref([]);
const menuPermissionTree = ref([]);
const resourcePermissionTree = ref([]);
const activeDrawerTab = ref("info");
const selectedTenant = ref(null);
const selectedProject = ref(null);
const projectOptions = ref([
  { id: 1, name: "产品 A" },
  { id: 2, name: "产品 B" },
  { id: 3, name: "产品 C" },
]);
const columns = [
  {
    title: "角色名称",
    dataIndex: "name",
    key: "name",
  },
  {
    title: "角色编码",
    dataIndex: "code",
    key: "code",
  },
  {
    title: "状态",
    dataIndex: "status",
    key: "status",
  },
  {
    title: "操作",
    key: "action",
    width: 200,
  },
];

const getTenantName = computed(() => (tenantId) => {
  const tenant = tenantOptions.value.find((t) => t.id === tenantId);
  return tenant ? tenant.name : "";
});

const openDrawer = (record, tab = "info") => {
  currentRole.value = record;
  Object.assign(formState, record);
  drawerVisible.value = true;
  activeDrawerTab.value = tab;
  loadPermissions();
};

const showCreateModal = () => {
  modalMode.value = "create";
  Object.assign(formState, {
    tenantId: selectedTenant.value,
    name: "",
    code: "",
    description: "",
  });
  modalVisible.value = true;
};

const handleModalOk = () => {
  modalLoading.value = true;
  const action = modalMode.value === "create" ? createRole : updateRole;
  action(formState)
    .then(() => {
      message.success(
        `${modalMode.value === "create" ? "创建" : "更新"}角色成功`
      );
      modalVisible.value = false;
      loadRoleList();
    })
    .catch((error) => {
      message.error(`操作失败: ${error.response?.data?.msg || "未知错误"}`);
    })
    .finally(() => {
      modalLoading.value = false;
    });
};

const handleModalCancel = () => {
  modalVisible.value = false;
};

const handleDrawerClose = () => {
  drawerVisible.value = false;
};

const handleDrawerSave = () => {
  drawerLoading.value = true;
  // 这里应该调用API保存权限配置
  setTimeout(() => {
    message.success("权限设置已保存");
    drawerLoading.value = false;
    drawerVisible.value = false;
  }, 1000);
};

const loadPermissions = () => {
  drawerLoading.value = true;
  getPermissionTree()
    .then((permissionTree) => {
      menuPermissionTree.value = permissionTree;
      resourcePermissionTree.value = permissionTree;
      return getRolePermissions(currentRole.value.id);
    })
    .then((permissions) => {
      checkedMenuPermissions.value = permissions.menu || [];
      checkedResourcePermissions.value = permissions.resource || [];
    })
    .catch((error) => {
      message.error(`获取权限数据失败：${error.message || "未知错误"}`);
    })
    .finally(() => {
      drawerLoading.value = false;
    });
};

const loadRoleList = () => {
  loading.value = true;
  const params = {
    keyword: searchKeyword.value,
    page: pagination.current,
    pageSize: pagination.pageSize,
  };
  if (selectedTenant.value) params.tenantId = selectedTenant.value;
  if (selectedProject.value) params.projectId = selectedProject.value;
  return listRoles(params)
    .then((response) => {
      const data = response.data || response;
      roleList.value = data.list || data || [];
      pagination.total = data.total || (data.list ? data.list.length : 0);
    })
    .catch((error) => {
      message.error(`加载角色列表失败：${error.message || "未知错误"}`);
    })
    .finally(() => {
      loading.value = false;
    });
};

const handleSearch = () => {
  pagination.current = 1;
  loadRoleList();
};

const handleTenantChange = () => {
  selectedProject.value = null;
  loadRoleList();
};

const handleProjectChange = () => {
  loadRoleList();
};

const handleTableChange = (pag) => {
  pagination.current = pag.current;
  pagination.pageSize = pag.pageSize;
  loadRoleList();
};

const toggleRoleStatus = async (record) => {
  loading.value = true;
  try {
    const newStatus = record.status === 1 ? 0 : 1;
    await updateRoleStatus(record.id, { status: newStatus });
    message.success(`角色已${newStatus === 1 ? "启用" : "禁用"}`);
    loadRoleList();
  } catch (error) {
    message.error(`角色状态更新失败: ${error.message || "未知错误"}`);
  } finally {
    loading.value = false;
  }
};

onMounted(() => {
  const params = {
    page: 1,
    pageSize: 10,
  };
  loadRoleList(params);
  getTenants(params)
    .then((response) => {
      tenantOptions.value = response.data.map((tenant) => ({
        id: tenant.id,
        name: tenant.name,
      }));
      if (tenantOptions.value.length > 0) {
        selectedTenant.value = tenantOptions.value[0].id;
        formState.tenantId = tenantOptions.value[0].id;
      }
    })
    .catch((error) => {
      message.error(`加载租户列表失败：${error.message || "未知错误"}`);
    });
  loadRoleList();
});
</script>

<style scoped>
.role-manage-container {
  padding: 24px;
  background-color: #f5f7fa;
}

.page-header-flex {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 16px;
  background-color: #ffffff;
  padding: 16px;
  border-radius: 8px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.05);
}

.header-actions {
  display: flex;
  align-items: center;
}

.selector-area-flex {
  display: flex;
  align-items: center;
}

.selector-area-flex a-select {
  border-radius: 6px;
  height: 32px;
  margin-right: 12px;
  background-color: #ffffff;
  border: 1px solid #d9d9d9;
}

.selector-area-flex a-select :deep(.ant-select-selector) {
  padding-left: 12px !important;
  border-radius: 6px;
}

.header-actions a-button {
  height: 32px;
  font-size: 14px;
  padding: 0 16px;
  border-radius: 6px;
  background-color: #1890ff;
  border-color: #1890ff;
  color: #ffffff;
}

.header-actions a-button:hover {
  background-color: #40a9ff;
  border-color: #40a9ff;
}

.role-content-area {
  background-color: #ffffff;
  padding: 20px;
  border-radius: 8px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.05);
}

a-table {
  font-size: 14px;
  width: 100%;
}

a-table :deep(.ant-table-thead > tr > th) {
  padding: 12px 16px;
  text-align: left;
  background-color: #fafafa;
  border-bottom: 1px solid #e8e8e8;
  color: #595959;
  font-weight: 500;
}

a-table :deep(.ant-table-tbody > tr > td) {
  padding: 12px 16px;
  text-align: left;
  border-bottom: 1px solid #e8e8e8;
}

a-table :deep(.ant-table-tbody > tr:hover > td) {
  background-color: #fafafa;
}

a-table :deep(.ant-btn-link) {
  padding: 0 8px;
}

.permission-config-container {
  display: flex;
  flex-direction: column;
  height: 100%;
}

.permission-config-container h3 {
  margin-top: 0;
  margin-bottom: 16px;
  font-size: 16px;
  font-weight: 500;
  color: #262626;
}

.permission-tree-wrapper {
  flex: 1;
  overflow-y: auto;
  border: 1px solid #e8e8e8;
  border-radius: 6px;
  padding: 12px;
  min-height: 400px;
  background-color: #ffffff;
}

.permission-tree-wrapper :deep(.ant-tree-node-content-wrapper) {
  padding: 4px 8px;
  line-height: 28px;
  border-radius: 4px;
}

.permission-tree-wrapper :deep(.ant-tree-node-content-wrapper:hover) {
  background-color: #f5f5f5;
}

.drawer-footer {
  text-align: right;
  padding-top: 16px;
  border-top: 1px solid #e8e8e8;
  margin-top: 16px;
}

.drawer-footer a-button {
  height: 32px;
  padding: 0 16px;
  border-radius: 6px;
  font-size: 14px;
}

.drawer-footer a-button[type="primary"] {
  background-color: #1890ff;
  border-color: #1890ff;
}
</style>

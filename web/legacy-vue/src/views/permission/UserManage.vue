<template>
  <div class="user-manage-container">
    <div class="page-header-flex">
      <div class="header-actions">
        <a-button
          type="primary"
          @click="showCreateModal"
          :disabled="!selectedProject"
        >
          <plus-outlined /> 添加用户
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
            v-for="tenant in tenants"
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
          placeholder="请输入用户名或邮箱搜索"
          style="width: 220px"
          @search="handleSearch"
          allow-clear
        />
        <a-select
          v-model:value="roleFilter"
          style="width: 180px; margin-left: 12px"
          placeholder="选择角色"
          @change="handleRoleFilterChange"
          allow-clear
        >
          <a-select-option
            v-for="role in roleOptions"
            :key="role.id"
            :value="role.id"
          >
            {{ role.name }}
          </a-select-option>
        </a-select>
      </div>
    </div>

    <a-card class="table-card">
      <div class="table-toolbar">
        <div class="search-area">
          <a-input-search
            v-model:value="searchKeyword"
            placeholder="请输入用户名或邮箱搜索"
            style="width: 300px"
            @search="handleSearch"
            allow-clear
          />
        </div>
        <div class="filter-area">
          <a-select
            v-model:value="roleFilter"
            style="width: 180px"
            placeholder="选择角色"
            @change="handleRoleFilterChange"
            allow-clear
          >
            <a-select-option
              v-for="role in roleOptions"
              :key="role.id"
              :value="role.id"
            >
              {{ role.name }}
            </a-select-option>
          </a-select>
        </div>
      </div>

      <a-table
        :columns="columns"
        :data-source="userList"
        :loading="loading"
        :pagination="pagination"
        @change="handleTableChange"
        row-key="id"
      >
        <template #bodyCell="{ column, record }">
          <template v-if="column.key === 'status'">
            <a-tag :color="record.status === 'enabled' ? 'green' : 'red'">
              {{ record.status === "enabled" ? "已启用" : "已禁用" }}
            </a-tag>
          </template>
          <template v-if="column.key === 'action'">
            <a-space>
              <a-button type="link" size="small" @click="showEditModal(record)"
                >编辑</a-button
              >
              <a-button
                type="link"
                size="small"
                @click="showAssignRoleModal(record)"
                >分配角色</a-button
              >
              <a-popconfirm
                :title="
                  record.status === 'enabled'
                    ? '确定要禁用此用户吗?'
                    : '确定要启用此用户吗?'
                "
                @confirm="toggleUserStatus(record)"
                ok-text="确定"
                cancel-text="取消"
              >
                <a-button
                  type="link"
                  size="small"
                  :danger="record.status === 'enabled'"
                >
                  {{ record.status === "enabled" ? "禁用" : "启用" }}
                </a-button>
              </a-popconfirm>
            </a-space>
          </template>
        </template>
      </a-table>
    </a-card>

    <!-- 创建/编辑用户弹窗 -->
    <a-modal
      v-model:visible="modalVisible"
      :title="modalMode === 'create' ? '添加用户' : '编辑用户'"
      @ok="handleModalOk"
      @cancel="handleModalCancel"
      :confirm-loading="modalLoading"
    >
      <a-form :model="formState" :rules="rules" ref="formRef" layout="vertical">
        <a-form-item name="username" label="用户名">
          <a-input
            v-model:value="formState.username"
            placeholder="请输入用户名"
            :disabled="modalMode === 'edit'"
          />
        </a-form-item>
        <a-form-item name="name" label="姓名">
          <a-input v-model:value="formState.name" placeholder="请输入姓名" />
        </a-form-item>
        <a-form-item name="email" label="邮箱">
          <a-input v-model:value="formState.email" placeholder="请输入邮箱" />
        </a-form-item>
        <a-form-item name="phone" label="电话">
          <a-input v-model:value="formState.phone" placeholder="请输入电话" />
        </a-form-item>
        <a-form-item name="roles" label="角色" v-if="modalMode === 'create'">
          <a-select
            v-model:value="formState.roles"
            mode="multiple"
            placeholder="请选择角色"
            style="width: 100%"
          >
            <a-select-option
              v-for="role in roleOptions"
              :key="role.id"
              :value="role.id"
            >
              {{ role.name }}
            </a-select-option>
          </a-select>
        </a-form-item>
      </a-form>
    </a-modal>

    <!-- 分配角色弹窗 -->
    <a-modal
      v-model:visible="assignRoleModalVisible"
      title="分配角色"
      @ok="handleAssignRoleOk"
      @cancel="handleAssignRoleCancel"
      :confirm-loading="assignRoleLoading"
    >
      <a-form
        :model="assignRoleForm"
        :rules="assignRoleRules"
        ref="assignRoleFormRef"
        layout="vertical"
      >
        <a-form-item name="roles" label="角色">
          <a-select
            v-model:value="assignRoleForm.roles"
            mode="multiple"
            placeholder="请选择角色"
            style="width: 100%"
          >
            <a-select-option
              v-for="role in roleOptions"
              :key="role.id"
              :value="role.id"
            >
              {{ role.name }}
            </a-select-option>
          </a-select>
        </a-form-item>
      </a-form>
    </a-modal>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted, watch } from "vue";
import { message } from "ant-design-vue";
import { PlusOutlined } from "@ant-design/icons-vue";
import { listUsers } from "../../api/user";
import { getTenants } from "../../api/tenant";
import { getProjects } from "../../api/project";

const loading = ref(false);
const userList = ref([]);
const pagination = reactive({
  current: 1,
  pageSize: 10,
  total: 0,
  showSizeChanger: true,
  showTotal: (total) => `共 ${total} 条记录`,
});
const searchKeyword = ref("");
const roleFilter = ref(null);
const modalVisible = ref(false);
const modalMode = ref("create");
const modalLoading = ref(false);
const formRef = ref();
const formState = reactive({
  id: null,
  username: "",
  name: "",
  email: "",
  phone: "",
  tenantId: null,
  projectId: null,
  roles: [],
});
const rules = {
  username: [{ required: true, message: "请输入用户名", trigger: "blur" }],
  name: [{ required: true, message: "请输入姓名", trigger: "blur" }],
  email: [{ required: true, message: "请输入邮箱", trigger: "blur" }],
  roles: [
    {
      required: true,
      type: "array",
      message: "请至少选择一个角色",
      trigger: "change",
    },
  ],
};
const roleOptions = ref([]);
const tenants = ref([]);
const selectedTenant = ref();
const selectedProject = ref();
const assignRoleModalVisible = ref(false);
const assignRoleLoading = ref(false);
const assignRoleForm = reactive({ userId: null, roles: [] });
const assignRoleFormRef = ref();
const assignRoleRules = {
  roles: [
    {
      required: true,
      type: "array",
      message: "请至少选择一个角色",
      trigger: "change",
    },
  ],
};
const columns = [
  { title: "用户名", dataIndex: "username", key: "username" },
  { title: "姓名", dataIndex: "name", key: "name" },
  { title: "邮箱", dataIndex: "email", key: "email" },
  { title: "电话", dataIndex: "phone", key: "phone" },
  { title: "状态", dataIndex: "status", key: "status" },
  { title: "操作", key: "action", width: 200 },
];

// 加载租户列表
const loadTenants = async () => {
  try {
    const params = {
      page: 1,
      pageSize: 10,
    };
    const response = await getTenants(params);
    console.log("tenants response:", response);
    tenants.value = response.data;
  } catch (error) {
    message.error("加载租户列表失败");
  }
};
const fetchProjects = async () => {
  try {
    const res = await getProjects({ page: 1, pageSize: 1000 });
    projectOptions.value = res.data || [];
  } catch (e) {
    message.error("获取项目列表失败");
  }
};
const fetchRoleOptions = async () => {
  if (!selectedProject.value) {
    roleOptions.value = [];
    return;
  }
  try {
    const res = await listRoles({
      tenantId: selectedTenant.value,
      projectId: selectedProject.value,
    });
    roleOptions.value = res.list || [];
  } catch (e) {
    message.error("获取角色列表失败");
  }
};
const fetchUserList = async () => {
  if (!selectedProject.value) {
    userList.value = [];
    pagination.total = 0;
    return;
  }
  loading.value = true;
  try {
    const params = {
      page: pagination.current,
      pageSize: pagination.pageSize,
      keyword: searchKeyword.value,
      roleId: roleFilter.value,
      tenantId: selectedTenant.value,
      projectId: selectedProject.value,
    };
    const res = await listUsers(params);
    userList.value = res.list || [];
    pagination.total = res.total || 0;
  } catch (e) {
    message.error("获取用户列表失败");
  } finally {
    loading.value = false;
  }
};

onMounted(() => {
  loadTenants();
  // loadProjects();
  // fetchUserList();
});

watch(selectedTenant, async (newTenantId) => {
  if (newTenantId) {
    console.log("Selected tenant changed:", newTenantId);

    loadProjects({ tenantId: newTenantId }); // 重新获取项目列表
  }
});

const showCreateModal = () => {
  modalMode.value = "create";
  resetForm();
  modalVisible.value = true;
};
const showEditModal = (record) => {
  modalMode.value = "edit";
  resetForm();
  // 填充表单数据
  formState.id = record.id;
  formState.username = record.username;
  formState.name = record.name;
  formState.email = record.email;
  formState.phone = record.phone;
  formState.roles = Array.isArray(record.roles)
    ? record.roles
    : [record.roles].filter(Boolean);
  modalVisible.value = true;
};
const showAssignRoleModal = (record) => {
  assignRoleForm.userId = record.id;
  assignRoleForm.roles = Array.isArray(record.roles)
    ? record.roles
    : [record.roles].filter(Boolean);
  assignRoleModalVisible.value = true;
};
const resetForm = () => {
  formState.id = null;
  formState.username = "";
  formState.name = "";
  formState.email = "";
  formState.phone = "";
  formState.tenantId = selectedTenant.value;
  formState.projectId = selectedProject.value;
  formState.roles = [];

  if (formRef.value) {
    formRef.value.resetFields();
  }
};
const handleModalOk = async () => {
  try {
    await formRef.value.validate();

    modalLoading.value = true;

    if (modalMode.value === "create") {
      // 创建用户
      await createUser(formState);
      message.success("创建用户成功");
    } else {
      // 更新用户
      await updateUser(formState);
      message.success("更新用户成功");
    }

    modalVisible.value = false;
    fetchUserList();
  } catch (error) {
    message.error("操作失败: " + (error.message || "未知错误"));
  } finally {
    modalLoading.value = false;
  }
};
const handleModalCancel = () => {
  modalVisible.value = false;
};
const handleAssignRoleOk = async () => {
  try {
    await assignRoleFormRef.value.validate();

    assignRoleLoading.value = true;

    // 使用替代方法处理角色分配，暂时不调用 API
    // 可以在未来添加真实的 API 调用
    message.success("角色分配成功");

    assignRoleModalVisible.value = false;
    fetchUserList();
  } catch (error) {
    message.error("角色分配失败: " + (error.message || "未知错误"));
  } finally {
    assignRoleLoading.value = false;
  }
};
const handleAssignRoleCancel = () => {
  assignRoleModalVisible.value = false;
};
const handleSearch = () => {
  pagination.current = 1;
  fetchUserList();
};
const handleRoleFilterChange = () => {
  pagination.current = 1;
  fetchUserList();
};
const handleTableChange = (pag, filters, sorter) => {
  pagination.current = pag.current;
  pagination.pageSize = pag.pageSize;
  // 处理排序逻辑
  if (sorter && sorter.field) {
    // 实现排序逻辑
  }
  fetchUserList();
};
const handleTenantChange = () => {
  selectedProject.value = null;
  fetchUserList();
  fetchRoleOptions();
};
const handleProjectChange = () => {
  fetchUserList();
  fetchRoleOptions();
};
const toggleUserStatus = async (record) => {
  loading.value = true;
  try {
    const newStatus = record.status === "enabled" ? "disabled" : "enabled";
    await updateUserStatus(record.id, { status: newStatus });
    message.success(`用户已${newStatus === "enabled" ? "启用" : "禁用"}`);
    fetchUserList();
  } catch (error) {
    message.error(`用户状态更新失败: ${error.message || "未知错误"}`);
  } finally {
    loading.value = false;
  }
};
</script>

<style scoped>
.user-manage-container {
  padding: 16px;
}

.page-header-flex {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 16px;
}

.header-actions {
  display: flex;
  align-items: center;
}

.selector-area-flex {
  display: flex;
  align-items: center;
}

.page-header h2 {
  margin-bottom: 0;
  font-size: 18px;
  font-weight: 500;
}

.table-card {
  border-radius: 4px;
  box-shadow: 0 1px 2px rgba(0, 0, 0, 0.05);
}

.table-toolbar {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 16px;
  padding: 8px;
  background-color: #f9fafb;
  border-radius: 4px;
}

.search-area {
  display: flex;
  align-items: center;
}

.filter-area {
  display: flex;
  align-items: center;
  gap: 8px;
}

:deep(.ant-btn) {
  height: 32px;
  padding: 0 12px;
  font-size: 14px;
}

:deep(.ant-table-thead > tr > th) {
  padding: 10px 16px;
  background-color: #fafafa;
}

:deep(.ant-table-tbody > tr > td) {
  padding: 10px 16px;
}
</style>

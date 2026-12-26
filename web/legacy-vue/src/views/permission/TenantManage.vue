<template>
  <div class="tenant-manage-container">
    <div class="page-header-flex">
      <div class="header-actions">
        <a-button type="primary" size="small" @click="showCreateModal">
          <template #icon>
            <PlusOutlined />
          </template>
          添加租户
        </a-button>
      </div>
      <div class="search-filter-bar-flex">
        <a-input-search
          v-model:value="searchKeyword"
          placeholder="搜索租户"
          size="small"
          @search="handleSearch"
          allow-clear
          style="width: 200px; margin-right: 12px"
        />
        <a-select
          v-model:value="statusFilter"
          style="width: 100px"
          size="small"
          placeholder="状态筛选"
          @change="handleStatusFilterChange"
          allow-clear
        >
          <a-select-option value="1">已启用</a-select-option>
          <a-select-option value="0">已禁用</a-select-option>
        </a-select>
      </div>
    </div>

    <a-table
      :columns="columns"
      :data-source="tenantList"
      :loading="loading"
      :pagination="pagination"
      @change="handleTableChange"
      size="small"
      row-key="id"
      class="tenant-table"
    >
      <template #bodyCell="{ column, record }">
        <template v-if="column.key === 'status'">
          <a-tag :color="record.status === 1 ? 'green' : 'red'">
            {{ record.status === 1 ? "已启用" : "已禁用" }}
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
              :danger="record.status === 1"
              @click="toggleTenantStatus(record)"
            >
              {{ record.status === 1 ? "禁用" : "启用" }}
            </a-button>
            <a-button
              type="link"
              size="small"
              danger
              @click="removeTenant(record)"
            >
              删除
            </a-button>
          </a-space>
        </template>
      </template>
    </a-table>

    <!-- 创建/编辑租户弹窗 -->
    <a-modal
      v-model:visible="modalVisible"
      :title="modalMode === 'create' ? '创建租户' : '编辑租户'"
      @ok="handleModalOk"
      @cancel="handleModalCancel"
      :confirm-loading="modalLoading"
    >
      <a-form :model="formState" :rules="rules" ref="formRef" layout="vertical">
        <a-form-item name="name" label="租户名称">
          <a-input
            v-model:value="formState.name"
            placeholder="请输入租户名称"
          />
        </a-form-item>
        <a-form-item name="area" label="区域">
          <a-select v-model:value="formState.area" placeholder="请选择区域">
            <a-select-option value="中国区">中国区</a-select-option>
            <a-select-option value="拉美">拉美</a-select-option>
            <a-select-option value="欧洲">欧洲</a-select-option>
            <a-select-option value="亚非拉">亚非拉</a-select-option>
          </a-select>
        </a-form-item>
        <a-form-item name="description" label="租户描述">
          <a-textarea
            v-model:value="formState.description"
            placeholder="请输入租户描述"
            :rows="3"
          />
        </a-form-item>
        <a-form-item name="status" label="状态">
          <a-select v-model:value="formState.status" placeholder="请选择状态">
            <a-select-option value="1">已启用</a-select-option>
            <a-select-option value="0">已禁用</a-select-option>
          </a-select>
        </a-form-item>
      </a-form>
    </a-modal>

    <!-- 编辑租户抽屉 -->
    <a-drawer
      v-model:visible="drawerVisible"
      :title="drawerTitle"
      placement="right"
      :width="600"
      @close="handleDrawerClose"
    >
      <a-tabs v-model:activeKey="activeDrawerTab" type="card">
        <a-tab-pane key="info" tab="基本信息">
          <a-form
            :model="formState"
            :rules="rules"
            ref="drawerFormRef"
            layout="vertical"
            style="padding-right: 16px"
          >
            <a-form-item name="name" label="租户名称">
              <a-input
                v-model:value="formState.name"
                placeholder="请输入租户名称"
              />
            </a-form-item>
            <a-form-item name="area" label="区域">
              <a-select v-model:value="formState.area" placeholder="请选择区域">
                <a-select-option value="中国区">中国区</a-select-option>
                <a-select-option value="拉美">拉美</a-select-option>
                <a-select-option value="欧洲">欧洲</a-select-option>
                <a-select-option value="亚非拉">亚非拉</a-select-option>
              </a-select>
            </a-form-item>
            <a-form-item name="description" label="租户描述">
              <a-textarea
                v-model:value="formState.description"
                placeholder="请输入租户描述"
                :rows="3"
              />
            </a-form-item>
            <a-form-item name="status" label="状态">
              <a-select
                v-model:value="formState.status"
                placeholder="请选择状态"
              >
                <a-select-option value="1">已启用</a-select-option>
                <a-select-option value="0">已禁用</a-select-option>
              </a-select>
            </a-form-item>
          </a-form>
        </a-tab-pane>
        <a-tab-pane key="project" tab="项目绑定">
          <div
            style="
              min-height: 300px;
              max-height: 400px;
              overflow: auto;
              padding: 8px 0;
            "
          >
            <a-tree
              v-model:checkedKeys="checkedProjectKeys"
              :tree-data="projectTree"
              checkable
              :defaultExpandAll="true"
              :height="400"
            />
          </div>
        </a-tab-pane>
      </a-tabs>
      <div
        style="
          text-align: right;
          margin-top: 16px;
          border-top: 1px solid #f0f0f0;
          padding-top: 16px;
        "
      >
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
    </a-drawer>
  </div>
</template>

<script setup>
// 依赖与组件引入
import { ref, reactive, onMounted } from "vue";
import { message, Modal } from "ant-design-vue";
import { PlusOutlined } from "@ant-design/icons-vue";
import { getTenants } from "../../api/tenant";
import { getProjects } from "../../api/project";
import { AddProjectsToTenant } from "../../api/permission";

// 响应式数据
const tenantOptions = ref([]);
const projectOptions = ref([]);
const selectedTenant = ref();
const selectedProject = ref();

// 其他原有响应式数据
const loading = ref(false);
const tenantList = ref([]);
const pagination = reactive({
  current: 1,
  pageSize: 10,
  total: 0,
  showSizeChanger: true,
  showTotal: (total) => `共 ${total} 条记录`,
});
const searchKeyword = ref("");
const statusFilter = ref();
const modalVisible = ref(false);
const modalLoading = ref(false);
const modalMode = ref("create");
const formRef = ref();
const formState = reactive({
  id: null,
  name: "",
  area: "",
  description: "",
  status: "1",
  createTime: null,
  updateTime: null,
});
const rules = {
  name: [{ required: true, message: "请输入租户名称", trigger: "blur" }],
  area: [{ required: true, message: "请选择区域", trigger: "blur" }],
  status: [{ required: true, message: "请选择状态", trigger: "blur" }],
};
const drawerVisible = ref(false);
const drawerLoading = ref(false);
const drawerTitle = ref("");
const activeDrawerTab = ref("info");
const projectTree = ref([]);
const checkedProjectKeys = ref([]);
const drawerFormRef = ref();

// 获取租户和项目列表
const fetchTenantOptions = async () => {
  try {
    const res = await getTenants({ page: 1, pageSize: 1000 });
    tenantOptions.value = res.data?.list || [];
  } catch (e) {
    message.error("获取租户列表失败");
  }
};
const fetchProjectOptions = async () => {
  try {
    const res = await getProjects({ page: 1, pageSize: 1000 });
    projectOptions.value = res.data || [];
  } catch (e) {
    message.error("获取项目列表失败");
  }
};

onMounted(() => {
  fetchTenantOptions();
  fetchProjectOptions();
  fetchTenantList();
});

// 表格列定义
const columns = [
  { title: "ID", dataIndex: "displayId", key: "displayId", width: 80 },
  { title: "租户名称", dataIndex: "name", key: "name", sorter: true },
  { title: "区域", dataIndex: "area", key: "area" },
  {
    title: "描述",
    dataIndex: "description",
    key: "description",
    ellipsis: true,
  },
  { title: "状态", dataIndex: "status", key: "status" },
  {
    title: "创建时间",
    dataIndex: "createTime",
    key: "createTime",
    sorter: true,
  },
  {
    title: "更新时间",
    dataIndex: "updateTime",
    key: "updateTime",
    sorter: true,
  },
  { title: "操作", key: "action", width: 220 },
];

// 变量/响应式数据
const tenantList = ref([]);
const pagination = reactive({
  current: 1,
  pageSize: 10,
  total: 0,
  showSizeChanger: true,
  showTotal: (total) => `共 ${total} 条记录`,
});
const searchKeyword = ref("");
const statusFilter = ref(undefined);

// 模态框相关
const modalVisible = ref(false);
const modalLoading = ref(false);
const modalMode = ref("create"); // 'create' 或 'edit'
const formRef = ref(null);
const formState = reactive({
  id: null,
  name: "",
  area: "",
  description: "",
  status: "1",
  createTime: null,
  updateTime: null,
});

// 表单校验规则
const rules = {
  name: [{ required: true, message: "请输入租户名称", trigger: "blur" }],
  area: [{ required: true, message: "请选择区域", trigger: "blur" }],
  status: [{ required: true, message: "请选择状态", trigger: "blur" }],
};

// 抽屉相关
const drawerVisible = ref(false);
const drawerLoading = ref(false);
const drawerTitle = ref("");
const activeDrawerTab = ref("info");
const projectTree = ref([]);
const checkedProjectKeys = ref([]);
const drawerFormRef = ref(null);

// 生命周期钩子
onMounted(() => {
  fetchTenantList();
});

// 业务方法
const fetchTenantList = async () => {
  loading.value = true;
  try {
    const params = {
      page: pagination.current,
      pageSize: pagination.pageSize,
    };
    const response = await getTenants(params);
    if (response && response.data) {
      let data = response.data.list || response.data.records || response.data;
      tenantList.value = data.map((item, index) => ({
        ...item,
        displayId: (pagination.current - 1) * pagination.pageSize + index + 1,
      }));
      pagination.total =
        response.data.total ||
        response.data.totalCount ||
        tenantList.value.length;
    } else {
      tenantList.value = [];
      pagination.total = 0;
      message.warning("未获取到租户数据");
    }
  } catch (error) {
    message.error("获取租户列表失败: " + (error.message || "未知错误"));
    tenantList.value = [];
    pagination.total = 0;
  } finally {
    loading.value = false;
  }
};

const resetForm = () => {
  formState.id = null;
  formState.name = "";
  formState.area = "";
  formState.description = "";
  formState.status = "1";
  formState.createTime = null;
  formState.updateTime = null;
  if (formRef.value) formRef.value.resetFields();
};

// 模态框相关方法
const showCreateModal = () => {
  modalMode.value = "create";
  resetForm();
  modalVisible.value = true;
};

const handleModalOk = async () => {
  try {
    await formRef.value.validate();
    modalLoading.value = true;
    if (modalMode.value === "create") {
      await createTenant(formState);
      message.success("创建租户成功");
    } else {
      await updateTenant({ id: formState.id, ...formState });
      message.success("更新租户成功");
    }
    modalVisible.value = false;
    fetchTenantList();
  } catch (error) {
    message.error("操作失败: " + (error.message || "未知错误"));
  } finally {
    modalLoading.value = false;
  }
};

const handleModalCancel = () => {
  modalVisible.value = false;
};

// 抽屉相关方法
const showEditDrawer = async (record) => {
  drawerTitle.value = "编辑租户";
  activeDrawerTab.value = "info";
  formState.id = record.id;
  formState.name = record.name;
  formState.area = record.area;
  formState.description = record.description;
  formState.status = record.status;
  formState.createTime = record.createTime;
  formState.updateTime = record.updateTime;
  await loadProjectTree(record.id); // 先加载所有项目和选中项
  drawerVisible.value = true;
};

/** 将后端项目数据转换为 Ant Design Vue Tree 需要的格式 */
const convertToTreeData = (projects) => {
  return projects.map((project) => ({
    ...project,
    key: project.id.toString(),
    title: project.name,
    children:
      project.childProjects && project.childProjects.length > 0
        ? convertToTreeData(project.childProjects)
        : [],
  }));
};

// 加载项目树并设置已绑定项目
const loadProjectTree = async (tenantId) => {
  try {
    // 1. 获取全部项目，用于构建树
    const allResp = await getProjects({
      page: 1,
      pageSize: 1000,
      type: "root",
    });
    if (allResp && allResp.data) {
      projectTree.value = convertToTreeData(allResp.data);
    } else {
      projectTree.value = [];
    }

    // 2. 获取该租户已绑定的项目，用于勾选
    const boundResp = await getProjects({
      tenantId,
      page: 1,
      pageSize: 1000,
      parentId: 0,
    });
    if (boundResp && boundResp.data) {
      checkedProjectKeys.value = boundResp.data.map((p) => p.id.toString());
    } else {
      checkedProjectKeys.value = [];
    }
  } catch (error) {
    message.error("加载项目树失败: " + (error.message || "未知错误"));
    projectTree.value = [];
    checkedProjectKeys.value = [];
  }
};

const handleDrawerSave = async () => {
  try {
    await drawerFormRef.value.validate();
    drawerLoading.value = true;
    await updateTenant({ id: formState.id, ...formState });
    // 保存项目绑定信息，调用封装好的 AddProjectsToTenant
    await AddProjectsToTenant({
      tenantId: formState.id,
      projectIds: checkedProjectKeys.value.map((id) => Number(id)),
    });
    message.success("租户信息更新成功");
    drawerVisible.value = false;
    fetchTenantList();
  } catch (error) {
    message.error("操作失败: " + (error.message || "未知错误"));
  } finally {
    drawerLoading.value = false;
  }
};

const handleDrawerClose = () => {
  drawerVisible.value = false;
};

// 事件/回调
const handleTableChange = (pag, filters, sorter) => {
  pagination.current = pag.current;
  pagination.pageSize = pag.pageSize;
  fetchTenantList();
};

const handleSearch = () => {
  pagination.current = 1;
  fetchTenantList();
};

const handleStatusFilterChange = () => {
  pagination.current = 1;
  fetchTenantList();
};

// 编辑按钮事件改为打开抽屉
const showEditModal = (record) => {
  showEditDrawer(record);
};

const toggleTenantStatus = async (record) => {
  try {
    const newStatus = record.status === 1 ? 0 : 1;
    await updateTenant(record.id, { ...record, status: newStatus });
    message.success(`租户已${newStatus === 1 ? "启用" : "禁用"}`);
    fetchTenantList();
  } catch (error) {
    message.error(`操作失败: ${error.message || "未知错误"}`);
  }
};

const removeTenant = async (record) => {
  try {
    await new Promise((resolve, reject) => {
      Modal.confirm({
        title: "确认删除",
        content: `您确定要删除租户 ${record.name} 吗？此操作无法撤销。`,
        okText: "确认",
        cancelText: "取消",
        onOk: () => {
          resolve();
          Modal.destroyAll();
        },
        onCancel: () => {
          reject(new Error("用户取消了操作"));
          Modal.destroyAll();
        },
      });
    });
    modalLoading.value = true;
    await deleteTenant(record.id);
    message.success("租户删除成功");
    fetchTenantList();
  } catch (error) {
    if (error.message !== "用户取消了操作") {
      message.error(`删除失败: ${error.message || "未知错误"}`);
    }
  } finally {
    modalLoading.value = false;
    modalVisible.value = false;
  }
};

// 监听（如有需要）
watch(tenantList, (list) => {
  // ...可扩展逻辑
});
</script>

<style scoped>
.tenant-manage-container {
  padding: 16px;
}

.page-header-flex {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 12px;
}

.header-actions {
  display: flex;
  align-items: center;
}

.search-filter-bar-flex {
  display: flex;
  align-items: center;
}

.tenant-table {
  background: #fff;
  border-radius: 6px;
  box-shadow: 0 1px 3px rgba(0, 0, 0, 0.05);
  overflow: hidden;
}
</style>

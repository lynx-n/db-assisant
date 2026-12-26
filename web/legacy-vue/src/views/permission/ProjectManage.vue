<template>
  <div class="project-manage">
    <!-- 顶部区域 -->
    <div class="header-area">
      <a-form layout="inline">
        <a-form-item label="租户">
          <a-select
            v-model:value="searchForm.tenantId"
            placeholder="请选择租户"
            style="width: 200px"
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
        </a-form-item>
        <a-form-item>
          <a-button
            type="primary"
            size="small"
            @click="handleAddTopLevelProject"
            >添加产品</a-button
          >
        </a-form-item>
      </a-form>
    </div>

    <div class="content-area">
      <!-- 项目树 -->
      <div class="project-tree">
        <a-tree
          v-if="projectTree.length"
          :tree-data="projectTree"
          :selectedKeys="selectedKeys"
          :expandedKeys="expandedKeys"
          @select="onSelect"
          @expand="onExpand"
        >
          <template #title="{ title, key, status }">
            <div class="tree-node-content">
              <span
                :class="{
                  active: selectedKeys.includes(key),
                  inactive: status === 0,
                }"
                >{{ title }}</span
              >
              <div class="node-actions">
                <a-tooltip title="添加子产品">
                  <a-button
                    type="link"
                    size="small"
                    class="action-btn"
                    @click.stop="handleAddSubProject(key)"
                  >
                    <template #icon><plus-outlined /></template>
                  </a-button>
                </a-tooltip>
                <a-tooltip title="编辑">
                  <a-button
                    type="link"
                    size="small"
                    class="action-btn"
                    @click.stop="handleEditProject(key)"
                  >
                    <template #icon><edit-outlined /></template>
                  </a-button>
                </a-tooltip>
                <a-tooltip :title="status === 1 ? '禁用' : '启用'">
                  <a-button
                    type="link"
                    size="small"
                    class="action-btn"
                    :class="status === 1 ? 'danger-action' : 'enable-action'"
                    @click.stop="handleToggleStatus(key, status)"
                  >
                    <template #icon
                      ><component
                        :is="status === 1 ? StopOutlined : CheckOutlined"
                    /></template>
                  </a-button>
                </a-tooltip>
              </div>
            </div>
          </template>
        </a-tree>
        <a-empty v-else description="暂无产品数据" />
      </div>

      <!-- 编辑区 -->
      <div class="project-detail">
        <div v-if="currentProject" class="detail-header">
          <h3>产品详情</h3>
          <div class="detail-actions">
            <a-button type="primary" size="small" @click="handleEdit"
              >编辑</a-button
            >
          </div>
        </div>

        <!-- 项目详情表格 -->
        <a-table
          v-if="currentProject"
          :columns="detailColumns"
          :data-source="currentProjectForTable?.details || []"
          :pagination="false"
          rowKey="attribute"
          size="small"
          class="detail-table"
        />

        <!-- 子项目表格 -->
        <div
          v-if="
            currentProject && currentProjectForTable?.childProjects?.length > 0
          "
          class="sub-projects"
        >
          <h4>子产品列表</h4>
          <a-table
            :columns="childColumns"
            :data-source="currentProjectForTable.childProjects"
            :pagination="false"
            rowKey="id"
            size="small"
          />
        </div>

        <!-- 编辑表单对话框 -->
        <a-modal
          v-model:visible="editModalVisible"
          :title="currentProject && currentProject.value && currentProject.value.id ? '编辑产品' : '添加产品'"
          @ok="handleSave"
        >
          <a-form
            :model="currentProject"
            :rules="rules"
            ref="formRef"
            :label-col="{ span: 6 }"
            :wrapper-col="{ span: 18 }"
          >
            <a-form-item v-if="currentProject.parentId && currentProject.parentId !== 0" label="所属父产品" class="parent-info">
              <div class="parent-field">
                <span class="parent-name">{{ getParentProjectName(currentProject.parentId) }}</span>
                <span class="parent-readonly-tag">自动带入</span>
              </div>
            </a-form-item>
            <a-form-item label="产品名称" name="name">
              <a-input
                v-model:value="currentProject.name"
                placeholder="请输入产品名称"
              />
            </a-form-item>
            <a-form-item label="产品编码" name="code">
              <a-input
                v-model:value="currentProject.code"
                placeholder="请输入产品编码"
              />
            </a-form-item>
            <a-form-item label="产品描述" name="description">
              <a-textarea
                v-model:value="currentProject.description"
                placeholder="请输入产品描述"
                :rows="4"
              />
            </a-form-item>
            <a-form-item label="状态" name="status">
              <a-switch v-model:checked="currentProject.status" />
            </a-form-item>
          </a-form>
        </a-modal>
        <a-empty description="请选择要编辑的产品" />
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted, watch, computed, h } from "vue";
import { message, Modal } from "ant-design-vue";
import {
  PlusOutlined,
  EditOutlined,
  StopOutlined,
  CheckOutlined,
} from "@ant-design/icons-vue";
import { getTenants } from "../../api/tenant";
import {
  getProjects,
  createProject,
  updateProject,
  deleteProject,
} from "../../api/project";

// 搜索表单
const searchForm = reactive({
  tenantId: undefined,
  name: "",
});

const pagination = reactive({
  current: 1,
  pageSize: 10,
  total: 0,
  showSizeChanger: true,
  showTotal: (total) => `共 ${total} 条记录`,
});

// 租户列表
const tenants = ref([]);

// 项目树数据
const projectTree = ref([]);
const projectTreeData = ref([
  {
    id: 1,
    name: "顶级产品 A",
    code: "TOP_A",
    description: "这是顶级产品 A 的描述",
    status: 1,
    children: [
      {
        id: 2,
        name: "子产品 A-1",
        code: "A_1",
        description: "这是子产品 A-1 的描述",
        status: 1,
        children: [],
      },
      {
        id: 3,
        name: "子产品 A-2",
        code: "A_2",
        description: "这是子产品 A-2 的描述",
        status: 0,
        children: [],
      },
    ],
  },
  {
    id: 4,
    name: "顶级产品 B",
    code: "TOP_B",
    description: "这是顶级产品 B 的描述",
    status: 1,
    children: [],
  },
]);
const selectedKeys = ref([]);
const expandedKeys = ref([]);
const currentProject = ref(null);
const editModalVisible = ref(false);

// 表单校验规则
const rules = {
  name: [{ required: true, message: "请输入产品名称", trigger: "blur" }],
  code: [{ required: true, message: "请输入产品编码", trigger: "blur" }],
};

const formRef = ref(null);

// 项目详情表格列定义
const detailColumns = [
  {
    title: "属性",
    dataIndex: "attribute",
    key: "attribute",
    width: "150px",
  },
  {
    title: "内容",
    dataIndex: "value",
    key: "value",
  },
];

// 子项目表格列定义
const childColumns = [
  {
    title: "产品名称",
    dataIndex: "name",
    key: "name",
  },
  {
    title: "产品编码",
    dataIndex: "code",
    key: "code",
  },
  {
    title: "描述",
    dataIndex: "description",
    key: "description",
    ellipsis: true,
  },
  {
    title: "状态",
    dataIndex: "status",
    key: "status",
    width: "80px",
    customRender: ({ text }) => {
      return text === 1
        ? h("span", { class: "status-active" }, "启用")
        : h("span", { class: "status-inactive" }, "禁用");
    },
  },
  {
    title: "操作",
    key: "action",
    width: "120px",
    customRender: ({ record }) => {
      return h("div", { class: "table-actions" }, [
        h(
          "a-button",
          {
            type: "link",
            size: "small",
            onClick: () => handleEditProject(record.key),
          },
          "编辑"
        ),
        h(
          "a-button",
          {
            type: "link",
            danger: record.status === 1,
            size: "small",
            onClick: () => handleToggleStatus(record.key, record.status),
          },
          record.status === 1 ? "禁用" : "启用"
        ),
      ]);
    },
  },
];

// 格式化当前项目为表格展示格式
const currentProjectForTable = computed(() => {
  if (!currentProject.value) return null;

  // 查找当前项目的子项目
  const children = [];
  if (projectTree.value && projectTree.value.length) {
    for (const node of projectTree.value) {
      if (node.id === currentProject.value.id) {
        if (node.children) {
          children.push(...node.children);
        }
        break;
      } else if (node.children && node.children.length) {
        for (const child of node.children) {
          if (child.id === currentProject.value.id) {
            if (child.children) {
              children.push(...child.children);
            }
            break;
          }
        }
      }
    }
  }

  // 展开为单行属性的格式
  return {
    key: currentProject.value.id,
    childProjects: children,
    details: [
      { attribute: "产品名称", value: currentProject.value.name },
      { attribute: "产品编码", value: currentProject.value.code },
      { attribute: "产品描述", value: currentProject.value.description },
      {
        attribute: "状态",
        value: currentProject.value.status ? "启用" : "禁用",
      },
      { attribute: "创建时间", value: currentProject.value.createdTime || "-" },
      { attribute: "更新时间", value: currentProject.value.updatedTime || "-" },
    ],
  };
});
// 转换后端返回的树形结构为前端树组件格式
const convertToTreeData = (projects) => {
  return projects.map((project) => ({
    ...project,
    key: project.id.toString(),
    title: project.name,
    status: project.status,
    children:
      project.childProjects && project.childProjects.length > 0
        ? convertToTreeData(project.childProjects)
        : [],
  }));
};

// 初始化数据
onMounted(async () => {
  await loadTenants();
  await loadProjects();
});

// 加载租户列表
const loadTenants = async () => {
  try {
    const params = {
      page: 1,
      pageSize: 10,
    };
    const response = await getTenants(params);
    console.log(response);
    tenants.value = response.data;
    if (tenants.value.length > 0) {
      searchForm.tenantId = tenants.value[0].id;
    }
  } catch (error) {
    message.error("加载租户列表失败");
  }
};

// 加载项目列表
const loadProjects = async () => {
  try {
    const params = {
      page: 1,
      pageSize: 10,
      parentId: 0,
    };
    const response = await getProjects(params);
    console.log("response", response);
    if (response && response.data) {
      projectTree.value = convertToTreeData(response.data);

      // 默认选中第一个项目
      if (projectTree.value.length > 0) {
        const firstProject = projectTree.value[0];
        selectedKeys.value = [firstProject.key];
        expandedKeys.value = [firstProject.key];
        console.log("firstProject", firstProject);
        // 创建编辑表单数据
        currentProject.value = {
          id: firstProject.id,
          parentId: firstProject.parentId,
          tenantId: searchForm.tenantId,
          name: firstProject.name || "",
          code: firstProject.code || "",
          description: firstProject.description || "",
          status: firstProject.status === 1,
        };

        console.log("Default selected project:", currentProject.value);

        // 确保表单引用已经初始化
        if (formRef.value) {
          formRef.value.resetFields();
        }
      }
    } else {
      projectTree.value = [];
      message.warning("未获取到项目数据");
    }
  } catch (error) {
    message.error("加载产品列表失败");
  }
};

// 监听搜索表单变化，自动刷新项目列表
watch(
  () => searchForm.tenantId,
  () => {
    loadProjects();
  }
);

// 租户变更
const handleTenantChange = async () => {
  currentProject.value = null;
  selectedKeys.value = [];
  await loadTenants();
};

// 项目树节点点击事件
const onSelect = (keys, info) => {
  selectedKeys.value = keys.map((key) => key.toString());
  if (info.node) {
    console.log("Selected node:", info.node);
    // 复制节点数据，保留需要的字段
    currentProject.value = {
      id: info.node.id,
      parentId: info.node.parentId,
      tenantId: searchForm.tenantId,
      name: info.node.name || "",
      code: info.node.code || "",
      description: info.node.description || "",
      status: info.node.status === 1,
    };
    if (formRef.value) {
      formRef.value.resetFields();
    }
  }
};

// 处理树节点展开和折叠
const onExpand = (keys) => {
  expandedKeys.value = keys;
};

// 添加顶级产品
const handleAddTopLevelProject = () => {
  currentProject.value = {
    tenantId: searchForm.tenantId,
    parentId: 0,
    name: "",
    code: "",
    description: "",
    status: true,
  };
  selectedKeys.value = [];
  // 打开编辑弹窗
  editModalVisible.value = true;
};

// 添加子产品
const handleAddSubProject = (parentKey) => {
  const parentProject = findProjectByKey(projectTree.value, parentKey);
  if (parentProject) {
    currentProject.value = {
      tenantId: searchForm.tenantId,
      parentId: parentProject.id,
      name: "",
      code: "",
      description: "",
      status: true,
    };
    selectedKeys.value = [];
    // 打开编辑弹窗
    editModalVisible.value = true;
  }
};

// 编辑产品
const handleEditProject = (key) => {
  console.log("编辑产品", key);
  const project = findProjectByKey(projectTree.value, key);
  if (project) {
    selectedKeys.value = [key];
    currentProject.value = { ...project };
    editModalVisible.value = true;
  }
};

// 当前表格中的编辑按钮
const handleEdit = () => {
  if (currentProject.value) {
    editModalVisible.value = true;
  }
};

// 切换产品状态
const handleToggleStatus = async (key, currentStatus) => {
  const project = findProjectByKey(projectTree.value, key);
  if (project) {
    const newStatus = !currentStatus;
    try {
      await updateProject({ ...project, status: newStatus });
      message.success(`产品已${newStatus ? "启用" : "禁用"}`);
      await loadProjects();
    } catch (error) {
      message.error(`操作失败: ${error.message || "未知错误"}`);
    }
  }
};

// 查找产品
const findProjectByKey = (tree, key, result = null) => {
  for (const node of tree) {
    if (node.key === key) {
      return node;
    }
    if (node.children && node.children.length) {
      const found = findProjectByKey(node.children, key);
      if (found) return found;
    }
  }
  return null;
};

// 根据parentId获取父项目名称
const getParentProjectName = (parentId) => {
  if (!parentId || parentId === 0) return '';
  
  // 递归查找父项目
  const findProjectById = (tree, id) => {
    for (const node of tree) {
      if (node.id === id) {
        return node;
      }
      if (node.children && node.children.length) {
        const found = findProjectById(node.children, id);
        if (found) return found;
      }
    }
    return null;
  };
  
  const parentProject = findProjectById(projectTree.value, parentId);
  return parentProject ? parentProject.name : '-';
};

// 保存产品
const handleSave = async () => {
  try {
    await formRef.value.validate();
    if (currentProject.value.id) {
      await updateProject(currentProject.value);
      message.success("更新产品成功");
    } else {
      await createProject(currentProject.value);
      message.success("创建产品成功");
    }
    await loadProjects();
    // 关闭编辑对话框，但保留当前选中项
    editModalVisible.value = false;
  } catch (error) {
    message.error("保存产品失败");
    return false;
  }
};
</script>

<style scoped>
.project-manage {
  padding: 16px;
  height: 100%;
  display: flex;
  flex-direction: column;
  background-color: #f5f7fa;
}

.header-area {
  margin-bottom: 12px;
  padding: 12px 16px;
  background: #fff;
  border-radius: 6px;
  box-shadow: 0 1px 2px rgba(0, 0, 0, 0.03);
}

.header-area :deep(.ant-form-item) {
  margin-bottom: 0;
  margin-right: 16px;
}

.header-area :deep(.ant-form-item-label > label) {
  height: 32px;
  color: #666;
}

.header-area :deep(.ant-select) {
  width: 180px;
}

.header-area .ant-btn {
  height: 32px;
  padding: 0 16px;
  border-radius: 4px;
  font-size: 13px;
}

.content-area {
  flex: 1;
  display: flex;
  gap: 16px;
  min-height: 0;
  height: 0;
}

.project-tree {
  width: 300px;
  padding: 12px;
  background: #fff;
  border-radius: 6px;
  box-shadow: 0 1px 3px rgba(0, 0, 0, 0.05);
  display: flex;
  flex-direction: column;
  overflow: hidden;
}

.project-tree :deep(.ant-tree) {
  flex: 1;
  overflow: auto;
  font-size: 13px;
}

.project-tree :deep(.ant-tree-treenode) {
  position: relative;
}

.project-tree :deep(.ant-tree-node-content-wrapper) {
  padding: 0;
  height: auto;
  line-height: normal;
}

.project-tree :deep(.ant-tree-switcher) {
  width: 24px;
  height: 32px;
  line-height: 32px;
}

.tree-node-content {
  display: flex;
  justify-content: space-between;
  align-items: center;
  width: 100%;
  padding: 4px 6px;
  min-height: 32px;
  transition: all 0.2s;
}

.node-actions {
  display: flex;
  gap: 2px;
  margin-left: 8px;
  opacity: 0.4;
  transition: opacity 0.2s;
}

.project-tree :deep(.ant-tree-treenode:hover) .node-actions {
  opacity: 1;
}

.action-btn {
  padding: 2px;
  height: auto;
  min-height: 22px;
  min-width: 22px;
  margin: 0;
  font-size: 12px;
  line-height: 1;
}

.danger-action {
  color: #ff4d4f;
}

.enable-action {
  color: #52c41a;
}

.project-tree :deep(.ant-tree-title) {
  display: block;
  width: 100%;
}

.project-detail {
  flex: 1;
  padding: 16px 20px;
  background: #fff;
  border-radius: 6px;
  box-shadow: 0 1px 3px rgba(0, 0, 0, 0.05);
  overflow: auto;
}

.detail-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 16px;
  padding-bottom: 12px;
  border-bottom: 1px solid #f0f0f0;
}

.detail-header h3 {
  font-size: 16px;
  font-weight: 500;
  color: #333;
  margin: 0;
}

.detail-actions {
  display: flex;
  gap: 8px;
}

.detail-table {
  margin-bottom: 24px;
}

.detail-table :deep(.ant-table-small) {
  font-size: 13px;
}

.detail-table :deep(.ant-table-cell) {
  padding: 10px 16px;
}

.sub-projects {
  margin-top: 16px;
}

.sub-projects h4 {
  font-size: 14px;
  font-weight: 500;
  color: #333;
  margin-bottom: 12px;
  padding-bottom: 8px;
  border-bottom: 1px solid #f0f0f0;
}

.table-actions {
  display: flex;
  gap: 8px;
}

.status-active {
  color: #52c41a;
}

.status-inactive {
  color: #ff4d4f;
}

.project-detail :deep(.ant-form) {
  max-width: 560px;
}

.project-detail :deep(.ant-form-item) {
  margin-bottom: 20px;
}

.project-detail :deep(.ant-form-item:last-child) {
  margin-bottom: 0;
  padding-top: 4px;
}

.project-detail :deep(.ant-form-item-label > label) {
  font-size: 13px;
  color: #666;
}

.project-detail :deep(.ant-input),
.project-detail :deep(.ant-input-textarea) {
  font-size: 13px;
  border-radius: 4px;
}

.project-detail :deep(.ant-btn) {
  height: 32px;
  padding: 0 16px;
  font-size: 13px;
  border-radius: 4px;
}

.project-detail :deep(.ant-btn-primary) {
  background: #1890ff;
  box-shadow: 0 2px 0 rgba(24, 144, 255, 0.1);
}

.active {
  color: #1890ff;
  font-weight: 500;
}

.inactive {
  color: #999;
}

.parent-info {
  margin-bottom: 16px;
  padding-bottom: 12px;
  border-bottom: 1px dashed #f0f0f0;
}

.parent-field {
  display: flex;
  align-items: center;
  gap: 8px;
}

.parent-name {
  font-weight: 500;
  color: #1890ff;
  padding: 4px 8px;
  background-color: #e6f7ff;
  border-radius: 4px;
  display: inline-block;
}

.parent-readonly-tag {
  font-size: 12px;
  color: #888;
  padding: 2px 6px;
  background-color: #f5f5f5;
  border-radius: 3px;
  display: inline-block;
}

.project-tree :deep(.ant-tree-node-content-wrapper:hover) {
  background-color: #f5f7fa;
}

.project-tree :deep(.ant-tree-node-selected) {
  background-color: #e6f4ff !important;
}
</style>

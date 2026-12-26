<template>
  <div class="online-change-container">
    <div class="task-list-section">
      <div class="section-header">
        <div class="header-left">
          <a-button type="primary"  @click="handleCreateTask">
            <plus-outlined />
            新建变更
          </a-button>
        </div>
        <div class="header-right">
          <a-input-search placeholder="搜索变更任务" style="width: 250px; margin-right: 8px" @search="onSearch" />
          <a-button @click="handleFilter">
            <filter-outlined />
            筛选
          </a-button>
        </div>
      </div>
      
      <a-table 
        :columns="columns" 
        :dataSource="dataSource" 
        :pagination="pagination"
        :loading="tableLoading"
        :scroll="{ x: 1500 }"
        :row-class-name="_=> 'single-line-row'">

        <template #bodyCell="{ column, record }">
          <template v-if="column.key === 'auditStatus'">
            <a-tag :color="getStatusColor(record.auditStatus)">{{ getStatusText(record.auditStatus) }}</a-tag>
          </template>
          <template v-if="column.key === 'action'">
            <a-space>
              <a-button type="link" size="small" @click="viewDetail(record)">
                查看
              </a-button>
            </a-space>
          </template>
        </template>
      </a-table>
    </div>
  </div>

  <!-- 筛选弹窗 -->
  <a-modal v-model:visible="filterModalVisible" title="筛选条件" @ok="handleFilterConfirm" width="600px">
    <div class="filter-form">
      <a-form :label-col="{ span: 6 }" :wrapper-col="{ span: 18 }">
        <a-form-item label="变更ID">
          <a-input v-model:value="filterForm.id" placeholder="请输入变更ID" />
        </a-form-item>
        <a-form-item label="变更名称">
          <a-input v-model:value="filterForm.name" placeholder="请输入变更名称" />
        </a-form-item>
        <a-form-item label="实例名称">
          <a-select v-model:value="filterForm.instanceName" placeholder="请选择实例名称" allowClear>
            <a-select-option value="master-db-01">master-db-01</a-select-option>
            <a-select-option value="master-db-02">master-db-02</a-select-option>
            <a-select-option value="bj-master-db-01">bj-master-db-01</a-select-option>
          </a-select>
        </a-form-item>
        <a-form-item label="状态">
          <a-select v-model:value="filterForm.status" placeholder="请选择状态" allowClear>
            <a-select-option value="待审核">待审核</a-select-option>
            <a-select-option value="已完成">已完成</a-select-option>
            <a-select-option value="已驳回">已驳回</a-select-option>
          </a-select>
        </a-form-item>
        <a-form-item label="创建时间">
          <a-range-picker v-model:value="filterForm.dateRange" style="width: 100%" />
        </a-form-item>
      </a-form>
    </div>
    <template #footer>
      <a-button @click="resetFilter">重置</a-button>
      <a-button type="primary" @click="handleFilterConfirm" style="margin-left: 8px">确定</a-button>
    </template>
  </a-modal>

  <!-- 新建工单弹窗 -->
  <a-modal v-model:visible="createModalVisible" title="新建变更" @ok="handleCreateConfirm" width="700px">
    <div class="create-form">
      <a-form :label-col="{ span: 4 }" :wrapper-col="{ span: 20 }">
        <a-form-item label="数据库类型" required>
          <a-select 
            v-model:value="createForm.dbType" 
            placeholder="请选择数据库类型"
            @change="handleDbTypeChange"
          >
            <a-select-option v-for="dbType in dbTypes" :key="dbType.value" :value="dbType.value">
              {{ dbType.label }}
            </a-select-option>
          </a-select>
        </a-form-item>
        
        <a-form-item label="实例选择" required>
          <a-select 
            v-model:value="createForm.instanceId" 
            placeholder="请选择实例"
            :loading="instancesLoading"
            @change="handleInstanceChange"
          >
            <a-select-option v-for="instance in filteredInstances" :key="instance.instanceId" :value="instance.instanceId">
              {{ instance.instanceName }} ({{ instance.host }}:{{ instance.port }})
            </a-select-option>
          </a-select>
        </a-form-item>
        
        <a-form-item label="数据库选择" required>
          <a-select 
            v-model:value="createForm.schema" 
            placeholder="请选择数据库"
            :loading="schemasLoading"
            :disabled="!createForm.instanceId"
          >
            <a-select-option v-for="db in filteredschemas" :key="db.schemaName" :value="db.schemaName">
              {{ db.schemaName }}
            </a-select-option>
          </a-select>
        </a-form-item>
        
        <a-form-item label="变更名称" required>
          <a-input v-model:value="createForm.title" placeholder="请输入变更名称，如：用户表添加手机号字段" />
        </a-form-item>
        
        <a-form-item label="SQL来源" required>
          <a-radio-group v-model:value="createForm.sqlSource" @change="handleSqlSourceChange">
            <a-radio value="file">上传SQL文件</a-radio>
            <a-radio value="input">手动输入SQL</a-radio>
          </a-radio-group>
        </a-form-item>
        
        <a-form-item v-if="createForm.sqlSource === 'file'" label="SQL文件" required>
          <a-upload-dragger
            v-model:fileList="createForm.fileList"
            :before-upload="beforeUpload"
            @change="handleUploadChange"
            :multiple="false"
            :maxCount="1"
            accept=".sql"
          >
            <p class="ant-upload-drag-icon">
              <inbox-outlined />
            </p>
            <p class="ant-upload-text">点击或拖拽文件到此区域上传</p>
            <p class="ant-upload-hint">支持单个 .sql 文件</p>
          </a-upload-dragger>
        </a-form-item>
        
        <a-form-item v-if="createForm.sqlSource === 'input'" label="SQL内容" required>
          <a-textarea v-model:value="createForm.sqlContent" :rows="8" placeholder="请输入SQL语句" />
        </a-form-item>
      </a-form>
    </div>
    <template #footer>
      <a-button @click="createModalVisible = false">取消</a-button>
      <a-button type="primary" @click="handleCreateConfirm" :loading="submitLoading" style="margin-left: 8px">提交</a-button>
    </template>
  </a-modal>
</template>

<script setup>
import { ref, reactive, computed, watch, onMounted } from 'vue';
import { useRouter } from 'vue-router';
import { PlusOutlined, FilterOutlined, InboxOutlined } from '@ant-design/icons-vue';
import { message } from 'ant-design-vue';

// 导入API
import { listInstance } from '../../api/instance';
import { fetchMetaData, META_TYPES } from '../../api/meta';
import { createAuditTask, listAuditTasks } from '../../api/change';

// Table columns definition
const columns = [
  {
    title: '变更 ID',
    dataIndex: 'id',
    key: 'id',
    width: 200,
    ellipsis: true,
  },
  {
    title: '变更名称',
    dataIndex: 'title',
    key: 'title',
    ellipsis: true,
  },
  {
    title: 'SQL文件名',
    dataIndex: 'fileName',
    key: 'fileName',
    ellipsis: true,
  },
  {
    title: '实例名称',
    dataIndex: 'instanceName',
    key: 'instanceName',
    ellipsis: true,
  },
  {
    title: '库名',
    dataIndex: 'schemaName',
    key: 'schemaName',
    ellipsis: true,
  },
  {
    title: 'IP地址',
    dataIndex: 'instanceIp',
    key: 'instanceIp',
    ellipsis: true,
  },
  {
    title: '数据库类型',
    dataIndex: 'dbType',
    key: 'dbType',
    ellipsis: true,
  },
  {
    title: '状态',
    dataIndex: 'auditStatus',
    key: 'auditStatus',
  },
  {
    title: '创建人',
    dataIndex: 'createdBy',
    key: 'createdBy',
    ellipsis: true,
  },
  {
    title: '创建时间',
    dataIndex: 'createdTime',
    key: 'createdTime',
    ellipsis: true,
  },
  {
    title: '操作',
    key: 'action',
    fixed: 'right',
  }
];

// 表格数据
const dataSource = ref([]);

// 加载状态
const tableLoading = ref(false);

// 分页参数
const pagination = reactive({
  current: 1,
  pageSize: 5,
  total: 0,
  showSizeChanger: true,
  showTotal: (total) => `共 ${total} 条记录`,
  onChange: (page, pageSize) => {
    pagination.current = page;
    pagination.pageSize = pageSize;
    loadAuditTasks();
  },
});

// 根据状态获取标签颜色
const getStatusColor = (status) => {
  switch (status) {
    case 'PENDING':
      return 'orange';
    case 'PASSED':
      return 'green';
    case 'FAILED':
      return 'red';
    case 'EXECUTING':
      return 'blue';
    case 'COMPLETED':
      return 'green';
    default:
      return 'default';
  }
};

// 根据状态码获取状态文本
const getStatusText = (status) => {
  switch (status) {
    case 'PENDING':
      return '待审核';
    case 'PASSED':
      return '审核通过';
    case 'FAILED':
      return '审核失败';
    case 'EXECUTING':
      return '执行中';
    case 'COMPLETED':
      return '已完成';
    default:
      return status || '未知状态';
  }
};

// 弹窗状态
const filterModalVisible = ref(false);
const createModalVisible = ref(false);

// 筛选表单数据
const filterForm = reactive({
  id: '',
  name: '',
  instanceName: undefined,
  status: undefined,
  dateRange: [],
});

// 新建变更表单数据
const createForm = reactive({
  instanceId: undefined,
  instanceName: undefined,
  dbType: 'MySQL', // 默认选择MySQL
  schema: undefined,
  name: '',
  sqlSource: 'file', // 默认选择文件上传
  fileList: [],
  sqlContent: '',
});

// 实例列表
const instances = ref([]);

// 数据库列表
const schemas = ref([]);

// 加载状态
const instancesLoading = ref(false);
const schemasLoading = ref(false);
const uploadLoading = ref(false);
const submitLoading = ref(false);

// 数据库类型列表
const dbTypes = ref([
  { label: "MySQL", value: "MySQL" },
  { label: "PostgreSQL", value: "PostgreSQL" },
  { label: "Oracle", value: "Oracle" },
  { label: "SQL Server", value: "SQLServer" },
]);

// 根据选择的数据库类型过滤实例列表
const filteredInstances = computed(() => {
  if (!createForm.dbType || !instances.value.length) {
    return instances.value;
  }
  
  // 根据数据库类型过滤实例
  return instances.value.filter(instance => instance.dbType === createForm.dbType);
});

// 根据选择的数据库类型过滤数据库列表
const filteredschemas = computed(() => {
  if (!schemas.value.length) {
    return schemas.value;
  }
  
  // 已经通过实例选择限定了数据库类型，这里可以直接返回所有数据库
  return schemas.value;
});

// 处理创建新任务
const handleCreateTask = () => {
  createModalVisible.value = true;
  // 打开弹窗时获取实例列表
  loadInstances();
};

// 加载变更任务列表
const loadAuditTasks = async () => {
  try {
    tableLoading.value = true;
    const params = {
      pageNum: pagination.current,
      pageSize: pagination.pageSize,
      ...filterForm // 将筛选条件也传递给后端
    };
    
    const response = await listAuditTasks(params);
    console.log("audit tasks", response);
    if (response.code === 200) {
      // 如果返回的是列表形式
      if (Array.isArray(response.data)) {
        dataSource.value = response.data;
        pagination.total = response.data.length;
      } 
      // 如果返回的是分页对象
      else if (response.data && response.data.list) {
        dataSource.value = response.data.list;
        pagination.total = response.data.total || response.data.list.length;
      }
      // 如果是单个对象
      else if (response.data && !response.data.list) {
        // 将单个对象包装为数组
        dataSource.value = [response.data];
        pagination.total = 1;
      } else {
        dataSource.value = [];
        pagination.total = 0;
      }
    } else {
      message.error('加载变更任务列表失败');
      dataSource.value = [];
      pagination.total = 0;
    }
  } catch (error) {
    message.error(`加载变更任务列表失败: ${error.message}`);
    dataSource.value = [];
    pagination.total = 0;
  } finally {
    tableLoading.value = false;
  }
};

// 处理筛选
const handleFilter = () => {
  filterModalVisible.value = true;
};

// 处理筛选确认
const handleFilterConfirm = () => {
  console.log('筛选条件:', filterForm);
  // 重置分页到第一页
  pagination.current = 1;
  // 根据筛选条件请求后端 API 获取数据
  loadAuditTasks();
  filterModalVisible.value = false;
};

// 组件挂载时加载数据
onMounted(() => {
  loadAuditTasks();
});

// 重置筛选条件
const resetFilter = () => {
  filterForm.id = '';
  filterForm.name = '';
  filterForm.instanceName = undefined;
  filterForm.status = undefined;
  filterForm.dateRange = [];
};

// 处理文件上传前的验证
const beforeUpload = (file) => {
  const isSql = file.type === 'application/sql' || file.name.endsWith('.sql');
  if (!isSql) {
    message.error('只能上传SQL文件!');
    return Upload.LIST_IGNORE;
  }
  return false; // 阻止自动上传，由我们手动处理
};

// 处理SQL来源变化
const handleSqlSourceChange = (e) => {
  const source = e.target.value;
  if (source === 'file') {
    // 切换到文件上传模式
    createForm.sqlContent = ''; // 清空手动输入的SQL内容
  } else if (source === 'input') {
    // 切换到手动输入模式
    createForm.fileList = []; // 清空文件列表
  }
};

// 处理文件上传变化
const handleUploadChange = async (info) => {
  const { file } = info;
  
  if (file.status === 'removed') {
    createForm.fileList = [];
    createForm.sqlContent = '';
    return;
  }
  
  // 读取文件内容并显示在SQL内容框中
  if (file && file.originFileObj) {
    const reader = new FileReader();
    reader.onload = (e) => {
      createForm.sqlContent = e.target.result;
    };
    reader.readAsText(file.originFileObj);
  }
};

// 手动上传SQL文件
const uploadSqlContent = async () => {
  // 根据SQLSource验证
  if (createForm.sqlSource === 'file' && !createForm.fileList.length) {
    message.error('请上传SQL文件');
    return false;
  }
  
  if (createForm.sqlSource === 'input' && !createForm.sqlContent.trim()) {
    message.error('请输入SQL内容');
    return false;
  }
  
  try {
    submitLoading.value = true;
    
    if (createForm.sqlSource === 'file' && createForm.fileList.length > 0) {
      // 提交文件上传
      const handleFileUpload = async () => {
        try {
          if (!createForm.fileList || createForm.fileList.length === 0) {
            message.error('请选择要上传的SQL文件');
            return false;
          }
          
          uploadLoading.value = true;
          
          // 创建FormData对象
          const formData = new FormData();
          formData.append('file', createForm.fileList[0].originFileObj);
          formData.append('instanceId', createForm.instanceId);
          formData.append('schemaName', createForm.schema);
          formData.append('title', createForm.title);
          formData.append('dbType', createForm.dbType);
          
          const response = await createAuditTask(formData);
          if (response.code === 200) {
            message.success('SQL文件上传成功');
            // 刷新变更任务列表
            loadAuditTasks();
            return true;
          } else {
            message.error(`上传失败: ${response.message || '未知错误'}`);
            return false;
          }
        } catch (error) {
          message.error(`上传失败: ${error.message}`);
          return false;
        } finally {
          uploadLoading.value = false;
        }
      };
      await handleFileUpload();
    } else if (createForm.sqlSource === 'input' && createForm.sqlContent.trim()) {
      // 直接提交SQL内容
      // 创建文本文件
      const blob = new Blob([createForm.sqlContent], { type: 'text/plain' });
      const file = new File([blob], `${createForm.title}.sql`, { type: 'application/sql' });
      
      const formData = new FormData();
      formData.append('file', file);
      formData.append('instanceId', createForm.instanceId);
      formData.append('schemaName', createForm.schema);
      formData.append('title', createForm.title);
      formData.append('dbType', createForm.dbType);
      
      const response = await createAuditTask(formData);
      if (response.code === 200) {
        message.success('SQL内容提交成功');
        // 刷新变更任务列表
        loadAuditTasks();
        return true;
      } else {
        message.error(`提交失败: ${response.message || '未知错误'}`);
        return false;
      }
    } else {
      message.error('请提供SQL内容');
      return false;
    }
  } catch (error) {
    message.error(`操作失败: ${error.message || '未知错误'}`);
    return false;
  } finally {
    submitLoading.value = false;
  }
};

// 处理新建变更确认
const handleCreateConfirm = async () => {
  // 表单验证
  if (!createForm.dbType) {
    message.error('请选择数据库类型');
    return;
  }
  if (!createForm.instanceId) {
    message.error('请选择实例');
    return;
  }
  if (!createForm.schema) {
    message.error('请选择数据库');
    return;
  }
  if (!createForm.title) {
    message.error('请输入变更名称');
    return;
  }
  
  // 根据SQLSource验证
  if (createForm.sqlSource === 'file' && !createForm.fileList.length) {
    message.error('请上传SQL文件');
    return;
  }
  
  if (createForm.sqlSource === 'input' && !createForm.sqlContent.trim()) {
    message.error('请输入SQL内容');
    return;
  }
  
  // 上传SQL文件或内容
  const success = await uploadSqlContent();
  
  if (success) {
    createModalVisible.value = false;
    // 重置表单
    createForm.instanceId = undefined;
    createForm.instanceName = undefined;
    createForm.dbType = 'MySQL';
    createForm.schema = undefined;
    createForm.title = '';
    createForm.sqlSource = 'file';
    createForm.fileList = [];
    createForm.sqlContent = '';
    
    // 刷新列表
    // TODO: 实现刷新列表的逻辑
  }
};

// 初始化路由
const router = useRouter();

// 查看变更详情
const viewDetail = (record) => {
  console.log('查看变更详情:', record);
  // 跳转到变更详情页面 /db-change/online/detail
  router.push(`/db-change/online/detail/${record.id}`);
};

// 编辑变更任务
const editTask = (record) => {
  console.log('编辑变更任务:', record);
  // 这里可以实现编辑任务的逻辑，例如打开编辑弹窗并填充数据
  // 可以复用创建弹窗，但需要预填充数据
  createForm.instanceName = record.instanceName;
  createForm.title = record.name;
  // 其他字段根据实际情况填充
  createModalVisible.value = true;
};

// 加载实例列表
const loadInstances = async () => {
  try {
    instancesLoading.value = true;
    // 传递分页参数和数据库类型过滤条件
    const params = {
      page: 0,
      pageSize: 100
    };
    
    // 如果选择了数据库类型，则添加到查询参数中
    if (createForm.dbType) {
      params.dbType = createForm.dbType;
    }

    console.log('params', params);
    
    const response = await listInstance(params);
    if (response.code === 200 && response.data) {
      instances.value = response.data;
      
      // 如果实例列表为空，显示提示
      if (instances.value.length === 0) {
        message.warning('没有找到实例，请先添加实例');
      }
      // 如果过滤后没有实例，显示提示
      else if (filteredInstances.value.length === 0 && createForm.dbType) {
        message.warning(`没有找到${createForm.dbType}类型的实例`);
      }
    } else {
      message.error('加载实例列表失败');
    }
  } catch (error) {
    message.error(`加载实例列表失败: ${error.message}`);
  } finally {
    instancesLoading.value = false;
  }
};

// 处理数据库类型变化
const handleDbTypeChange = async (value) => {
  // 清空实例和数据库选择
  createForm.instanceId = undefined;
  createForm.instanceName = undefined;
  createForm.schema = undefined;
  schemas.value = [];
  
  // 加载实例列表
  await loadInstances();
};

// 处理实例变化
const handleInstanceChange = async (instanceId) => {
  // 清空数据库选择
  createForm.schema = undefined;
  
  if (!instanceId) return;
  
  // 获取选中实例的名称
  const selectedInstance = instances.value.find(item => item.instanceId === instanceId);
  if (selectedInstance) {
    createForm.instanceName = selectedInstance.instanceName;
  }
  
  // 加载数据库列表
  await loadschemas(instanceId);
};

// 加载数据库列表
const loadschemas = async (instanceId) => {
  if (!instanceId) return;
  
  try {
    schemasLoading.value = true;
    const response = await fetchMetaData(META_TYPES.SCHEMAS, {
          instanceId,
        });
    console.log('response', response);
    if (response.code === 200 && response.data) {
      schemas.value = response.data;
      
      // 如果数据库列表为空，显示提示
      if (schemas.value.length === 0) {
        message.warning('没有找到数据库，请检查实例配置');
      }
    } else {
      message.error('获取数据库列表失败');
      schemas.value = [];
    }
  } catch (error) {
    message.error(`获取数据库列表失败: ${error.message}`);
    schemas.value = [];
  } finally {
    schemasLoading.value = false;
  }
};

// 页面加载时初始化
onMounted(async () => {
  // 加载实例列表
  await loadInstances();
});
</script>

<style scoped>
.online-change-container {
  background-color: #fff;
  padding: 24px;
  border-radius: 4px;
}

.task-list-section {
  margin-top: 0;
}

.section-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 16px;
}

.header-left {
  display: flex;
  align-items: center;
}

.header-right {
  display: flex;
  align-items: center;
  gap: 8px;
}

.section-header h3 {
  margin-bottom: 0;
}

.create-btn {
  margin-left: 8px;
}

.single-line-row td {
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}
</style>

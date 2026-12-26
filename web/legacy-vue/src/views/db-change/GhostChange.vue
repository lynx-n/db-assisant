<template>
  <div class="ghost-change-container">
    <div class="task-list-section">
      <div class="section-header">
        <div class="header-left">
          <a-button type="primary" @click="showCreateModal">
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
        :scroll="{ x: 1500 }"
        :row-class-name="_=> 'single-line-row'">
        <template #bodyCell="{ column, record }">
          <template v-if="column.key === 'status'">
            <a-tag :color="getStatusColor(record.status)">{{ record.status }}</a-tag>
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
              <a-select-option value="待执行">待执行</a-select-option>
              <a-select-option value="执行中">执行中</a-select-option>
              <a-select-option value="已完成">已完成</a-select-option>
              <a-select-option value="已暂停">已暂停</a-select-option>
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
    
    <!-- GH-OST变更创建弹窗 -->
    <a-modal v-model:visible="createModalVisible" title="创建GH-OST变更任务" width="700px">
      <template #footer>
        <a-button @click="createModalVisible = false">取消</a-button>
        <a-button type="primary" @click="handleCreateConfirm" style="margin-left: 8px">提交</a-button>
      </template>
      <div class="create-form">
        <a-form :label-col="{ span: 4 }" :wrapper-col="{ span: 20 }">
          <a-form-item label="实例选择" required>
            <a-select v-model:value="createForm.instance" placeholder="请选择实例" style="width: 100%">
              <a-select-option value="master-db-01">master-db-01 (192.168.1.100:3306)</a-select-option>
              <a-select-option value="master-db-02">master-db-02 (192.168.1.101:3306)</a-select-option>
              <a-select-option value="bj-master-db-01">bj-master-db-01 (192.168.2.100:3306)</a-select-option>
            </a-select>
          </a-form-item>
          
          <a-form-item label="数据库选择" required>
            <a-select v-model:value="createForm.database" placeholder="请选择数据库" style="width: 100%">
              <a-select-option value="prod_db">prod_db</a-select-option>
              <a-select-option value="test_db">test_db</a-select-option>
              <a-select-option value="dev_db">dev_db</a-select-option>
            </a-select>
          </a-form-item>
          
          <a-form-item label="变更名称" required>
            <a-input v-model:value="createForm.name" placeholder="请输入变更名称，如：用户表添加索引" />
          </a-form-item>
          
          <a-form-item label="SQL文件">
            <a-upload-dragger
              v-model:fileList="fileList"
              :before-upload="beforeUpload"
              @change="handleUploadChange"
              :multiple="false"
              accept=".sql"
            >
              <p class="ant-upload-drag-icon">
                <inbox-outlined />
              </p>
              <p class="ant-upload-text">点击或拖拽文件到此区域上传</p>
              <p class="ant-upload-hint">支持单个 .sql 文件</p>
            </a-upload-dragger>
          </a-form-item>
          
          <a-form-item label="SQL语句" required>
            <a-textarea
              v-model:value="createForm.sql"
              placeholder="请输入ALTER TABLE语句，例如：ALTER TABLE users ADD INDEX idx_email (email);"
              :rows="6"
            />
          </a-form-item>
          
          <a-form-item label="高级选项" :wrapper-col="{ span: 20 }">
            <a-checkbox v-model:checked="createForm.confirmBeforeSwitch">启用切换前确认</a-checkbox>
            <a-checkbox v-model:checked="createForm.enableNotification" style="margin-left: 16px">启用执行进度通知</a-checkbox>
          </a-form-item>
        </a-form>
      </div>
    </a-modal>
  </div>
</template>

<script setup>
import { ref, reactive } from 'vue';
import { useRouter } from 'vue-router';
import { PlusOutlined, UploadOutlined, FileTextOutlined, DeleteOutlined, InboxOutlined, FilterOutlined } from '@ant-design/icons-vue';

// Table columns definition
const columns = [
  {
    title: '变更 ID',
    dataIndex: 'id',
    key: 'id',
    width: 150,
    ellipsis: true,
  },
  {
    title: '变更名称',
    dataIndex: 'name',
    key: 'name',
    width: 200,
    ellipsis: true,
  },
  {
    title: 'SQL文件名',
    dataIndex: 'sqlFile',
    key: 'sqlFile',
    width: 180,
    ellipsis: true,
  },
  {
    title: '库名',
    dataIndex: 'database',
    key: 'database',
    width: 120,
    ellipsis: true,
  },
  {
    title: '实例名称',
    dataIndex: 'instanceName',
    key: 'instanceName',
    width: 150,
    ellipsis: true,
  },
  {
    title: 'IP地址',
    dataIndex: 'instanceIp',
    key: 'instanceIp',
    width: 120,
    ellipsis: true,
  },
  {
    title: '端口',
    dataIndex: 'instancePort',
    key: 'instancePort',
    width: 80,
    ellipsis: true,
  },
  {
    title: '创建人',
    dataIndex: 'creator',
    key: 'creator',
    width: 100,
    ellipsis: true,
  },
  {
    title: '状态',
    dataIndex: 'status',
    key: 'status',
    width: 100,
  },
  {
    title: '创建时间',
    dataIndex: 'createdAt',
    key: 'createdAt',
    width: 160,
    ellipsis: true,
  },
  {
    title: '操作',
    key: 'action',
    width: 100,
    fixed: 'right',
  }
];

// Sample data
const dataSource = ref([
  {
    id: 'GHOST20231221001',
    name: '用户表添加邮箱索引',
    sqlFile: 'add_email_index.sql',
    database: 'user_center',
    instanceName: 'master-db-01',
    instanceIp: '192.168.1.100',
    instancePort: '3306',
    creator: '张明阳',
    status: '执行中',
    createdAt: '2023-12-21 10:30:00'
  },
  {
    id: 'GHOST20231221002',
    name: '订单表添加商品ID索引',
    sqlFile: 'add_product_id_index.sql',
    database: 'order_system',
    instanceName: 'master-db-02',
    instanceIp: '192.168.1.101',
    instancePort: '3306',
    creator: '王浩然',
    status: '已完成',
    createdAt: '2023-12-21 11:45:00'
  },
  {
    id: 'GHOST20231221003',
    name: '商品表修改字段类型',
    sqlFile: 'modify_product_field.sql',
    database: 'product_catalog',
    instanceName: 'bj-master-db-01',
    instanceIp: '192.168.2.100',
    instancePort: '3306',
    creator: '赵雪萍',
    status: '已暂停',
    createdAt: '2023-12-21 14:20:00'
  }
]);

// Pagination configuration
const pagination = {
  total: 15,
  current: 1,
  pageSize: 10,
  showTotal: (total) => `共 ${total} 条记录`,
  showSizeChanger: true,
  pageSizeOptions: ['10', '20', '50', '100']
};

// Get status tag color based on status
const getStatusColor = (status) => {
  switch (status) {
    case '执行中':
      return 'blue';
    case '已完成':
      return 'green';
    case '已暂停':
      return 'orange';
    case '已失败':
      return 'red';
    default:
      return 'default';
  }
};

// 弹窗状态
const createModalVisible = ref(false);
const filterModalVisible = ref(false);

// 筛选表单数据
const filterForm = reactive({
  id: '',
  name: '',
  instanceName: undefined,
  status: undefined,
  dateRange: [],
});

// 创建表单数据
const createForm = reactive({
  instance: '',
  database: '',
  name: '',
  sql: '',
  confirmBeforeSwitch: true,
  enableNotification: false
});

// 文件上传列表
const fileList = ref([]);

// 显示创建弹窗
const showCreateModal = () => {
  createModalVisible.value = true;
};

// 处理筛选
const handleFilter = () => {
  filterModalVisible.value = true;
};

// 搜索功能
const onSearch = (value) => {
  console.log('搜索:', value);
  // 这里实现搜索逻辑
};

// 查看任务详情
const router = useRouter();
const viewDetail = (record) => {
  console.log('查看变更详情:', record);
  // 跳转到变更详情页面
  router.push(`/db-change/ghost/detail/${record.id}`);
};

// 处理创建确认
// 处理筛选确认
const handleFilterConfirm = () => {
  console.log('筛选条件:', filterForm);
  // 这里应该根据筛选条件请求后端API获取数据
  filterModalVisible.value = false;
};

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
  const isSqlFile = file.name.endsWith('.sql');
  if (!isSqlFile) {
    console.error('只能上传SQL文件!');  // 实际应用中应该使用消息提示框
    return false;
  }
  const isLt2M = file.size / 1024 / 1024 < 2;
  if (!isLt2M) {
    console.error('文件必须小于2MB!');  // 实际应用中应该使用消息提示框
    return false;
  }
  return false;  // 返回false阻止自动上传，我们将手动处理文件
};

// 处理文件上传变化
const handleUploadChange = (info) => {
  if (info.file.status !== 'uploading') {
    console.log(info.file, info.fileList);
  }
  
  // 读取文件内容
  const reader = new FileReader();
  reader.onload = (e) => {
    createForm.sql = e.target.result;
    fileList.value = [info.file];
  };
  reader.readAsText(info.file.originFileObj);
};

// 移除文件
const removeFile = (file) => {
  fileList.value = fileList.value.filter(item => item.uid !== file.uid);
  if (fileList.value.length === 0) {
    createForm.sql = '';
  }
};

// 从SQL语句中提取表名
const extractTableName = (sql) => {
  if (!sql) return '';
  
  // 尝试匹配ALTER TABLE语句中的表名
  const match = sql.match(/ALTER\s+TABLE\s+[`'"]?([\w_]+)[`'"]?/i);
  return match ? match[1] : '';
};

const handleCreateConfirm = () => {
  // 这里可以添加表单验证逻辑
  console.log('创建GH-OST变更任务:', createForm);
  
  // 模拟添加新任务
  const newTask = {
    id: `GHOST${new Date().getTime().toString().substring(0, 10)}`,
    name: createForm.name,
    tableName: extractTableName(createForm.sql),
    instance: createForm.instance + '\n' + '192.168.1.100:3306', // 实际应用中应该根据选择的实例获取IP和端口
    status: '待执行',
    progress: 0,
    creator: '陈思远', // 实际应用中应该获取当前登录用户
    createdAt: new Date().toLocaleString('zh-CN', { hour12: false })
  };
  
  dataSource.value.unshift(newTask);
  createModalVisible.value = false;
  
  // 重置表单
  Object.assign(createForm, {
    instance: '',
    database: '',
    name: '',
    sql: '',
    confirmBeforeSwitch: true,
    enableNotification: false
  });
  fileList.value = [];
};
</script>

<style scoped>
.ghost-change-container {
  background-color: #fff;
  padding: 24px;
  border-radius: 4px;
}

.page-title {
  margin-bottom: 24px;
  font-weight: 500;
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
}

.header-right {
  display: flex;
  align-items: center;
  gap: 8px;
}

.section-header h3 {
  margin-bottom: 0;
}

.create-form {
  max-height: 70vh;
  overflow-y: auto;
  padding-right: 8px;
}

/* 自定义滚动条样式 */
.create-form::-webkit-scrollbar {
  width: 6px;
}

.create-form::-webkit-scrollbar-track {
  background: #f0f0f0;
  border-radius: 3px;
}

.create-form::-webkit-scrollbar-thumb {
  background: #ccc;
  border-radius: 3px;
}

.create-form::-webkit-scrollbar-thumb:hover {
  background: #aaa;
}

.single-line-row td {
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}
</style>

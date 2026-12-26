<template>
  <div class="schema-manage">
    <div class="page-header">
      <div class="header-left">
        <a-button type="primary" @click="showCreateDialog">
          <template #icon><plus-outlined /></template>
          新建 Schema
        </a-button>
        <a-button class="ml-3" type="primary" @click="showSyncDialog">
          <template #icon><sync-outlined /></template>
          同步 Schema
        </a-button>
        <a-select
          v-model:value="selectedInstance"
          style="width: 250px; margin-left: 16px"
          placeholder="选择实例"
          size="middle"
          class="instance-select"
          @change="handleInstanceChange"
        >
          <a-select-option 
          v-for="item in instanceOptions" 
          :key="item.instanceName" 
          :value="item.instanceId"
        >
  <span>{{ item.instanceName }} - {{ item.ip }}</span>
</a-select-option>
        </a-select>
      </div>
      <div class="header-right">
        <a-input-search
          v-model:value="searchText"
          placeholder="搜索 Schema"
          style="width: 250px"
          @search="onSearch"
        />
        <a-button class="ml-3">
          <template #icon><filter-outlined /></template>
          筛选
        </a-button>
        <a-button class="ml-3">
          <template #icon><export-outlined /></template>
          导出
        </a-button>
      </div>
    </div>

    <a-table
      :columns="columns"
      :data-source="schemaList"
      :pagination="pagination"
      @change="handleTableChange"
    >
      <template #bodyCell="{ column, record }">
        <template v-if="column.key === 'action'">
          <a-space size="small">
            <a-tooltip title="查看表">
              <table-outlined class="action-icon" @click="() => handleViewTables(record)" />
            </a-tooltip>
            <a-tooltip title="删除">
              <delete-outlined class="action-icon danger" @click="() => handleDelete(record)" />
            </a-tooltip>
          </a-space>
        </template>
      </template>
    </a-table>
    <!-- 创建schema弹窗 -->
    <a-modal
      v-model:visible="createDialogVisible"
      title="新建Schema"
      @cancel="handleCreateDialogClose"
      ok-text="确认"
      cancel-text="取消" 
      @ok="handleCreateSchema"
      width="500px"
    >
      <a-form :model="createForm"  
      :label-col="{ span: 5 }"
      :wrapper-col="{ span: 16 }">
        <a-form-item label="名称" name="schemaName">
          <a-input v-model:value="createForm.schemaName" />
        </a-form-item>
        <a-form-item label="字符集" name="charset">
          <a-select v-model:value="createForm.charset">
            <a-select-option value="utf8mb4">utf8mb4</a-select-option>
            <a-select-option value="latin1">latin1</a-select-option>
          </a-select>
        </a-form-item>
        <a-form-item label="排序规则" name="collation">
          <a-select v-model:value="createForm.collation">
            <a-select-option value="utf8mb4_general_ci">utf8mb4_general_ci</a-select-option>
            <a-select-option value="latin1_swedish_ci">latin1_swedish_ci</a-select-option>
          </a-select>
        </a-form-item>
      </a-form>
    </a-modal>
    <!-- 表信息对话框 -->
    <a-modal
      v-model:visible="tableDialogVisible"
      :title="`${currentSchema?.name} - 表信息`"
      width="900px"
      @cancel="handleTableDialogClose"
    >
      <a-table
        :columns="tableColumns"
        :data-source="tableList"
        :pagination="tablePagination"
        :loading="tableLoading"
      >
        <template #bodyCell="{ column, record }">
          <template v-if="column.key === 'action'">
            <a-tooltip title="查看表结构">
              <table-outlined class="action-icon" @click="() => handleViewTableStructure(record)" />
            </a-tooltip>
          </template>
        </template>
      </a-table>
    </a-modal>

    <!-- 表结构对话框 -->
    <a-modal
      v-model:visible="structureDialogVisible"
      :title="`${currentTable?.name} - 表结构`"
      width="800px"
      @cancel="handleStructureDialogClose"
    >
      <div v-if="structureLoading" class="loading-container">
        <a-spin />
      </div>
      <a-typography v-else>
        <pre class="create-table-sql">{{ tableStructure }}</pre>
      </a-typography>
    </a-modal>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import {
  PlusOutlined,
  SyncOutlined,
  FilterOutlined,
  ExportOutlined,
  TableOutlined,
  DeleteOutlined,
} from '@ant-design/icons-vue'
import { message } from 'ant-design-vue'
import { listSchema } from '../../api/schema'
import { listInstance} from '../../api/instance'
import { createSchema } from '../../api/schema'

// 选中的实例
const selectedInstance = ref('')
const instanceOptions = ref([])
const createForm = ref({ schemaName: '', charset: '', collation: '' });
const createDialogVisible = ref(false);

// 组件挂载时获取初始数据
onMounted(() => {
  fetchInstances()
})

// 搜索文本
const searchText = ref('')

// 表格列定义
const columns = [
  {
    title: 'Id',
    dataIndex: 'id',
    key: 'id',
    width: 50
  },
  {
    title: 'Schema名称',
    dataIndex: 'schemaName',
    key: 'schemaName',
    width: 180
  },
  {
    title: '字符集',
    dataIndex: 'charset',
    key: 'charset',
    width: 120
  },
  {
    title: '排序规则',
    dataIndex: 'collation',
    key: 'collation',
    width: 180
  },
  {
    title: '表数量',
    dataIndex: 'tables',
    key: 'tables',
    width: 100
  },
  {
    title: '空间大小',
    dataIndex: 'size',
    key: 'size',
    width: 120
  },
  {
    title: '创建时间',
    dataIndex: 'createdTime',
    key: 'createdTime',
    width: 180
  },
  {
    title: '更新时间',
    dataIndex: 'updatedTime',
    key: 'updatedTime',
    width: 180
  },
  {
    title: '操作',
    key: 'action',
    width: 150,
    fixed: 'right'
  }
]

// Schema 列表数据
const schemaList = ref([])
const loading = ref(false)
const maxId = ref(0)
// 获取Schema列表
const fetchSchemas = async (instanceId, page = 1, pageSize = 5) => {
  try {
    loading.value = true
    const response = await listSchema({
      instanceId: instanceId,
      page,
      pageSize: pageSize
    })
    console.log('Schema列表:', response.data)
    schemaList.value = response.data.map(item => ({
      id: maxId.value += 1,
      schemaName: item.schemaName,
      charset: item.charset,
      collation: item.collation,
      tables: item.tables,
      size: item.size,
      createdTime: item.createdTime ? formatTime(item.createdTime) : '',
      updatedTime: item.updatedTime ? formatTime(item.updatedTime) : ''
    }))
    pagination.total = response.data.total
  } catch (error) {
    message.error('获取Schema列表失败: ' + error.message)
  } finally {
    loading.value = false
  }
}

// 格式化存储大小
const formatSize = (bytes) => {
  const units = ['B', 'KB', 'MB', 'GB']
  let unitIndex = 0
  while (bytes >= 1024 && unitIndex < units.length - 1) {
    bytes /= 1024
    unitIndex++
  }
  return `${bytes.toFixed(1)} ${units[unitIndex]}`
}

// 格式化时间
const formatTime = (timestamp) => {
  if (typeof timestamp === 'string') {
    return timestamp.slice(0, 16).replace('T', ' ')
  }
  return new Date(timestamp * 1000).toISOString().slice(0, 16).replace('T', ' ')
}

// 分页配置
const pagination = {
  total: 50,
  current: 1,
  pageSize: 10,
  showSizeChanger: true,
  showQuickJumper: true
}

// 实例选择变化
const handleInstanceChange = (value) => {
  console.log('Selected instance:', value)
  fetchSchemas(value)
}

// 获取实例列表
const fetchInstances = async () => {
  try {
    const response = await listInstance({page:1, pageSize:100})
    instanceOptions.value = response.data.map(item => ({
      instanceId: item.instanceId,
      instanceName: item.instanceName,
      ip: item.ip
    }))
    if (instanceOptions.value.length > 0) {
      selectedInstance.value = instanceOptions.value[0].instanceId
      fetchSchemas(selectedInstance.value)
    }
  } catch (error) {
    message.error('获取实例列表失败: ' + error.message)
  }
}

// 搜索
const onSearch = (value) => {
  console.log('Search text:', value)
  // TODO: 实现搜索逻辑
}

// 表格变化
const handleTableChange = (pag, filters, sorter) => {
  pagination.current = pag.current
  pagination.pageSize = pag.pageSize
  fetchSchemas(selectedInstance.value, pag.current, pag.pageSize)
}

// 表信息对话框状态
const tableDialogVisible = ref(false)
const currentSchema = ref(null)
const tableLoading = ref(false)

// 表格列定义
const tableColumns = [
  {
    title: '表名',
    dataIndex: 'name',
    key: 'name',
    width: 200
  },
  {
    title: '引擎',
    dataIndex: 'engine',
    key: 'engine',
    width: 100
  },
  {
    title: '字符集',
    dataIndex: 'charset',
    key: 'charset',
    width: 100
  },
  {
    title: '排序规则',
    dataIndex: 'collation',
    key: 'collation',
    width: 150
  },
  {
    title: '数据量',
    dataIndex: 'rows',
    key: 'rows',
    width: 100
  },
  {
    title: '数据大小',
    dataIndex: 'dataSize',
    key: 'dataSize',
    width: 100
  },
  {
    title: '索引大小',
    dataIndex: 'indexSize',
    key: 'indexSize',
    width: 100
  },
  {
    title: '操作',
    key: 'action',
    width: 120,
    fixed: 'right'
  }
]

// 表格数据
const tableList = ref([])

// 表格分页
const tablePagination = {
  total: 0,
  current: 1,
  pageSize: 5,
  showSizeChanger: true,
  showQuickJumper: true
}

// 查看表
const handleViewTables = (record) => {
  currentSchema.value = record
  tableDialogVisible.value = true
  loadTableList(record)
}

// 加载表列表
const loadTableList = (schema) => {
  tableLoading.value = true
  // 模拟数据，实际项目中需要调用后端 API
  setTimeout(() => {
    tableList.value = [
      {
        name: 'users',
        engine: 'InnoDB',
        charset: 'utf8mb4',
        collation: 'utf8mb4_general_ci',
        rows: 10000,
        dataSize: '1.5 MB',
        indexSize: '512 KB'
      },
      {
        name: 'orders',
        engine: 'InnoDB',
        charset: 'utf8mb4',
        collation: 'utf8mb4_general_ci',
        rows: 50000,
        dataSize: '8.2 MB',
        indexSize: '2.1 MB'
      },
      {
        name: 'products',
        engine: 'InnoDB',
        charset: 'utf8mb4',
        collation: 'utf8mb4_general_ci',
        rows: 5000,
        dataSize: '2.8 MB',
        indexSize: '768 KB'
      }
    ]
    tableLoading.value = false
  }, 500)
}

// 关闭对话框
const handleTableDialogClose = () => {
  currentSchema.value = null
  tableList.value = []
}

// 表结构对话框状态
const structureDialogVisible = ref(false)
const currentTable = ref(null)
const structureLoading = ref(false)
const tableStructure = ref('')

// 查看表结构
const handleViewTableStructure = (record) => {
  currentTable.value = record
  structureDialogVisible.value = true
  loadTableStructure(record)
}

// 加载表结构
const loadTableStructure = (table) => {
  structureLoading.value = true
  // 模拟数据，实际项目中需要调用后端 API
  setTimeout(() => {
    tableStructure.value = 'CREATE TABLE ' + table.name + ' (\n'
      + '  id bigint(20) NOT NULL AUTO_INCREMENT,\n'
      + '  username varchar(50) NOT NULL,\n'
      + '  email varchar(100) NOT NULL,\n'
      + '  status tinyint(1) NOT NULL DEFAULT \'1\',\n'
      + '  created_at timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,\n'
      + '  updated_at timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,\n'
      + '  PRIMARY KEY (id),\n'
      + '  UNIQUE KEY uk_username (username),\n'
      + '  UNIQUE KEY uk_email (email),\n'
      + '  KEY idx_status (status)\n'
      + ') ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;'
    structureLoading.value = false
  }, 500)
}

// 关闭表结构对话框
const handleStructureDialogClose = () => {
  currentTable.value = null
  tableStructure.value = ''
}

// 删除 Schema
const handleDelete = (record) => {
  console.log('Delete schema:', record)
  // TODO: 实现删除逻辑
}

const handleCreateSchema = async () => {
  loading.value = true
  try {
    const response = await createSchema({
      instanceId: selectedInstance.value,
      schemaName: createForm.value.schemaName,
      charset: createForm.value.charset,
      collation: createForm.value.collation
    })
    if (response.status === 200) {
      message.success('Schema 创建成功')
      createDialogVisible.value = false
      fetchSchemas(selectedInstance.value)
    } else {
      console.log('Schema 创建失败:', response.data)
      message.error(`Schema 创建失败: ${response.data.msg}`)
    }
  } catch (error) {
    console.log('Schema 创建失败 ERR:',error)
    message.error(`Schema 创建失败: ${error.message}`)
  } finally {
    loading.value = false
  }

}

// 显示创建对话框
const showCreateDialog = () => {
  console.log('Show create dialog')
  createDialogVisible.value = true
}

// 引入同步 Schema 的 API
// import { syncSchema } from '../../api/schema'


// 显示同步对话框
const showSyncDialog = async () => {
  const confirm = await ElMessageBox.confirm(
    '确定要同步 Schema 吗？',
    '提示',
    {
      confirmButtonText: '确定',
      cancelButtonText: '取消',
      type: 'warning',
    }
  )

  if (confirm) {
    try {
      loading.value = true
      await syncSchema({ instanceId: selectedInstance.value })
      message.success('Schema 同步成功')
      fetchSchemas(selectedInstance.value)
    } catch (error) {
      message.error('Schema 同步失败: ' + error.message)
    } finally {
      loading.value = false
    }
  }
}
</script>

<style scoped>
.schema-manage {
  padding: 24px;
  background: #fff;
  border-radius: 2px;
}

:deep(.instance-select .ant-select-selector) {
  height: 32px !important;
}

:deep(.instance-select .ant-select-selection-item) {
  padding-left: 8px !important;
}

.page-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 24px;
}

.header-left,
.header-right {
  display: flex;
  align-items: center;
}

.ml-3 {
  margin-left: 12px;
}

.action-icon {
  font-size: 16px;
  color: #1890ff;
  cursor: pointer;
  transition: color 0.3s;
}

.action-icon:hover {
  color: #40a9ff;
}

.action-icon.danger {
  color: #ff4d4f;
}

.action-icon.danger:hover {
  color: #ff7875;
}

.loading-container {
  display: flex;
  justify-content: center;
  padding: 24px;
}

.create-table-sql {
  margin: 0;
  padding: 16px;
  background-color: #f5f5f5;
  border-radius: 4px;
  font-family: 'Courier New', Courier, monospace;
  white-space: pre-wrap;
  word-break: break-all;
}
</style>

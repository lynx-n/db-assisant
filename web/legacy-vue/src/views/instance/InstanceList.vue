<template>
  <div class="instance-list">
    <div class="page-header">
      <div class="header-left">
        <a-button type="primary" @click="createInstance">
          <plus-outlined /> 创建实例
        </a-button>
        <a-button class="ml-3" @click="showManageDialog">
          <plus-outlined /> 纳管实例
        </a-button>

        <a-modal
          v-model:visible="manageDialogVisible"
          title="纳管实例"
          @ok="handleManageInstance"
          width="600px"
        >
          <a-form
            :model="manageForm"
            :rules="rules"
            ref="manageFormRef"
            :label-col="{ span: 6 }"
            :wrapper-col="{ span: 16 }"
          >
            <a-form-item label="数据库类型" name="type">
              <a-select v-model:value="manageForm.type">
                <a-select-option value="MySQL">MySQL</a-select-option>
                <a-select-option value="PostgreSQL">PostgreSQL</a-select-option>
                <a-select-option value="Redis">Redis</a-select-option>
                <a-select-option value="MongoDB">MongoDB</a-select-option>
              </a-select>
            </a-form-item>
            <a-form-item label="实例名称" name="name">
              <a-input v-model:value="manageForm.instanceName" placeholder="请输入实例名称" />
            </a-form-item>
            <a-form-item label="实例 IP" name="ip">
              <a-input v-model:value="manageForm.ip" placeholder="请输入实例 IP" />
            </a-form-item>
            <a-form-item label="端口" name="port">
              <a-input-number v-model:value="manageForm.port" :min="1" :max="65535" style="width: 100%" />
            </a-form-item>
            <a-form-item label="用户名" name="username">
              <a-input v-model:value="manageForm.username" placeholder="请输入用户名" />
            </a-form-item>
            <a-form-item label="密码" name="password">
              <a-input-password v-model:value="manageForm.password" placeholder="请输入密码" />
            </a-form-item>
          </a-form>
        </a-modal>
      </div>
      <div class="header-right">
        <a-input-search
          v-model:value="searchText"
          placeholder="搜索实例"
          style="width: 250px"
          @search="onSearch"
        />
        <a-button class="ml-3" @click="showFilterDialog">
          <filter-outlined /> 筛选
        </a-button>

        <a-modal
          v-model:visible="filterDialogVisible"
          title="筛选条件"
          @ok="handleFilter"
          @cancel="clearFilters"
          width="600px"
        >
          <a-form
            :model="filterForm"
            :label-col="{ span: 6 }"
            :wrapper-col="{ span: 16 }"
          >
            <a-form-item label="实例 ID">
              <a-input v-model:value="filterForm.instanceId" placeholder="请输入实例 ID" />
            </a-form-item>
            <a-form-item label="实例名称">
              <a-input v-model:value="filterForm.instanceName" placeholder="请输入实例名称" />
            </a-form-item>
            <a-form-item label="实例 IP">
              <a-input v-model:value="filterForm.ip" placeholder="请输入实例 IP" />
            </a-form-item>
            <a-form-item label="数据库类型">
              <a-select
                v-model:value="filterForm.type"
                mode="multiple"
                placeholder="请选择数据库类型"
                style="width: 100%"
              >
                <a-select-option value="MySQL">MySQL</a-select-option>
                <a-select-option value="PostgreSQL">PostgreSQL</a-select-option>
                <a-select-option value="Redis">Redis</a-select-option>
                <a-select-option value="MongoDB">MongoDB</a-select-option>
              </a-select>
            </a-form-item>
            <a-form-item label="状态">
              <a-select
                v-model:value="filterForm.status"
                mode="multiple"
                placeholder="请选择状态"
                style="width: 100%"
              >
                <a-select-option value="运行中">运行中</a-select-option>
                <a-select-option value="异常">异常</a-select-option>
                <a-select-option value="修护中">修护中</a-select-option>
              </a-select>
            </a-form-item>
            <a-form-item label="版本">
              <a-input v-model:value="filterForm.version" placeholder="请输入版本号" />
            </a-form-item>
          </a-form>
        </a-modal>
        <a-button class="ml-3">
          <export-outlined /> 导出
        </a-button>
      </div>
    </div>

    <a-table
      :columns="columns"
      :data-source="instanceList"
      :pagination="pagination"
      @change="handleTableChange"
      :row-key="record => record.id"
    >
      <template #bodyCell="{ column, record }">
        <template v-if="column.key === 'status'">
          <a-tag :color="getStatusColor(record.status)">
            {{ record.status }}
          </a-tag>
        </template>
        <template v-if="column.key === 'action'">
          <a-space>
            <a-tooltip title="进入实例">
              <a-button 
                type="link" 
                size="small"
                @click="router.push(`/instance/${record.id}`)"
              >
                <template #icon><arrow-right-outlined /></template>
              </a-button>
            </a-tooltip>
            <a-tooltip title="查看监控信息">
              <a-button type="link" size="small">
                <template #icon><line-chart-outlined /></template>
              </a-button>
            </a-tooltip>
            <a-tooltip title="设置">
              <a-button type="link" size="small">
                <template #icon><setting-outlined /></template>
              </a-button>
            </a-tooltip>
          </a-space>
        </template>
      </template>
    </a-table>
  </div>
</template>

<script setup>
import { ref, h, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import DbTypeIcon from '../../components/DbTypeIcon.vue'
import { listInstance } from '../../api/instance'
import {
  PlusOutlined,
  SyncOutlined,
  FilterOutlined,
  ExportOutlined,
  ArrowRightOutlined,
  LineChartOutlined,
  SettingOutlined,
  CopyOutlined
} from '@ant-design/icons-vue'
import { message } from 'ant-design-vue'

const router = useRouter()

const searchText = ref('')
const manageDialogVisible = ref(false)
const filterDialogVisible = ref(false)
const manageFormRef = ref()

const filterForm = ref({
  id: '',
  name: '',
  ip: '',
  type: [],
  status: [],
  version: ''
})

const manageForm = ref({
  type: 'MySQL',
  name: '',
  ip: '',
  port: 3306,
  username: '',
  password: ''
})

const rules = {
  type: [{ required: true, message: '请选择数据库类型' }],
  name: [{ required: true, message: '请输入实例名称' }],
  ip: [{ required: true, message: '请输入实例 IP' }],
  port: [{ required: true, message: '请输入端口号' }],
  username: [{ required: true, message: '请输入用户名' }],
  password: [{ required: true, message: '请输入密码' }]
}

const showManageDialog = () => {
  manageDialogVisible.value = true
}

const handleManageInstance = () => {
  manageFormRef.value.validate().then(() => {
    // TODO: 调用纳管实例 API
    console.log('Form values:', manageForm.value)
    manageDialogVisible.value = false
    // 重置表单
    manageFormRef.value.resetFields()
  })
}

// 实例列表数据
const instanceList = ref([]);
// 分页信息
const pagination = ref({
  total: 0,
  current: 1,
  pageSize: 5
});
// 加载状态
const loading = ref(false);

/**
 * 获取实例列表数据
 * @param {Object} params - 查询参数
 */
const fetchInstanceList = async (params = {}) => {
  try {
    loading.value = true;
    // 合并分页参数
    const queryParams = {
      page: pagination.value.current,
      pageSize: pagination.value.pageSize,
      ...params
    };
    
    // 调用封装好的 API 接口
    const res = await listInstance(queryParams);
    
    // 检查响应数据结构
    console.log('响应数据:', res);
    
    let instances = [];
    
    // 处理响应数据
    if (Array.isArray(res)) {
      instances = res;
    } else if (res && res.data) {
      instances = res.data;
      pagination.value.total = res.total || 0;
      pagination.value.current = res.page || 1;
      pagination.value.pageSize = res.pageSize || 10;
    }
    
    // 将后端返回的字段名称（大写）转换为前端需要的字段名称（小写）
    instanceList.value = instances.map(item => ({ instanceId: item.instanceId, instanceName: item.instanceName, dbType: item.dbType, version: item.version, ip: item.ip, port: item.port, status: item.status, createTime: item.createdTime }));
    
    if (Array.isArray(res)) {
      pagination.value.total = instanceList.value.length;
    }
  } catch (error) {
    console.error('获取实例列表失败:', error);
    message.error('获取实例列表失败');
    instanceList.value = [];
  } finally {
    loading.value = false;
  }
};

// 页面加载时获取数据
onMounted(() => {
  fetchInstanceList();
});

// 处理分页变化
const handlePageChange = (page) => {
  pagination.value.current = page;
  fetchInstanceList();
};

// 处理每页条数变化
const handleSizeChange = (size) => {
  pagination.value.pageSize = size;
  pagination.value.current = 1; // 重置到第一页
  fetchInstanceList();
};

// 实例列表数据已在上面定义

// 筛选条件
const activeFilters = ref(null)

const columns = [
  {
    title: '实例 ID',
    dataIndex: 'instanceId',
    key: 'instanceId',
    width: 200,
    ellipsis: true,
    customRender: ({ text }) => {
      return h('div', { style: { display: 'flex', alignItems: 'center', gap: '8px' } }, [
        h('span', { style: { fontFamily: 'monospace', color: '#333', fontWeight: '500' } }, text),
        h(CopyOutlined, { style: { cursor: 'pointer', color: '#1890ff', fontSize: '14px' }, onClick: () => copyToClipboard(text) })
      ])
    }
  },
  {
    title: '实例名称',
    dataIndex: 'instanceName',
    key: 'instanceName',
    width: 180,
    ellipsis: true,
    customRender: ({ text }) => {
      return h('span', { style: { fontWeight: '500', color: '#1f1f1f' } }, text)
    }
  },
  {
    title: '数据库类型',
    dataIndex: 'dbType',
    key: 'type',
    width: 120,
    customRender: ({ text }) => {
      const dbTypeMap = {
        'mysql': { color: '#4479A1' },
        'postgresql': { color: '#336791' },
        'redis': { color: '#DC382D' },
        'mongodb': { color: '#4DB33D' },
      }
      const dbType = text ? text.toLowerCase() : ''
      const config = dbTypeMap[dbType] || { color: '#666' }
      return h('div', { style: { display: 'flex', alignItems: 'center', gap: '12px' } }, [
        h(DbTypeIcon, { type: text, size: 'default', showText: false }),
        h('span', { style: { color: config.color, fontWeight: '500' } }, text)
      ])
    }
  },
  {
    title: '内核版本',
    dataIndex: 'version',
    key: 'version',
    width: 100,
    customRender: ({ text }) => {
      return h('span', { style: { color: text ? '#333' : '#999', fontStyle: text ? 'normal' : 'italic' } }, text || '未知')
    }
  },
  {
    title: '实例 IP',
    dataIndex: 'ip',
    key: 'ip',
    width: 120,
    customRender: ({ text }) => {
      return h('div', { style: { display: 'flex', alignItems: 'center', gap: '8px' } }, [
        h('span', { style: { fontFamily: 'monospace', color: '#333' } }, text),
        h(CopyOutlined, { style: { cursor: 'pointer', color: '#1890ff', fontSize: '14px', opacity: 0.7 }, onClick: () => copyToClipboard(text) })
      ])
    }
  },
  {
    title: '实例端口',
    dataIndex: 'port',
    key: 'port',
    width: 100,
    customRender: ({ text }) => {
      return h('span', { style: { fontFamily: 'monospace', color: '#333' } }, text)
    }
  },
  {
    title: '状态',
    dataIndex: 'status',
    key: 'status',
    width: 100,
    customRender: ({ text }) => {
      const statusTextMap = {
        'active': '运行中',
        'error': '异常',
        'maintenance': '维护中',
        'inactive': '未启用'
      }
      const displayText = statusTextMap[text] || text
      return h('a-tag', { color: getStatusColor(text) }, displayText)
    }
  },
  {
    title: '操作',
    key: 'action',
    width: 120
  }
]


const getStatusColor = (status) => {
  const statusMap = {
    'active': 'success',
    'error': 'error',
    'maintenance': 'warning',
    'inactive': 'default'
  }
  return statusMap[status] || 'default'
}

const showFilterDialog = () => {
  filterDialogVisible.value = true
}

const handleFilter = () => {
  // 保存当前的筛选条件
  activeFilters.value = {
    ...filterForm.value,
    type: [...filterForm.value.type],
    status: [...filterForm.value.status]
  }

  // 应用筛选逻辑
  applyFilters()
  
  filterDialogVisible.value = false
}

const applyFilters = () => {
  if (!activeFilters.value) {
    // 如果没有筛选条件，获取所有数据
    fetchInstanceList()
    return
  }

  // 构建查询参数
  const queryParams = {}
  
  // 添加实例 ID、名称和 IP 筛选
  if (activeFilters.value.id) {
    queryParams.instanceIds = [activeFilters.value.id]
  }
  
  if (activeFilters.value.name) {
    queryParams.instanceName = activeFilters.value.name
  }
  
  if (activeFilters.value.ip) {
    queryParams.ip = activeFilters.value.ip
  }
  
  // 添加数据库类型筛选
  if (activeFilters.value.type && activeFilters.value.type.length > 0) {
    queryParams.dbType = activeFilters.value.type[0] // API 只支持单一类型筛选
  }
  
  // 添加状态筛选
  if (activeFilters.value.status && activeFilters.value.status.length > 0) {
    queryParams.status = activeFilters.value.status[0] // API 只支持单一状态筛选
  }
  
  // 添加版本筛选
  if (activeFilters.value.version) {
    queryParams.version = activeFilters.value.version
  }
  
  // 调用 API 获取筛选后的数据
  fetchInstanceList(queryParams)
}

const clearFilters = () => {
  // 清空筛选条件
  filterForm.value = {
    id: '',
    name: '',
    ip: '',
    type: [],
    status: [],
    version: ''
  }
  activeFilters.value = null
  applyFilters()
}

const createInstance = () => {
  // 实现创建实例的逻辑
}

const onSearch = (value) => {
  // 清空其他筛选条件
  filterForm.value = {
    id: value,
    name: '',
    ip: '',
    type: [],
    status: [],
    version: ''
  }
  handleFilter()
}

const copyToClipboard = async (text) => {
  try {
    await navigator.clipboard.writeText(text)
    message.success('复制成功')
  } catch (err) {
    message.error('复制失败')
  }
}

const handleTableChange = (pag, filters, sorter) => {
  // 处理分页变化
  if (pag) {
    pagination.value.current = pag.current;
    pagination.value.pageSize = pag.pageSize;
    
    // 调用接口获取新的数据
    const queryParams = {};
    
    // 如果有激活的筛选条件，将其添加到查询参数中
    if (activeFilters.value) {
      // 添加实例 ID、名称和 IP 筛选
      if (activeFilters.value.id) {
        queryParams.instanceIds = [activeFilters.value.id];
      }
      
      if (activeFilters.value.name) {
        queryParams.instanceName = activeFilters.value.name;
      }
      
      if (activeFilters.value.ip) {
        queryParams.ip = activeFilters.value.ip;
      }
      
      // 添加数据库类型筛选
      if (activeFilters.value.type && activeFilters.value.type.length > 0) {
        queryParams.dbType = activeFilters.value.type[0]; // API 只支持单一类型筛选
      }
      
      // 添加状态筛选
      if (activeFilters.value.status && activeFilters.value.status.length > 0) {
        queryParams.status = activeFilters.value.status[0]; // API 只支持单一状态筛选
      }
      
      // 添加版本筛选
      if (activeFilters.value.version) {
        queryParams.version = activeFilters.value.version;
      }
    }
    
    // 调用 API 获取新的分页数据
    fetchInstanceList(queryParams);
  }
  
  // 处理排序变化
  if (sorter && sorter.field) {
    console.log('排序字段:', sorter.field, '排序方式:', sorter.order);
    // 如果后端支持排序，可以在这里添加排序参数
  }
}
</script>

<style scoped>
.instance-list {
  padding: 24px;
  background: #fff;
  border-radius: 4px;
  box-shadow: 0 1px 2px rgba(0, 0, 0, 0.05);
}

.page-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 24px;
  padding-bottom: 16px;
  border-bottom: 1px solid #f0f0f0;
}

.ml-3 {
  margin-left: 12px;
}

/* 表格样式优化 */
:deep(.ant-table) {
  border-radius: 4px;
}

:deep(.ant-table-thead > tr > th) {
  background-color: #fafafa;
  font-weight: 600;
  color: #333;
  border-bottom: 1px solid #f0f0f0;
}

:deep(.ant-table-tbody > tr:hover > td) {
  background-color: #f5f5f5;
}

:deep(.ant-table-row) {
  transition: all 0.2s;
}

:deep(.ant-table-row:nth-child(even)) {
  background-color: #fafafa;
}

:deep(.ant-table-pagination) {
  margin: 16px 0;
}

/* 状态标签样式 */
:deep(.ant-tag) {
  border-radius: 12px;
  padding: 0 10px;
  height: 24px;
  line-height: 22px;
  font-weight: 500;
}

/* 按钮样式 */
:deep(.ant-btn) {
  border-radius: 4px;
  transition: all 0.3s;
}

:deep(.ant-btn-primary) {
  box-shadow: 0 2px 0 rgba(0, 0, 0, 0.045);
}

:deep(.ant-btn-link) {
  padding: 4px 8px;
}

:deep(.ant-btn-link:hover) {
  background-color: rgba(0, 0, 0, 0.04);
  color: #1890ff;
}
</style>

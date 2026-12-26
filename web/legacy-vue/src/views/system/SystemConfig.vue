<template>
  <div class="system-config-container">
    <a-card title="系统配置" :bordered="false">
      <template #extra>
        <a-button type="primary" @click="refreshConfig">
          <reload-outlined />
          刷新配置
        </a-button>
      </template>
      
      <a-table
        :columns="columns"
        :data-source="configData"
        :pagination="pagination"
        :loading="loading"
        rowKey="key"
      >
        <template #bodyCell="{ column, record }">
          <template v-if="column.key === 'value'">
            <div v-if="editingKey === record.key">
              <a-input
                v-if="record.type === 'text' || record.type === 'number'"
                v-model:value="record.editValue"
                :type="record.type === 'number' ? 'number' : 'text'"
                style="width: 100%"
              />
              <a-select
                v-else-if="record.type === 'select'"
                v-model:value="record.editValue"
                style="width: 100%"
              >
                <a-select-option v-for="option in record.options" :key="option.value" :value="option.value">
                  {{ option.label }}
                </a-select-option>
              </a-select>
              <a-switch
                v-else-if="record.type === 'boolean'"
                v-model:checked="record.editValue"
              />
            </div>
            <div v-else>
              <span v-if="record.type === 'boolean'">
                <a-tag :color="record.value ? 'success' : 'default'">
                  {{ record.value ? '是' : '否' }}
                </a-tag>
              </span>
              <span v-else-if="record.type === 'select'">
                {{ getOptionLabel(record) }}
              </span>
              <span v-else>{{ record.value }}</span>
            </div>
          </template>
          <template v-else-if="column.key === 'previousValue'">
            <span v-if="record.previousValue !== undefined && record.previousValue !== null">
              <span v-if="record.type === 'boolean'">
                <a-tag :color="record.previousValue ? 'success' : 'default'">
                  {{ record.previousValue ? '是' : '否' }}
                </a-tag>
              </span>
              <span v-else-if="record.type === 'select'">
                {{ getPreviousOptionLabel(record) }}
              </span>
              <span v-else>{{ record.previousValue }}</span>
            </span>
            <span v-else>-</span>
          </template>
          <template v-else-if="column.key === 'lastModified'">
            <span v-if="record.lastModified && record.lastModified !== '-'">{{ record.lastModified }}</span>
            <span v-else>-</span>
          </template>
          <template v-else-if="column.key === 'action'">
            <div class="editable-row-operations">
              <span v-if="editingKey === record.key">
                <a @click="saveEdit(record.key)">保存</a>
                <a-divider type="vertical" />
                <a @click="cancelEdit">取消</a>
              </span>
              <span v-else>
                <a @click="startEdit(record)">编辑</a>
              </span>
            </div>
          </template>
        </template>
      </a-table>
    </a-card>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted, h } from 'vue';
import { message, Modal } from 'ant-design-vue';
import { ReloadOutlined } from '@ant-design/icons-vue';

// 表格列定义
const columns = [
  {
    title: '配置ID',
    dataIndex: 'id',
    key: 'id',
    width: '8%',
  },
  {
    title: '配置码',
    dataIndex: 'key',
    key: 'key',
    width: '12%',
  },
  {
    title: '配置项',
    dataIndex: 'name',
    key: 'name',
    width: '12%',
  },
  {
    title: '配置值',
    dataIndex: 'value',
    key: 'value',
    width: '12%',
  },
  {
    title: '上次修改值',
    dataIndex: 'previousValue',
    key: 'previousValue',
    width: '12%',
  },
  {
    title: '修改人',
    dataIndex: 'modifiedBy',
    key: 'modifiedBy',
    width: '10%',
  },
  {
    title: '上次修改时间',
    dataIndex: 'lastModified',
    key: 'lastModified',
    width: '12%',
  },
  {
    title: '描述',
    dataIndex: 'description',
    key: 'description',
    width: '12%',
  },
  {
    title: '操作',
    key: 'action',
    width: '10%',
  },
];

// 加载状态
const loading = ref(false);
// 当前正在编辑的配置项key
const editingKey = ref('');

// 分页配置
const pagination = ref({
  current: 1,
  pageSize: 10,
  total: 0,
  showSizeChanger: true,
  showQuickJumper: true,
  showTotal: (total) => `共 ${total} 条记录`,
  pageSizeOptions: ['5', '10', '20', '50'],
  onChange: (page, pageSize) => {
    pagination.value.current = page;
    pagination.value.pageSize = pageSize;
  },
  onShowSizeChange: (current, size) => {
    pagination.value.current = 1;
    pagination.value.pageSize = size;
  }
});

// 模拟配置数据
const configData = ref([
  {
    id: 'SYS001',
    key: 'query_max_rows',
    name: '查询最大行数',
    value: 1000,
    editValue: 1000,
    previousValue: 500,
    modifiedBy: 'admin',
    lastModified: '2025-03-25 14:30:22',
    description: '单次查询返回的最大行数',
    type: 'number',
  },
  {
    id: 'SYS002',
    key: 'upload_max_size',
    name: '上传文件大小限制',
    value: 10,
    editValue: 10,
    previousValue: 5,
    modifiedBy: 'admin',
    lastModified: '2025-03-26 10:12:35',
    description: '上传文件的最大大小（MB）',
    type: 'number',
  },
  {
    id: 'SYS003',
    key: 'session_timeout',
    name: '会话超时时间',
    value: 30,
    editValue: 30,
    previousValue: 15,
    modifiedBy: 'system',
    lastModified: '2025-03-24 16:45:10',
    description: '用户会话超时时间（分钟）',
    type: 'number',
  },
  {
    id: 'SYS004',
    key: 'enable_audit_log',
    name: '启用审计日志',
    value: true,
    editValue: true,
    previousValue: false,
    modifiedBy: 'admin',
    lastModified: '2025-03-22 11:30:45',
    description: '是否记录用户操作审计日志',
    type: 'boolean',
  },
  {
    id: 'SYS005',
    key: 'default_theme',
    name: '默认主题',
    value: 'light',
    editValue: 'light',
    previousValue: 'system',
    modifiedBy: 'admin',
    lastModified: '2025-03-26 09:20:15',
    description: '系统默认主题设置',
    type: 'select',
    options: [
      { value: 'light', label: '浅色' },
      { value: 'dark', label: '深色' },
      { value: 'system', label: '跟随系统' },
    ],
  },
  {
    id: 'SYS006',
    key: 'email_notification',
    name: '邮件通知',
    value: true,
    editValue: true,
    previousValue: null,
    modifiedBy: '-',
    lastModified: '-',
    description: '是否启用邮件通知功能',
    type: 'boolean',
  },
  {
    id: 'SYS007',
    key: 'inspection_frequency',
    name: '巡检频率',
    value: 'daily',
    editValue: 'daily',
    previousValue: 'weekly',
    modifiedBy: 'system',
    lastModified: '2025-03-23 08:45:30',
    description: '默认健康巡检执行频率',
    type: 'select',
    options: [
      { value: 'hourly', label: '每小时' },
      { value: 'daily', label: '每天' },
      { value: 'weekly', label: '每周' },
      { value: 'monthly', label: '每月' },
    ],
  },
  {
    id: 'SYS008',
    key: 'backup_retention',
    name: '备份保留天数',
    value: 7,
    editValue: 7,
    previousValue: 3,
    modifiedBy: 'admin',
    lastModified: '2025-03-25 17:10:40',
    description: '自动备份的保留天数',
    type: 'number',
  },
  {
    id: 'SYS009',
    key: 'log_level',
    name: '日志级别',
    value: 'info',
    editValue: 'info',
    previousValue: 'debug',
    modifiedBy: 'admin',
    lastModified: '2025-03-26 11:20:15',
    description: '系统日志记录级别',
    type: 'select',
    options: [
      { value: 'debug', label: '调试' },
      { value: 'info', label: '信息' },
      { value: 'warn', label: '警告' },
      { value: 'error', label: '错误' },
    ],
  },
  {
    id: 'SYS010',
    key: 'auto_backup',
    name: '自动备份',
    value: true,
    editValue: true,
    previousValue: false,
    modifiedBy: 'system',
    lastModified: '2025-03-24 09:30:45',
    description: '是否启用自动备份功能',
    type: 'boolean',
  },
  {
    id: 'SYS011',
    key: 'backup_time',
    name: '备份时间',
    value: '03:00',
    editValue: '03:00',
    previousValue: '02:00',
    modifiedBy: 'admin',
    lastModified: '2025-03-25 14:45:20',
    description: '每日自动备份执行时间',
    type: 'text',
  },
  {
    id: 'SYS012',
    key: 'max_connections',
    name: '最大连接数',
    value: 100,
    editValue: 100,
    previousValue: 50,
    modifiedBy: 'admin',
    lastModified: '2025-03-26 16:20:30',
    description: '数据库连接池最大连接数',
    type: 'number',
  },
  {
    id: 'SYS013',
    key: 'connection_timeout',
    name: '连接超时时间',
    value: 60,
    editValue: 60,
    previousValue: 30,
    modifiedBy: 'system',
    lastModified: '2025-03-23 10:15:50',
    description: '数据库连接超时时间（秒）',
    type: 'number',
  },
  {
    id: 'SYS014',
    key: 'export_format',
    name: '导出格式',
    value: 'excel',
    editValue: 'excel',
    previousValue: 'csv',
    modifiedBy: 'admin',
    lastModified: '2025-03-24 15:30:25',
    description: '数据导出默认格式',
    type: 'select',
    options: [
      { value: 'excel', label: 'Excel' },
      { value: 'csv', label: 'CSV' },
      { value: 'json', label: 'JSON' },
      { value: 'sql', label: 'SQL' },
    ],
  },
  {
    id: 'SYS015',
    key: 'enable_cache',
    name: '启用缓存',
    value: true,
    editValue: true,
    previousValue: null,
    modifiedBy: '-',
    lastModified: '-',
    description: '是否启用系统缓存功能',
    type: 'boolean',
  },
  {
    id: 'SYS016',
    key: 'cache_expiration',
    name: '缓存过期时间',
    value: 1800,
    editValue: 1800,
    previousValue: 3600,
    modifiedBy: 'admin',
    lastModified: '2025-03-25 11:40:35',
    description: '缓存过期时间（秒）',
    type: 'number',
  },
  {
    id: 'SYS017',
    key: 'date_format',
    name: '日期格式',
    value: 'YYYY-MM-DD',
    editValue: 'YYYY-MM-DD',
    previousValue: 'DD/MM/YYYY',
    modifiedBy: 'admin',
    lastModified: '2025-03-26 14:25:40',
    description: '系统日期显示格式',
    type: 'text',
  },
  {
    id: 'SYS018',
    key: 'time_format',
    name: '时间格式',
    value: 'HH:mm:ss',
    editValue: 'HH:mm:ss',
    previousValue: 'hh:mm:ss A',
    modifiedBy: 'admin',
    lastModified: '2025-03-26 14:26:10',
    description: '系统时间显示格式',
    type: 'text',
  },
]);

// 获取选择项的标签
const getOptionLabel = (record) => {
  if (record.type !== 'select' || !record.options) return record.value;
  const option = record.options.find(opt => opt.value === record.value);
  return option ? option.label : record.value;
};

// 获取上次修改值的标签
const getPreviousOptionLabel = (record) => {
  if (record.type !== 'select' || !record.options || record.previousValue === undefined) return record.previousValue;
  const option = record.options.find(opt => opt.value === record.previousValue);
  return option ? option.label : record.previousValue;
};

// 开始编辑
const startEdit = (record) => {
  editingKey.value = record.key;
  // 确保editvValue是最新的value
  record.editValue = record.value;
};

// 保存编辑
const saveEdit = (key) => {
  const index = configData.value.findIndex(item => item.key === key);
  if (index > -1) {
    const item = configData.value[index];
    
    // 如果值没有变化，不进行保存
    if (item.value === item.editValue) {
      editingKey.value = '';
      return;
    }
    
    // 保存上一次的值
    item.previousValue = item.value;
    item.lastModified = new Date().toLocaleString('zh-CN', {
      year: 'numeric',
      month: '2-digit',
      day: '2-digit',
      hour: '2-digit',
      minute: '2-digit',
      second: '2-digit',
      hour12: false
    }).replace(/\//g, '-');
    
    // 更新修改人
    item.modifiedBy = localStorage.getItem('username') || 'admin';
    
    // 更新当前值
    item.value = item.editValue;
    
    message.success(`已更新配置: ${item.name}`);
    
    // 这里应该有一个API调用来保存配置到后端
    // 模拟API调用
    setTimeout(() => {
      // 保存成功后清除编辑状态
      editingKey.value = '';
    }, 500);
  }
};

// 取消编辑
const cancelEdit = () => {
  editingKey.value = '';
};



// 刷新配置
const refreshConfig = () => {
  loading.value = true;
  
  // 模拟从服务器获取最新配置
  setTimeout(() => {
    loading.value = false;
    message.success('配置已刷新');
  }, 1000);
};

// 组件挂载时加载配置
onMounted(() => {
  refreshConfig();
  // 设置分页总记录数
  pagination.value.total = configData.value.length;
});
</script>

<style scoped>
.system-config-container {
  background: #f0f2f5;
  min-height: calc(100vh - 64px);
}

.editable-row-operations a {
  margin-right: 8px;
}
</style>

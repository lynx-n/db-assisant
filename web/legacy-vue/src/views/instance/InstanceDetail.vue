<template>
  <div class="instance-detail">
    <!-- 重置密码弹窗 -->
    <a-modal
      v-model:visible="resetPasswordVisible"
      title="重置管理员密码"
      @ok="handleResetPassword"
      :confirmLoading="resetPasswordLoading"
      :maskClosable="false"
      :keyboard="false"
    >
      <a-form :model="resetPasswordForm" :rules="resetPasswordRules" ref="resetPasswordFormRef">
        <a-alert
          message="安全提示"
          :description="`1. 重置密码后，新密码将通过邮件发送给实例的负责人：${instanceData.tags.find(t => t.key === 'owner')?.value || '-'}
2. 在收到新密码前，请勿重新连接数据库
3. 重置密码可能会导致当前连接被断开`"
          type="warning"
          show-icon
          class="mb-4"
        />
        <a-form-item label="当前账号" class="mb-4">
          <span>{{ instanceData.adminAccount }}</span>
        </a-form-item>
        <a-form-item name="verifyMessage" label="验证信息" :rules="[{ required: true, message: '请输入验证信息' }]">
          <a-input v-model:value="resetPasswordForm.verifyMessage" placeholder="请输入：我确认要重置密码" />
        </a-form-item>
      </a-form>
    </a-modal>
    <div class="page-header">
      <div class="header-title">
        <a-breadcrumb>
          <a-breadcrumb-item>
            <router-link to="/instance/list">实例列表</router-link>
          </a-breadcrumb-item>
          <a-breadcrumb-item>{{ instanceId }}</a-breadcrumb-item>
        </a-breadcrumb>
        <h2>{{ instanceId }} <a-tag :color="getStatusColor(instanceData.status)">{{ instanceData.status }}</a-tag></h2>
      </div>
    </div>

    <div class="detail-content">
      <a-card title="基础信息" :bordered="false">
        <a-descriptions :column="3">
          <a-descriptions-item label="实例 ID">{{ instanceData.instanceId }}</a-descriptions-item>
          <a-descriptions-item label="数据库类型">
            <a-space align="center" :size="12">
              <div style="width: 32px; height: 32px; display: flex; align-items: center; justify-content: center;">
                <db-type-icon 
                  :type="instanceData.dbType" 
                  size="large" 
                  :showText="false"
                />
              </div>
              <div>
                <span style="font-weight: 500; font-size: 14px;">{{ instanceData.dbType }}</span>
                <span v-if="instanceData.version" style="color: #666; margin-left: 4px; font-size: 13px;">({{ instanceData.version }})</span>
              </div>
            </a-space>
          </a-descriptions-item>
          <a-descriptions-item label="付费类型">
            {{ instanceData.chargeType }}
            <a-tag v-if="instanceData.chargeType === '包年包月'" color="warning" class="ml-2">
              {{ getExpirationStatus(instanceData.expireTime) }}
            </a-tag>
          </a-descriptions-item>
          <a-descriptions-item label="实例规格">{{ instanceData.spec }}</a-descriptions-item>
          <a-descriptions-item label="实例内存">{{ instanceData.memory }} GB</a-descriptions-item>
          <a-descriptions-item label="数据库端口">{{ instanceData.port }}</a-descriptions-item>
          <a-descriptions-item label="实例地址">{{ instanceData.host }}</a-descriptions-item>
          <a-descriptions-item label="可用区">{{ instanceData.zone }}</a-descriptions-item>
          <a-descriptions-item label="网络类型">{{ instanceData.network }}</a-descriptions-item>
          <a-descriptions-item label="数据库字符集">{{ instanceData.charset }}</a-descriptions-item>
          <a-descriptions-item label="存储类型">{{ instanceData.storageType }}</a-descriptions-item>
          <a-descriptions-item label="创建时间">{{ instanceData.createTime }}</a-descriptions-item>
          <a-descriptions-item label="到期时间" v-if="instanceData.chargeType === '包年包月'">{{ instanceData.expireTime }}</a-descriptions-item>
          <a-descriptions-item label="管理员账号">
            <a-space>
              <span>{{ instanceData.adminAccount }}</span>
              <a-button type="link" size="small" @click="showResetPasswordModal">重置密码</a-button>
            </a-space>
          </a-descriptions-item>
          <a-descriptions-item label="实例标签" :span="3">
            <template v-if="instanceData.tags && instanceData.tags.length">
              <a-space>
                <a-tag v-for="tag in instanceData.tags" :key="tag.key" color="blue">
                  {{ tag.key }}: {{ tag.value }}
                </a-tag>
              </a-space>
            </template>
            <template v-else>-</template>
          </a-descriptions-item>
        </a-descriptions>
      </a-card>

      <a-card title="存储空间使用" :bordered="false" class="detail-card">
        <div class="usage-section">
          <div class="usage-item">
            <div class="usage-header">
              <span>已使用存储空间</span>
              <a-tooltip title="查看监控">
                <line-chart-outlined class="monitor-icon" />
              </a-tooltip>
            </div>
            <div class="usage-value">
              <span class="value">{{ instanceData.storage.used }}</span>
              <span class="unit">GB</span>
            </div>
            <a-progress 
              :percent="instanceData.storage.usagePercent"
              :stroke-color="getStorageColor(instanceData.storage.usagePercent)"
            />
            <div class="usage-footer">
              剩余 {{ instanceData.storage.remaining }} GB
            </div>
          </div>

          <div class="usage-item">
            <div class="usage-header">
              <span>当前连接数</span>
              <a-tooltip title="查看监控">
                <line-chart-outlined class="monitor-icon" />
              </a-tooltip>
            </div>
            <div class="usage-value">
              <span class="value">{{ instanceData.connections.current }}</span>
            </div>
            <a-progress 
              :percent="instanceData.connections.usagePercent"
              :stroke-color="getConnectionColor(instanceData.connections.usagePercent)"
            />
            <div class="usage-footer">
              最大连接数 {{ instanceData.connections.max }}
            </div>
          </div>
        </div>
      </a-card>

      <a-card title="主从复制状态" :bordered="false" class="detail-card">
        <a-table
          :columns="replicationColumns"
          :data-source="instanceData.replications"
          :pagination="false"
          size="middle"
        >
          <template #bodyCell="{ column, record }">
            <template v-if="column.key === 'status'">
              <a-tag :color="getStatusColor(record.status)">
                {{ record.status }}
              </a-tag>
            </template>
            <template v-if="column.key === 'action'">
              <a-space>
                <a-button type="link" size="small">查看监控</a-button>
                <a-button type="link" size="small">主备切换</a-button>
              </a-space>
            </template>
          </template>
        </a-table>
      </a-card>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { useRoute } from 'vue-router'
import { LineChartOutlined } from '@ant-design/icons-vue'
import { message } from 'ant-design-vue'
import { getInstanceDetail } from '../../api/instance'
import DbTypeIcon from '../../components/DbTypeIcon.vue'

const route = useRoute()
const instanceId = ref(route.params.id)

// 重置密码相关
const resetPasswordVisible = ref(false)
const resetPasswordLoading = ref(false)
const resetPasswordFormRef = ref()
const resetPasswordForm = ref({
  verifyMessage: ''
})

const resetPasswordRules = {
  verifyMessage: [{
    validator: (rule, value) => {
      if (value === '我确认要重置密码') {
        return Promise.resolve()
      }
      return Promise.reject('请输入正确的验证信息')
    }
  }]
}

const showResetPasswordModal = () => {
  resetPasswordVisible.value = true
  resetPasswordForm.value.verifyMessage = ''
}

const handleResetPassword = () => {
  resetPasswordFormRef.value.validate().then(() => {
    resetPasswordLoading.value = true
    // 模拟重置密码请求
    setTimeout(() => {
      resetPasswordLoading.value = false
      resetPasswordVisible.value = false
      resetPasswordForm.value.verifyMessage = ''
      message.success('密码重置链接已发送到负责人邮箱')
    }, 1500)
  })
}



// 实例数据
const instanceData = ref({
  id: '',
  dbType: '',
  version: '',
  status: '',
  spec: '',
  memory: 0,
  port: 0,
  host: '',
  zone: '',
  network: '',
  charset: '',
  chargeType: '',
  createTime: '',
  expireTime: '',
  storageType: '',
  tags: [
    { key: 'env', value: '' },
    { key: 'project', value: '' },
    { key: 'owner', value: 'db-team' }
  ],
  adminAccount: '',
  storage: {
    used: 0,
    total: 0,
    remaining: 0,
    usagePercent: 0
  },
  connections: {
    current: 0,
    max: 0,
    usagePercent: 0
  },
  replications: []
})

// 加载状态
const loading = ref(false)

// 获取实例详情
const fetchInstanceDetail = async () => {
  loading.value = true
  try {
    const response = await getInstanceDetail(instanceId.value)
    if (response.code === 200 && response.data) {
      // 处理实例数据
      const instance = response.data.instance || {}
      const nodes = response.data.nodes || []
      
      // 字段映射，保持前端原有的小写字段名称风格
      instanceData.value = {
        instanceId: instance.instanceId || instance.id || '',
        dbType: instance.dbType || instance.type || '',
        version: instance.version || '',
        status: instance.status || '',
        spec: instance.spec || '',
        memory: instance.memory || 0,
        port: instance.port || 0,
        host: instance.ip || instance.host || '',
        zone: instance.zone || '',
        network: instance.network || '',
        charset: instance.charset || '',
        chargeType: instance.chargeType || '',
        createTime: formatDateTime(instance.createdTime),
        expireTime: formatDateTime(instance.expireTime),
        storageType: instance.storageType || '',
        tags: [
          { key: 'env', value: 'prod' },
          { key: 'project', value: 'mall' },
          { key: 'owner', value: 'db-team' }
        ],
        adminAccount: instance.adminAccount || 'root',
        storage: {
          used: 75.6,
          total: 128,
          remaining: 52.4,
          usagePercent: 59
        },
        connections: {
          current: 1286,
          max: 5000,
          usagePercent: 25.72
        },
        replications: []
      }
      
      // 处理节点数据
      if (nodes && nodes.length > 0) {
        // 根据节点角色构建复制关系数据
        instanceData.value.replications = nodes.map(node => ({
          role: translateRole(node.role),
          id: node.instanceId || node.id || '',
          host: `${node.ip}:${node.port}`,
          delay: node.role === 'master' ? '-' : '0.03s', // 主节点无延迟
          status: node.status || ''
        }))
      } else {
        // 如果没有节点数据，添加一个默认节点
        instanceData.value.replications = [{
          role: '主节点',
          id: instanceData.value.id,
          host: `${instanceData.value.host}:${instanceData.value.port}`,
          delay: '-',
          status: instanceData.value.status
        }]
      }
      
      console.log('实例详情数据:', instanceData.value)
    } else {
      message.error(response.msg || '获取实例详情失败')
    }
  } catch (error) {
    console.error('获取实例详情出错:', error)
    message.error('获取实例详情失败')
  } finally {
    loading.value = false
  }
}

// 格式化时间
const formatDateTime = (timestamp) => {
  if (!timestamp) return ''
  
  try {
    // 如果是字符串直接返回
    if (typeof timestamp === 'string') return timestamp
    
    // 如果是数字时间戳，转换为日期字符串
    const date = new Date(timestamp)
    return date.toLocaleString('zh-CN', {
      year: 'numeric',
      month: '2-digit',
      day: '2-digit',
      hour: '2-digit',
      minute: '2-digit',
      second: '2-digit',
      hour12: false
    }).replace(/\//g, '-')
  } catch (e) {
    console.error('时间格式化错误:', e)
    return ''
  }
}

// 节点角色翻译
const translateRole = (role) => {
  const roleMap = {
    'master': '主节点',
    'slave': '从节点',
    'replica': '从节点',
    'primary': '主节点',
    'secondary': '从节点'
  }
  return roleMap[role] || role
}

// 在组件挂载时获取实例详情
onMounted(() => {
  fetchInstanceDetail()
})

// 复制状态表格列定义
const replicationColumns = [
  {
    title: '角色',
    dataIndex: 'role',
    key: 'role',
    width: 100
  },
  {
    title: '实例 ID',
    dataIndex: 'id',
    key: 'id'
  },
  {
    title: '实例地址',
    dataIndex: 'host',
    key: 'host'
  },
  {
    title: '延迟时间',
    dataIndex: 'delay',
    key: 'delay',
    width: 100
  },
  {
    title: '状态',
    dataIndex: 'status',
    key: 'status',
    width: 100
  },
  {
    title: '操作',
    key: 'action',
    width: 200
  }
]

// 获取状态颜色
const getStatusColor = (status) => {
  const colorMap = {
    '运行中': 'success',
    '已停止': 'error',
    '创建中': 'processing',
    '异常': 'error',
    '维护中': 'warning'
  }
  return colorMap[status] || 'default'
}

// 获取存储使用颜色
const getStorageColor = (percent) => {
  if (percent >= 90) return '#ff4d4f'
  if (percent >= 70) return '#faad14'
  return '#1890ff'
}

// 获取连接数使用颜色
const getConnectionColor = (percent) => {
  if (percent >= 90) return '#ff4d4f'
  if (percent >= 70) return '#faad14'
  return '#1890ff'
}



// 获取过期状态
const getExpirationStatus = (expireTime) => {
  const now = new Date()
  const expireDate = new Date(expireTime)
  const daysLeft = Math.ceil((expireDate - now) / (1000 * 60 * 60 * 24))

  if (daysLeft <= 0) return '已过期'
  if (daysLeft <= 7) return `${daysLeft}天后过期`
  if (daysLeft <= 30) return '即将过期'
  return ''
}
</script>

<style scoped>
.instance-detail {
  padding: 24px;
}

.page-header {
  margin-bottom: 24px;
}

.header-title {
  h2 {
    margin: 16px 0 0;
    font-size: 20px;
    display: flex;
    align-items: center;
    gap: 12px;
  }
}

.detail-card {
  margin-top: 24px;
}

.usage-section {
  display: flex;
  gap: 24px;
}

.usage-item {
  flex: 1;
  padding: 16px;
  background: #fafafa;
  border-radius: 4px;
}

.usage-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 16px;

  .monitor-icon {
    color: #1890ff;
    cursor: pointer;
    font-size: 16px;

    &:hover {
      color: #40a9ff;
    }
  }
}

.usage-value {
  margin-bottom: 8px;

  .value {
    font-size: 24px;
    font-weight: 500;
    margin-right: 4px;
  }

  .unit {
    font-size: 14px;
    color: rgba(0, 0, 0, 0.45);
  }
}

.usage-footer {
  margin-top: 8px;
  font-size: 12px;
  color: rgba(0, 0, 0, 0.45);
}

.db-icon {
  width: 16px;
  height: 16px;
}

.mb-4 {
  margin-bottom: 16px;
}
</style>

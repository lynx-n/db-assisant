<template>
  <div class="health-inspection-container">
    <!-- 定时巡检任务管理 -->
    <a-card title="定时巡检任务" :bordered="false" style="margin-bottom: 16px;">
      <div class="scheduled-tasks">
        <div class="table-operations">
          <a-button type="primary" @click="showInspectionConfig">
            <template #icon><plus-outlined /></template>
            创建定时任务
          </a-button>
          <a-button class="ml-10" @click="refreshScheduledTasks">
            <template #icon><reload-outlined /></template>
            刷新
          </a-button>
        </div>
        <a-table
          :columns="scheduledTaskColumns"
          :data-source="scheduledTasks"
          :pagination="{ pageSize: 5 }"
          row-key="id"
        >
          <template #bodyCell="{ column, record }">
            <template v-if="column.key === 'status'">
              <a-tag :color="record.active ? 'green' : 'red'">
                {{ record.active ? '启用' : '禁用' }}
              </a-tag>
            </template>
            <template v-if="column.key === 'nextRun'">
              {{ record.nextRunTime }}
            </template>
            <template v-if="column.key === 'action'">
              <a-space>
                <a-switch
                  :checked="record.active"
                  @change="(checked) => toggleTaskStatus(record, checked)"
                  size="small"
                />
                <a @click="editScheduledTask(record)">编辑</a>
                <a-popconfirm
                  title="确定要删除这个定时任务吗？"
                  @confirm="deleteScheduledTask(record)"
                >
                  <a style="color: #ff4d4f;">删除</a>
                </a-popconfirm>
              </a-space>
            </template>
          </template>
        </a-table>
      </div>
    </a-card>
    
    <!-- 巡检历史记录 -->
    <a-card title="巡检历史记录" :bordered="false">
      <div class="inspection-records">
        <div class="table-operations">
          <a-button type="primary" @click="showInspectionConfig">
            <template #icon><plus-outlined /></template>
            创建手动巡检
          </a-button>
          <a-button class="ml-10" @click="refreshRecords">
            <template #icon><reload-outlined /></template>
            刷新
          </a-button>
        </div>
        <a-table
          :columns="historyColumns"
          :data-source="historyRecords"
          :pagination="{ pageSize: 10 }"
          row-key="id"
        >
          <template #bodyCell="{ column, record }">
            <template v-if="column.key === 'status'">
              <a-tag :color="getHealthStatusColor(record.status)">
                {{ record.status }}
              </a-tag>
            </template>
            <template v-if="column.key === 'action'">
              <a-space>
                <a @click="viewHistoryReport(record)">查看报告</a>
                <a @click="compareWithPrevious(record)" v-if="record.hasPrevious">对比分析</a>
              </a-space>
            </template>
          </template>
        </a-table>
      </div>
    </a-card>
    
    <!-- 巡检配置弹窗 -->
    <a-modal
      v-model:visible="configModalVisible"
      title="创建巡检任务"
      width="800px"
      :footer="null"
    >
      <div class="inspection-config">
        <a-form :model="inspectionForm" :label-col="{ span: 4 }" :wrapper-col="{ span: 20 }">
          <!-- 数据库实例选择 -->
          <a-form-item label="选择实例" name="instances">
            <a-select
              v-model:value="inspectionForm.instances"
              mode="multiple"
              placeholder="请选择需要巡检的数据库实例"
              style="width: 100%"
              :options="instanceOptions"
            ></a-select>
          </a-form-item>
          
          <!-- 巡检维度 -->
          <a-form-item label="巡检维度" name="dimensions">
            <a-checkbox-group v-model:value="inspectionForm.dimensions">
              <a-checkbox value="maintainability">可维护性</a-checkbox>
              <a-checkbox value="availability">可用性</a-checkbox>
              <a-checkbox value="performance">性能</a-checkbox>
            </a-checkbox-group>
          </a-form-item>
          
          <!-- 巡检项目 -->
          <a-form-item label="巡检项目">
            <a-collapse v-model:activeKey="activeCollapseKeys">
              <!-- 可维护性巡检项 -->
              <a-collapse-panel key="maintainability" header="可维护性巡检项">
                <a-checkbox-group v-model:value="inspectionForm.maintainabilityItems">
                  <a-row>
                    <a-col :span="8"><a-checkbox value="version">版本检查</a-checkbox></a-col>
                    <a-col :span="8"><a-checkbox value="parameters">参数配置</a-checkbox></a-col>
                    <a-col :span="8"><a-checkbox value="storage">存储空间</a-checkbox></a-col>
                    <a-col :span="8"><a-checkbox value="accounts">账号安全</a-checkbox></a-col>
                    <a-col :span="8"><a-checkbox value="logs">日志管理</a-checkbox></a-col>
                    <a-col :span="8"><a-checkbox value="maintenance">维护窗口</a-checkbox></a-col>
                  </a-row>
                </a-checkbox-group>
              </a-collapse-panel>
              
              <!-- 可用性巡检项 -->
              <a-collapse-panel key="availability" header="可用性巡检项">
                <a-checkbox-group v-model:value="inspectionForm.availabilityItems">
                  <a-row>
                    <a-col :span="8"><a-checkbox value="multiAZ">多AZ部署</a-checkbox></a-col>
                    <a-col :span="8"><a-checkbox value="backup">备份策略</a-checkbox></a-col>
                    <a-col :span="8"><a-checkbox value="readonly">只读实例</a-checkbox></a-col>
                    <a-col :span="8"><a-checkbox value="failover">故障转移</a-checkbox></a-col>
                    <a-col :span="8"><a-checkbox value="disaster">容灾能力</a-checkbox></a-col>
                    <a-col :span="8"><a-checkbox value="connection">连接可用性</a-checkbox></a-col>
                  </a-row>
                </a-checkbox-group>
              </a-collapse-panel>
              
              <!-- 性能巡检项 -->
              <a-collapse-panel key="performance" header="性能巡检项">
                <a-checkbox-group v-model:value="inspectionForm.performanceItems">
                  <a-row>
                    <a-col :span="8"><a-checkbox value="cpu">CPU使用率</a-checkbox></a-col>
                    <a-col :span="8"><a-checkbox value="memory">内存使用率</a-checkbox></a-col>
                    <a-col :span="8"><a-checkbox value="io">IO性能</a-checkbox></a-col>
                    <a-col :span="8"><a-checkbox value="connections">连接数</a-checkbox></a-col>
                    <a-col :span="8"><a-checkbox value="slowQueries">慢查询</a-checkbox></a-col>
                    <a-col :span="8"><a-checkbox value="tablespace">表空间</a-checkbox></a-col>
                  </a-row>
                </a-checkbox-group>
              </a-collapse-panel>
            </a-collapse>
          </a-form-item>
          
          <!-- 自动巡检设置 -->
          <a-form-item label="自动巡检" name="autoInspection">
            <a-switch v-model:checked="inspectionForm.autoInspection" />
          </a-form-item>
          
          <!-- 自动巡检频率 -->
          <a-form-item 
            label="巡检频率" 
            name="schedule"
            v-if="inspectionForm.autoInspection"
          >
            <a-radio-group v-model:value="inspectionForm.schedule">
              <a-radio value="daily">每日</a-radio>
              <a-radio value="weekly">每周</a-radio>
              <a-radio value="monthly">每月</a-radio>
            </a-radio-group>
          </a-form-item>
          
          <!-- 邮件通知 -->
          <a-form-item label="邮件通知" name="emailNotification">
            <a-switch v-model:checked="inspectionForm.emailNotification" />
          </a-form-item>
          
          <!-- 邮件地址 -->
          <a-form-item 
            label="邮件地址" 
            name="emails"
            v-if="inspectionForm.emailNotification"
          >
            <a-select
              v-model:value="inspectionForm.emails"
              mode="tags"
              placeholder="请输入邮件地址"
              style="width: 100%"
            ></a-select>
          </a-form-item>
          
          <!-- 操作按钮 -->
          <a-form-item :wrapper-col="{ offset: 4, span: 20 }">
            <a-space>
              <a-button type="primary" @click="startInspection">开始巡检</a-button>
              <a-button @click="saveConfig">保存配置</a-button>
              <a-button @click="resetForm">重置</a-button>
              <a-button @click="configModalVisible = false">取消</a-button>
            </a-space>
          </a-form-item>
        </a-form>
      </div>
    </a-modal>
    
    <!-- 巡检报告详情弹窗 -->
    <a-modal
      v-model:visible="reportModalVisible"
      :title="`巡检报告 - ${currentReport.inspectionTime || ''}`"
      width="900px"
      :footer="null"
    >
      <div class="report-container">
        <!-- 报告头部信息 -->
        <div class="report-header">
          <a-descriptions :column="3" bordered>
            <a-descriptions-item label="巡检时间">{{ currentReport.inspectionTime }}</a-descriptions-item>
            <a-descriptions-item label="巡检类型">{{ currentReport.type }}</a-descriptions-item>
            <a-descriptions-item label="实例数量">{{ currentReport.instanceCount }}</a-descriptions-item>
            <a-descriptions-item label="总评分">
              <span class="score-text">{{ currentReport.totalScore }}</span>
            </a-descriptions-item>
            <a-descriptions-item label="健康状态">
              <a-tag :color="getHealthStatusColor(currentReport.status)">{{ currentReport.status }}</a-tag>
            </a-descriptions-item>
            <a-descriptions-item label="巡检人员">系统管理员</a-descriptions-item>
          </a-descriptions>
        </div>
        
        <!-- 巡检结果摘要 -->
        <div class="report-summary">
          <a-alert 
            :type="getAlertType(currentReport.status)" 
            :message="getReportSummary(currentReport)" 
            show-icon 
            style="margin: 16px 0;"
          />
        </div>
        
        <!-- 各维度评分 -->
        <div class="report-dimensions">
          <a-divider>各维度评分</a-divider>
          <a-row :gutter="16">
            <a-col :span="8">
              <a-card>
                <template #title>
                  <span>可维护性</span>
                  <a-tag color="blue" style="margin-left: 8px;">{{ currentReport.maintainabilityScore }}</a-tag>
                </template>
                <a-progress 
                  :percent="currentReport.maintainabilityScore" 
                  :stroke-color="getProgressColor(currentReport.maintainabilityScore)" 
                  :status="getProgressStatus(currentReport.maintainabilityScore)" 
                />
                <p>{{ getMaintainabilitySummary(currentReport) }}</p>
                <!-- 可维护性巡检项结果 -->
                <div class="inspection-items" v-if="currentReport.maintainabilityItemResults && currentReport.maintainabilityItemResults.length > 0">
                  <a-divider orientation="left" plain>巡检项结果</a-divider>
                  <a-table 
                    :columns="itemResultColumns" 
                    :data-source="currentReport.maintainabilityItemResults" 
                    :pagination="false"
                    size="small"
                    :bordered="true"
                  >
                    <template #bodyCell="{ column, record }">
                      <template v-if="column.key === 'name'">
                        {{ getItemName('maintainability', record.key) }}
                      </template>
                      <template v-if="column.key === 'values'">
                        <div class="values-container">
                          <div class="current-value">
                            <span class="value-label">当前值:</span> 
                            <span class="value-content">{{ record.currentValue }}</span>
                          </div>
                          <div class="target-value">
                            <span class="value-label">目标值:</span> 
                            <span class="value-content">{{ record.targetValue }}</span>
                          </div>
                        </div>
                      </template>
                      <template v-if="column.key === 'status'">
                        <a-tag :color="getItemStatusColor(record.status)">{{ record.status }}</a-tag>
                      </template>
                    </template>
                  </a-table>
                </div>
              </a-card>
            </a-col>
            <a-col :span="8">
              <a-card>
                <template #title>
                  <span>可用性</span>
                  <a-tag color="blue" style="margin-left: 8px;">{{ currentReport.availabilityScore }}</a-tag>
                </template>
                <a-progress 
                  :percent="currentReport.availabilityScore" 
                  :stroke-color="getProgressColor(currentReport.availabilityScore)" 
                  :status="getProgressStatus(currentReport.availabilityScore)" 
                />
                <p>{{ getAvailabilitySummary(currentReport) }}</p>
                <!-- 可用性巡检项结果 -->
                <div class="inspection-items" v-if="currentReport.availabilityItemResults && currentReport.availabilityItemResults.length > 0">
                  <a-divider orientation="left" plain>巡检项结果</a-divider>
                  <a-table 
                    :columns="itemResultColumns" 
                    :data-source="currentReport.availabilityItemResults" 
                    :pagination="false"
                    size="small"
                    :bordered="true"
                  >
                    <template #bodyCell="{ column, record }">
                      <template v-if="column.key === 'name'">
                        {{ getItemName('availability', record.key) }}
                      </template>
                      <template v-if="column.key === 'values'">
                        <div class="values-container">
                          <div class="current-value">
                            <span class="value-label">当前值:</span> 
                            <span class="value-content">{{ record.currentValue }}</span>
                          </div>
                          <div class="target-value">
                            <span class="value-label">目标值:</span> 
                            <span class="value-content">{{ record.targetValue }}</span>
                          </div>
                        </div>
                      </template>
                      <template v-if="column.key === 'status'">
                        <a-tag :color="getItemStatusColor(record.status)">{{ record.status }}</a-tag>
                      </template>
                    </template>
                  </a-table>
                </div>
              </a-card>
            </a-col>
            <a-col :span="8">
              <a-card>
                <template #title>
                  <span>性能</span>
                  <a-tag color="blue" style="margin-left: 8px;">{{ currentReport.performanceScore }}</a-tag>
                </template>
                <a-progress 
                  :percent="currentReport.performanceScore" 
                  :stroke-color="getProgressColor(currentReport.performanceScore)" 
                  :status="getProgressStatus(currentReport.performanceScore)" 
                />
                <p>{{ getPerformanceSummary(currentReport) }}</p>
                <!-- 性能巡检项结果 -->
                <div class="inspection-items" v-if="currentReport.performanceItemResults && currentReport.performanceItemResults.length > 0">
                  <a-divider orientation="left" plain>巡检项结果</a-divider>
                  <a-table 
                    :columns="itemResultColumns" 
                    :data-source="currentReport.performanceItemResults" 
                    :pagination="false"
                    size="small"
                    :bordered="true"
                  >
                    <template #bodyCell="{ column, record }">
                      <template v-if="column.key === 'name'">
                        {{ getItemName('performance', record.key) }}
                      </template>
                      <template v-if="column.key === 'values'">
                        <div class="values-container">
                          <div class="current-value">
                            <span class="value-label">当前值:</span> 
                            <span class="value-content">{{ record.currentValue }}</span>
                          </div>
                          <div class="target-value">
                            <span class="value-label">目标值:</span> 
                            <span class="value-content">{{ record.targetValue }}</span>
                          </div>
                        </div>
                      </template>
                      <template v-if="column.key === 'status'">
                        <a-tag :color="getItemStatusColor(record.status)">{{ record.status }}</a-tag>
                      </template>
                    </template>
                  </a-table>
                </div>
              </a-card>
            </a-col>
          </a-row>
        </div>
        
        <!-- 巡检详情 -->
        <div class="report-details">
          <a-divider>巡检详情</a-divider>
          <a-tabs default-active-key="1">
            <a-tab-pane key="1" tab="实例详情">
              <a-table :columns="instanceColumns" :data-source="currentReport.instances" :pagination="false">
                <template #bodyCell="{ column, record }">
                  <template v-if="column.key === 'status'">
                    <a-tag :color="getHealthStatusColor(record.status)">{{ record.status }}</a-tag>
                  </template>
                </template>
              </a-table>
            </a-tab-pane>
            <a-tab-pane key="2" tab="问题列表">
              <a-table :columns="issueColumns" :data-source="currentReport.issues" :pagination="false">
                <template #bodyCell="{ column, record }">
                  <template v-if="column.key === 'severity'">
                    <a-tag :color="getIssueSeverityColor(record.severity)">{{ record.severity }}</a-tag>
                  </template>
                </template>
              </a-table>
            </a-tab-pane>
            <a-tab-pane key="3" tab="建议措施">
              <a-timeline>
                <a-timeline-item v-for="(suggestion, index) in currentReport.suggestions" :key="index">
                  <p class="suggestion-title">{{ suggestion.title }}</p>
                  <p class="suggestion-content">{{ suggestion.content }}</p>
                  <p class="suggestion-benefit">预期收益: {{ suggestion.benefit }}</p>
                </a-timeline-item>
              </a-timeline>
            </a-tab-pane>
          </a-tabs>
        </div>
        
        <!-- 操作按钮 -->
        <div class="report-actions" style="margin-top: 24px; text-align: center;">
          <a-space>
            <a-button type="primary" @click="exportReport">导出报告</a-button>
            <a-button @click="reportModalVisible = false">关闭</a-button>
          </a-space>
        </div>
      </div>
    </a-modal>
  </div>
</template>

<script setup>
import { ref, reactive, watch, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import dayjs from 'dayjs'
import { message } from 'ant-design-vue'
import { PlusOutlined, ReloadOutlined, CalendarOutlined, EditOutlined, DeleteOutlined } from '@ant-design/icons-vue'

const router = useRouter()

// 巡检配置弹窗相关数据
const configModalVisible = ref(false)

// 巡检报告弹窗相关数据
const reportModalVisible = ref(false)

// 定时巡检任务列表
const scheduledTasks = ref([])

// 是否是编辑模式
const isEditMode = ref(false)

// 当前编辑的任务ID
const currentEditTaskId = ref('')

// 折叠面板激活的key
const activeCollapseKeys = ref(['maintainability', 'availability', 'performance'])

// 巡检表单
const inspectionForm = reactive({
  instances: [],
  dimensions: ['maintainability', 'availability', 'performance'],
  maintainabilityItems: ['version', 'parameters', 'storage', 'accounts', 'logs', 'maintenance'],
  availabilityItems: ['multiAZ', 'backup', 'readonly', 'failover', 'disaster', 'connection'],
  performanceItems: ['cpu', 'memory', 'io', 'connections', 'slowQueries', 'tablespace'],
  autoInspection: false,
  schedule: 'daily',
  emailNotification: false,
  emails: []
})

// 定时巡检任务列表列定义
const scheduledTaskColumns = [
  { title: '任务名称', dataIndex: 'name', key: 'name' },
  { title: '巡检实例', dataIndex: 'instanceCount', key: 'instanceCount' },
  { title: '巡检项', dataIndex: 'itemCount', key: 'itemCount' },
  { title: '执行频率', dataIndex: 'schedule', key: 'schedule' },
  { title: '下次执行', key: 'nextRun' },
  { title: '邮件通知', dataIndex: 'emailNotification', key: 'emailNotification', align: 'center',
    customRender: ({ text }) => text ? '✓' : '✕'
  },
  { title: '状态', key: 'status', align: 'center' },
  { title: '操作', key: 'action', width: 150, align: 'center' }
]

// 巡检记录列表列定义
const historyColumns = [
  { title: '巡检时间', dataIndex: 'inspectionTime', key: 'inspectionTime' },
  { title: '实例数量', dataIndex: 'instanceCount', key: 'instanceCount' },
  { title: '总评分', dataIndex: 'totalScore', key: 'totalScore' },
  { title: '健康状态', dataIndex: 'status', key: 'status' },
  { title: '巡检类型', dataIndex: 'type', key: 'type' },
  { title: '操作', key: 'action' }
]

// 巡检记录列表
const historyRecords = ref([])

// 当前查看的报告
const currentReport = ref({})

// 巡检项结果表格列定义
const itemResultColumns = [
  {
    title: '巡检项',
    dataIndex: 'name',
    key: 'name',
    width: '25%'
  },
  {
    title: '当前值/目标值',
    dataIndex: 'values',
    key: 'values',
    width: '50%'
  },
  {
    title: '状态',
    dataIndex: 'status',
    key: 'status',
    width: '25%',
    align: 'center'
  }
]

// 实例选项
const instanceOptions = ref([
  { value: 'mysql-prod-1', label: 'MySQL生产实例-1 (192.168.1.100:3306)' },
  { value: 'mysql-prod-2', label: 'MySQL生产实例-2 (192.168.1.101:3306)' },
  { value: 'mysql-test-1', label: 'MySQL测试实例-1 (192.168.1.200:3306)' },
  { value: 'pg-prod-1', label: 'PostgreSQL生产实例-1 (192.168.1.102:5432)' },
  { value: 'pg-test-1', label: 'PostgreSQL测试实例-1 (192.168.1.201:5432)' }
])

// 获取健康状态颜色
const getHealthStatusColor = (status) => {
  switch (status) {
    case '健康':
      return 'success'
    case '良好':
      return 'processing'
    case '一般':
      return 'warning'
    case '风险':
      return 'error'
    default:
      return 'default'
  }
}

// 刷新记录
const refreshRecords = () => {
  message.loading('正在刷新巡检记录...')
  // 模拟异步加载数据
  setTimeout(() => {
    // 模拟生成一些新的巡检记录
    generateMockHistoryRecords()
    message.success('巡检记录已刷新')
  }, 1000)
}

// 查看历史报告
const viewHistoryReport = (record) => {
  // 跳转到报告详情页面
  router.push(`/health-inspection/report/${record.id}`)
}

// 与前一次巡检对比
const compareWithPrevious = (record) => {
  message.info(`对比 ${record.inspectionTime} 与前一次巡检结果`)
  // 实际应该跳转到对比分析页面
}

// 监听维度变化，自动展开或折叠对应的面板
watch(() => inspectionForm.dimensions, (newVal) => {
  activeCollapseKeys.value = newVal
})

// 显示巡检配置弹窗
const showInspectionConfig = () => {
  configModalVisible.value = true
}

// 开始巡检
const startInspection = () => {
  if (inspectionForm.instances.length === 0) {
    message.error('请至少选择一个数据库实例')
    return
  }
  
  if (inspectionForm.dimensions.length === 0) {
    message.error('请至少选择一个巡检维度')
    return
  }
  
  // 检查是否选择了巡检项
  let hasItems = false
  if (inspectionForm.dimensions.includes('maintainability') && inspectionForm.maintainabilityItems.length > 0) {
    hasItems = true
  } else if (inspectionForm.dimensions.includes('availability') && inspectionForm.availabilityItems.length > 0) {
    hasItems = true
  } else if (inspectionForm.dimensions.includes('performance') && inspectionForm.performanceItems.length > 0) {
    hasItems = true
  }
  
  if (!hasItems) {
    message.error('请至少选择一个巡检项')
    return
  }
  
  // 关闭配置弹窗
  configModalVisible.value = false
  
  // 显示加载中
  message.loading('正在进行数据库健康巡检...', 2.5).then(() => {
    // 生成模拟结果并添加到历史记录
    generateMockInspectionResult()
    
    // 显示成功消息
    message.success('巡检完成！')
  })
}

// 生成模拟巡检结果
// 这里会生成一个新的巡检记录并添加到历史记录中
const generateMockInspectionResult = () => {
  const maintainabilityScore = Math.floor(Math.random() * 30) + 70
  const availabilityScore = Math.floor(Math.random() * 20) + 75
  const performanceScore = Math.floor(Math.random() * 40) + 60
  const totalScore = Math.floor((maintainabilityScore + availabilityScore + performanceScore) / 3)
  
  let healthStatus = '风险'
  if (totalScore >= 90) {
    healthStatus = '健康'
  } else if (totalScore >= 80) {
    healthStatus = '良好'
  } else if (totalScore >= 70) {
    healthStatus = '一般'
  }
  
  // 创建新的巡检记录
  const newRecord = {
    id: Date.now().toString(),
    inspectionTime: new Date().toLocaleString(),
    instanceCount: inspectionForm.instances.length,
    totalScore: totalScore,
    status: healthStatus,
    type: inspectionForm.autoInspection ? '自动巡检' : '手动巡检',
    hasPrevious: historyRecords.value.length > 0,
    maintainabilityScore,
    availabilityScore,
    performanceScore
  }
  
  // 添加到历史记录的开头
  historyRecords.value = [newRecord, ...historyRecords.value]
}

// 生成模拟历史记录
const generateMockHistoryRecords = () => {
  // 生成一些随机的历史记录
  const newRecords = []
  
  for (let i = 0; i < 3; i++) {
    const date = new Date()
    date.setDate(date.getDate() - i - 1)
    
    const maintainabilityScore = Math.floor(Math.random() * 30) + 70
    const availabilityScore = Math.floor(Math.random() * 20) + 75
    const performanceScore = Math.floor(Math.random() * 40) + 60
    const score = Math.floor((maintainabilityScore + availabilityScore + performanceScore) / 3)
    
    let status = '风险'
    if (score >= 90) {
      status = '健康'
    } else if (score >= 80) {
      status = '良好'
    } else if (score >= 70) {
      status = '一般'
    }
    
    newRecords.push({
      id: `mock-${Date.now()}-${i}`,
      inspectionTime: date.toLocaleString(),
      instanceCount: Math.floor(Math.random() * 3) + 1,
      totalScore: score,
      status: status,
      type: Math.random() > 0.5 ? '自动巡检' : '手动巡检',
      hasPrevious: i < 2, // 除了第一条记录外，其他都有前一次巡检
      maintainabilityScore,
      availabilityScore,
      performanceScore
    })
  }
  
  // 将新记录添加到现有记录中
  historyRecords.value = [...newRecords, ...historyRecords.value]
}

// 保存配置
const saveConfig = () => {
  // 这里可以调用API保存配置
  message.success('巡检配置已保存')
  configModalVisible.value = false
}

// 重置表单
const resetForm = () => {
  inspectionForm.instances = []
  inspectionForm.dimensions = ['maintainability', 'availability', 'performance']
  inspectionForm.maintainabilityItems = ['version', 'parameters', 'storage', 'accounts', 'logs', 'maintenance']
  inspectionForm.availabilityItems = ['multiAZ', 'backup', 'readonly', 'failover', 'disaster', 'connection']
  inspectionForm.performanceItems = ['cpu', 'memory', 'io', 'connections', 'slowQueries', 'tablespace']
  inspectionForm.autoInspection = false
  inspectionForm.schedule = 'daily'
  inspectionForm.emailNotification = false
  inspectionForm.emails = []
  
  message.success('表单已重置')
}

// 生成报告详情数据
const generateReportDetails = (record) => {
  // 复制基本信息
  currentReport.value = { ...record }
  
  // 生成实例详情
  const instances = []
  for (let i = 0; i < record.instanceCount; i++) {
    const instanceScore = Math.floor(Math.random() * 30) + 70
    let instanceStatus = '风险'
    if (instanceScore >= 90) {
      instanceStatus = '健康'
    } else if (instanceScore >= 80) {
      instanceStatus = '良好'
    } else if (instanceScore >= 70) {
      instanceStatus = '一般'
    }
    
    instances.push({
      key: i,
      name: i === 0 ? 'MySQL生产实例-1' : i === 1 ? 'MySQL生产实例-2' : 'PostgreSQL生产实例-1',
      ip: i === 0 ? '192.168.1.100' : i === 1 ? '192.168.1.101' : '192.168.1.102',
      port: i === 2 ? 5432 : 3306,
      version: i === 2 ? 'PostgreSQL 14.5' : 'MySQL 8.0.28',
      score: instanceScore,
      status: instanceStatus
    })
  }
  currentReport.value.instances = instances
  
  // 生成各维度巡检项结果
  
  // 可维护性巡检项结果
  const maintainabilityItems = [
    { key: 'version', name: '版本检查' },
    { key: 'parameters', name: '参数配置' },
    { key: 'storage', name: '存储空间' },
    { key: 'accounts', name: '账号安全' },
    { key: 'logs', name: '日志管理' },
    { key: 'maintenance', name: '维护窗口' }
  ]
  
  const maintainabilityItemResults = []
  maintainabilityItems.forEach(item => {
    // 模拟生成巡检结果
    const score = Math.floor(Math.random() * 100) + 1
    let status = '不满足'
    if (score >= 90) {
      status = '优秀'
    } else if (score >= 80) {
      status = '良好'
    } else if (score >= 60) {
      status = '一般'
    }
    
    // 生成当前值和目标值
    let currentValue = ''
    let targetValue = ''
    
    switch(item.key) {
      case 'version':
        currentValue = 'MySQL 5.7.32'
        targetValue = 'MySQL 8.0+'
        break
      case 'parameters':
        currentValue = '默认配置'
        targetValue = '优化配置'
        break
      case 'storage':
        currentValue = '剩余空间 15%'
        targetValue = '剩余空间 > 30%'
        break
      case 'accounts':
        currentValue = '存在默认账号'
        targetValue = '无默认账号'
        break
      case 'logs':
        currentValue = '保存 7 天'
        targetValue = '保存 30 天'
        break
      case 'maintenance':
        currentValue = '未设置'
        targetValue = '每周固定时间'
        break
    }
    
    maintainabilityItemResults.push({
      key: item.key,
      name: item.name,
      score: score,
      status: status,
      currentValue: currentValue,
      targetValue: targetValue
    })
  })
  currentReport.value.maintainabilityItemResults = maintainabilityItemResults
  
  // 可用性巡检项结果
  const availabilityItems = [
    { key: 'multiAZ', name: '多AZ部署' },
    { key: 'backup', name: '备份策略' },
    { key: 'readonly', name: '只读实例' },
    { key: 'failover', name: '故障转移' },
    { key: 'disaster', name: '容灾能力' },
    { key: 'connection', name: '连接可用性' }
  ]
  
  const availabilityItemResults = []
  availabilityItems.forEach(item => {
    const score = Math.floor(Math.random() * 100) + 1
    let status = '不满足'
    if (score >= 90) {
      status = '优秀'
    } else if (score >= 80) {
      status = '良好'
    } else if (score >= 60) {
      status = '一般'
    }
    
    // 生成当前值和目标值
    let currentValue = ''
    let targetValue = ''
    
    switch(item.key) {
      case 'multiAZ':
        currentValue = '单AZ部署'
        targetValue = '多AZ部署'
        break
      case 'backup':
        currentValue = '每周备份一次'
        targetValue = '每日备份 + 定时归档'
        break
      case 'readonly':
        currentValue = '无只读实例'
        targetValue = '至少 1 个只读实例'
        break
      case 'failover':
        currentValue = '手动故障转移'
        targetValue = '自动故障转移 < 30秒'
        break
      case 'disaster':
        currentValue = '无容灾方案'
        targetValue = '跨区域容灾方案'
        break
      case 'connection':
        currentValue = '平均可用性 99.5%'
        targetValue = '平均可用性 > 99.95%'
        break
    }
    
    availabilityItemResults.push({
      key: item.key,
      name: item.name,
      score: score,
      status: status,
      currentValue: currentValue,
      targetValue: targetValue
    })
  })
  currentReport.value.availabilityItemResults = availabilityItemResults
  
  // 性能巡检项结果
  const performanceItems = [
    { key: 'cpu', name: 'CPU使用率' },
    { key: 'memory', name: '内存使用率' },
    { key: 'io', name: 'IO性能' },
    { key: 'connections', name: '连接数' },
    { key: 'slowQueries', name: '慢查询' },
    { key: 'tablespace', name: '表空间' }
  ]
  
  const performanceItemResults = []
  performanceItems.forEach(item => {
    const score = Math.floor(Math.random() * 100) + 1
    let status = '不满足'
    if (score >= 90) {
      status = '优秀'
    } else if (score >= 80) {
      status = '良好'
    } else if (score >= 60) {
      status = '一般'
    }
    
    // 生成当前值和目标值
    let currentValue = ''
    let targetValue = ''
    
    switch(item.key) {
      case 'cpu':
        currentValue = '平均 75%, 峰值 95%'
        targetValue = '平均 < 60%, 峰值 < 80%'
        break
      case 'memory':
        currentValue = '平均 85%, 峰值 92%'
        targetValue = '平均 < 70%, 峰值 < 85%'
        break
      case 'io':
        currentValue = '平均响应时间 15ms'
        targetValue = '平均响应时间 < 5ms'
        break
      case 'connections':
        currentValue = '平均 500, 峰值 1200'
        targetValue = '平均 < 400, 峰值 < 800'
        break
      case 'slowQueries':
        currentValue = '每小时 25 次'
        targetValue = '每小时 < 5 次'
        break
      case 'tablespace':
        currentValue = '最大表 15GB, 磁盘使用率 85%'
        targetValue = '分表策略, 磁盘使用率 < 70%'
        break
    }
    
    performanceItemResults.push({
      key: item.key,
      name: item.name,
      score: score,
      status: status,
      currentValue: currentValue,
      targetValue: targetValue
    })
  })
  currentReport.value.performanceItemResults = performanceItemResults
  
  // 生成问题列表
  const issues = []
  const issueCount = Math.floor(Math.random() * 5) + 1
  
  const possibleIssues = [
    { title: '数据库版本过低', dimension: '可维护性', severity: '高' },
    { title: '备份策略不完善', dimension: '可用性', severity: '高' },
    { title: '慢查询数量过多', dimension: '性能', severity: '中' },
    { title: '连接数接近上限', dimension: '性能', severity: '中' },
    { title: '未配置多AZ部署', dimension: '可用性', severity: '高' },
    { title: '存储空间利用率过高', dimension: '可维护性', severity: '中' },
    { title: '未设置只读实例', dimension: '可用性', severity: '低' },
    { title: 'CPU使用率波动大', dimension: '性能', severity: '低' },
    { title: '账号权限配置不合理', dimension: '可维护性', severity: '中' },
    { title: '日志管理不规范', dimension: '可维护性', severity: '低' }
  ]
  
  for (let i = 0; i < issueCount; i++) {
    const issueIndex = Math.floor(Math.random() * possibleIssues.length)
    issues.push({
      key: i,
      ...possibleIssues[issueIndex],
      instance: instances[Math.floor(Math.random() * instances.length)].name,
      description: `${possibleIssues[issueIndex].title}可能导致系统${possibleIssues[issueIndex].severity === '高' ? '严重故障' : possibleIssues[issueIndex].severity === '中' ? '性能下降' : '稳定性问题'}。`
    })
    // 避免重复问题
    possibleIssues.splice(issueIndex, 1)
  }
  currentReport.value.issues = issues
  
  // 生成建议措施
  const suggestions = [
    {
      title: '升级数据库版本',
      content: '建议将数据库版本升级到最新的稳定版本，以获取更好的性能和安全性。',
      benefit: '提高系统稳定性和安全性'
    },
    {
      title: '优化备份策略',
      content: '建议配置自动备份，并定期测试备份恢复流程，确保数据安全。',
      benefit: '降低数据丢失风险'
    },
    {
      title: '优化慢查询',
      content: '分析并优化慢查询，添加适当的索引，提高查询效率。',
      benefit: '提升系统响应速度'
    }
  ]
  currentReport.value.suggestions = suggestions
}

// 获取报告摘要
const getReportSummary = (report) => {
  if (report.status === '健康') {
    return '数据库整体运行状况良好，各项指标正常，无需立即采取措施。'
  } else if (report.status === '良好') {
    return '数据库运行状况良好，存在少量需要关注的问题，建议适时优化。'
  } else if (report.status === '一般') {
    return '数据库存在一定风险，部分指标异常，建议尽快采取优化措施。'
  } else {
    return '数据库存在严重风险，多项指标异常，建议立即采取措施进行优化。'
  }
}

// 获取可维护性摘要
const getMaintainabilitySummary = (report) => {
  if (report.maintainabilityScore >= 90) {
    return '数据库可维护性良好，版本、参数配置和存储空间管理合理。'
  } else if (report.maintainabilityScore >= 80) {
    return '数据库可维护性较好，个别配置项需要优化。'
  } else if (report.maintainabilityScore >= 70) {
    return '数据库可维护性一般，存在多个配置不合理的情况。'
  } else {
    return '数据库可维护性较差，需要进行全面的配置优化。'
  }
}

// 获取可用性摘要
const getAvailabilitySummary = (report) => {
  if (report.availabilityScore >= 90) {
    return '数据库可用性保障措施完善，具备良好的容灾能力。'
  } else if (report.availabilityScore >= 80) {
    return '数据库可用性较好，建议完善部分高可用配置。'
  } else if (report.availabilityScore >= 70) {
    return '数据库可用性一般，存在单点故障风险。'
  } else {
    return '数据库可用性较差，缺乏必要的高可用保障措施。'
  }
}

// 获取性能摘要
const getPerformanceSummary = (report) => {
  if (report.performanceScore >= 90) {
    return '数据库性能良好，资源利用合理，响应迅速。'
  } else if (report.performanceScore >= 80) {
    return '数据库性能较好，个别时段存在资源压力。'
  } else if (report.performanceScore >= 70) {
    return '数据库性能一般，存在性能瓶颈，需要优化。'
  } else {
    return '数据库性能较差，多项指标异常，亟需优化。'
  }
}

// 获取进度条颜色
const getProgressColor = (score) => {
  if (score >= 90) {
    return '#52c41a'
  } else if (score >= 80) {
    return '#1890ff'
  } else if (score >= 70) {
    return '#faad14'
  } else {
    return '#f5222d'
  }
}

// 获取进度条状态
const getProgressStatus = (score) => {
  if (score >= 90) {
    return 'success'
  } else if (score >= 70) {
    return 'normal'
  } else {
    return 'exception'
  }
}

// 获取告警类型
const getAlertType = (status) => {
  switch (status) {
    case '健康':
      return 'success'
    case '良好':
      return 'info'
    case '一般':
      return 'warning'
    case '风险':
      return 'error'
    default:
      return 'info'
  }
}

// 获取问题严重程度颜色
const getIssueSeverityColor = (severity) => {
  switch (severity) {
    case '高':
      return 'error'
    case '中':
      return 'warning'
    case '低':
      return 'blue'
    default:
      return 'default'
  }
}

// 获取巡检项状态颜色
const getItemStatusColor = (status) => {
  switch (status) {
    case '优秀':
      return 'success'
    case '良好':
      return 'processing'
    case '一般':
      return 'warning'
    case '不满足':
      return 'error'
    default:
      return 'default'
  }
}

// 获取巡检项名称
const getItemName = (dimension, key) => {
  const itemMap = {
    maintainability: {
      version: '版本检查',
      parameters: '参数配置',
      storage: '存储空间',
      accounts: '账号安全',
      logs: '日志管理',
      maintenance: '维护窗口'
    },
    availability: {
      multiAZ: '多AZ部署',
      backup: '备份策略',
      readonly: '只读实例',
      failover: '故障转移',
      disaster: '容灾能力',
      connection: '连接可用性'
    },
    performance: {
      cpu: 'CPU使用率',
      memory: '内存使用率',
      io: 'IO性能',
      connections: '连接数',
      slowQueries: '慢查询',
      tablespace: '表空间'
    }
  }
  
  return itemMap[dimension] && itemMap[dimension][key] ? itemMap[dimension][key] : key
}

// 导出报告
const exportReport = () => {
  message.success('报告已导出')
}

// 实例详情表格列定义
const instanceColumns = [
  { title: '实例名称', dataIndex: 'name', key: 'name' },
  { title: 'IP地址', dataIndex: 'ip', key: 'ip' },
  { title: '端口', dataIndex: 'port', key: 'port' },
  { title: '版本', dataIndex: 'version', key: 'version' },
  { title: '评分', dataIndex: 'score', key: 'score' },
  { title: '状态', dataIndex: 'status', key: 'status' }
]

// 问题列表表格列定义
const issueColumns = [
  { title: '问题', dataIndex: 'title', key: 'title' },
  { title: '影响实例', dataIndex: 'instance', key: 'instance' },
  { title: '所属维度', dataIndex: 'dimension', key: 'dimension' },
  { title: '严重程度', dataIndex: 'severity', key: 'severity' },
  { title: '问题描述', dataIndex: 'description', key: 'description' }
]

// 页面加载
onMounted(() => {
  // 模拟加载历史记录
  generateMockHistoryRecords()
})
</script>

<style scoped>
.health-inspection-container {
  padding: 0px;
}

.table-operations {
  margin-bottom: 16px;
  display: flex;
  justify-content: flex-end;
}

.ml-10 {
  margin-left: 10px;
}

.inspection-config {
  max-height: 70vh;
  overflow-y: auto;
  padding-right: 8px;
}

/* 滚动条样式 */
.inspection-config::-webkit-scrollbar {
  width: 6px;
}

.inspection-config::-webkit-scrollbar-thumb {
  background-color: #d9d9d9;
  border-radius: 3px;
}

.inspection-config::-webkit-scrollbar-track {
  background-color: #f0f0f0;
}

/* 报告容器样式 */
.report-container {
  max-height: 70vh;
  overflow-y: auto;
  padding-right: 8px;
}

.report-container::-webkit-scrollbar {
  width: 6px;
}

.report-container::-webkit-scrollbar-thumb {
  background-color: #d9d9d9;
  border-radius: 3px;
}

.report-container::-webkit-scrollbar-track {
  background-color: #f0f0f0;
}

.score-text {
  font-size: 16px;
  font-weight: bold;
  color: #1890ff;
}

.suggestion-title {
  font-weight: bold;
  margin-bottom: 4px;
}

.suggestion-content {
  color: #666;
  margin-bottom: 4px;
}

.suggestion-benefit {
  color: #1890ff;
  font-style: italic;
}

.inspection-items {
  margin-top: 12px;
}

.item-result {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 8px;
}

.item-name {
  font-size: 14px;
}

.values-container {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.current-value, .target-value {
  display: flex;
  align-items: center;
}

.value-label {
  font-weight: bold;
  margin-right: 8px;
  min-width: 60px;
}

.value-content {
  flex: 1;
}
</style>
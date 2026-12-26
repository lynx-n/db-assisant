<template>
  <div class="report-detail-container">
    <a-page-header
      title="巡检报告详情"
      :sub-title="'报告ID: ' + reportId"
      @back="goBack"
    >
      <template #extra>
        <a-button type="primary" @click="exportReport">
          <template #icon><download-outlined /></template>
          导出报告
        </a-button>
      </template>
    </a-page-header>
    
    <a-spin :spinning="loading">
      <div class="report-content" v-if="currentReport.id">
        <!-- 报告头部信息 -->
        <a-card class="report-section">
          <a-descriptions :column="3" bordered>
            <a-descriptions-item label="巡检时间">{{ currentReport.inspectionTime }}</a-descriptions-item>
            <a-descriptions-item label="巡检类型">{{ currentReport.type }}</a-descriptions-item>
            <a-descriptions-item label="实例数量">{{ currentReport.instanceCount }}</a-descriptions-item>
            <a-descriptions-item label="总评分">{{ currentReport.totalScore }}</a-descriptions-item>
            <a-descriptions-item label="健康状态">
              <a-tag :color="getHealthStatusColor(currentReport.status)">{{ currentReport.status }}</a-tag>
            </a-descriptions-item>
            <a-descriptions-item label="巡检人员">{{ currentReport.inspector || '系统自动' }}</a-descriptions-item>
          </a-descriptions>
        </a-card>
        
        <!-- 巡检结果摘要 -->
        <a-card class="report-section" title="巡检结果摘要">
          <a-alert
            :message="getReportSummary(currentReport)"
            :type="getAlertType(currentReport.status)"
            show-icon
          />
        </a-card>
        
        <!-- 各维度评分 -->
        <a-card class="report-section" title="各维度评分">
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
              </a-card>
            </a-col>
          </a-row>
        </a-card>
        
        <!-- 巡检项详情 -->
        <a-card class="report-section" title="巡检项详情">
          <a-tabs default-active-key="maintainability">
            <a-tab-pane key="maintainability" tab="可维护性">
              <a-table 
                :columns="itemResultColumns" 
                :data-source="currentReport.maintainabilityItems || []" 
                :pagination="false"
                :row-key="record => record.id"
              >
                <template #bodyCell="{ column, record }">
                  <template v-if="column.key === 'values'">
                    <div class="value-comparison">
                      <div class="current-value">
                        <span class="value-label">当前值：</span>
                        <span class="value-content">{{ record.currentValue }}</span>
                      </div>
                      <div class="target-value">
                        <span class="value-label">目标值：</span>
                        <span class="value-content">{{ record.targetValue }}</span>
                      </div>
                    </div>
                  </template>
                  <template v-else-if="column.key === 'status'">
                    <a-tag :color="getStatusColor(record.status)">
                      {{ record.status }}
                    </a-tag>
                  </template>
                </template>
              </a-table>
            </a-tab-pane>
            
            <a-tab-pane key="availability" tab="可用性">
              <a-table 
                :columns="itemResultColumns" 
                :data-source="currentReport.availabilityItems || []" 
                :pagination="false"
                :row-key="record => record.id"
              >
                <template #bodyCell="{ column, record }">
                  <template v-if="column.key === 'values'">
                    <div class="value-comparison">
                      <div class="current-value">
                        <span class="value-label">当前值：</span>
                        <span class="value-content">{{ record.currentValue }}</span>
                      </div>
                      <div class="target-value">
                        <span class="value-label">目标值：</span>
                        <span class="value-content">{{ record.targetValue }}</span>
                      </div>
                    </div>
                  </template>
                  <template v-else-if="column.key === 'status'">
                    <a-tag :color="getStatusColor(record.status)">
                      {{ record.status }}
                    </a-tag>
                  </template>
                </template>
              </a-table>
            </a-tab-pane>
            
            <a-tab-pane key="performance" tab="性能">
              <a-table 
                :columns="itemResultColumns" 
                :data-source="currentReport.performanceItems || []" 
                :pagination="false"
                :row-key="record => record.id"
              >
                <template #bodyCell="{ column, record }">
                  <template v-if="column.key === 'values'">
                    <div class="value-comparison">
                      <div class="current-value">
                        <span class="value-label">当前值：</span>
                        <span class="value-content">{{ record.currentValue }}</span>
                      </div>
                      <div class="target-value">
                        <span class="value-label">目标值：</span>
                        <span class="value-content">{{ record.targetValue }}</span>
                      </div>
                    </div>
                  </template>
                  <template v-else-if="column.key === 'status'">
                    <a-tag :color="getStatusColor(record.status)">
                      {{ record.status }}
                    </a-tag>
                  </template>
                </template>
              </a-table>
            </a-tab-pane>
          </a-tabs>
        </a-card>
        
        <!-- 问题列表和建议措施 -->
        <a-card class="report-section" title="问题列表和建议措施">
          <a-collapse>
            <a-collapse-panel key="1" header="数据库参数配置不合理">
              <p><strong>问题描述：</strong>当前数据库 max_connections 参数设置过低，可能导致高并发场景下连接数不足。</p>
              <p><strong>建议措施：</strong>将 max_connections 参数从当前的 150 调整为 300-500 之间，并根据实际负载情况进行微调。</p>
            </a-collapse-panel>
            <a-collapse-panel key="2" header="存储空间利用率过高">
              <p><strong>问题描述：</strong>主数据库实例存储空间利用率达到 85%，超过安全阈值。</p>
              <p><strong>建议措施：</strong>清理无用数据或者扫描大表，或者扩容存储空间。建议将存储空间利用率控制在 70% 以下。</p>
            </a-collapse-panel>
            <a-collapse-panel key="3" header="CPU 使用率过高">
              <p><strong>问题描述：</strong>实例 CPU 使用率在峰值时间超过 90%，可能导致某些查询响应时间变长。</p>
              <p><strong>建议措施：</strong>优化高负载 SQL，增加索引，或者升级实例规格。建议将平均 CPU 使用率控制在 60% 以下，峰值不超过 80%。</p>
            </a-collapse-panel>
          </a-collapse>
        </a-card>
      </div>
      <a-empty v-else description="未找到报告数据" />
    </a-spin>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { message } from 'ant-design-vue'
import { DownloadOutlined } from '@ant-design/icons-vue'

const route = useRoute()
const router = useRouter()
const reportId = ref(route.params.id)
const currentReport = ref({})
const loading = ref(true)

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

// 页面加载时获取报告数据
onMounted(() => {
  fetchReportData()
})

// 获取报告数据
const fetchReportData = () => {
  loading.value = true
  // 这里应该是从API获取数据，现在模拟一下
  setTimeout(() => {
    // 模拟数据
    currentReport.value = generateMockReportData(reportId.value)
    loading.value = false
  }, 1000)
}

// 生成模拟报告数据
const generateMockReportData = (id) => {
  // 这里应该是根据ID从后端获取数据
  // 现在先返回一个模拟数据
  return {
    id: id,
    inspectionTime: '2025-03-26 14:30:00',
    type: '全面巡检',
    instanceCount: 3,
    totalScore: 85,
    status: '良好',
    inspector: '系统自动',
    maintainabilityScore: 88,
    availabilityScore: 82,
    performanceScore: 85,
    // 可维护性巡检项
    maintainabilityItems: [
      {
        id: 'm1',
        name: '数据库版本',
        currentValue: 'MySQL 5.7.32',
        targetValue: 'MySQL 5.7.x 最新版本或 8.0.x',
        status: '良好'
      },
      {
        id: 'm2',
        name: '参数配置',
        currentValue: 'max_connections=150, innodb_buffer_pool_size=4GB',
        targetValue: 'max_connections=300-500, innodb_buffer_pool_size=总内存的50%',
        status: '一般'
      },
      {
        id: 'm3',
        name: '存储空间',
        currentValue: '已使用 85%',
        targetValue: '使用率 < 70%',
        status: '不满足'
      },
      {
        id: 'm4',
        name: '备份策略',
        currentValue: '每日全量备份，保存 7 天',
        targetValue: '每日全量 + 增量备份，保存 14+ 天',
        status: '良好'
      },
      {
        id: 'm5',
        name: '字符集配置',
        currentValue: 'utf8mb4_general_ci',
        targetValue: 'utf8mb4_general_ci 或 utf8mb4_unicode_ci',
        status: '优秀'
      }
    ],
    // 可用性巡检项
    availabilityItems: [
      {
        id: 'a1',
        name: '多可用区部署',
        currentValue: '单可用区',
        targetValue: '多可用区',
        status: '不满足'
      },
      {
        id: 'a2',
        name: '只读实例数量',
        currentValue: '1 个',
        targetValue: '2+ 个',
        status: '一般'
      },
      {
        id: 'a3',
        name: '自动故障转移',
        currentValue: '已配置',
        targetValue: '已配置',
        status: '优秀'
      },
      {
        id: 'a4',
        name: '数据库审计日志',
        currentValue: '未开启',
        targetValue: '开启并保存 30+ 天',
        status: '不满足'
      },
      {
        id: 'a5',
        name: '数据库监控',
        currentValue: '基础监控',
        targetValue: '全面监控 + 告警',
        status: '良好'
      }
    ],
    // 性能巡检项
    performanceItems: [
      {
        id: 'p1',
        name: 'CPU 使用率',
        currentValue: '平均 75%，峰值 95%',
        targetValue: '平均 < 60%，峰值 < 80%',
        status: '不满足'
      },
      {
        id: 'p2',
        name: '内存使用率',
        currentValue: '平均 65%',
        targetValue: '平均 < 70%',
        status: '良好'
      },
      {
        id: 'p3',
        name: '慢查询数量',
        currentValue: '每小时 15+ 个',
        targetValue: '每小时 < 5 个',
        status: '不满足'
      },
      {
        id: 'p4',
        name: '连接数',
        currentValue: '平均 120，峰值 145',
        targetValue: '峰值 < max_connections 的 80%',
        status: '良好'
      },
      {
        id: 'p5',
        name: '索引使用率',
        currentValue: '85%',
        targetValue: '> 90%',
        status: '一般'
      }
    ]
  }
}

// 返回上一页
const goBack = () => {
  router.push('/health-inspection')
}

// 导出报告
const exportReport = () => {
  message.success('报告已导出')
}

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

// 获取报告摘要
const getReportSummary = (report) => {
  switch (report.status) {
    case '健康':
      return '数据库整体健康状况良好，各项指标符合预期，无需进行额外优化。'
    case '良好':
      return '数据库整体状况良好，存在少量可优化项，建议关注性能指标。'
    case '一般':
      return '数据库存在一定风险，部分指标不达标，建议及时优化。'
    case '风险':
      return '数据库存在较多风险项，多项指标不达标，建议尽快进行优化。'
    default:
      return '未知状态'
  }
}

// 获取可维护性摘要
const getMaintainabilitySummary = (report) => {
  if (report.maintainabilityScore >= 90) {
    return '可维护性优秀，配置规范，管理便捷。'
  } else if (report.maintainabilityScore >= 80) {
    return '可维护性良好，存在少量优化空间。'
  } else if (report.maintainabilityScore >= 70) {
    return '可维护性一般，建议优化配置和管理流程。'
  } else {
    return '可维护性较差，存在较多管理风险，建议尽快优化。'
  }
}

// 获取可用性摘要
const getAvailabilitySummary = (report) => {
  if (report.availabilityScore >= 90) {
    return '可用性优秀，高可用保障完善。'
  } else if (report.availabilityScore >= 80) {
    return '可用性良好，建议完善部分高可用措施。'
  } else if (report.availabilityScore >= 70) {
    return '可用性一般，存在可用性风险，建议加强高可用建设。'
  } else {
    return '可用性较差，缺乏必要的高可用保障，建议尽快改进。'
  }
}

// 获取性能摘要
const getPerformanceSummary = (report) => {
  if (report.performanceScore >= 90) {
    return '性能优秀，各项指标表现良好。'
  } else if (report.performanceScore >= 80) {
    return '性能良好，个别指标有优化空间。'
  } else if (report.performanceScore >= 70) {
    return '性能一般，部分指标不达标，建议优化。'
  } else {
    return '性能较差，多项指标不达标，建议尽快进行性能调优。'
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

// 获取巡检项状态颜色
const getStatusColor = (status) => {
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
</script>

<style scoped>
.report-detail-container {
  padding: 0 24px 24px;
  background-color: #f0f2f5;
  min-height: calc(100vh - 64px);
}

.report-section {
  margin-bottom: 24px;
}

.report-content {
  margin-top: 24px;
}

.value-comparison {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.current-value, .target-value {
  display: flex;
  align-items: baseline;
}

.value-label {
  font-weight: bold;
  width: 70px;
  display: inline-block;
  color: rgba(0, 0, 0, 0.65);
}

.current-value .value-content {
  color: #1890ff;
}

.target-value .value-content {
  color: #52c41a;
}
</style>

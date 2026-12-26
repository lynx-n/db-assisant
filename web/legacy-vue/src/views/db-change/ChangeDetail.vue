<template>
  <div class="change-detail-container" style="padding: 20px; background-color: #fff; border-radius: 8px; box-shadow: 0 2px 8px rgba(0,0,0,0.1);">
    <!-- 标题 -->
    <div class="detail-header" style="margin-bottom: 20px; border-bottom: 1px solid #eee; padding-bottom: 10px;">
      <h2>在线变更详情 - {{ changeId }}</h2>
    </div>

    <!-- 主要内容区域 - 变更详情和风险分析在同一行 -->
    <div class="main-content">
      <!-- 左侧：基本信息区域 -->
      <div class="basic-info-section">
        <div class="section-title">基本信息</div>
        <div class="info-content">
          <div class="info-row">
            <div class="info-item">
              <div class="info-label">变更名称</div>
              <div class="info-value">{{ changeInfo.name }}</div>
            </div>
          </div>
          <div class="info-row">
            <div class="info-item">
              <div class="info-label">实例信息</div>
              <div class="info-value">{{ changeInfo.instanceName }} ({{ changeInfo.instanceIp }}:{{ changeInfo.instancePort }})</div>
            </div>
          </div>
          <div class="info-row">
            <div class="info-item">
              <div class="info-label">数据库</div>
              <div class="info-value">{{ changeInfo.database }}</div>
            </div>
          </div>
          <div class="info-row">
            <div class="info-item">
              <div class="info-label">创建人</div>
              <div class="info-value">{{ changeInfo.creator }}</div>
            </div>
          </div>
          <div class="info-row">
            <div class="info-item">
              <div class="info-label">创建时间</div>
              <div class="info-value">{{ changeInfo.createdAt }}</div>
            </div>
          </div>
          <div class="info-row">
            <div class="info-item">
              <div class="info-label">状态</div>
              <div class="info-value">
                <a-tag :color="getStatusColor(changeInfo.status)">{{ changeInfo.status }}</a-tag>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- 右侧：风险分析区域 -->
      <div class="analysis-section">
        <div class="section-title">风险分析</div>
        <div class="analysis-grid">
          <!-- SQL风险分布 -->
          <div class="analysis-card">
            <risk-distribution :risk-data="riskData" :total-count="sqlData.length" />
          </div>

          <!-- 影响表统计 -->
          <div class="analysis-card">
            <affected-tables :tables="affectedTables" />
          </div>

          <!-- 高风险原因 -->
          <div class="analysis-card">
            <high-risk-reasons :reasons="highRiskReasons" />
          </div>
        </div>
      </div>
    </div>

    <!-- 备份列表 -->
    <div class="backup-section">
      <div class="section-header">
        <h3>备份列表</h3>
        <div class="button-group">
          <a-button @click="executeBackup" type="primary" style="margin-right: 8px">执行备份</a-button>
          <a-button type="primary" @click="createBackup">创建备份</a-button>
        </div>
      </div>
      <a-table :columns="backupColumns" :dataSource="backupData" :pagination="{ pageSize: 3, showSizeChanger: true, pageSizeOptions: ['3', '5', '10', '20', '50'] }">
        <template #bodyCell="{ column, record }">
          <template v-if="column.key === 'status'">
            <a-tag :color="getExecutionStatusColor(record.status)">{{ record.status }}</a-tag>
          </template>
          <template v-else-if="column.key === 'progress'">
            <div v-if="record.status === '执行中'" class="backup-progress">
              <a-progress :percent="record.progress || 0" :stroke-color="{ from: '#108ee9', to: '#87d068' }" />
              <!-- <div style="display: flex; justify-content: center; font-size: 12px;">
                <span>{{ record.progress || 0 }}%</span>
              </div> -->
            </div>
            <span v-else-if="record.status === '已完成'" class="backup-progress">
              <a-progress :percent="100" status="success" />
              <!-- <div style="text-align: right; font-size: 12px; color: #52c41a;">完成</div> -->
            </span>
            <span v-else-if="record.status === '待执行'" class="backup-progress">
              <a-progress :percent="0" status="normal" />
              <!-- <div style="text-align: right; font-size: 12px; color: #999;">等待中</div> -->
            </span>
            <span v-else>-</span>
          </template>
          <template v-else-if="column.key === 'action'">
            <a-space size="small">
              <a-button type="link" size="small" style="padding: 0 1px" @click="switchBackup(record)">切换</a-button>
              <a-button type="link" size="small" style="padding: 0 1px" @click="downloadBackup(record)">下载</a-button>
              <a-popconfirm
                title="确定要删除该备份吗？"
                @confirm="deleteBackup(record)"
                ok-text="确定"
                cancel-text="取消"
              >
                <a-button type="link" danger size="small" style="padding: 0 1px">删除</a-button>
              </a-popconfirm>
            </a-space>
          </template>
        </template>
      </a-table>
    </div>

    <!-- SQL执行列表 -->
    <div class="sql-execution-section">
      <div class="section-header">
        <h3>SQL 执行列表</h3>
        <div class="button-group">
          <a-button type="primary" style="margin-right: 8px" @click="reviewSql">立即审核</a-button>
          <a-button type="primary" @click="executeSql">立即执行</a-button>
        </div>
      </div>
      <a-table :columns="sqlColumns" :dataSource="sqlData" :pagination="sqlPagination" :loading="sqlLoading" @change="handleSqlTableChange">
        <template #bodyCell="{ column, record }">
          <template v-if="column.key === 'risk'">
            <a-tag :color="getRiskColor(record.riskLevel)">{{ getRiskText(record.riskLevel) }}</a-tag>
          </template>
          <template v-if="column.key === 'status'">
            <a-tag :color="getExecutionStatusColor(record.status)">{{ record.status }}</a-tag>
          </template>
          <template v-if="column.key === 'reviewStatus'">
            <a-tag :color="getReviewStatusColor(record.auditStatus)">{{ getAuditStatusText(record.auditStatus) }}</a-tag>
          </template>
          <template v-if="column.key === 'executeStatus'">
            <a-tag :color="getExecutionStatusColor(record.executeStatus)">{{ record.executeStatus || '待执行' }}</a-tag>
          </template>
          <template v-if="column.key === 'action'">
            <a-button type="link" size="small" style="padding: 0 1px" @click="viewSqlDetail(record)">查看</a-button>
          </template>
        </template>
      </a-table>
    </div>
    
    <!-- 创建备份任务弹窗 -->
    <a-modal v-model:visible="createBackupModalVisible" title="创建备份任务" @ok="handleCreateBackupOk">
      <a-form :model="backupForm" :label-col="{ span: 6 }" :wrapper-col="{ span: 16 }">
        <a-form-item label="schema" name="schema">
          <a-select v-model:value="backupForm.schema" placeholder="请选择Schema名称" @change="handleSchemaChange">
            <a-select-option v-for="schema in schemaOptions" :key="schema.value" :value="schema.value">
              {{ schema.label }}
            </a-select-option>
          </a-select>
        </a-form-item>
        <a-form-item label="表名称" name="tables">
          <a-select 
            v-model:value="backupForm.tables" 
            mode="multiple" 
            placeholder="请选择表名称" 
            :options="tableOptions"
            :filter-option="filterOption"
            style="width: 100%"
          ></a-select>
        </a-form-item>
      </a-form>
    </a-modal>

    <!-- 执行备份弹窗 -->
    <a-modal v-model:visible="executeBackupModalVisible" title="执行备份" @ok="handleExecuteBackupOk">
      <p class="warning-text">此操作将执行所有备份任务，是否确认继续？</p>
      <a-form :model="executeBackupForm" :label-col="{ span: 6 }" :wrapper-col="{ span: 16 }">
        <a-form-item v-if="executeBackupForm.executeTime === 'scheduled'" label="计划时间" name="scheduledTime">
          <a-date-picker v-model:value="executeBackupForm.scheduledTime" show-time format="YYYY-MM-DD HH:mm:ss" />
        </a-form-item>
      </a-form>
    </a-modal>
    
    <!-- SQL详情弹窗 -->
    <a-modal v-model:visible="sqlDetailModalVisible" title="SQL详情" width="800px" :footer="null">
      <a-tabs v-model:activeKey="activeTabKey">
        <a-tab-pane key="risk" tab="风险详情">
          <div class="detail-section">
            <div class="detail-item">
              <div class="detail-label">风险等级：</div>
              <div class="detail-value">
                <a-tag :color="getRiskColor(currentSql.risk)">{{ currentSql.risk }}</a-tag>
              </div>
            </div>
            <div class="detail-item">
              <div class="detail-label">风险原因：</div>
              <div class="detail-value">
                <ul class="risk-reason-list">
                  <li v-if="currentSql.risk === '高风险'">大表操作，影响行数超过100万</li>
                  <li v-if="currentSql.risk === '高风险' || currentSql.risk === '中风险'">缺少WHERE条件，可能导致全表扫描</li>
                  <li v-if="currentSql.sql && typeof currentSql.sql === 'string' && currentSql.sql.includes('ALTER')">DDL操作，可能导致表锁定</li>
                </ul>
              </div>
            </div>
            <div class="detail-item">
              <div class="detail-label">影响表：</div>
              <div class="detail-value">{{ currentSql.schema }}.{{ currentSql.table }}</div>
            </div>
            <div class="detail-item">
              <div class="detail-label">影响行数：</div>
              <div class="detail-value">{{ currentSql.affectedRows }}</div>
            </div>
            <div class="detail-item">
              <div class="detail-label">建议操作：</div>
              <div class="detail-value">
                <ul class="suggestion-list">
                  <li v-if="currentSql.risk === '高风险'">建议在低峰期执行此SQL</li>
                  <li v-if="currentSql.sql && typeof currentSql.sql === 'string' && currentSql.sql.includes('ALTER')">建议使用Online DDL工具执行变更</li>
                  <li>执行前请确保已创建备份</li>
                </ul>
              </div>
            </div>
          </div>
        </a-tab-pane>
        <a-tab-pane key="sql" tab="SQL详情">
          <div class="detail-section">
            <div class="detail-item">
              <div class="detail-label">Schema：</div>
              <div class="detail-value">{{ currentSql.schema }}</div>
            </div>
            <div class="detail-item">
              <div class="detail-label">表名：</div>
              <div class="detail-value">{{ currentSql.table }}</div>
            </div>
            <div class="detail-item">
              <div class="detail-label">SQL语句：</div>
              <div class="detail-value">
                <pre class="sql-code">{{ currentSql.sql }}</pre>
              </div>
            </div>
            <div class="detail-item">
              <div class="detail-label">执行计划：</div>
              <div class="detail-value">即时执行</div>
            </div>
          </div>
        </a-tab-pane>
        <a-tab-pane key="execution" tab="执行详情">
          <div class="detail-section">
            <div class="detail-item" v-if="currentSql.executeStatus === '已完成' || currentSql.executeStatus === '失败'">
              <div class="detail-label">数据库结果：</div>
              <div class="detail-value">
                <pre class="execution-result">{{ currentSql.dbResult || '无结果返回' }}</pre>
              </div>
            </div>
            <div class="detail-item" v-if="currentSql.executeStatus === '已完成' || currentSql.executeStatus === '失败'">
              <div class="detail-label">执行耗时：</div>
              <div class="detail-value">
                <span class="execution-time">{{ currentSql.executionDuration || '-' }}</span>
              </div>
            </div>
          </div>
        </a-tab-pane>
      </a-tabs>
    </a-modal>
  </div>
</template>

<script setup>
import { ref, onMounted, computed, reactive, h } from 'vue';
import { useRoute, useRouter } from 'vue-router';
import RiskDistribution from '../../components/change/RiskDistribution.vue';
import AffectedTables from '../../components/change/AffectedTables.vue';
import HighRiskReasons from '../../components/change/HighRiskReasons.vue';
import { listAuditTaskDetail } from '../../api/change';

const route = useRoute();
const router = useRouter();
const changeId = ref(route.params.id || 'CHG20231220001');

// 变更详情数据
const changeInfo = ref({
  name: '用户表添加手机号字段',
  instanceName: 'master-db-01',
  instanceIp: '192.168.1.100',
  instancePort: '3306',
  database: 'db_user',
  creator: '张明阳',
  createdAt: '2023-12-20 14:30:00',
  status: '待审核'
});

// 风险分布数据
const riskData = ref({
  high: 30,
  medium: 20,
  low: 50
});

// 影响表数据
const affectedTables = ref([
  { name: 'users', count: 5 },
  { name: 'orders', count: 3 },
  { name: 'products', count: 2 },
  { name: 'categories', count: 1 }
]);

// 高风险原因数据
const highRiskReasons = ref([
  {
    type: 'critical',
    title: '大表 DDL 操作',
    description: '在生产环境中对大表进行结构变更可能导致锁表',
    sql: 'ALTER TABLE users ADD COLUMN mobile VARCHAR(20)',
    count: 3
  },  
  {
    type: 'error',
    title: '缺少索引条件',
    description: '查询条件未使用索引，可能导致全表扫描',
    sql: 'SELECT * FROM orders WHERE status = 1',
    count: 2
  },
  {
    type: 'warning',
    title: '全表扫描',
    description: '未指定WHERE条件，将扫描整个表',
    sql: 'SELECT * FROM products',
    count: 1
  }
]);

// 备份列表列定义
const backupColumns = [
  {
    title: '备份ID',
    dataIndex: 'id',
    key: 'id',
  },
  {
    title: 'schema',
    dataIndex: 'schema',
    key: 'schema',
  },
  {
    title: '原始表',
    dataIndex: 'originalTable',
    key: 'originalTable',
  },
  {
    title: '备份表',
    dataIndex: 'table',
    key: 'table',
  },
  {
    title: '备份大小',
    dataIndex: 'size',
    key: 'size',
  },
  {
    title: '备份时间',
    dataIndex: 'time',
    key: 'time',
  },
  {
    title: '状态',
    dataIndex: 'status',
    key: 'status',
  },
  {
    title: '进度',
    dataIndex: 'progress',
    key: 'progress',
  },
  {
    title: '操作',
    key: 'action',
    width: 80
  }
];

// 备份数据
const backupData = ref([
  {
    id: 'BAK20250323001',
    schema: 'test_db',
    originalTable: 'user',
    table: 'user_bak_20250323',
    size: '256 MB',
    time: '2025-03-23 10:15:30',
    status: '已完成',
    progress: 100
  },
  {
    id: 'BAK20250323002',
    schema: 'prod_db',
    originalTable: 'customer',
    table: 'customer_bak_20250323',
    size: '1.2 GB',
    time: '2025-03-23 12:30:45',
    status: '已完成',
    progress: 100
  },
  {
    id: 'BAK20250323003',
    schema: 'prod_db',
    originalTable: 'transaction',
    table: 'transaction_bak_20250323',
    size: '3.5 GB',
    time: '2025-03-23 14:20:10',
    status: '待执行',
    progress: 0
  },
  {
    id: 'BAK20250323004',
    schema: 'dev_db',
    originalTable: 'test_table',
    table: 'test_table_bak_20250323',
    size: '45 MB',
    time: '2025-03-23 15:45:22',
    status: '执行中',
    progress: 65
  },
  {
    id: 'BAK20250323005',
    schema: 'test_db',
    originalTable: 'order',
    table: 'order_bak_20250323',
    size: '780 MB',
    time: '2025-03-23 16:10:05',
    status: '待执行',
    progress: 0
  }
]);

// SQL执行列表列定义
const sqlColumns = [
  {
    title: '序号',
    key: 'index',
    width: 60,
    ellipsis: true,
    customRender: ({ index }) => index + 1 + (sqlPagination.current - 1) * sqlPagination.pageSize
  },
  {
    title: '数据库',
    dataIndex: 'databaseName',
    key: 'databaseName',
    width: 100,
    ellipsis: true
  },
  {
    title: 'SQL语句',
    dataIndex: 'statement',
    key: 'statement',
    width: 300,
    ellipsis: true,
    customRender: ({ text }) => {
      const shortText = text && text.length > 30 ? text.substring(0, 30) + '...' : text || '';
      return h('div', [
        h('a-tooltip', {
          title: text || ''
        }, [
          h('span', shortText)
        ])
      ]);
    }
  },
  {
    title: 'SQL类型',
    dataIndex: 'sqlType',
    key: 'sqlType',
    width: 80,
    ellipsis: true
  },
  {
    title: '风险等级',
    dataIndex: 'riskLevel',
    key: 'risk',
    width: 80,
    ellipsis: true
  },
  {
    title: '审核状态',
    dataIndex: 'auditStatus',
    key: 'reviewStatus',
    width: 80,
    ellipsis: true
  },
  {
    title: '执行状态',
    dataIndex: 'executeStatus',
    key: 'executeStatus',
    width: 80,
    ellipsis: true
  },
  {
    title: '操作',
    key: 'action',
    width: 80,
    ellipsis: true
  }
];

// SQL执行列表分页配置
const sqlPagination = reactive({
  current: 1,
  pageSize: 5,
  total: 0,
  showSizeChanger: true,
  pageSizeOptions: ['3', '5', '10', '20', '50'],
  showTotal: (total) => `共 ${total} 条记录`
});

// SQL执行数据
const sqlData = ref([]);
const sqlLoading = ref(false);

// 加载SQL执行列表数据
const loadAuditTaskDetail = async () => {
  if (!changeId.value) return;
  
  sqlLoading.value = true;
  try {
    const params = {
      auditTaskId: changeId.value,
      page: sqlPagination.current,
      pageSize: sqlPagination.pageSize
    };
    
    const res = await listAuditTaskDetail(params);
    console.log('SQL执行列表数据:', res);
    
    if (res && res.data) {
      // 处理返回的数据
      if (Array.isArray(res.data.list)) {
        sqlData.value = res.data.list;
        sqlPagination.total = res.data.total || 0;
      } else if (Array.isArray(res.data)) {
        sqlData.value = res.data;
        sqlPagination.total = res.data.length;
      } else {
        sqlData.value = [];
        sqlPagination.total = 0;
      }
    } else {
      sqlData.value = [];
      sqlPagination.total = 0;
    }
  } catch (error) {
    console.error('加载SQL执行列表失败:', error);
    sqlData.value = [];
    sqlPagination.total = 0;
  } finally {
    sqlLoading.value = false;
  }
};

// 处理表格分页变化
const handleSqlTableChange = (pagination) => {
  sqlPagination.current = pagination.current;
  sqlPagination.pageSize = pagination.pageSize;
  loadAuditTaskDetail();
};

// 获取风险等级文本
const getRiskText = (riskLevel) => {
  switch (riskLevel) {
    case 'HIGH':
      return '高风险';
    case 'MEDIUM':
      return '中风险';
    case 'LOW':
      return '低风险';
    case 'NOT_AUDIT':
      return '未审核';
    default:
      return riskLevel || '未知';
  }
};

// 获取审核状态文本
const getAuditStatusText = (status) => {
  switch (status) {
    case 'PENDING':
      return '待审核';
    case 'PASSED':
      return '审核通过';
    case 'FAILED':
      return '审核失败';
    case 'EXECUTING':
      return '执行中';
    case 'EXECUTED':
      return '已执行';
    default:
      return status || '未知';
  }
};

// 获取风险等级颜色
const getRiskColor = (riskLevel) => {
  switch (riskLevel) {
    case 'HIGH':
    case '高风险':
      return 'red';
    case 'MEDIUM':
    case '中风险':
      return 'orange';
    case 'LOW':
    case '低风险':
      return 'green';
    case 'NOT_AUDIT':
      return 'gray';
    default:
      return 'gray';
  }
};

// 获取审核状态颜色
const getReviewStatusColor = (status) => {
  switch (status) {
    case 'PENDING':
    case '待审核':
      return 'orange';
    case 'PASSED':
    case '审核通过':
      return 'green';
    case 'FAILED':
    case '审核不通过':
      return 'red';
    case 'EXECUTING':
      return 'blue';
    case 'EXECUTED':
      return 'green';
    default:
      return 'gray';
  }
};

// 模拟SQL执行数据（仅在API未返回数据时使用）
const mockSqlData = [
  {
    id: 1,
    schema: 'test_db',
    table: 'users',
    sql: 'ALTER TABLE users ADD COLUMN phone VARCHAR(20) NOT NULL DEFAULT \'\';',
    affectedRows: '1,234,567',
    risk: '高风险',
    status: '待执行',
    reviewStatus: '待审核',
    executeStatus: '待执行'
  },
  {
    id: 2,
    schema: 'prod_db',
    table: 'orders',
    sql: 'CREATE INDEX idx_order_status ON orders(status);',
    affectedRows: '567,890',
    risk: '中风险',
    status: '待执行',
    reviewStatus: '待审核',
    executeStatus: '待执行'
  },
  {
    id: 3,
    schema: 'prod_db',
    table: 'customers',
    sql: 'UPDATE customers SET status = 1 WHERE last_login < \'2025-01-01\';',
    affectedRows: '23,456',
    risk: '中风险',
    status: '待执行',
    reviewStatus: '待审核',
    executeStatus: '待执行'
  },
  {
    id: 4,
    schema: 'test_db',
    table: 'products',
    sql: 'ALTER TABLE products ADD COLUMN category_id INT NOT NULL DEFAULT 0;',
    affectedRows: '45,678',
    risk: '高风险',
    status: '待执行',
    reviewStatus: '待审核',
    executeStatus: '待执行'
  },
  {
    id: 5,
    schema: 'prod_db',
    table: 'transactions',
    sql: 'CREATE INDEX idx_transaction_date ON transactions(created_at);',
    affectedRows: '789,012',
    risk: '中风险',
    status: '待执行',
    reviewStatus: '待审核',
    executeStatus: '待执行'
  },
  {
    id: 6,
    schema: 'prod_db',
    table: 'inventory',
    sql: 'UPDATE inventory SET status = \'available\' WHERE last_check > \'2025-02-01\';',
    affectedRows: '34,567',
    risk: '低风险',
    status: '待执行',
    reviewStatus: '待审核',
    executeStatus: '待执行'
  },
  {
    id: 7,
    schema: 'dev_db',
    table: 'test_users',
    sql: 'DELETE FROM test_users WHERE created_at < \'2024-01-01\';',
    affectedRows: '1,234',
    risk: '低风险',
    status: '待执行',
    reviewStatus: '待审核',
    executeStatus: '待执行'
  },
  {
    id: 8,
    schema: 'prod_db',
    table: 'categories',
    sql: 'ALTER TABLE categories ADD COLUMN parent_id INT NULL;',
    affectedRows: '123',
    risk: '中风险',
    status: '待执行',
    reviewStatus: '待审核',
    executeStatus: '待执行'
  }
];

// 获取状态标签颜色
const getStatusColor = (status) => {
  switch (status) {
    case '待审核':
      return 'orange';
    case '已完成':
      return 'green';
    case '已驳回':
      return 'red';
    default:
      return 'blue';
  }
};





// SQL详情弹窗状态
const sqlDetailModalVisible = ref(false);
const activeTabKey = ref('risk');
const currentSql = ref({});

// 组件挂载时加载数据
onMounted(() => {
    // 加载SQL执行列表
    loadAuditTaskDetail();
});

// 查看SQL详情
const viewSqlDetail = (record) => {
  console.log('查看SQL详情:', record);
  currentSql.value = { ...record };
  
  // 处理审核和执行信息
  if (record.auditStatus === 'PASSED') {
    currentSql.value.reviewer = record.auditedBy || '系统审核';
    currentSql.value.reviewTime = record.auditedTime || '-';
  }
  
  if (record.executeStatus === 'EXECUTED') {
    currentSql.value.executor = record.executedBy || '系统执行';
    currentSql.value.executeTime = record.executedTime || '-';
    
    // 数据库执行结果
    if (record.executeResult) {
      currentSql.value.dbResult = record.executeResult;
    } else if (record.statement && typeof record.statement === 'string' && record.statement.toLowerCase().includes('select')) {
      currentSql.value.dbResult = '查询结果未返回';
    } else {
      currentSql.value.dbResult = `Query OK, 0 rows affected`;
    }
    
    // 执行耗时
    currentSql.value.executionDuration = record.executionDuration || '-';
    
    // 执行结果摘要
    currentSql.value.executeResult = record.executeResult || '执行结果未返回';
  }
  
  sqlDetailModalVisible.value = true;
  activeTabKey.value = 'risk'; // 默认显示风险详情页签
};

// 审核所有SQL
const reviewSql = async () => {
  console.log('审核所有SQL');
  if (!changeId.value) return;
  
  try {
    // 调用审核API，这里需要根据实际API调整
    const data = {
      id: parseInt(changeId.value),
      status: 'PASSED',
      auditResult: '自动审核通过'
    };
    
    // 这里应该调用审核API，如果需要实现该功能，请在change.js中添加相应接口
    // await auditChange(data);
    
    // 刷新数据
    loadAuditTaskDetail();
  } catch (error) {
    console.error('审核失败:', error);
  }
};

// 执行所有SQL
const executeSql = async () => {
  console.log('执行所有SQL');
  if (!changeId.value) return;
  
  try {
    // 调用执行API，这里需要根据实际API调整
    const data = {
      id: parseInt(changeId.value)
    };
    
    // 这里应该调用执行API，如果需要实现该功能，请在change.js中添加相应接口
    // await executeAuditTask(data);
    
    // 刷新数据
    loadAuditTaskDetail();
  } catch (error) {
    console.error('执行失败:', error);
  }
};

// 获取执行状态颜色
const getExecutionStatusColor = (status) => {
  switch (status) {
    case '待执行':
      return 'orange';
    case '执行中':
      return 'blue';
    case '已完成':
      return 'green';
    case '失败':
      return 'red';
    default:
      return 'gray';
  }
};

// 下载备份
const downloadBackup = (record) => {
  console.log('下载备份:', record);
  // 这里实现下载备份的逻辑
};

// 切换备份
const switchBackup = (record) => {
  console.log('切换到备份:', record);
  // 实际应用中应调用API切换到该备份
  alert(`已切换到备份表: ${record.table}`);
};

// 删除备份
const deleteBackup = (record) => {
  console.log('删除备份:', record);
  // 实际应用中应调用API删除备份
  
  // 从列表中移除该备份
  const index = backupData.value.findIndex(item => item.id === record.id);
  if (index !== -1) {
    backupData.value.splice(index, 1);
  }
};

// 格式化进度时间
const formatProgressTime = (record) => {
  // 根据进度计算剩余时间
  if (!record.progress || record.progress >= 100) {
    return '完成';
  }
  
  // 模拟计算剩余时间
  const remainingPercent = 100 - (record.progress || 0);
  const estimatedMinutes = Math.ceil(remainingPercent / 10); // 每10%进度大约1分钟
  
  if (estimatedMinutes < 1) {
    return '即将完成';
  } else if (estimatedMinutes === 1) {
    return '大约1分钟';
  } else if (estimatedMinutes < 60) {
    return `大约${estimatedMinutes}分钟`;
  } else {
    const hours = Math.floor(estimatedMinutes / 60);
    const minutes = estimatedMinutes % 60;
    return `大约${hours}小时${minutes > 0 ? minutes + '分钟' : ''}`;
  }
};

// 创建备份任务相关状态
const createBackupModalVisible = ref(false);
// Schema选项
const schemaOptions = ref([
  { value: 'test_db', label: 'test_db' },
  { value: 'prod_db', label: 'prod_db' },
  { value: 'dev_db', label: 'dev_db' }
]);

// 表选项
const tableOptions = ref([]);

const backupForm = reactive({
  schema: '',
  tables: [],
  backupType: 'full'
});

// 处理Schema变化
const handleSchemaChange = (value) => {
  // 根据Schema加载相应的表
  if (value === 'test_db') {
    tableOptions.value = [
      { value: 'user', label: 'user' },
      { value: 'order', label: 'order' },
      { value: 'product', label: 'product' }
    ];
  } else if (value === 'prod_db') {
    tableOptions.value = [
      { value: 'customer', label: 'customer' },
      { value: 'transaction', label: 'transaction' },
      { value: 'inventory', label: 'inventory' }
    ];
  } else if (value === 'dev_db') {
    tableOptions.value = [
      { value: 'test_table', label: 'test_table' },
      { value: 'demo_data', label: 'demo_data' }
    ];
  } else {
    tableOptions.value = [];
  }
  // 清空已选表
  backupForm.tables = [];
};

// 过滤选项
const filterOption = (input, option) => {
  return option.label.toLowerCase().indexOf(input.toLowerCase()) >= 0;
};

// 打开创建备份任务弹窗
const createBackup = () => {
  createBackupModalVisible.value = true;
};

// 处理创建备份任务确认
const handleCreateBackupOk = () => {
  console.log('创建备份任务:', backupForm);
  // 实际应用中应调用API创建备份任务
  // 成功后刷新备份列表
  
  // 为每个选中的表创建备份任务
  backupForm.tables.forEach(table => {
    // 添加一条模拟数据
    const newBackup = {
      id: `BAK${new Date().getTime()}-${Math.floor(Math.random() * 1000)}`,
      schema: backupForm.schema,
      originalTable: table,
      table: `${table}_bak_${new Date().toISOString().slice(0, 10).replace(/-/g, '')}`,
      size: '0 KB',
      time: new Date().toLocaleString(),
      status: '待执行'
    };
    backupData.value.unshift(newBackup);
  });
  
  // 关闭弹窗
  createBackupModalVisible.value = false;
  
  // 重置表单
  backupForm.schema = '';
  backupForm.tables = [];
  backupForm.backupType = 'full';
  tableOptions.value = [];
};

// 执行备份相关状态
const executeBackupModalVisible = ref(false);
const executeBackupForm = reactive({
  executeTime: 'now',
  scheduledTime: null
});

// 打开执行备份弹窗
const executeBackup = () => {
  if (backupData.value.length === 0) {
    // 如果没有备份任务，提示用户
    alert('没有可执行的备份任务，请先创建备份任务');
    return;
  }
  
  executeBackupModalVisible.value = true;
};

// 处理执行备份确认
const handleExecuteBackupOk = () => {
  console.log('执行所有备份:', executeBackupForm);
  // 实际应用中应调用API执行备份
  
  // 更新所有备份状态
  backupData.value.forEach(backup => {
    if (backup.status === '待执行') {
      backup.status = '执行中';
    }
  });
  
  // 关闭弹窗
  executeBackupModalVisible.value = false;
};

// 确认执行
const handleExecute = () => {
  console.log('确认执行变更:', changeId.value);
  // 这里实现确认执行的逻辑
};

onMounted(() => {
  // 这里可以根据changeId加载实际的变更详情数据
  console.log('加载变更详情:', changeId.value);
});
</script>

<style scoped>
.change-detail-container {
  background-color: #fff;
  padding: 24px;
  border-radius: 4px;
}

.section-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 16px;
}

.button-group {
  display: flex;
  align-items: center;
}

.backup-progress {
  min-width: 80px;
  width: auto;
}

.warning-text {
  color: #f5222d;
  font-weight: bold;
  margin-bottom: 16px;
}

/* SQL详情弹窗样式 */
.detail-section {
  padding: 8px 0;
}

.detail-item {
  display: flex;
  margin-bottom: 12px;
}

.detail-label {
  width: 100px;
  color: #666;
  flex-shrink: 0;
}

.detail-value {
  flex: 1;
}

.sql-code, .execution-result {
  background-color: #f5f5f5;
  padding: 8px 12px;
  border-radius: 4px;
  font-family: 'Courier New', monospace;
  white-space: pre-wrap;
  word-break: break-word;
  margin: 0;
  max-height: 200px;
  overflow-y: auto;
}

.risk-reason-list, .suggestion-list {
  margin: 0;
  padding-left: 20px;
}

.risk-reason-list li, .suggestion-list li {
  margin-bottom: 4px;
}

.detail-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 24px;
  border-bottom: 1px solid #f0f0f0;
  padding-bottom: 16px;
}

.main-content {
  display: flex;
  gap: 24px;
  margin-bottom: 24px;
}

.basic-info-section {
  width: 30%;
  background-color: #fff;
  border-radius: 8px;
  box-shadow: 0 1px 2px rgba(0, 0, 0, 0.05);
}

.info-content {
  height: 260px;
  overflow-y: auto;
}

.info-row {
  margin-bottom: 16px;
}

.info-item {
  width: 100%;
}

.info-label {
  color: #888;
  margin-bottom: 8px;
  font-size: 13px;
}

.info-value {
  font-weight: 500;
  word-break: break-all;
}

.analysis-section {
  width: 70%;
  background-color: #fff;
  border-radius: 8px;
  box-shadow: 0 1px 2px rgba(0, 0, 0, 0.05);
}

.section-title {
  font-size: 16px;
  font-weight: 500;
  color: #333;
  margin-bottom: 16px;
  border-bottom: 1px solid #f0f0f0;
  padding-bottom: 12px;
}

.analysis-grid {
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  gap: 20px;
  height: 260px;
}

.analysis-card {
  height: 100%;
  background-color: #fff;
  border-radius: 8px;
  overflow: hidden;
  box-shadow: 0 1px 2px rgba(0, 0, 0, 0.05);
}

.backup-section, .sql-execution-section {
  margin-top: 24px;
  background-color: #fff;
  border-radius: 8px;
  box-shadow: 0 1px 2px rgba(0, 0, 0, 0.05);
  padding: 20px;
}
</style>

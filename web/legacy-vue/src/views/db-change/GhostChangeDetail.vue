<template>
  <div class="ghost-change-detail-container">
    <!-- 标题 -->
    <div class="detail-header">
      <h2>GH-OST变更详情 - {{ changeId }}</h2>
    </div>

    <!-- 主要内容区域 - 分为左右两栏 -->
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
              <div class="info-label">表名</div>
              <div class="info-value">{{ changeInfo.tableName }}</div>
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

      <!-- 右侧：GH-OST检查项 -->
      <div class="ghost-config-section">
        <div class="section-title">GH-OST检查项</div>
        <div class="config-content">
          <div class="config-row">
            <div class="config-item">
              <div class="config-label">账号权限检查</div>
              <div class="config-value">
                <a-tag color="success" v-if="checkItems.accountPermission">通过</a-tag>
                <a-tag color="error" v-else>失败</a-tag>
              </div>
            </div>
          </div>
          <div class="config-row">
            <div class="config-item">
              <div class="config-label">Binlog格式</div>
              <div class="config-value">
                <a-tag color="success" v-if="checkItems.binlogFormat">通过</a-tag>
                <a-tag color="error" v-else>失败</a-tag>
                <span class="detail-text" style="margin-left: 8px; color: #666; background-color: #f5f5f5; padding: 2px 8px; border-radius: 4px; font-size: 12px;">{{ checkItems.binlogFormatValue }}</span>
              </div>
            </div>
          </div>
          <div class="config-row">
            <div class="config-item">
              <div class="config-label">表主键检查</div>
              <div class="config-value">
                <a-tag color="success" v-if="checkItems.primaryKey">通过</a-tag>
                <a-tag color="error" v-else>失败</a-tag>
              </div>
            </div>
          </div>
          <div class="config-row">
            <div class="config-item">
              <div class="config-label">外键检查</div>
              <div class="config-value">
                <a-tag color="success" v-if="checkItems.foreignKey">通过</a-tag>
                <a-tag color="error" v-else>失败</a-tag>
              </div>
            </div>
          </div>
          <div class="config-row">
            <div class="config-item">
              <div class="config-label">触发器检查</div>
              <div class="config-value">
                <a-tag color="success" v-if="checkItems.triggers">通过</a-tag>
                <a-tag color="error" v-else>失败</a-tag>
              </div>
            </div>
          </div>
          <div class="config-row">
            <div class="config-item">
              <div class="config-label">磁盘空间检查</div>
              <div class="config-value">
                <a-tag color="success" v-if="checkItems.diskSpace">通过</a-tag>
                <a-tag color="error" v-else>失败</a-tag>
                <span class="detail-text" style="margin-left: 8px; color: #666; background-color: #f5f5f5; padding: 2px 8px; border-radius: 4px; font-size: 12px;">{{ checkItems.diskSpaceAvailable }}</span>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- SQL语句列表 -->
    <div class="sql-section">
      <div class="section-header">
        <h3>变更SQL列表</h3>
        <div class="button-group">
          <a-button type="primary" @click="showEditParams">修改参数</a-button>
          <a-button type="primary" @click="executeAllSql">立即执行</a-button>
        </div>
      </div>
      <div class="sql-content">
        <a-table :dataSource="sqlList" :columns="sqlColumns" :pagination="{
          showSizeChanger: true,
          pageSizeOptions: ['3', '5', '10', '20', '50'],
          defaultPageSize: 10,
          showTotal: (total) => `共 ${total} 条记录`
        }">
          <template #bodyCell="{ column, record }">
            <template v-if="column.key === 'sql'">
              <div class="sql-cell">
                <a-tooltip :title="record.sql">
                  <span>{{ truncateSql(record.sql) }}</span>
                </a-tooltip>
              </div>
            </template>
            <template v-else-if="column.key === 'auditStatus'">
              <a-tag :color="getAuditStatusColor(record.auditStatus)">{{ record.auditStatus }}</a-tag>
            </template>
            <template v-else-if="column.key === 'execStatus'">
              <a-tag :color="getExecStatusColor(record.execStatus)">{{ record.execStatus }}</a-tag>
            </template>
            <template v-else-if="column.key === 'execProgress'">
              <div v-if="record.execStatus === '执行中' || record.execProgress > 0" style="display: flex; align-items: center;">
                <div style="flex: 1; margin-right: 8px;">
                  <a-progress :percent="record.execProgress || 0" size="small" :show-info="false" :status="getProgressStatus(record.execStatus)" />
                </div>
                <span style="font-size: 12px; color: #999; white-space: nowrap;">{{ record.execProgress || 0 }}%</span>
              </div>
              <span v-else style="color: #999;">-</span>
            </template>
            <template v-else-if="column.key === 'action'">
              <a @click="viewSqlDetail(record)">查看</a>
            </template>
          </template>
        </a-table>
      </div>
    </div>


    <!-- 切换确认弹窗 -->
    <a-modal v-model:visible="cutOverModalVisible" title="确认切换" @ok="confirmCutOver">
      <p class="warning-text">此操作将执行最终的表切换，可能会短暂影响线上服务，是否确认继续？</p>
    </a-modal>
    
    <!-- 修改参数弹窗 -->
    <a-modal 
      v-model:visible="editParamsVisible" 
      title="修改GH-OST参数" 
      @ok="saveParams"
      width="700px"
    >
      <a-form :model="ghostParams" :label-col="{ span: 6 }" :wrapper-col="{ span: 18 }">
        <a-form-item label="并发连接数">
          <a-input-number v-model:value="ghostParams.concurrent" :min="1" :max="20" style="width: 100%" />
        </a-form-item>
        <a-form-item label="切片大小">
          <a-input-number v-model:value="ghostParams.chunkSize" :min="100" :max="10000" :step="100" style="width: 100%" />
          <div class="form-item-help">每个事务处理的行数</div>
        </a-form-item>
        <a-form-item label="最大负载">
          <a-input-number v-model:value="ghostParams.maxLoad" :min="1" :max="100" style="width: 100%" suffix="%" />
          <div class="form-item-help">当服务器负载超过该值时会自动暂停</div>
        </a-form-item>
        <a-form-item label="临时表位置">
          <a-select v-model:value="ghostParams.tmpTableLocation">
            <a-select-option value="original">原表所在库</a-select-option>
            <a-select-option value="ghost">指定库</a-select-option>
          </a-select>
        </a-form-item>
        <a-form-item label="指定库名" v-if="ghostParams.tmpTableLocation === 'ghost'">
          <a-input v-model:value="ghostParams.ghostSchema" placeholder="输入数据库名" />
        </a-form-item>
        <a-form-item label="切换策略">
          <a-select v-model:value="ghostParams.cutoverType">
            <a-select-option value="auto">自动切换</a-select-option>
            <a-select-option value="manual">手动切换</a-select-option>
          </a-select>
        </a-form-item>
        <a-form-item label="其他参数">
          <a-textarea v-model:value="ghostParams.extraParams" placeholder="每行一个参数，格式：--param=value" :rows="4" />
        </a-form-item>
      </a-form>
    </a-modal>
    <!-- SQL详情弹窗 -->
    <a-modal
      v-model:visible="sqlDetailVisible"
      title="SQL详情"
      width="800px"
      @cancel="closeSqlDetail"
      :footer="null"
    >
      <a-tabs v-model:activeKey="activeTabKey" @change="changeTab">
        <a-tab-pane key="1" tab="GH-OST日志">
          <div class="ghost-log-content">
            <div v-for="(log, index) in ghostLogs" :key="index" class="log-item">
              {{ log }}
            </div>
          </div>
        </a-tab-pane>
        <a-tab-pane key="2" tab="变更进度">
          <div class="progress-detail">
            <div class="sql-info">
              <p><strong>Schema:</strong> {{ currentSql.schema }}</p>
              <p><strong>SQL语句:</strong> {{ currentSql.sql }}</p>
              <p><strong>执行状态:</strong> <a-tag :color="getExecStatusColor(currentSql.execStatus)">{{ currentSql.execStatus }}</a-tag></p>
            </div>
            <div class="progress-bar-detail" v-if="currentSql.execStatus === '执行中'">
              <p><strong>执行进度:</strong></p>
              <a-progress :percent="currentSql.execProgress || 0" :status="getProgressStatus(currentSql.execStatus)" />
              <p class="progress-info">预计剩余时间: {{ 100 - (currentSql.execProgress || 0) < 10 ? '小于1分钟' : '约' + Math.ceil((100 - (currentSql.execProgress || 0)) / 10) + '分钟' }}</p>
            </div>
          </div>
        </a-tab-pane>
        <a-tab-pane key="3" tab="变更指令">
          <div class="command-content">
            <a-alert type="info" show-icon>
              <template #message>GH-OST执行命令</template>
              <template #description>
                <div class="command-code">
                  <div class="command-title">gh-ost</div>
                  <div class="command-params">
                    <div v-for="(param, index) in formattedGhostCommand" :key="index" class="param-item">
                      <span class="param-name">{{ param.name }}</span>
                      <span class="param-value">{{ param.value }}</span>
                    </div>
                  </div>
                </div>
              </template>
            </a-alert>
          </div>
        </a-tab-pane>
      </a-tabs>
    </a-modal>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted, computed } from 'vue';
import { useRoute } from 'vue-router';
import { message, Modal } from 'ant-design-vue';

const route = useRoute();
const changeId = ref(route.params.id);

// 变更基本信息
const changeInfo = reactive({
  id: changeId.value,
  name: '用户表添加手机号字段',
  instanceName: 'master-db-01',
  instanceIp: '192.168.1.100',
  instancePort: '3306',
  database: 'user_center',
  tableName: 'users',
  creator: '张明阳',
  status: '执行中',
  createdAt: '2023-12-20 14:30:00',
  progress: 75,
  sql: 'ALTER TABLE users ADD COLUMN phone_number VARCHAR(20) COMMENT "用户手机号";'
});

// GH-OST检查项
const checkItems = reactive({
  accountPermission: true,
  binlogFormat: true,
  binlogFormatValue: 'ROW',
  primaryKey: true,
  foreignKey: true,
  triggers: false,
  diskSpace: true,
  diskSpaceAvailable: '25.6GB 可用',
  enableNotification: true,
  concurrentWriters: 4,
  batchSize: 100,
  maxLoad: 'Threads_running=25',
  ghostTableName: '_users_gho'
});

// 进度详情
const progressDetails = reactive({
  copiedRows: 7500000,
  totalRows: 10000000,
  copySpeed: 1200,
  eta: '约 35 分钟'
});

// SQL列表列定义
const sqlColumns = [
  {
    title: '序号',
    dataIndex: 'index',
    key: 'index',
    width: 60
  },
  {
    title: 'Schema',
    dataIndex: 'schema',
    key: 'schema',
    width: 120
  },
  {
    title: 'SQL语句',
    dataIndex: 'sql',
    key: 'sql',
    ellipsis: true
  },
  {
    title: '审核状态',
    dataIndex: 'auditStatus',
    key: 'auditStatus',
    width: 90
  },
  {
    title: '执行状态',
    dataIndex: 'execStatus',
    key: 'execStatus',
    width: 90
  },
  {
    title: '执行进度',
    key: 'execProgress',
    width: 120
  },
  {
    title: '操作',
    key: 'action',
    width: 60
  }
];

// SQL列表数据
const sqlList = ref([
  {
    key: '1',
    index: 1,
    schema: 'user_center',
    sql: 'ALTER TABLE users ADD COLUMN phone_number VARCHAR(20) COMMENT "用户手机号";',
    auditStatus: '通过',
    execStatus: '执行中',
    execProgress: 75
  },
  {
    key: '2',
    index: 2,
    schema: 'user_center',
    sql: 'ALTER TABLE user_profiles ADD COLUMN phone_verified TINYINT(1) DEFAULT 0 COMMENT "手机号验证状态";',
    auditStatus: '通过',
    execStatus: '排队中',
    execProgress: 0
  },
  {
    key: '3',
    index: 3,
    schema: 'user_center',
    sql: 'CREATE INDEX idx_phone ON users(phone_number);',
    auditStatus: '通过',
    execStatus: '排队中',
    execProgress: 0
  },
  {
    key: '4',
    index: 4,
    schema: 'user_center',
    sql: 'UPDATE users SET phone_verified = 1 WHERE id IN (SELECT user_id FROM verified_phones);',
    auditStatus: '通过',
    execStatus: '执行中',
    execProgress: 35
  },
  {
    key: '5',
    index: 5,
    schema: 'user_center',
    sql: 'ALTER TABLE verified_phones ADD CONSTRAINT fk_user_id FOREIGN KEY (user_id) REFERENCES users(id);',
    auditStatus: '警告',
    execStatus: '未执行',
    execProgress: 0
  }
]);

// 操作日志列定义
const logColumns = [
  {
    title: '时间',
    dataIndex: 'time',
    key: 'time',
    width: 180,
  },
  {
    title: '类型',
    dataIndex: 'type',
    key: 'type',
    width: 100,
  },
  {
    title: '内容',
    dataIndex: 'content',
    key: 'content',
  }
];

// 操作日志数据
const logData = ref([
  {
    key: '1',
    time: '2023-12-20 14:35:00',
    type: '信息',
    content: '开始执行 GH-OST 变更任务'
  },
  {
    key: '2',
    time: '2023-12-20 14:35:05',
    type: '信息',
    content: '创建临时表 _users_gho 成功'
  },
  {
    key: '3',
    time: '2023-12-20 14:35:10',
    type: '信息',
    content: '开始数据复制过程'
  },
  {
    key: '4',
    time: '2023-12-20 15:15:30',
    type: '警告',
    content: '复制速度下降，当前 800 行/秒'
  },
  {
    key: '5',
    time: '2023-12-20 15:20:45',
    type: '信息',
    content: '复制速度恢复，当前 1200 行/秒'
  }
]);

// 切换确认弹窗
const cutOverModalVisible = ref(false);

// 获取状态颜色
const getStatusColor = (status) => {
  const statusMap = {
    '待执行': 'blue',
    '执行中': 'processing',
    '已完成': 'success',
    '已暂停': 'warning',
    '已失败': 'error'
  };
  return statusMap[status] || 'default';
};

// 截断SQL语句
const truncateSql = (sql) => {
  return sql.length > 30 ? sql.substring(0, 30) + '...' : sql;
};

// 获取审核状态颜色
const getAuditStatusColor = (status) => {
  const colorMap = {
    '通过': 'success',
    '失败': 'error',
    '警告': 'warning',
    '待审核': 'processing'
  };
  return colorMap[status] || 'default';
};

// 获取执行状态颜色
const getExecStatusColor = (status) => {
  const colorMap = {
    '执行中': 'processing',
    '排队中': 'warning',
    '成功': 'success',
    '失败': 'error',
    '未执行': 'default'
  };
  return colorMap[status] || 'default';
};

// SQL详情弹窗
const sqlDetailVisible = ref(false);
const currentSql = ref({});
const activeTabKey = ref('1');

// GH-OST日志
const ghostLogs = ref([
  '[2025-03-26 19:30:00] INFO: Initiating GH-OST process',
  '[2025-03-26 19:30:02] INFO: Connecting to MySQL server at 127.0.0.1:3306',
  '[2025-03-26 19:30:05] INFO: Connected to MySQL server',
  '[2025-03-26 19:30:08] INFO: Checking server version compatibility',
  '[2025-03-26 19:30:10] INFO: Server version 5.7.32 is compatible',
  '[2025-03-26 19:30:12] INFO: Starting GH-OST process on user_center.users',
  '[2025-03-26 19:30:15] INFO: Connection validated on user_center.users',
  '[2025-03-26 19:30:18] INFO: Table validated on user_center.users',
  '[2025-03-26 19:30:20] INFO: Altering user_center.users',
  '[2025-03-26 19:30:22] INFO: Creating ghost table _user_center_users_gho',
  '[2025-03-26 19:30:24] INFO: Ghost table created successfully',
  '[2025-03-26 19:30:25] INFO: Row copy in progress: 10%',
  '[2025-03-26 19:30:28] INFO: Row copy in progress: 15%',
  '[2025-03-26 19:30:30] INFO: Row copy in progress: 20%',
  '[2025-03-26 19:30:32] INFO: Row copy in progress: 25%',
  '[2025-03-26 19:30:35] INFO: Row copy in progress: 30%',
  '[2025-03-26 19:30:38] INFO: Row copy in progress: 35%',
  '[2025-03-26 19:30:40] INFO: Row copy in progress: 40%',
  '[2025-03-26 19:30:42] INFO: Row copy in progress: 45%',
  '[2025-03-26 19:30:45] INFO: Row copy in progress: 50%',
  '[2025-03-26 19:30:48] INFO: Row copy in progress: 55%',
  '[2025-03-26 19:30:50] INFO: Row copy in progress: 60%',
  '[2025-03-26 19:30:52] INFO: Row copy in progress: 65%',
  '[2025-03-26 19:30:55] INFO: Row copy in progress: 70%',
  '[2025-03-26 19:30:58] INFO: Row copy in progress: 75%',
  '[2025-03-26 19:31:00] INFO: Row copy in progress: 80%',
  '[2025-03-26 19:31:02] INFO: Row copy in progress: 85%',
  '[2025-03-26 19:31:05] INFO: Row copy in progress: 90%',
  '[2025-03-26 19:31:08] INFO: Row copy in progress: 95%',
  '[2025-03-26 19:31:10] INFO: Row copy in progress: 100%',
  '[2025-03-26 19:31:12] INFO: Row copy completed',
  '[2025-03-26 19:31:15] INFO: Preparing for cut-over',
  '[2025-03-26 19:31:18] INFO: Cut-over preparation completed',
  '[2025-03-26 19:31:20] INFO: Locking tables for cut-over',
  '[2025-03-26 19:31:22] INFO: Tables locked',
  '[2025-03-26 19:31:25] INFO: Swapping tables',
  '[2025-03-26 19:31:28] INFO: Tables swapped',
  '[2025-03-26 19:31:30] INFO: Dropping old table',
  '[2025-03-26 19:31:32] INFO: Old table dropped',
  '[2025-03-26 19:31:35] INFO: Releasing table locks',
  '[2025-03-26 19:31:38] INFO: Table locks released',
  '[2025-03-26 19:31:40] INFO: GH-OST operation completed successfully'
]);

// 变更指令
const ghostCommand = ref('gh-ost --user=dbadmin --password=******** --host=127.0.0.1 --port=3306 --database=user_center --table=users --alter="ADD COLUMN phone_number VARCHAR(20) COMMENT \"用户手机号\"" --allow-on-master --execute');

// 格式化GH-OST命令
const formattedGhostCommand = computed(() => {
  const command = ghostCommand.value;
  const parts = command.split(' --');
  
  const result = [];
  // 处理第一部分（gh-ost 命令本身）
  if (parts.length > 0) {
    const firstPart = parts[0].split(' ');
    // 命令名称已在模板中单独显示，这里只处理第一个参数
    if (firstPart.length > 1) {
      result.push({
        name: firstPart[1].replace('--', ''),
        value: firstPart[2] || ''
      });
    }
    
    // 处理其余参数
    for (let i = 1; i < parts.length; i++) {
      const paramParts = parts[i].split('=');
      const paramName = paramParts[0];
      const paramValue = paramParts.length > 1 ? paramParts.slice(1).join('=') : '';
      
      result.push({
        name: paramName,
        value: paramValue
      });
    }
  }
  
  return result;
});

// 查看SQL详情
const viewSqlDetail = (record) => {
  console.log('查看SQL详情:', record);
  currentSql.value = record;
  // 设置默认页签为GH-OST日志
  activeTabKey.value = '1';
  sqlDetailVisible.value = true;
};

// 关闭弹窗
const closeSqlDetail = () => {
  sqlDetailVisible.value = false;
};

// 切换页签
const changeTab = (key) => {
  activeTabKey.value = key;
};

// 获取日志类型颜色
const getLogTypeColor = (type) => {
  const typeMap = {
    '信息': 'blue',
    '警告': 'warning',
    '错误': 'error',
    '成功': 'success'
  };
  return typeMap[type] || 'default';
};

// 获取进度状态
const getProgressStatus = (status) => {
  if (status === '成功') return 'success';
  if (status === '失败') return 'exception';
  if (status === '排队中' || status === '未执行') return 'normal';
  return 'active';
};

// 获取变更进度状态
const getChangeProgressStatus = () => {
  if (changeInfo.status === '已完成') return 'success';
  if (changeInfo.status === '已失败') return 'exception';
  if (changeInfo.status === '已暂停') return 'normal';
  return 'active';
};

// 格式化数字
const formatNumber = (num) => {
  return num.toString().replace(/\B(?=(\d{3})+(?!\d))/g, ",");
};

// 修改参数弹窗
const editParamsVisible = ref(false);
const ghostParams = reactive({
  concurrent: 5,
  chunkSize: 1000,
  maxLoad: 70,
  tmpTableLocation: 'original',
  ghostSchema: '',
  cutoverType: 'auto',
  extraParams: '--allow-on-master\n--assume-rbr\n--exact-rowcount'
});

// 显示修改参数弹窗
const showEditParams = () => {
  editParamsVisible.value = true;
};

// 保存参数
const saveParams = () => {
  // 构建新的GH-OST命令
  const baseCommand = 'gh-ost --user=dbadmin --password=******** --host=127.0.0.1 --port=3306';
  const dbParams = `--database=${changeInfo.schema} --table=${changeInfo.tableName}`;
  const alterCommand = `--alter="${changeInfo.alterSql}"`;
  
  // 添加用户设置的参数
  const concurrentParam = `--concurrent=${ghostParams.concurrent}`;
  const chunkSizeParam = `--chunk-size=${ghostParams.chunkSize}`;
  const maxLoadParam = `--max-load=Threads_running=${ghostParams.maxLoad}`;
  
  // 处理临时表位置
  let schemaParam = '';
  if (ghostParams.tmpTableLocation === 'ghost' && ghostParams.ghostSchema) {
    schemaParam = `--ghost-schema=${ghostParams.ghostSchema}`;
  }
  
  // 处理切换策略
  const cutoverParam = ghostParams.cutoverType === 'manual' ? '--postpone-cut-over-flag-file=/tmp/ghost.postpone.flag' : '';
  
  // 处理额外参数
  const extraParams = ghostParams.extraParams
    .split('\n')
    .filter(line => line.trim() !== '')
    .join(' ');
  
  // 组合最终命令
  const finalCommand = [
    baseCommand,
    dbParams,
    alterCommand,
    concurrentParam,
    chunkSizeParam,
    maxLoadParam,
    schemaParam,
    cutoverParam,
    extraParams,
    '--execute'
  ].filter(part => part !== '').join(' ');
  
  // 更新命令
  ghostCommand.value = finalCommand;
  
  message.success('参数修改成功');
  editParamsVisible.value = false;
};

// 立即执行所有SQL
const executeAllSql = () => {
  // 确认弹窗
  Modal.confirm({
    title: '确认执行',
    content: '确定要立即执行所有SQL吗？这将会开始数据库变更操作。',
    okText: '确认',
    cancelText: '取消',
    onOk() {
      // 将所有SQL状态改为执行中或排队中
      sqlList.forEach((sql, index) => {
        if (index === 0) {
          sql.execStatus = '执行中';
          sql.execProgress = 5; // 初始进度
        } else {
          sql.execStatus = '排队中';
        }
      });
      
      // 更新变更状态
      changeInfo.status = '执行中';
      changeInfo.progress = 5;
      
      // 模拟执行进度更新
      simulateExecution();
      
      message.success('已开始执行变更');
    }
  });
};

// 模拟执行进度
const simulateExecution = () => {
  let currentSqlIndex = 0;
  
  const updateProgress = () => {
    if (currentSqlIndex >= sqlList.length) return;
    
    const currentSql = sqlList[currentSqlIndex];
    if (currentSql.execProgress < 100) {
      // 更新当前执行的SQL进度
      currentSql.execProgress += Math.floor(Math.random() * 5) + 1;
      if (currentSql.execProgress >= 100) {
        currentSql.execProgress = 100;
        currentSql.execStatus = '成功';
        
        // 移动到下一个SQL
        currentSqlIndex++;
        if (currentSqlIndex < sqlList.length) {
          sqlList[currentSqlIndex].execStatus = '执行中';
          sqlList[currentSqlIndex].execProgress = 5;
        }
      }
      
      // 更新总体进度
      const totalProgress = sqlList.reduce((sum, sql) => sum + (sql.execProgress || 0), 0) / sqlList.length;
      changeInfo.progress = Math.floor(totalProgress);
      
      // 继续更新
      setTimeout(updateProgress, 1000);
    }
  };
  
  // 开始更新
  updateProgress();
};

// 开始执行
const startExecution = () => {
  changeInfo.status = '执行中';
  changeInfo.progress = 0;
  // 这里应该调用后端API开始执行GH-OST任务
  addLog('信息', '开始执行 GH-OST 变更任务');
};

// 暂停执行
const pauseExecution = () => {
  changeInfo.status = '已暂停';
  // 这里应该调用后端API暂停GH-OST任务
  addLog('信息', '暂停执行 GH-OST 变更任务');
};

// 继续执行
const resumeExecution = () => {
  changeInfo.status = '执行中';
  // 这里应该调用后端API继续执行GH-OST任务
  addLog('信息', '继续执行 GH-OST 变更任务');
};

// 切换操作
const cutOver = () => {
  cutOverModalVisible.value = true;
};

// 确认切换
const confirmCutOver = () => {
  // 这里应该调用后端API执行最终的表切换
  addLog('信息', '执行表切换操作');
  setTimeout(() => {
    changeInfo.status = '已完成';
    changeInfo.progress = 100;
    addLog('成功', 'GH-OST 变更任务完成，表切换成功');
  }, 2000);
  cutOverModalVisible.value = false;
};

// 刷新日志
const refreshLogs = () => {
  // 这里应该调用后端API获取最新的操作日志
  console.log('刷新日志');
};

// 添加日志
const addLog = (type, content) => {
  const now = new Date();
  const timeStr = now.toLocaleString('zh-CN', { hour12: false });
  logData.value.unshift({
    key: Date.now().toString(),
    time: timeStr,
    type: type,
    content: content
  });
};

// 页面加载时获取数据
onMounted(() => {
  // 这里应该调用后端API获取变更详情
  console.log('加载变更详情:', changeId.value);
  // 模拟数据已加载
});
</script>

<style scoped>
.ghost-change-detail-container {
  background-color: #fff;
  padding: 24px;
  border-radius: 4px;
}

.detail-header {
  margin-bottom: 24px;
  border-bottom: 1px solid #f0f0f0;
  padding-bottom: 16px;
}

.main-content {
  display: flex;
  gap: 24px;
  margin-bottom: 24px;
}

.basic-info-section, .ghost-config-section {
  flex: 1;
  background-color: #fafafa;
  border-radius: 4px;
  padding: 16px;
}

.section-title {
  font-size: 16px;
  font-weight: 500;
  margin-bottom: 16px;
  color: #1890ff;
  border-bottom: 1px solid #f0f0f0;
  padding-bottom: 8px;
}

.info-row, .config-row {
  margin-bottom: 12px;
}

.info-item, .config-item {
  display: flex;
}

.info-label, .config-label {
  width: 100px;
  color: #666;
}

.info-value, .config-value {
  flex: 1;
  word-break: break-all;
}

.sql-section {
  margin-bottom: 24px;
  background-color: #fafafa;
  border-radius: 4px;
  padding: 16px;
}

.sql-code {
  background-color: #f5f5f5;
  padding: 12px;
  border-radius: 4px;
  font-family: 'Courier New', Courier, monospace;
  overflow-x: auto;
}

.progress-section, .log-section {
  margin-bottom: 24px;
  background-color: #fafafa;
  border-radius: 4px;
  padding: 16px;
}

.section-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 16px;
  border-bottom: 1px solid #f0f0f0;
  padding-bottom: 8px;
}

.section-header h3 {
  margin: 0;
  font-size: 16px;
  color: #1890ff;
}

.progress-details {
  display: flex;
  flex-wrap: wrap;
  margin-top: 16px;
}

.progress-item {
  flex: 1;
  min-width: 150px;
  margin-bottom: 12px;
}

.progress-label {
  color: #666;
  margin-bottom: 4px;
}

.progress-value {
  font-weight: 500;
}

.warning-text {
  color: #ff4d4f;
  font-weight: 500;
}

.button-group {
  display: flex;
  gap: 8px;
}

.single-line-row td {
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

/* SQL详情弹窗样式 */
.ghost-log-content {
  max-height: 400px;
  overflow-y: scroll;
  background-color: #f5f5f5;
  padding: 12px;
  border-radius: 4px;
  border: 1px solid #e8e8e8;
}

.log-item {
  font-family: monospace;
  padding: 4px 0;
  border-bottom: 1px dashed #e8e8e8;
}

.progress-detail {
  padding: 16px;
}

.sql-info {
  margin-bottom: 20px;
}

.sql-info p {
  margin-bottom: 10px;
}

.progress-bar-detail {
  margin-top: 24px;
}

.progress-info {
  margin-top: 10px;
  color: #666;
  font-size: 13px;
}

.command-content {
  padding: 16px;
}

.command-code {
  margin-top: 10px;
  background-color: #f5f5f5;
  padding: 12px;
  border-radius: 4px;
  overflow-x: auto;
}

.command-code pre {
  font-family: monospace;
  margin: 0;
  white-space: pre-wrap;
  word-break: break-all;
}

.command-title {
  font-family: monospace;
  font-weight: bold;
  font-size: 16px;
  color: #1890ff;
  margin-bottom: 10px;
  padding-bottom: 8px;
  border-bottom: 1px solid #e8e8e8;
}

.command-params {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.param-item {
  display: flex;
  font-family: monospace;
}

.param-name {
  color: #722ed1;
  min-width: 120px;
  padding-right: 10px;
}

.param-name::before {
  content: '--';
}

.param-value {
  color: #333;
  flex: 1;
}
</style>

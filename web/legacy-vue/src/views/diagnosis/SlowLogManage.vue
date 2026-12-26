<template>
  <div class="slow-log-manage-container">
    <div class="page-header">
      <h2>慢日志管理</h2>
      <div class="header-actions">
        <a-button type="primary" @click="refreshData">
          <reload-outlined /> 刷新数据
        </a-button>
      </div>
    </div>

    <a-card class="table-card">
      <div class="table-toolbar">
        <div class="search-area">
          <a-select
            v-model:value="searchType"
            style="width: 85px"
            :options="[
              { value: 'sql', label: 'SQL文本' },
              { value: 'user', label: '用户名' },
              { value: 'db', label: '数据库' }
            ]"
          ></a-select>
          <a-input-search
            v-model:value="searchKeyword"
            placeholder="请输入搜索内容"
            style="width: 250px"
            @search="handleSearch"
            allow-clear
          />
        </div>
        <div class="filter-area">
          <a-select
            v-model:value="instanceFilter"
            style="width: 180px"
            placeholder="选择数据库实例"
            @change="handleInstanceFilterChange"
            allow-clear
          >
            <a-select-option v-for="instance in instanceOptions" :key="instance.id" :value="instance.id">
              {{ instance.name }}
            </a-select-option>
          </a-select>
          <a-date-picker
            v-model:value="dateRange"
            type="daterange"
            style="width: 220px"
            @change="handleDateRangeChange"
          />
        </div>
      </div>

      <a-table
        :columns="columns"
        :data-source="slowLogList"
        :loading="loading"
        :pagination="pagination"
        @change="handleTableChange"
        row-key="id"
      >
        <template #bodyCell="{ column, record }">
          <template v-if="column.key === 'queryTime'">
            <span :class="getQueryTimeClass(record.queryTime)">{{ record.queryTime }}s</span>
          </template>
          <template v-else-if="column.key === 'sql'">
            <div class="sql-snippet">{{ truncateSql(record.sql) }}</div>
          </template>
          <template v-else-if="column.key === 'action'">
            <a-space>
              <a-button type="link" size="small" @click="showDetailModal(record)">查看详情</a-button>
              <a-button type="link" size="small" @click="showOptimizeModal(record)">优化建议</a-button>
            </a-space>
          </template>
        </template>
      </a-table>
    </a-card>

    <!-- 慢日志详情弹窗 -->
    <a-modal
      v-model:visible="detailModalVisible"
      title="慢日志详情"
      width="800px"
      @cancel="handleDetailModalCancel"
      :footer="null"
    >
      <div v-if="currentLog" class="log-detail">
        <a-descriptions bordered :column="2">
          <a-descriptions-item label="数据库实例">{{ currentLog.instance }}</a-descriptions-item>
          <a-descriptions-item label="数据库">{{ currentLog.db }}</a-descriptions-item>
          <a-descriptions-item label="用户">{{ currentLog.user }}</a-descriptions-item>
          <a-descriptions-item label="主机">{{ currentLog.host }}</a-descriptions-item>
          <a-descriptions-item label="执行时间">{{ currentLog.queryTime }}s</a-descriptions-item>
          <a-descriptions-item label="锁定时间">{{ currentLog.lockTime }}s</a-descriptions-item>
          <a-descriptions-item label="发生时间" :span="2">{{ currentLog.timestamp }}</a-descriptions-item>
        </a-descriptions>
        
        <div class="log-sql">
          <h4>SQL语句</h4>
          <pre>{{ currentLog.sql }}</pre>
        </div>
        
        <div class="log-explain" v-if="currentLog.explainPlan">
          <h4>执行计划</h4>
          <a-table :columns="explainColumns" :dataSource="currentLog.explainPlan" size="small" />
        </div>
      </div>
    </a-modal>

    <!-- 优化建议弹窗 -->
    <a-modal
      v-model:visible="optimizeModalVisible"
      title="SQL优化建议"
      width="800px"
      @cancel="handleOptimizeModalCancel"
      :footer="null"
    >
      <div v-if="optimizeSuggestions.length" class="optimize-suggestions">
        <a-timeline>
          <a-timeline-item v-for="(item, index) in optimizeSuggestions" :key="index">
            <div class="suggestion-item">
              <h4>{{ item.title }}</h4>
              <p>{{ item.description }}</p>
              <div class="suggestion-sql" v-if="item.optimizedSql">
                <h5>优化后SQL</h5>
                <pre>{{ item.optimizedSql }}</pre>
              </div>
            </div>
          </a-timeline-item>
        </a-timeline>
      </div>
      <a-empty v-else description="暂无优化建议" />
    </a-modal>
  </div>
</template>

<script>
import { ref, reactive, onMounted } from 'vue';
import { listSlowLogs, getSlowLogDetail, getSlowLogOptimizeSuggestions } from '../../api/diagnosis';

export default {
  setup() {
    const searchType = ref('sql');
    const searchKeyword = ref('');
    const instanceFilter = ref(null);
    const dateRange = ref(null);
    const slowLogList = ref([]);
    const loading = ref(false);
    const pagination = reactive({
      current: 1,
      pageSize: 10,
      total: 0
    });
    
    const instanceOptions = ref([]);
    const detailModalVisible = ref(false);
    const currentLog = ref(null);
    
    const optimizeModalVisible = ref(false);
    const optimizeSuggestions = ref([]);
    
    const columns = [
      {
        title: '发生时间',
        dataIndex: 'timestamp',
        key: 'timestamp',
        sorter: true,
        width: 180
      },
      {
        title: '数据库',
        dataIndex: 'db',
        key: 'db',
        width: 120
      },
      {
        title: '用户',
        dataIndex: 'user',
        key: 'user',
        width: 100
      },
      {
        title: '执行时间',
        dataIndex: 'queryTime',
        key: 'queryTime',
        sorter: true,
        width: 100
      },
      {
        title: 'SQL语句',
        dataIndex: 'sql',
        key: 'sql',
        ellipsis: true
      },
      {
        title: '操作',
        key: 'action',
        width: 150,
        fixed: 'right'
      }
    ];
    
    const explainColumns = [
      {
        title: 'id',
        dataIndex: 'id',
        key: 'id',
        width: 60
      },
      {
        title: 'select_type',
        dataIndex: 'select_type',
        key: 'select_type',
        width: 120
      },
      {
        title: 'table',
        dataIndex: 'table',
        key: 'table',
        width: 100
      },
      {
        title: 'type',
        dataIndex: 'type',
        key: 'type',
        width: 80
      },
      {
        title: 'key',
        dataIndex: 'key',
        key: 'key',
        width: 100
      },
      {
        title: 'rows',
        dataIndex: 'rows',
        key: 'rows',
        width: 80
      },
      {
        title: 'Extra',
        dataIndex: 'Extra',
        key: 'Extra'
      }
    ];
    
    // 根据查询时间获取样式类名
    const getQueryTimeClass = (time) => {
      if (time > 10) return 'query-time-danger';
      if (time > 3) return 'query-time-warning';
      return 'query-time-normal';
    };
    
    // 截断SQL文本
    const truncateSql = (sql) => {
      if (!sql) return '';
      return sql.length > 80 ? `${sql.substring(0, 80)}...` : sql;
    };
    
    // 加载慢日志列表
    const loadSlowLogs = () => {
      loading.value = true;
      const params = {
        page: pagination.current,
        pageSize: pagination.pageSize,
        searchType: searchType.value,
        keyword: searchKeyword.value,
        instanceId: instanceFilter.value,
        startTime: dateRange.value ? dateRange.value[0] : null,
        endTime: dateRange.value ? dateRange.value[1] : null
      };
      
      listSlowLogs(params)
        .then(res => {
          slowLogList.value = res.data;
          pagination.total = res.total;
        })
        .finally(() => {
          loading.value = false;
        });
    };
    
    // 刷新数据
    const refreshData = () => {
      loadSlowLogs();
    };
    
    // 搜索
    const handleSearch = () => {
      pagination.current = 1;
      loadSlowLogs();
    };
    
    // 实例过滤变化
    const handleInstanceFilterChange = () => {
      pagination.current = 1;
      loadSlowLogs();
    };
    
    // 日期范围变化
    const handleDateRangeChange = () => {
      pagination.current = 1;
      loadSlowLogs();
    };
    
    // 表格变化
    const handleTableChange = (pag, filters, sorter) => {
      pagination.current = pag.current;
      pagination.pageSize = pag.pageSize;
      loadSlowLogs();
    };
    
    // 查看详情
    const showDetailModal = (record) => {
      currentLog.value = record;
      detailModalVisible.value = true;
      
      // 加载详细信息
      getSlowLogDetail(record.id)
        .then(res => {
          currentLog.value = { ...record, ...res };
        });
    };
    
    // 关闭详情弹窗
    const handleDetailModalCancel = () => {
      detailModalVisible.value = false;
    };
    
    // 显示优化建议
    const showOptimizeModal = (record) => {
      optimizeModalVisible.value = true;
      optimizeSuggestions.value = [];
      
      // 获取优化建议
      getSlowLogOptimizeSuggestions(record.id)
        .then(res => {
          optimizeSuggestions.value = res || [];
        });
    };
    
    // 关闭优化建议弹窗
    const handleOptimizeModalCancel = () => {
      optimizeModalVisible.value = false;
    };
    
    onMounted(() => {
      loadSlowLogs();
      // 加载实例选项
      // loadInstanceOptions();
    });
    
    return {
      searchType,
      searchKeyword,
      instanceFilter,
      dateRange,
      slowLogList,
      loading,
      pagination,
      instanceOptions,
      columns,
      explainColumns,
      detailModalVisible,
      currentLog,
      optimizeModalVisible,
      optimizeSuggestions,
      getQueryTimeClass,
      truncateSql,
      refreshData,
      handleSearch,
      handleInstanceFilterChange,
      handleDateRangeChange,
      handleTableChange,
      showDetailModal,
      handleDetailModalCancel,
      showOptimizeModal,
      handleOptimizeModalCancel
    };
  }
};
</script>

<style scoped>
.slow-log-manage-container {
  padding: 16px;
}

.page-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 16px;
}

.page-header h2 {
  margin-bottom: 0;
  font-size: 18px;
  font-weight: 500;
}

.table-card {
  border-radius: 4px;
  box-shadow: 0 1px 2px rgba(0, 0, 0, 0.05);
}

.table-toolbar {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 16px;
  padding: 8px;
  background-color: #f9fafb;
  border-radius: 4px;
}

.search-area {
  display: flex;
  align-items: center;
}

.search-area :deep(.ant-select) {
  border-top-right-radius: 0;
  border-bottom-right-radius: 0;
}

.search-area :deep(.ant-select-selector) {
  border-right: none !important;
}

.search-area :deep(.ant-input-search) {
  width: 250px;
}

.search-area :deep(.ant-input) {
  border-top-left-radius: 0;
  border-bottom-left-radius: 0;
}

.filter-area {
  display: flex;
  align-items: center;
  gap: 8px;
}

:deep(.ant-btn) {
  height: 32px;
  padding: 0 12px;
  font-size: 14px;
}

:deep(.ant-table-thead > tr > th) {
  padding: 10px 16px;
  background-color: #fafafa;
}

:deep(.ant-table-tbody > tr > td) {
  padding: 10px 16px;
}

.query-time-normal {
  color: #52c41a;
}

.query-time-warning {
  color: #faad14;
}

.query-time-danger {
  color: #f5222d;
}

.log-detail {
  margin-top: 16px;
}

.log-sql {
  margin-top: 16px;
}

.log-sql pre {
  background-color: #f5f5f5;
  padding: 12px;
  border-radius: 4px;
  max-height: 200px;
  overflow: auto;
}

.log-explain {
  margin-top: 16px;
}

.optimize-suggestions {
  padding: 8px 0;
}

.suggestion-item {
  margin-bottom: 8px;
}

.suggestion-item h4 {
  margin-bottom: 8px;
  font-weight: 500;
}

.suggestion-sql {
  margin-top: 8px;
}

.suggestion-sql pre {
  background-color: #f5f5f5;
  padding: 12px;
  border-radius: 4px;
  max-height: 150px;
  overflow: auto;
}

.sql-snippet {
  color: #555;
  font-family: monospace;
}
</style>

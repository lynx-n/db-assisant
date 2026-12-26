<template>
  <div class="space-manage-container">
    <div class="page-header">
      <h2>空间管理</h2>
      <div class="header-actions">
        <a-button type="primary" @click="refreshData">
          <reload-outlined /> 刷新数据
        </a-button>
      </div>
    </div>

    <a-card class="table-card">
      <div class="table-toolbar">
        <div class="search-area">
          <a-input-search
            v-model:value="searchKeyword"
            placeholder="请输入数据库名或表名搜索"
            style="width: 300px"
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
          <a-select
            v-model:value="spaceFilter"
            style="width: 120px"
            placeholder="空间类型"
            @change="handleSpaceFilterChange"
            allow-clear
          >
            <a-select-option value="database">数据库</a-select-option>
            <a-select-option value="table">数据表</a-select-option>
            <a-select-option value="index">索引</a-select-option>
          </a-select>
        </div>
      </div>

      <a-table
        :columns="columns"
        :data-source="spaceDataList"
        :loading="loading"
        :pagination="pagination"
        @change="handleTableChange"
        row-key="id"
      >
        <template #bodyCell="{ column, record }">
          <template v-if="column.key === 'usedPercent'">
            <a-progress :percent="record.usedPercent" size="small" :status="getProgressStatus(record.usedPercent)" />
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

    <!-- 空间详情弹窗 -->
    <a-modal
      v-model:visible="detailModalVisible"
      title="空间详情"
      width="800px"
      @cancel="handleDetailModalCancel"
      :footer="null"
    >
      <div v-if="currentSpace" class="space-detail">
        <a-tabs>
          <a-tab-pane key="basic" tab="基本信息">
            <a-descriptions bordered :column="2">
              <a-descriptions-item label="名称">{{ currentSpace.name }}</a-descriptions-item>
              <a-descriptions-item label="类型">{{ currentSpace.type }}</a-descriptions-item>
              <a-descriptions-item label="总大小">{{ currentSpace.totalSize }}</a-descriptions-item>
              <a-descriptions-item label="已用大小">{{ currentSpace.usedSize }}</a-descriptions-item>
              <a-descriptions-item label="使用率">{{ currentSpace.usedPercent }}%</a-descriptions-item>
              <a-descriptions-item label="创建时间">{{ currentSpace.createTime }}</a-descriptions-item>
              <a-descriptions-item label="引擎" v-if="currentSpace.engine">{{ currentSpace.engine }}</a-descriptions-item>
              <a-descriptions-item label="字符集" v-if="currentSpace.charset">{{ currentSpace.charset }}</a-descriptions-item>
            </a-descriptions>
          </a-tab-pane>
          <a-tab-pane key="trend" tab="增长趋势">
            <div class="space-chart">
              <a-empty v-if="!spaceChartData.length" description="暂无数据" />
              <!-- 这里可以添加图表组件 -->
            </div>
          </a-tab-pane>
        </a-tabs>
      </div>
    </a-modal>

    <!-- 优化建议弹窗 -->
    <a-modal
      v-model:visible="optimizeModalVisible"
      title="空间优化建议"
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
              <div class="suggestion-sql" v-if="item.sql">
                <pre>{{ item.sql }}</pre>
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
import { listSpaceData, getSpaceDetail, getSpaceOptimizeSuggestions } from '../../api/diagnosis';

export default {
  setup() {
    const searchKeyword = ref('');
    const instanceFilter = ref(null);
    const spaceFilter = ref(null);
    const spaceDataList = ref([]);
    const loading = ref(false);
    const pagination = reactive({
      current: 1,
      pageSize: 10,
      total: 0
    });
    
    const instanceOptions = ref([]);
    const detailModalVisible = ref(false);
    const currentSpace = ref(null);
    const spaceChartData = ref([]);
    
    const optimizeModalVisible = ref(false);
    const optimizeSuggestions = ref([]);
    
    const columns = [
      {
        title: '名称',
        dataIndex: 'name',
        key: 'name',
        sorter: true
      },
      {
        title: '类型',
        dataIndex: 'type',
        key: 'type'
      },
      {
        title: '总大小',
        dataIndex: 'totalSize',
        key: 'totalSize',
        sorter: true
      },
      {
        title: '已用大小',
        dataIndex: 'usedSize',
        key: 'usedSize',
        sorter: true
      },
      {
        title: '使用率',
        dataIndex: 'usedPercent',
        key: 'usedPercent',
        sorter: true
      },
      {
        title: '引擎',
        dataIndex: 'engine',
        key: 'engine'
      },
      {
        title: '创建时间',
        dataIndex: 'createTime',
        key: 'createTime',
        sorter: true
      },
      {
        title: '操作',
        key: 'action'
      }
    ];
    
    // 获取进度条状态
    const getProgressStatus = (percent) => {
      if (percent > 90) return 'exception';
      if (percent > 70) return 'warning';
      return 'normal';
    };
    
    // 加载空间数据列表
    const loadSpaceData = () => {
      loading.value = true;
      const params = {
        page: pagination.current,
        pageSize: pagination.pageSize,
        keyword: searchKeyword.value,
        instanceId: instanceFilter.value,
        spaceType: spaceFilter.value
      };
      
      listSpaceData(params)
        .then(res => {
          spaceDataList.value = res.data;
          pagination.total = res.total;
        })
        .finally(() => {
          loading.value = false;
        });
    };
    
    // 刷新数据
    const refreshData = () => {
      loadSpaceData();
    };
    
    // 搜索
    const handleSearch = () => {
      pagination.current = 1;
      loadSpaceData();
    };
    
    // 实例过滤变化
    const handleInstanceFilterChange = () => {
      pagination.current = 1;
      loadSpaceData();
    };
    
    // 空间类型过滤变化
    const handleSpaceFilterChange = () => {
      pagination.current = 1;
      loadSpaceData();
    };
    
    // 表格变化
    const handleTableChange = (pag, filters, sorter) => {
      pagination.current = pag.current;
      pagination.pageSize = pag.pageSize;
      loadSpaceData();
    };
    
    // 查看详情
    const showDetailModal = (record) => {
      currentSpace.value = record;
      detailModalVisible.value = true;
      
      // 加载详细信息
      getSpaceDetail(record.id)
        .then(res => {
          currentSpace.value = { ...record, ...res };
          spaceChartData.value = res.trendData || [];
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
      getSpaceOptimizeSuggestions(record.id)
        .then(res => {
          optimizeSuggestions.value = res || [];
        });
    };
    
    // 关闭优化建议弹窗
    const handleOptimizeModalCancel = () => {
      optimizeModalVisible.value = false;
    };
    
    onMounted(() => {
      loadSpaceData();
      // 加载实例选项
      // loadInstanceOptions();
    });
    
    return {
      searchKeyword,
      instanceFilter,
      spaceFilter,
      spaceDataList,
      loading,
      pagination,
      instanceOptions,
      columns,
      detailModalVisible,
      currentSpace,
      spaceChartData,
      optimizeModalVisible,
      optimizeSuggestions,
      getProgressStatus,
      refreshData,
      handleSearch,
      handleInstanceFilterChange,
      handleSpaceFilterChange,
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
.space-manage-container {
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

.space-detail {
  margin-top: 16px;
}

.space-chart {
  height: 300px;
  margin: 16px 0;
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
</style>

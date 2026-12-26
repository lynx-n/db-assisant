<template>
  <div class="query-history-container">
    <!-- 顶部控制栏 -->
    <div class="history-toolbar">
      <!-- 数据操作工具栏 -->
      <div class="data-controls">
        <!-- 分页控制器 -->
        <div class="pagination-controls">
          <a-button size="small" :disabled="currentPage === 1" @click="prevPage">
            ← 上一页
          </a-button>
          <span class="page-info">{{ currentPage }}/{{ totalPages }}</span>
          <a-button size="small" :disabled="currentPage === totalPages" @click="nextPage">
            下一页 →
          </a-button>
          <a-select v-model:value="pageSize" size="small" style="width: 120px; margin-left: 8px;">
            <a-select-option :value="10">每页 10 条</a-select-option>
            <a-select-option :value="20">每页 20 条</a-select-option>
            <a-select-option :value="50">每页 50 条</a-select-option>
            <a-select-option :value="100">每页 100 条</a-select-option>
          </a-select>
        </div>

        <!-- 数据操作按钮 -->
        <div class="action-buttons">
          <a-button size="small" @click="refreshHistory" style="margin-left: 8px;">
            <SyncOutlined /> 刷新
          </a-button>
          <a-button size="small" @click="clearHistory" style="margin-left: 8px;">
            <DeleteOutlined /> 清空历史
          </a-button>
        </div>
      </div>
    </div>

    <!-- 历史记录展示区 -->
    <div class="history-display-area">
      <a-table
        :data-source="currentData"
        :columns="historyColumns"
        :pagination="false"
        :scroll="{ x: 'max-content', y: 'calc(100vh - 200px)' }"
        bordered
        size="small"
        @change="onTableChange"
      >
        <template #headerCell="{ column }">
          <div class="smart-header" @click="handleColumnSort(column)">
            <span class="column-title">{{ column.title }}</span>
            <span class="sort-indicator" v-if="column.key === sortKey">
              <CaretUpOutlined v-if="sortOrder === 'ascend'" />
              <CaretDownOutlined v-else-if="sortOrder === 'descend'" />
            </span>
          </div>
        </template>

        <template #bodyCell="{ column, text, record }">
          <div v-if="column.key === 'action'" class="action-cell">
            <a-space size="mini" style="display: flex; justify-content: center; gap: 2px;">
              <a-button type="link" size="small" @click="useHistoryRecord(record)" class="action-btn">
                使用
              </a-button>
              <a-divider type="vertical" style="margin: 0; height: 12px" />
              <a-button type="link" size="small" @click="copyHistorySQL(record.sql)" class="action-btn">
                复制
              </a-button>
            </a-space>
          </div>
          <div v-else-if="column.key === 'status'" class="status-cell">
            <a-tag :color="getStatusColor(text)">
              {{ getStatusText(text) }}
            </a-tag>
          </div>
          <div v-else-if="column.key === 'sql' || column.key === 'result'" class="long-text-cell">
            <div class="history-cell-content" :title="text" style="overflow: hidden; text-overflow: ellipsis; white-space: nowrap;">
              {{ text }}
            </div>
          </div>
          <div v-else-if="column.key === 'executeTime' && text">
            {{ parseFloat(text).toFixed(6) }}s
          </div>
          <div v-else>
            {{ text }}
          </div>
        </template>
      </a-table>

      <!-- 右键菜单 -->
      <a-dropdown :trigger="['contextmenu']" v-model:visible="contextMenuVisible" :style="{ left: contextMenuX + 'px', top: contextMenuY + 'px' }">
        <template #overlay>
          <a-menu>
            <a-menu-item @click="useSelectedHistory">使用此记录</a-menu-item>
            <a-menu-item @click="copySelectedSQL">复制SQL</a-menu-item>
            <a-menu-item @click="deleteSelectedHistory">删除记录</a-menu-item>
          </a-menu>
        </template>
        <div style="position: absolute; z-index: 999;" />
      </a-dropdown>
    </div>
  </div>
</template>

<script>
import { ref, computed, watch, onMounted } from 'vue';
import { SyncOutlined, DeleteOutlined, CaretUpOutlined, CaretDownOutlined } from '@ant-design/icons-vue';

export default {
  name: 'QueryHistoryTab',
  props: {
    // 历史记录数据
    historyData: {
      type: Array,
      default: () => []
    },
    // 列定义
    historyColumns: {
      type: Array,
      default: () => []
    }
  },
  setup(props, { emit }) {
    // 分页相关
    const currentPage = ref(1);
    const pageSize = ref(10);
    const totalItems = computed(() => props.historyData.length);
    const totalPages = computed(() => Math.ceil(totalItems.value / pageSize.value));

    // 当前页数据
    const currentData = computed(() => {
      if (!Array.isArray(props.historyData)) {
        return [];
      }
      const start = (currentPage.value - 1) * pageSize.value;
      const end = start + pageSize.value;
      console.log("historyData length:", props.historyData.length);
      console.log("currentPage:", currentPage.value, "pageSize:", pageSize.value, "start:", start, "end:", end);
      return props.historyData.slice(start, end);
    });

    // 监听数据变化
    watch(() => props.historyData, (newVal) => {
      console.log("historyData updated:", newVal.length);
    });

    // 排序相关
    const sortKey = ref('');
    const sortOrder = ref('');

    // 右键菜单相关
    const contextMenuVisible = ref(false);
    const contextMenuX = ref(0);
    const contextMenuY = ref(0);
    const selectedRecord = ref(null);

    // 监听数据变化
    watch(() => props.historyData, (newData) => {
      if (newData && newData.length > 0) {
        // 重置分页
        currentPage.value = 1;
      }
    });

    // 监听页大小变化
    watch(pageSize, () => {
      // 重新计算页数并确保当前页有效
      if (currentPage.value > totalPages.value) {
        currentPage.value = totalPages.value || 1;
      }
    });

    // 初始化
    onMounted(() => {
      // 为表格添加右键事件监听
      const tableElement = document.querySelector('.query-history-container .ant-table');
      if (tableElement) {
        tableElement.addEventListener('contextmenu', handleContextMenu);
      }
    });

    // 分页方法
    const prevPage = () => {
      if (currentPage.value > 1) {
        currentPage.value--;
      }
    };

    const nextPage = () => {
      if (currentPage.value < totalPages.value) {
        currentPage.value++;
      }
    };

    // 表格变化回调
    const onTableChange = (pagination, filters, sorter) => {
      if (sorter && sorter.column) {
        sortKey.value = sorter.column.key;
        sortOrder.value = sorter.order;
        
        // 触发排序
        emit('sort-change', {
          key: sortKey.value,
          order: sortOrder.value
        });
      }
    };

    // 列排序处理
    const handleColumnSort = (column) => {
      if (sortKey.value === column.key) {
        // 如果已经在当前列上排序，则切换排序方向
        if (sortOrder.value === 'ascend') {
          sortOrder.value = 'descend';
        } else if (sortOrder.value === 'descend') {
          sortOrder.value = '';
        } else {
          sortOrder.value = 'ascend';
        }
      } else {
        // 否则在新列上开始升序排序
        sortKey.value = column.key;
        sortOrder.value = 'ascend';
      }
      
      // 触发排序事件
      emit('sort-change', {
        key: sortKey.value,
        order: sortOrder.value
      });
    };

    // 右键菜单处理
    const handleContextMenu = (event) => {
      event.preventDefault();
      contextMenuX.value = event.clientX;
      contextMenuY.value = event.clientY;
      contextMenuVisible.value = true;
      
      // 获取点击的行信息
      const row = event.target.closest('.ant-table-row');
      if (row) {
        const rowKey = row.dataset.rowKey;
        // 查找对应的记录
        selectedRecord.value = props.historyData.find(record => record.key === rowKey || record.id === rowKey);
      }
    };

    // 右键菜单操作
    const useSelectedHistory = () => {
      if (selectedRecord.value) {
        emit('use-history', selectedRecord.value);
        contextMenuVisible.value = false;
      }
    };

    const copySelectedSQL = () => {
      if (selectedRecord.value && selectedRecord.value.sql) {
        navigator.clipboard.writeText(selectedRecord.value.sql);
        contextMenuVisible.value = false;
      }
    };

    const deleteSelectedHistory = () => {
      if (selectedRecord.value) {
        emit('delete-history', selectedRecord.value);
        contextMenuVisible.value = false;
      }
    };

    // 状态颜色和文本
    const getStatusColor = (status) => {
      switch (status) {
        case 'success':
          return 'success';
        case 'error':
          return 'error';
        case 'warning':
          return 'warning';
        case 'running':
          return 'processing';
        case 'pending':
          return 'default';
        default:
          return 'default';
      }
    };

    const getStatusText = (status) => {
      switch (status) {
        case 'success':
          return '成功';
        case 'error':
          return '失败';
        case 'warning':
          return '警告';
        case 'running':
          return '执行中';
        case 'pending':
          return '等待中';
        default:
          return '未知';
      }
    };

    // 使用历史记录
    const useHistoryRecord = (record) => {
      if (record && record.sql) {
        emit('use-history', record);
        console.log('发送历史 SQL 到编辑区:', record.sql);
      }
    };

    // 复制历史SQL
    const copyHistorySQL = (sql) => {
      navigator.clipboard.writeText(sql);
      // 可以添加一个通知表示复制成功
    };

    // 刷新历史记录
    const refreshHistory = () => {
      emit('refresh-history');
    };

    // 清空历史记录
    const clearHistory = () => {
      emit('clear-history');
    };

    return {
      // 分页相关
      currentPage,
      totalPages,
      pageSize,
      currentData,
      prevPage,
      nextPage,
      
      // 排序相关
      sortKey,
      sortOrder,
      handleColumnSort,
      onTableChange,
      
      // 右键菜单相关
      contextMenuVisible,
      contextMenuX,
      contextMenuY,
      selectedRecord,
      useSelectedHistory,
      copySelectedSQL,
      deleteSelectedHistory,
      
      // 历史记录操作
      useHistoryRecord,
      copyHistorySQL,
      refreshHistory,
      clearHistory,
      
      // 状态处理
      getStatusColor,
      getStatusText
    };
  }
};
</script>

<style scoped>
.action-btn {
  padding: 0;
  height: 22px;
  line-height: 22px;
  font-size: 12px;
  color: #1890ff;
}

.action-btn:hover {
  color: #40a9ff;
  background: transparent;
}

.query-history-container {
  height: 100%;
  display: flex;
  flex-direction: column;
  background-color: #fff;
  border-radius: 4px;
  overflow: hidden;
}

.history-toolbar {
  display: flex;
  justify-content: flex-end;
  align-items: center;
  padding: 8px 12px;
  background-color: #f5f5f5;
  border-bottom: 1px solid #e8e8e8;
}

.data-controls {
  display: flex;
  align-items: center;
}

.pagination-controls {
  display: flex;
  align-items: center;
}

.pagination-controls .page-info {
  margin: 0 8px;
}

.action-buttons {
  margin-left: 16px;
}

.history-display-area {
  flex: 1;
  overflow: hidden;
  position: relative;
}

.smart-header {
  display: flex;
  align-items: center;
  cursor: pointer;
}

.smart-header .column-title {
  font-weight: 500;
}

.smart-header .sort-indicator {
  margin-left: 4px;
  display: flex;
  flex-direction: column;
}

.action-cell {
  text-align: center;
}

.status-cell {
  display: flex;
  justify-content: center;
}

.long-text-cell {
  overflow: hidden;
}

.history-cell-content {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
</style>

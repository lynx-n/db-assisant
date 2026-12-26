<template>
  <div class="query-result-container">
    <!-- 顶部控制栏 -->
    <div class="result-toolbar">
      <!-- 视图模式切换器 -->
      <div class="view-mode-switcher">
        <a-radio-group v-model:value="activeViewMode" button-style="solid" size="small">
          <a-radio-button value="table">
            <TableOutlined /> 表格视图
          </a-radio-button>
          <a-radio-button value="json">
            <CodeOutlined /> JSON视图
          </a-radio-button>
        </a-radio-group>
      </div>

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
            <a-select-option :value="50">每页 50 条</a-select-option>
            <a-select-option :value="100">每页 100 条</a-select-option>
            <a-select-option :value="200">每页 200 条</a-select-option>
          </a-select>
        </div>

        <!-- 数据操作按钮 -->
        <div class="action-buttons">
          <a-button size="small" @click="showColumnFilter">
            <SearchOutlined /> 列过滤
          </a-button>
          <a-button size="small" @click="refreshData" style="margin-left: 8px;">
            <SyncOutlined /> 刷新
          </a-button>
          <a-button size="small" @click="exportData" style="margin-left: 8px;">
            <DownloadOutlined /> 导出
          </a-button>
          <a-button size="small" @click="showDisplaySettings" style="margin-left: 8px;">
            <SettingOutlined /> 显示设置
          </a-button>
        </div>
      </div>
    </div>

    <!-- 中央数据展示区 -->
    <div class="data-display-area">
      <!-- 表格视图模式 -->
      <div v-if="activeViewMode === 'table'" class="table-view">
        <a-table
          :data-source="currentData"
          :columns="columns"
          :pagination="false"
          :scroll="{ x: 'max-content', y: 'calc(100vh - 200px)' }"
          bordered
          size="small"
          :row-selection="rowSelection"
          @change="onTableChange"
        >
          <template #headerCell="{ column }">
            <div class="smart-header" @click="handleColumnSort(column)">
              <span class="column-title">{{ column.title }}</span>
              <span class="column-type">{{ column.dataType }}</span>
              <a-tooltip v-if="column.comment" :title="column.comment">
                <InfoCircleOutlined class="comment-icon" />
              </a-tooltip>
              <span class="sort-indicator" v-if="column.key === sortKey">
                <CaretUpOutlined v-if="sortOrder === 'ascend'" />
                <CaretDownOutlined v-else-if="sortOrder === 'descend'" />
              </span>
            </div>
          </template>

          <template #bodyCell="{ column, text, record }">
            <div v-if="isJsonField(column, text)" class="json-cell">
              <pre class="json-content">{{ formatJson(text) }}</pre>
            </div>
            <div v-else-if="isBlobField(column, text)" class="blob-cell" @click="viewBlobData(record, column)">
              <FileOutlined /> [查看二进制]
            </div>
            <div v-else-if="isSensitiveField(column, text)" class="sensitive-cell">
              {{ maskSensitiveData(text) }}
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
              <a-menu-item @click="copyCellValue">复制值</a-menu-item>
              <a-menu-item @click="editCell">编辑单元格</a-menu-item>
              <a-menu-item @click="locateRelatedData">定位关联数据</a-menu-item>
            </a-menu>
          </template>
          <div style="position: absolute; z-index: 999;" />
        </a-dropdown>
      </div>

      <!-- JSON视图模式 -->
      <div v-else-if="activeViewMode === 'json'" class="json-view">
        <!-- 路径导航和搜索 -->
        <div class="json-toolbar">
          <div class="path-navigator">
            <span>路径: {{ currentJsonPath }}</span>
          </div>
          <div class="json-controls">
            <a-input v-model:value="jsonSearchQuery" placeholder="搜索路径..." size="small" style="width: 200px; margin-right: 8px;" />
            <a-button size="small" @click="toggleJsonFormat">
              {{ isJsonFormatted ? '压缩' : '格式化' }}
            </a-button>
          </div>
        </div>

        <!-- 树形结构展示器 -->
        <div class="json-tree-container" :style="{ height: 'calc(100vh - 240px)' }">
          <a-tree
            :tree-data="jsonTreeData"
            :expanded-keys="expandedKeys"
            @expand="onJsonNodeExpand"
          >
            <template #title="{ title, type }">
              <div class="json-node">
                <span class="type-icon" :class="getTypeIconClass(type)"></span>
                <span class="node-title" :class="{ 'highlight': isHighlighted(title) }">{{ title }}</span>
              </div>
            </template>
          </a-tree>
        </div>
      </div>
    </div>

    <!-- 列过滤模态框 -->
    <a-modal
      v-model:visible="columnFilterVisible"
      title="列过滤"
      :ok-text="'确认'"
      :cancel-text="'取消'"
      @ok="applyColumnFilter"
    >
      <a-checkbox-group v-model:value="selectedColumns">
        <a-row>
          <a-col v-for="col in allColumns" :key="col.key" :span="24">
            <a-checkbox :value="col.key">{{ col.title }}</a-checkbox>
          </a-col>
        </a-row>
      </a-checkbox-group>
    </a-modal>

    <!-- 显示设置模态框 -->
    <a-modal
      v-model:visible="displaySettingsVisible"
      title="显示设置"
      :ok-text="'确认'"
      :cancel-text="'取消'"
      @ok="applyDisplaySettings"
    >
      <a-form :model="displaySettings" :label-col="{ span: 6 }" :wrapper-col="{ span: 18 }">
        <a-form-item label="列宽">
          <a-slider v-model:value="displaySettings.columnWidth" :min="80" :max="300" />
        </a-form-item>
        <a-form-item label="行高">
          <a-slider v-model:value="displaySettings.rowHeight" :min="20" :max="60" />
        </a-form-item>
        <a-form-item label="主题">
          <a-select v-model:value="displaySettings.theme" placeholder="选择主题">
            <a-select-option value="default">默认主题</a-select-option>
            <a-select-option value="dark">暗色主题</a-select-option>
            <a-select-option value="compact">紧凑主题</a-select-option>
          </a-select>
        </a-form-item>
      </a-form>
    </a-modal>
  </div>
</template>

<script>
import { ref, computed, watch, onMounted } from 'vue';
import {
  TableOutlined,
  CodeOutlined,
  SearchOutlined,
  SyncOutlined,
  DownloadOutlined,
  SettingOutlined,
  InfoCircleOutlined,
  CaretUpOutlined,
  CaretDownOutlined,
  FileOutlined
} from '@ant-design/icons-vue';

export default {
  name: 'QueryResultTab',
  props: {
    // 结果数据
    resultData: {
      type: Array,
      default: () => []
    },
    // 列定义
    resultColumns: {
      type: Array,
      default: () => []
    },
    // 执行时间等信息
    queryResult: {
      type: Object,
      default: () => ({ executeTime: null })
    }
  },
  setup(props, { emit }) {
    // 视图模式相关
    const activeViewMode = ref('table');

    // 分页相关
    const currentPage = ref(1);
    const pageSize = ref(50);
    const totalItems = computed(() => props.resultData.length);
    const totalPages = computed(() => Math.ceil(totalItems.value / pageSize.value));

    // 当前页数据
    const currentData = computed(() => {
      const start = (currentPage.value - 1) * pageSize.value;
      const end = start + pageSize.value;
      return props.resultData.slice(start, end);
    });

    // 列相关
    const allColumns = ref([]);
    const selectedColumns = ref([]);
    const columns = computed(() => {
      // 如果没有选择列，则显示所有列
      if (selectedColumns.value.length === 0) {
        return allColumns.value;
      }
      // 否则只显示选择的列
      return allColumns.value.filter(col => selectedColumns.value.includes(col.key));
    });

    // 排序相关
    const sortKey = ref('');
    const sortOrder = ref('');

    // 行选择相关
    const rowSelection = ref({
      selectedRowKeys: [],
      onChange: (selectedRowKeys) => {
        rowSelection.value.selectedRowKeys = selectedRowKeys;
      }
    });

    // 右键菜单相关
    const contextMenuVisible = ref(false);
    const contextMenuX = ref(0);
    const contextMenuY = ref(0);
    const selectedCell = ref(null);

    // JSON视图相关
    const jsonTreeData = ref([]);
    const expandedKeys = ref([]);
    const currentJsonPath = ref('$.root');
    const jsonSearchQuery = ref('');
    const isJsonFormatted = ref(true);

    // 模态框可见性
    const columnFilterVisible = ref(false);
    const displaySettingsVisible = ref(false);

    // 显示设置
    const displaySettings = ref({
      columnWidth: 150,
      rowHeight: 30,
      theme: 'default'
    });

    // 监听数据变化
    watch(() => props.resultData, (newData) => {
      if (newData && newData.length > 0) {
        // 重置分页
        currentPage.value = 1;
        
        // 更新列信息
        updateColumns();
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
      // 初始化列信息
      updateColumns();
      
      // 为表格添加右键事件监听
      document.querySelector('.table-view .ant-table').addEventListener('contextmenu', handleContextMenu);
    });

    // 更新列信息
    const updateColumns = () => {
      allColumns.value = props.resultColumns.map(col => {
        return {
          ...col,
          dataType: col.dataType || 'VARCHAR', // 假设默认类型
          comment: col.comment || ''
        };
      });
      
      // 初始化选择的列（全部选中）
      selectedColumns.value = allColumns.value.map(col => col.key);
    };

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
      
      // 获取点击的单元格信息（这里需要根据实际情况实现）
      const cell = event.target.closest('.ant-table-cell');
      if (cell) {
        // 获取单元格数据（这里是伪代码，需要根据实际实现）
        selectedCell.value = {
          rowKey: cell.dataset.rowKey,
          columnKey: cell.dataset.columnKey,
          value: cell.textContent
        };
      }
    };

    // 右键菜单操作
    const copyCellValue = () => {
      if (selectedCell.value) {
        navigator.clipboard.writeText(selectedCell.value.value);
        contextMenuVisible.value = false;
      }
    };

    const editCell = () => {
      // 触发编辑单元格事件
      if (selectedCell.value) {
        emit('edit-cell', selectedCell.value);
        contextMenuVisible.value = false;
      }
    };

    const locateRelatedData = () => {
      // 触发定位关联数据事件
      if (selectedCell.value) {
        emit('locate-related-data', selectedCell.value);
        contextMenuVisible.value = false;
      }
    };

    // 字段类型判断方法
    const isJsonField = (column, text) => {
      if (!text) return false;
      try {
        if (typeof text === 'object') return true;
        if (typeof text === 'string') {
          const trimmed = text.trim();
          return (trimmed.startsWith('{') && trimmed.endsWith('}')) || 
                 (trimmed.startsWith('[') && trimmed.endsWith(']'));
        }
        return false;
      } catch (e) {
        return false;
      }
    };

    const formatJson = (text) => {
      try {
        if (typeof text === 'object') {
          return JSON.stringify(text, null, 2);
        }
        return JSON.stringify(JSON.parse(text), null, 2);
      } catch (e) {
        return text;
      }
    };

    const isBlobField = (column, value) => {
      // 根据列的类型判断是否为BLOB
      return column.dataType === 'BLOB' || column.dataType === 'BINARY';
    };

    const isSensitiveField = (column, value) => {
      // 判断是否为敏感字段（根据字段名或其他规则）
      const sensitiveKeywords = ['phone', 'email', 'password', 'idcard', 'creditcard'];
      return sensitiveKeywords.some(keyword => 
        column.key.toLowerCase().includes(keyword)
      );
    };

    // 敏感数据脱敏
    const maskSensitiveData = (value) => {
      if (!value) return value;
      
      const str = value.toString();
      if (str.length < 6) {
        return str.replace(/./g, '*');
      }
      
      return str.slice(0, 3) + '****' + str.slice(-4);
    };

    // 展开JSON字段
    const expandJsonField = (record, column) => {
      // 触发展开JSON字段事件
      emit('expand-json-field', {
        record,
        column
      });
    };

    // 查看BLOB数据
    const viewBlobData = (record, column) => {
      // 触发查看BLOB数据事件
      emit('view-blob-data', {
        record,
        column
      });
    };

    // JSON视图相关方法
    const onJsonNodeExpand = (expanded, { node }) => {
      expandedKeys.value = expanded;
      // 可以在这里加载子节点数据（如果需要异步加载）
    };

    const toggleJsonFormat = () => {
      isJsonFormatted.value = !isJsonFormatted.value;
      // 重新格式化JSON数据
      // 这里需要实现格式化或压缩逻辑
    };

    const isHighlighted = (title) => {
      // 检查节点标题是否匹配搜索查询
      if (jsonSearchQuery.value) {
        return title.toLowerCase().includes(jsonSearchQuery.value.toLowerCase());
      }
      return false;
    };

    const getTypeIconClass = (type) => {
      // 根据类型返回不同的图标类
      switch (type) {
        case 'string':
          return 'type-string';
        case 'number':
          return 'type-number';
        case 'array':
          return 'type-array';
        case 'object':
          return 'type-object';
        default:
          return 'type-unknown';
      }
    };

    // 工具栏操作方法
    const showColumnFilter = () => {
      columnFilterVisible.value = true;
    };

    const applyColumnFilter = () => {
      columnFilterVisible.value = false;
      // 应用列过滤
      // 这里可能需要触发事件通知父组件
    };

    const refreshData = () => {
      // 触发刷新数据事件
      emit('refresh-data');
    };

    const exportData = () => {
      // 触发导出数据事件
      emit('export-data');
    };

    const showDisplaySettings = () => {
      displaySettingsVisible.value = true;
    };

    const applyDisplaySettings = () => {
      displaySettingsVisible.value = false;
      // 应用显示设置
      // 这里可能需要触发事件通知父组件
      emit('update-display-settings', displaySettings.value);
    };

    return {
      // 视图模式
      activeViewMode,
      
      // 分页相关
      currentPage,
      totalPages,
      pageSize,
      currentData,
      prevPage,
      nextPage,
      
      // 列相关
      columns,
      allColumns,
      selectedColumns,
      columnFilterVisible,
      showColumnFilter,
      applyColumnFilter,
      
      // 排序相关
      sortKey,
      sortOrder,
      handleColumnSort,
      onTableChange,
      
      // 行选择相关
      rowSelection,
      
      // 右键菜单相关
      contextMenuVisible,
      contextMenuX,
      contextMenuY,
      selectedCell,
      copyCellValue,
      editCell,
      locateRelatedData,
      
      // JSON视图相关
      jsonTreeData,
      expandedKeys,
      currentJsonPath,
      jsonSearchQuery,
      isJsonFormatted,
      toggleJsonFormat,
      onJsonNodeExpand,
      isHighlighted,
      getTypeIconClass,
      
      // 显示设置相关
      displaySettings,
      displaySettingsVisible,
      showDisplaySettings,
      applyDisplaySettings,
      
      // 字段处理方法
      isJsonField,
      isBlobField,
      isSensitiveField,
      maskSensitiveData,
      expandJsonField,
      viewBlobData,
      
      // 工具栏操作
      refreshData,
      exportData
    };
  }
};
</script>

<style scoped>
.json-content {
  margin: 0;
  padding: 4px 8px;
  background-color: #f5f5f5;
  border-radius: 2px;
  font-family: monospace;
  font-size: 12px;
  white-space: pre-wrap;
  word-break: break-all;
  max-height: 200px;
  overflow-y: auto;
}

.query-result-container {
  height: 100%;
  display: flex;
  flex-direction: column;
  background-color: #fff;
  border-radius: 4px;
  overflow: hidden;
}

.result-toolbar {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 8px 12px;
  background-color: #f5f5f5;
  border-bottom: 1px solid #e8e8e8;
}

.view-mode-switcher .ant-radio-group {
  display: flex;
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

.data-display-area {
  flex: 1;
  overflow: hidden;
  position: relative;
}

.table-view,
.json-view {
  height: 100%;
  display: flex;
  flex-direction: column;
}

.smart-header {
  display: flex;
  align-items: center;
  cursor: pointer;
}

.smart-header .column-title {
  font-weight: 500;
}

.smart-header .column-type {
  margin-left: 4px;
  font-size: 11px;
  color: #888;
}

.smart-header .comment-icon {
  margin-left: 4px;
  color: #888;
  font-size: 12px;
}

.smart-header .sort-indicator {
  margin-left: 4px;
  display: flex;
  flex-direction: column;
}

.json-cell,
.blob-cell {
  cursor: pointer;
  color: #1890ff;
}

.sensitive-cell {
  color: #888;
}

.json-toolbar {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 8px 12px;
  background-color: #fafafa;
  border-bottom: 1px solid #e8e8e8;
}

.json-controls {
  display: flex;
  align-items: center;
}

.json-tree-container {
  flex: 1;
  overflow: auto;
}

.json-node {
  display: flex;
  align-items: center;
}

.type-icon {
  margin-right: 6px;
  font-size: 12px;
}

.type-string::before {
  content: '"';
  color: #2196f3;
}

.type-number::before {
  content: '123';
  color: #4caf50;
  font-weight: bold;
  font-size: 10px;
}

.type-array::before {
  content: '[ ]';
  color: #ff9800;
}

.type-object::before {
  content: '{ }';
  color: #9c27b0;
}

.type-unknown::before {
  content: '?';
  color: #9e9e9e;
}

.node-title.highlight {
  background-color: yellow;
}

.history-cell-content {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
</style>

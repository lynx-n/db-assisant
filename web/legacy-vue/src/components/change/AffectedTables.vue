<template>
  <div class="affected-tables-container">
    <h3 class="component-title">影响表统计</h3>
    <div class="chart-container">
      <div class="tables-chart">
        <div v-for="(table, index) in sortedTables" :key="index" class="table-bar-container">
          <div class="table-name">{{ table.name }}</div>
          <div class="table-bar-wrapper">
            <div class="table-bar" :style="{ width: `${getBarWidth(table.count)}%`, backgroundColor: getBarColor(table.count) }">
              <span class="table-count">{{ table.count }}</span>
            </div>
          </div>
        </div>
      </div>
    </div>
    <div class="tables-summary">
      <div class="summary-item">
        <div class="summary-value">{{ totalTables }}</div>
        <div class="summary-label">影响表总数</div>
      </div>
      <div class="summary-item">
        <div class="summary-value">{{ totalOperations }}</div>
        <div class="summary-label">操作总数</div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { computed } from 'vue';

const props = defineProps({
  tables: {
    type: Array,
    default: () => [
      { name: 'users', count: 5 },
      { name: 'orders', count: 3 },
      { name: 'products', count: 2 },
      { name: 'categories', count: 1 }
    ]
  }
});

// 计算排序后的表格数据（按操作数量降序）
const sortedTables = computed(() => {
  return [...props.tables].sort((a, b) => b.count - a.count);
});

// 计算表格总数
const totalTables = computed(() => {
  return props.tables.length;
});

// 计算操作总数
const totalOperations = computed(() => {
  return props.tables.reduce((sum, table) => sum + table.count, 0);
});

// 获取柱状图宽度百分比（最大为95%）
const getBarWidth = (count) => {
  const maxCount = Math.max(...props.tables.map(t => t.count));
  return (count / maxCount) * 95;
};

// 根据操作数量获取柱状图颜色
const getBarColor = (count) => {
  const maxCount = Math.max(...props.tables.map(t => t.count));
  if (count > maxCount * 0.7) return '#ff4d4f'; // 高频操作表
  if (count > maxCount * 0.3) return '#faad14'; // 中频操作表
  return '#52c41a'; // 低频操作表
};
</script>

<style scoped>
.affected-tables-container {
  background-color: #fff;
  border-radius: 8px;
  box-shadow: 0 1px 2px rgba(0, 0, 0, 0.05);
  padding: 16px;
  height: 100%;
  display: flex;
  flex-direction: column;
}

.component-title {
  font-size: 16px;
  font-weight: 500;
  margin-top: 0;
  margin-bottom: 16px;
  color: #333;
  text-align: center;
}

.chart-container {
  flex: 1;
  overflow-y: auto;
  margin-bottom: 16px;
}

.tables-chart {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.table-bar-container {
  display: flex;
  align-items: center;
}

.table-name {
  width: 100px;
  font-size: 13px;
  color: #666;
  text-align: right;
  padding-right: 8px;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.table-bar-wrapper {
  flex: 1;
  height: 20px;
  background-color: #f5f5f5;
  border-radius: 4px;
  overflow: hidden;
}

.table-bar {
  height: 100%;
  display: flex;
  align-items: center;
  padding: 0 8px;
  border-radius: 4px;
  transition: width 0.3s ease;
  min-width: 30px;
}

.table-count {
  color: white;
  font-size: 12px;
  font-weight: 500;
}

.tables-summary {
  display: flex;
  justify-content: space-around;
  border-top: 1px solid #f0f0f0;
  padding-top: 12px;
}

.summary-item {
  text-align: center;
}

.summary-value {
  font-size: 20px;
  font-weight: bold;
  color: #1890ff;
}

.summary-label {
  font-size: 12px;
  color: #888;
  margin-top: 4px;
}
</style>

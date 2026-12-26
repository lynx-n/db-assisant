<template>
  <div class="high-risk-reasons-container">
    <h3 class="component-title">高风险原因 </h3>
    <div class="reasons-list">
      <div v-for="(reason, index) in reasons" :key="index" class="reason-item">
        <div class="reason-dot">●</div>
        <div class="reason-title">{{ reason.title }}</div>
        <div class="reason-count">{{ reason.count }} 处</div>
      </div>
      <div v-if="reasons.length === 0" class="empty-reasons">
        <check-circle-outlined />
        <span>未检测到高风险SQL</span>
      </div>
    </div>
  </div>
</template>

<script setup>
import { 
  WarningOutlined, 
  ExclamationCircleOutlined, 
  StopOutlined,
  CheckCircleOutlined
} from '@ant-design/icons-vue';

const props = defineProps({
  reasons: {
    type: Array,
    default: () => [
      {
        title: '大表 DDL 操作',
        count: 3
      },
      {
        title: '缺少索引条件',
        count: 2
      },
      {
        title: '全表扫描',
        count: 2
      },
      {
        title: '未使用强制索引',
        count: 1
      },
      {
        title: '数据量超过 100w',
        count: 1
      }
    ]
  }
});

// 计算高风险原因总数
const getTotalCount = () => {
  return props.reasons.reduce((total, reason) => total + reason.count, 0);
};
</script>

<style scoped>
.high-risk-reasons-container {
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

.reason-count-total {
  font-size: 14px;
  color: #666;
  font-weight: normal;
}

.reasons-list {
  flex: 1;
  overflow-y: auto;
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.reason-item {
  display: flex;
  align-items: center;
}

.reason-dot {
  color: #ff4d4f;
  margin-right: 8px;
  font-size: 16px;
  line-height: 1;
}

.reason-title {
  flex: 1;
  font-size: 14px;
  color: #333;
}

.reason-count {
  color: #666;
  font-size: 14px;
  margin-left: 8px;
}

.empty-reasons {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  height: 100px;
  color: #52c41a;
  font-size: 14px;
  gap: 8px;
}
</style>

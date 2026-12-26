<template>
  <div class="risk-distribution-container">
    <h3 class="component-title">SQL 风险分布</h3>
    <div class="chart-container">
      <div class="risk-chart">
        <div class="risk-chart-inner">
          <div class="risk-segment high" :style="{ transform: 'rotate(0deg)', clipPath: getClipPath(riskData.high) }">
            <div class="risk-label-container">
              <span class="risk-label">高风险</span>
              <span class="risk-percentage">{{ riskData.high }}%</span>
            </div>
          </div>
          <div class="risk-segment medium" :style="{ transform: 'rotate(' + getRotation(riskData.high) + 'deg)', clipPath: getClipPath(riskData.medium) }">
            <div class="risk-label-container">
              <span class="risk-label">中风险</span>
              <span class="risk-percentage">{{ riskData.medium }}%</span>
            </div>
          </div>
          <div class="risk-segment low" :style="{ transform: 'rotate(' + getRotation(riskData.high + riskData.medium) + 'deg)', clipPath: getClipPath(riskData.low) }">
            <div class="risk-label-container">
              <span class="risk-label">低风险</span>
              <span class="risk-percentage">{{ riskData.low }}%</span>
            </div>
          </div>
          <div class="risk-chart-center">
            <div class="risk-total">
              <div class="risk-total-count">{{ totalCount }}</div>
              <div class="risk-total-label">SQL总数</div>
            </div>
          </div>
        </div>
      </div>
    </div>
    <div class="risk-legend">
      <div class="legend-item">
        <div class="legend-color high"></div>
        <div class="legend-text">高风险 ({{ riskData.high }}%)</div>
      </div>
      <div class="legend-item">
        <div class="legend-color medium"></div>
        <div class="legend-text">中风险 ({{ riskData.medium }}%)</div>
      </div>
      <div class="legend-item">
        <div class="legend-color low"></div>
        <div class="legend-text">低风险 ({{ riskData.low }}%)</div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { computed } from 'vue';

const props = defineProps({
  riskData: {
    type: Object,
    default: () => ({
      high: 30,
      medium: 20,
      low: 50
    })
  },
  totalCount: {
    type: Number,
    default: 10
  }
});

// 计算旋转角度
const getRotation = (percentage) => {
  return percentage * 3.6; // 360度 / 100 = 3.6
};

// 计算裁剪路径
const getClipPath = (percentage) => {
  if (percentage >= 50) {
    return 'polygon(50% 50%, 50% 0%, 100% 0%, 100% 100%, 0% 100%, 0% 0%, 50% 0%)';
  } else {
    const angle = percentage * 3.6;
    const radians = (angle - 90) * (Math.PI / 180);
    const x = 50 + 50 * Math.cos(radians);
    const y = 50 + 50 * Math.sin(radians);
    return `polygon(50% 50%, 50% 0%, 100% 0%, 100% 50%, ${x}% ${y}%)`;
  }
};
</script>

<style scoped>
.risk-distribution-container {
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
  display: flex;
  justify-content: center;
  align-items: center;
  margin-bottom: 12px;
}

.risk-chart {
  width: 150px;
  height: 150px;
  position: relative;
}

.risk-chart-inner {
  width: 100%;
  height: 100%;
  border-radius: 50%;
  position: relative;
  overflow: hidden;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.1);
}

.risk-segment {
  position: absolute;
  width: 100%;
  height: 100%;
  top: 0;
  left: 0;
  transition: all 0.3s ease;
}

.risk-segment.high {
  background-color: #ff4d4f;
}

.risk-segment.medium {
  background-color: #faad14;
}

.risk-segment.low {
  background-color: #52c41a;
}

.risk-chart-center {
  position: absolute;
  width: 60%;
  height: 60%;
  background-color: white;
  border-radius: 50%;
  top: 20%;
  left: 20%;
  z-index: 1;
  display: flex;
  justify-content: center;
  align-items: center;
  box-shadow: inset 0 1px 3px rgba(0, 0, 0, 0.1);
}

.risk-total {
  text-align: center;
}

.risk-total-count {
  font-size: 24px;
  font-weight: bold;
  color: #333;
}

.risk-total-label {
  font-size: 12px;
  color: #888;
}

.risk-legend {
  display: flex;
  justify-content: center;
  gap: 16px;
}

.legend-item {
  display: flex;
  align-items: center;
  font-size: 12px;
}

.legend-color {
  width: 12px;
  height: 12px;
  border-radius: 2px;
  margin-right: 4px;
}

.legend-color.high {
  background-color: #ff4d4f;
}

.legend-color.medium {
  background-color: #faad14;
}

.legend-color.low {
  background-color: #52c41a;
}

.legend-text {
  color: #666;
}

.risk-label-container {
  display: none;
}
</style>

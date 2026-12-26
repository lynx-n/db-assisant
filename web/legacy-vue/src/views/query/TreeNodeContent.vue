<template>
  <div class="tree-node-content" @click="handleClick">
    <span class="node-icon">
      <node-icon :node-data="nodeData.dataRef" />
    </span>
    <span class="node-content">
      <template v-if="nodeType === 'column'">
        <span class="node-title column-title">{{ nodeData.title.split('-').pop() }}</span>
        <span class="type-info column-type">({{ nodeData.dataType }}{{ nodeData.length ? `(${nodeData.length})` : '' }})</span>
      </template>
      <template v-else-if="nodeType === 'connection'">
        <span class="node-title connection-title">{{ nodeData.title }}</span>
      </template>
      <template v-else>
        <span class="node-title" :class="`${nodeType}-title`">{{ nodeData.title }}</span>
        <span v-if="nodeType === 'database' && nodeData.size" class="size-info">({{ formatSize(nodeData.size) }})</span>
        <span v-if="nodeType === 'table' && nodeData.size" class="size-info">({{ formatSize(nodeData.size) }})</span>
      </template>
      <span v-if="nodeType === 'index' && nodeData.columns" class="type-info index-info" :title="`${nodeData.indexType} on ${nodeData.columns.join(', ')}`">({{ nodeData.indexType }} on {{ nodeData.columns.join(', ') }})</span>
      <span v-if="nodeType === 'view' && nodeData.definition" class="type-info view-info" :title="nodeData.definition">(查看定义)</span>
      <span v-if="(nodeType === 'procedure' || nodeType === 'function') && nodeData.parameters" class="type-info procedure-info" :title="`(${formatParams(nodeData.parameters)})`">
        ({{ formatParams(nodeData.parameters) }})
      </span>
      <span v-if="nodeType === 'trigger' && nodeData.event" class="type-info trigger-info" :title="`(${nodeData.timing} ${nodeData.event} on ${nodeData.table})`">
        ({{ nodeData.timing }} {{ nodeData.event }} on {{ nodeData.table }})
      </span>
    </span>
  </div>
</template>

<script setup>
import { computed, defineProps, defineEmits } from 'vue'
import NodeIcon from './NodeIcon.vue'

const props = defineProps({
  nodeData: {
    type: Object,
    required: true
  }
})

const emit = defineEmits(['click'])

// 获取节点类型
const nodeType = computed(() => {
  return props.nodeData.dataRef?.type || 'default'
})

// 处理点击事件
const handleClick = () => {
  emit('click', props.nodeData.dataRef)
}

// 格式化大小显示
const formatSize = (bytes) => {
  if (bytes === 0) return '0 B'
  const k = 1024
  const sizes = ['B', 'KB', 'MB', 'GB', 'TB']
  const i = Math.floor(Math.log(bytes) / Math.log(k))
  return parseFloat((bytes / Math.pow(k, i)).toFixed(2)) + ' ' + sizes[i]
}

// 格式化参数显示
const formatParams = (params) => {
  if (!params || !Array.isArray(params)) return ''
  const formatted = params.map(p => `${p.name || ''} ${p.dataType || ''}`).join(', ')
  // 如果参数太长，就截断显示
  if (formatted.length > 30) {
    return formatted.substring(0, 30) + '...'
  }
  return formatted
}
</script>

<style scoped>
.tree-node-content {
  display: flex;
  align-items: center;
  padding: 2px 0;
  cursor: pointer;
  width: 100%;
  overflow: hidden;
  white-space: nowrap;
  text-overflow: ellipsis;
}

.node-icon {
  margin-right: 8px;
  display: flex;
  align-items: center;
}

.node-content {
  display: flex;
  flex-wrap: nowrap;
  align-items: center;
  flex: 1;
  overflow: hidden;
  white-space: nowrap;
  text-overflow: ellipsis;
}

.node-title {
  font-weight: 500;
  margin-right: 4px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  flex-shrink: 1;
  min-width: 0;
}

/* 图标颜色 */
.icon-database {
  color: #1890ff;
}

.icon-folder {
  color: #faad14;
}

.icon-table {
  color: #52c41a;
}

.icon-index {
  color: #722ed1;
}

.icon-view {
  color: #eb2f96;
}

.icon-procedure, .icon-function {
  color: #fa8c16;
}

.icon-trigger {
  color: #f5222d;
}

.icon-connection {
  color: #1890ff;
}

.icon-column {
  color: #08979c;
}

/* 节点类型样式 */
.database-title {
  color: #1890ff;
}

.table-title {
  color: #52c41a;
}

.connection-title {
  color: #1890ff;
}

.column-title {
  font-weight: normal;
}

/* 信息标签样式 - 基础样式 */
.type-info, .size-info {
  font-size: 12px !important;
  font-weight: normal !important;
  color: #999;
  margin-left: 4px;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
  flex-shrink: 0;
  max-width: 200px; /* 限制最大宽度，避免过长内容占据过多空间 */
}

/* 各类型节点信息的统一颜色 */
.column-type,
.index-info,
.view-info,
.procedure-info,
.trigger-info {
  color: #722ed1 !important;
}


</style>

<template>
  <div class="node-icon-container">
    <!-- Connection icons -->
    <template v-if="nodeData.type === 'connection'">
      <img
        v-if="nodeData.dbType === 'MySQL'"
        src="../../assets/db-icons/mysql.svg"
        class="icon-connection"
        alt="MySQL"
      />
      <img
        v-else-if="nodeData.dbType === 'PostgreSQL'"
        src="../../assets/db-icons/postgresql.svg"
        class="icon-connection"
        alt="PostgreSQL"
      />
      <img
        v-else-if="nodeData.dbType === 'MongoDB'"
        src="../../assets/db-icons/mongodb.svg"
        class="icon-connection"
        alt="MongoDB"
      />
      <img
        v-else-if="nodeData.dbType === 'Redis'"
        src="../../assets/db-icons/redis.svg"
        class="icon-connection"
        alt="Redis"
      />
      <database-outlined v-else class="fallback-db-icon" />
    </template>
    
    <!-- Other node type icons -->
    <database-outlined v-else-if="nodeData.type === 'database'" class="icon-database" />
    <folder-outlined v-else-if="nodeData.type === 'folder'" class="icon-folder" />
    <table-outlined v-else-if="nodeData.type === 'table'" class="icon-table" />
    <unordered-list-outlined v-else-if="nodeData.type === 'column'" class="icon-column" />
    <unordered-list-outlined v-else-if="nodeData.type === 'index'" class="icon-index" />
    <search-outlined v-else-if="nodeData.type === 'view'" class="icon-view" />
    <api-outlined v-else-if="nodeData.type === 'procedure'" class="icon-procedure" />
    <block-outlined v-else-if="nodeData.type === 'function'" class="icon-function" />
    <node-index-outlined v-else-if="nodeData.type === 'trigger'" class="icon-trigger" />
  </div>
</template>

<script setup>
import {
  DatabaseOutlined,
  FolderOutlined,
  TableOutlined,
  UnorderedListOutlined,
  SearchOutlined,
  ApiOutlined,
  BlockOutlined,
  NodeIndexOutlined
} from '@ant-design/icons-vue'

const props = defineProps({
  nodeData: {
    type: Object,
    required: true
  }
})
</script>

<style scoped>
.node-icon-container {
  display: flex;
  align-items: center;
  justify-content: center;
}

.icon-connection {
  width: 18px;
  height: 18px;
}

.fallback-db-icon {
  color: #1890ff;
  font-size: 18px;
}

.icon-database {
  color: #1890ff;
}

.icon-folder {
  color: #faad14;
}

.icon-table {
  color: #52c41a;
}

.icon-column, .icon-index {
  color: #722ed1;
}

.icon-view {
  color: #eb2f96;
}

.icon-procedure,
.icon-function {
  color: #fa8c16;
}

.icon-trigger {
  color: #f5222d;
}
</style>

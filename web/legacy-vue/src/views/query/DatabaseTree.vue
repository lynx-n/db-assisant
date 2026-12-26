<template>
  <div class="database-tree-container">
    <a-tree
      v-model:expandedKeys="expandedKeys"
      v-model:selectedKeys="selectedKeys"
      :tree-data="filteredTreeData"
      :field-names="{ children: 'children', title: 'title', key: 'key' }"
      :loading="loading"
      blockNode
      @expand="handleExpand"
      @select="handleSelect"
    >
      <template #title="nodeData">
        <tree-node-content 
          :node-data="nodeData" 
          @click.stop="handleNodeClick(nodeData)" 
        />
      </template>
    </a-tree>
  </div>
</template>

<script setup>
import { ref, computed, defineProps, defineEmits, watch } from 'vue'
import { message } from 'ant-design-vue'
import TreeNodeContent from './TreeNodeContent.vue'
import { fetchMetaData, META_TYPES } from '../../api/meta'

const props = defineProps({
  treeData: {
    type: Array,
    default: () => []
  },
  searchText: {
    type: String,
    default: ''
  },
  searchType: {
    type: String,
    default: 'all'
  },
  loading: {
    type: Boolean,
    default: false
  }
})

const emit = defineEmits(['update:treeData', 'node-selected'])

// Tree state
const expandedKeys = ref([])
const selectedKeys = ref([])

// Filtered tree data based on search text and type
const filteredTreeData = computed(() => {
  if (!props.searchText) {
    return props.treeData
  }

  const searchLower = props.searchText.toLowerCase()
  const searchType = props.searchType

  // Recursive search function
  const filterNode = (node) => {
    // Check if node title matches
    const titleMatch = node.title.toLowerCase().includes(searchLower)
    
    // Filter by node type if searchType is not 'all'
    const typeMatch = searchType === 'all' || 
      (searchType === 'instance' && node.type === 'connection') ||
      (searchType === 'database' && node.type === 'database') ||
      (searchType === 'table' && (node.type === 'table' || node.type === 'view')) ||
      (searchType === 'field' && node.type === 'column')
    
    // If node has children, recursively search children
    if (node.children && node.children.length) {
      const filteredChildren = node.children
        .map((child) => filterNode(child))
        .filter((child) => child !== null)

      // If there are matching children, return node with filtered children
      if (filteredChildren.length > 0) {
        return {
          ...node,
          children: filteredChildren
        }
      }
    }

    // If current node matches both title and type criteria, return node
    return (titleMatch && (searchType === 'all' || typeMatch)) ? node : null
  }

  // Filter root nodes
  return props.treeData.map((node) => filterNode(node)).filter((node) => node !== null)
})

// 数据库连接处理
const connectToDatabase = async (nodeData, node) => {
  // 默认已连接状态
  node.dataRef.connected = true
  
  // 直接返回成功
  return true
}

// 获取连接状态
const getConnectionStatus = async (connections) => {
  const status = {}
  
  // 默认将所有连接设置为已连接状态
  connections.forEach(conn => {
    status[conn.id] = true
  })
  
  return status
}

// Handle tree node expansion
const handleExpand = async (expandedKeys, { expanded, node }) => {
  if (!expanded) return // If node is collapsed, no need to process
  
  const nodeData = node.dataRef || {}
  
  // Connection node expansion
  if (nodeData.type === 'connection' && (!nodeData.children || nodeData.children.length === 0)) {
    // 默认设置为已连接状态
    nodeData.connected = true
    await loadDatabases(nodeData, node)
  }
  
  // Folder node expansion
  if (nodeData.type === 'folder' && (!nodeData.children || nodeData.children.length === 0)) {
    await loadFolderContents(nodeData, node)
  }
}

// Load databases for a connection
const loadDatabases = async (nodeData, node) => {
  try {
    const response = await fetchMetaData(META_TYPES.SCHEMAS, { instanceId: nodeData.instanceId })
    
    if (response && response.code === 200 && response.data) {
      // Convert databases to tree nodes
      const databaseNodes = response.data.map(db => ({
        title: db.schemaName,
        key: `conn-${nodeData.instanceId}-db-${db.schemaName}`,
        type: 'database',
        instanceId: nodeData.instanceId,
        size: parseInt(db.schemaSize) || 0,
        schemaName: db.schemaName,
        charset: db.defaultCharacterSet_name,
        collation: db.defaultCollationName,
        isLeaf: false,
        // Initialize with standard object type folders
        children: createStandardFolders(nodeData.instanceId, db.schemaName)
      }))
      
      // Update node's children
      node.dataRef.children = databaseNodes
      
      // Force tree re-render by updating the reference
      updateTreeData()
      
    } else {
      message.error('加载数据库列表失败: ' + (response?.message || '未知错误'))
    }
  } catch (error) {
    console.error('获取数据库列表失败:', error)
    message.error('获取数据库列表失败: ' + (error.message || '未知错误'))
  }
}

// Create standard folder structure for database objects
const createStandardFolders = (instanceId, schemaName) => {
  return [
    createFolderNode('表', instanceId, schemaName, 'table'),
    createFolderNode('视图', instanceId, schemaName, 'view'),
    createFolderNode('触发器', instanceId, schemaName, 'trigger'),
    createFolderNode('函数', instanceId, schemaName, 'function'),
    createFolderNode('存储过程', instanceId, schemaName, 'procedure')
  ]
}

// Create a folder node
const createFolderNode = (title, instanceId, schemaName, objectType, tableName = '') => {
  // 生成唯一的key，包含表名信息（如果有）
  const keyParts = [`conn-${instanceId}`, `db-${schemaName}`]
  
  if (tableName) {
    keyParts.push(`table-${tableName}`)
  }
  
  keyParts.push(`${objectType}s`)
  
  return {
    title,
    key: keyParts.join('-'),
    type: 'folder',
    instanceId,
    schemaName,
    objectType,
    tableName,  // 保存表名信息
    isLeaf: false,
    children: []
  }
}

// Load folder contents based on object type
const loadFolderContents = async (nodeData, node) => {
  const instanceId = nodeData.instanceId
  const objectType = nodeData.objectType
  const schemaName = nodeData.schemaName
  
  // Prepare request parameters
  const params = {
    instanceId: instanceId,
    schemaName: schemaName
  }
  
  try {
    let response
    let objectNodes = []
    
    // Call appropriate API based on object type
    switch (objectType) {
      case 'table':
        objectNodes = await loadTables(params, nodeData)
        break
      case 'view':
        objectNodes = await loadViews(params, nodeData)
        break
      case 'column':
        objectNodes = await loadColumns(params, nodeData)
        break
      case 'index':
        objectNodes = await loadIndexes(params, nodeData)
        break
      case 'trigger':
        objectNodes = await loadTriggers(params, nodeData)
        break
      case 'function':
        objectNodes = await loadFunctions(params, nodeData)
        break
      case 'procedure':
        objectNodes = await loadProcedures(params, nodeData)
        break
    }
    
    // Update node's children
    node.dataRef.children = objectNodes
    
    // Force tree re-render
    updateTreeData()
  } catch (error) {
    console.error(`获取${nodeData.title}列表失败:`, error)
    message.error(`获取${nodeData.title}列表失败: ` + (error.message || '未知错误'))
  }
}

// Load tables
const loadTables = async (params, nodeData) => {
  const response = await fetchMetaData(META_TYPES.TABLES, params)
  if (response && response.code === 200 && response.data) {
    return response.data.map(table => ({
      title: table.tableName,
      key: `conn-${nodeData.instanceId}-db-${nodeData.schemaName}-table-${table.tableName}`,
      type: 'table',
      instanceId: nodeData.instanceId,
      schemaName: nodeData.schemaName,
      size: parseInt(table.tableSize) || 0,
      engine: table.engine,
      rows: table.tableRows,
      isLeaf: false,
      children: [
        createFolderNode('列', nodeData.instanceId, nodeData.schemaName, 'column', table.tableName),
        createFolderNode('索引', nodeData.instanceId, nodeData.schemaName, 'index', table.tableName)
      ]
    }))
  }
  return []
}

// Load views
const loadViews = async (params, nodeData) => {
  const response = await fetchMetaData(META_TYPES.VIEWS, params)
  if (response && response.code === 200 && response.data) {
    return response.data.map(view => ({
      title: view.viewName,
      key: `conn-${nodeData.instanceId}-db-${nodeData.schemaName}-view-${view.viewName}`,
      type: 'view',
      instanceId: nodeData.instanceId,
      schemaName: nodeData.schemaName,
      definition: view.viewDefinition,
      isLeaf: true
    }))
  }
  return []
}

// Load columns
const loadColumns = async (params, nodeData) => {
  const columnParams = {
    ...params,
    tableName: nodeData.tableName
  }
  const response = await fetchMetaData(META_TYPES.COLUMNS, columnParams)
  if (response && response.code === 200 && response.data) {
    return response.data.map(column => ({
      title: `${column.columnName}`,
      key: `conn-${nodeData.instanceId}-db-${nodeData.schemaName}-table-${nodeData.tableName}-column-${column.columnName}-${Date.now()}-${Math.random().toString(36).substring(2, 10)}`,
      type: 'column',
      instanceId: nodeData.instanceId,
      schemaName: nodeData.schemaName,
      tableName: nodeData.tableName,
      columnName: column.columnName,
      dataType: column.columnType,
      length: column.characterMaximumLength,
      nullable: column.isNullable === 'NO' ? false : true,
      defaultValue: column.columnDefault,
      comment: column.columnComment || '',
      isLeaf: true
    }))
  }
  return []
}

// Load indexes
const loadIndexes = async (params, nodeData) => {
  if (nodeData.tableName) {
    const indexParams = {
      ...params,
      tableName: nodeData.tableName
    }
    const response = await fetchMetaData(META_TYPES.INDEXES, indexParams)
    if (response && response.code === 200 && response.data) {
      // Group indexes by name
      const indexMap = {}
      response.data.forEach(index => {
        if (!indexMap[index.indexName]) {
          indexMap[index.indexName] = {
            name: index.indexName,
            type: index.indexType,
            isUnique: index.nonUnique === '0',
            columns: []
          }
        }
        indexMap[index.indexName].columns.push(index.columnName)
      })
      
      // Convert grouped indexes to nodes
      return Object.values(indexMap).map(index => ({
        title: `${index.name}${index.isUnique ? ' (UNIQUE)' : ''}`,
        key: `conn-${nodeData.instanceId}-db-${nodeData.schemaName}-table-${nodeData.tableName}-index-${index.name}-${Date.now()}-${Math.random().toString(36).substring(2, 10)}`,
        type: 'index',
        instanceId: nodeData.instanceId,
        schemaName: nodeData.schemaName,
        tableName: nodeData.tableName,
        indexName: index.name,
        indexType: index.type,
        isUnique: index.isUnique,
        columns: index.columns,
        isLeaf: true
      }))
    }
  }
  return []
}

// Load triggers
const loadTriggers = async (params, nodeData) => {
  const response = await fetchMetaData(META_TYPES.TRIGGERS, params)
  if (response && response.code === 200 && response.data) {
    return response.data.map(trigger => ({
      title: trigger.triggerName,
      key: `conn-${nodeData.instanceId}-db-${nodeData.schemaName}-trigger-${trigger.triggerName}`,
      type: 'trigger',
      instanceId: nodeData.instanceId,
      schemaName: nodeData.schemaName,
      table: trigger.tableName,
      event: trigger.event,
      timing: trigger.timing,
      definition: trigger.triggerDefinition,
      isLeaf: true
    }))
  }
  return []
}

// Load functions
const loadFunctions = async (params, nodeData) => {
  const response = await fetchMetaData(META_TYPES.FUNCTIONS, params)
  if (response && response.code === 200 && response.data) {
    return response.data.map(func => ({
      title: func.functionName,
      key: `conn-${nodeData.instanceId}-db-${nodeData.schemaName}-function-${func.functionName}`,
      type: 'function',
      instanceId: nodeData.instanceId,
      schemaName: nodeData.schemaName,
      parameters: func.parameters || [],
      returnType: func.returnType,
      definition: func.functionDefinition,
      isLeaf: true
    }))
  }
  return []
}

// Load procedures
const loadProcedures = async (params, nodeData) => {
  const response = await fetchMetaData(META_TYPES.PROCEDURES, params)
  if (response && response.code === 200 && response.data) {
    return response.data.map(proc => ({
      title: proc.procedureName,
      key: `conn-${nodeData.instanceId}-db-${nodeData.schemaName}-procedure-${proc.procedureName}`,
      type: 'procedure',
      instanceId: nodeData.instanceId,
      schemaName: nodeData.schemaName,
      parameters: proc.parameters || [],
      definition: proc.procedureDefinition,
      isLeaf: true
    }))
  }
  return []
}

// Update tree data by emitting event to parent
const updateTreeData = () => {
  emit('update:treeData', [...props.treeData])
}

// 处理节点点击事件
const handleNodeClick = async (nodeData) => {
  // 如果是连接节点，尝试连接数据库
  if (nodeData.type === 'connection') {
    const node = findNodeByKey(props.treeData, nodeData.key)
    if (node) {
      // 如果未连接，则连接数据库
      if (!node.connected) {
        await connectToDatabase(node, { dataRef: node })
        
        // 如果连接成功且节点未展开，则自动展开节点
        if (node.connected && !expandedKeys.value.includes(node.key)) {
          expandedKeys.value = [...expandedKeys.value, node.key]
          await loadDatabases(node, { dataRef: node })
        }
      } else {
        // 如果已连接，则显示状态信息
        message.info(`已连接到 ${node.title}`)
      }
    }
  }
}

// 处理节点选择事件
const handleSelect = (selectedKeys, { selected, node, selectedNodes }) => {
  if (selected && selectedKeys.length > 0) {
    const selectedNode = node.dataRef
    if (selectedNode) {
      emit('node-selected', selectedNode)
    }
  }
}

// Watch for selection changes
watch(selectedKeys, (newKeys) => {
  if (newKeys && newKeys.length > 0) {
    const selectedNode = findNodeByKey(props.treeData, newKeys[0])
    if (selectedNode) {
      emit('node-selected', selectedNode)
    }
  }
})

// Find a node by its key
const findNodeByKey = (nodes, key) => {
  for (const node of nodes) {
    if (node.key === key) {
      return node
    }
    if (node.children && node.children.length > 0) {
      const found = findNodeByKey(node.children, key)
      if (found) {
        return found
      }
    }
  }
  return null
}
</script>

<style scoped>
.database-tree-container {
  height: 100%;
  overflow: auto;
}

:deep(.ant-tree) {
  background: transparent;
}

:deep(.ant-tree-node-content-wrapper) {
  width: 100%;
  display: flex;
  align-items: center;
}

:deep(.ant-tree-title) {
  width: 100%;
  overflow: hidden;
}

:deep(.ant-tree-node-selected) {
  background-color: #e6f7ff !important;
}
</style>

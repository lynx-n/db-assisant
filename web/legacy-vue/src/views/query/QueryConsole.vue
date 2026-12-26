<template>
  <div class="query-layout">
    <!-- 顶部选择器区域 -->
    <div class="top-selectors">
      <div class="selectors-wrapper">
        <!-- 数据库类型选择器 -->
        <div class="selector-item">
          <a-select
            v-model:value="selectedDbType"
            size="small"
            placeholder="选择数据库类型"
            class="dbtype-select"
            :dropdown-style="{ maxHeight: '270px', overflow: 'auto' }"
          >
            <template #addonBefore>
              <DatabaseOutlined />
            </template>
            <a-select-option
              v-for="dbType in dbTypes"
              :key="dbType.value"
              :value="dbType.value"
            >
              {{ dbType.label }}
            </a-select-option>
          </a-select>
        </div>

        <!-- 实例选择器 -->
        <div class="selector-item">
          <a-select
            v-model:value="selectedInstance"
            size="small"
            placeholder="选择数据库实例"
            class="instance-select"
            :dropdown-style="{ maxHeight: '270px', overflow: 'auto' }"
            @change="handleInstanceChange"
          >
            <template #addonBefore>
              <DatabaseOutlined />
            </template>
            <a-select-option
              v-for="instance in instances"
              :key="instance.instanceId"
              :value="instance.instanceId"
            >
              <div class="instance-option">
                {{ instance.instanceName }}
                <span class="instance-info"
                  >{{ instance.ip }}:{{ instance.port }}</span
                >
              </div>
            </a-select-option>
          </a-select>
        </div>

        <!-- 数据库选择器 -->
        <div class="selector-item">
          <a-select
            v-model:value="selectedDatabase"
            size="small"
            placeholder="选择数据库"
            class="database-select"
            :dropdown-style="{ maxHeight: '300px', overflow: 'auto' }"
            @change="handleDatabaseChange"
            :disabled="!selectedInstance"
          >
            <template #addonBefore>
              <folder-outlined />
            </template>
            <a-select-option
              v-for="db in availableDatabases"
              :key="db.schemaName"
              :value="db.schemaName"
            >
              {{ db.schemaName }}
            </a-select-option>
          </a-select>
        </div>
      </div>
    </div>

    <!-- 主内容区域 -->
    <div class="main-content">
      <!-- 左侧面板 - 数据库树结构 -->
      <div class="left-panel">
        <!-- 面板标题 -->
        <div class="panel-header">
          <div class="panel-title">
            <DatabaseOutlined style="font-size: 14px" />
            <span style="font-size: 14px; margin: 0 4px;">数据库对象</span>
            <span class="current-db" v-if="selectedDatabase" style="margin-left: 8px; display: flex; align-items: center;">
              <span class="db-label" style="font-size: 12px; color: #666; margin-right: 4px;">当前操作:</span>
              <a-tag color="blue" size="small" style="margin: 0; font-size: 12px; line-height: 18px; height: 20px;">
                {{ selectedDatabase }}
              </a-tag>
            </span>
          </div>
        </div>

        <!-- 搜索框 -->
        <div class="search-box">
          <a-input-group compact class="search-input-group">
            <a-select
              v-model:value="searchType"
              size="small"
              style="width: 70px"
              :dropdown-style="{ maxHeight: '200px', overflow: 'auto' }"
            >
              <a-select-option value="database">数据库</a-select-option>
              <a-select-option value="table">表</a-select-option>
              <a-select-option value="field">字段</a-select-option>
            </a-select>
            <a-input-search
              v-model:value="searchText"
              placeholder="搜索表、视图、字段..."
              size="small"
              allow-clear
              style="width: calc(100% - 70px)"
            />
          </a-input-group>
        </div>

        <!-- 数据库树 -->
        <div class="tree-container">
          <database-tree
            v-model:treeData="treeData"
            :searchText="searchText"
            :searchType="searchType"
            :loading="treeLoading"
            @node-selected="handleNodeSelected"
          />
        </div>
      </div>

      <!-- 右侧面板 - 编辑区 -->
      <div class="right-panel">
        <!-- SQL编辑器区域 -->
        <div class="sql-editor">
          <div class="editor-toolbar">
            <div class="toolbar-left">
              <a-space size="small">
                <a-button type="primary" size="small" @click="runQuery">
                  <template #icon><play-circle-outlined /></template>
                  执行
                </a-button>
                <a-button size="small" @click="stopQuery">
                  <template #icon><stop-outlined /></template>
                  停止
                </a-button>
                <a-button size="small" @click="formatSql">
                  <template #icon><code-outlined /></template>
                  格式化
                </a-button>
                <a-button size="small" @click="showExecutionPlan">
                  <template #icon><apartment-outlined /></template>
                  执行计划
                </a-button>

                <!-- 我的SQL下拉框 -->
                <a-dropdown :trigger="['click']">
                  <a-button size="small">
                    我的SQL
                    <down-outlined />
                  </a-button>
                  <template #overlay>
                    <a-menu>
                      <a-sub-menu key="view" title="查看">
                        <a-menu-item
                          v-for="item in savedSqlList"
                          :key="item.id"
                          @click="loadSavedSql(item)"
                        >
                          {{ item.title }}
                        </a-menu-item>
                        <a-menu-divider v-if="savedSqlList.length > 0" />
                        <a-menu-item v-if="savedSqlList.length === 0" disabled
                          >暂无保存的SQL</a-menu-item
                        >
                      </a-sub-menu>
                      <a-menu-item key="save" @click="showSaveSqlModal"
                        >保存</a-menu-item
                      >
                      <a-menu-item key="edit" @click="showEditSqlModal"
                        >编辑</a-menu-item
                      >
                    </a-menu>
                  </template>
                </a-dropdown>
              </a-space>
            </div>

            <div class="toolbar-right">
              <!-- 工具栏右侧区域，数据库选择器已移至顶部 -->
            </div>
          </div>
          <div class="editor-content">
            <div class="monaco-editor-container" ref="editorContainer"></div>
          </div>

          <!-- 查询结果区域 -->
          <div class="query-result">
            <a-tabs
              v-model:activeKey="activeTab"
              class="result-tabs"
              @change="handleTabChange"
              type="card"
              size="small"
              :tab-bar-style="{
                margin: 0,
                padding: '8px 12px 0',
                borderBottom: '1px solid #f0f0f0',
                backgroundColor: '#fafafa'
              }"
            >
              <!-- 历史记录标签页 -->
              <a-tab-pane key="history" tab="历史记录">
                <QueryHistoryTab
                  :history-data="Array.isArray(queryHistory) ? queryHistory : []"
                  :history-columns="historyColumns"
                  :table-columns="historyColumns"
                  @use-history="loadHistorySQL"
                  @refresh-history="fetchHistoryRecords"
                />
              </a-tab-pane>

              <!-- 查询结果标签页 -->
              <a-tab-pane key="result" tab="查询结果">
                <div class="result-info" v-if="queryResult.executeTime">
                  <a-space>
                    <a-tag color="blue" v-if="queryResult.time">
                      <ClockCircleOutlined /> {{ queryResult.time }} 秒
                    </a-tag>
                    <a-tag color="green" v-if="queryResult.rowCount">
                      <UnorderedListOutlined /> {{ queryResult.rowCount }} 行
                    </a-tag>
                  </a-space>
                </div>
                <QueryResultTab
                  :result-data="resultData"
                  :result-columns="resultColumns"
                  :query-result="queryResult"
                />
              </a-tab-pane>
            </a-tabs>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>
<script setup>
import {
  ref,
  computed,
  onMounted,
  onBeforeUnmount,
  nextTick,
  watch,
} from "vue";
import { listInstance, getMetaInfo } from "../../api/instance";
import { message } from "ant-design-vue";
import * as monaco from "monaco-editor";
import DatabaseTree from "./DatabaseTree.vue";
import QueryHistoryTab from './QueryHistoryTab.vue';
import QueryResultTab from './QueryResultTab.vue';
import {
  TableOutlined,
  CloseOutlined,
  CopyOutlined,
  DeleteOutlined,
  DownloadOutlined,
  PlayCircleOutlined,
  StopOutlined,
  SaveOutlined,
  HistoryOutlined,
  FileTextOutlined,
  CheckOutlined,
  ExclamationCircleOutlined,
  InfoCircleOutlined,
  CloseCircleOutlined,
  LoadingOutlined,
  CodeOutlined,
  FileOutlined,
  ClockCircleOutlined,
  UnorderedListOutlined,
} from '@ant-design/icons-vue';
// 引入查询相关 API
import {
  executeQuery,
  getExecutionPlan,
  killSession,
  getQueryHistory,
  addQueryHistory,
  saveSql,
  getSavedSqlList,
  updateSavedSql,
  deleteSavedSql,
} from "../../api/query";

// 数据库类型列表
const dbTypes = ref([
  { label: "MySQL", value: "mysql" },
  { label: "PostgreSQL", value: "postgresql" },
  { label: "Oracle", value: "oracle" },
  { label: "SQL Server", value: "sqlserver" },
  { label: "SQLite", value: "sqlite" },
  { label: "MongoDB", value: "mongodb" },
  { label: "Redis", value: "redis" },
]);
const selectedDbType = ref("mysql");

// 数据库实例列表
const instances = ref([]);
const selectedInstance = ref(undefined);
const treeLoading = ref(false);
const searchText = ref("");
const searchType = ref("数据库"); // 搜索类型：全部、实例、数据库、表、字段

// 获取数据库实例列表
const fetchInstances = async () => {
  try {
    const response = await listInstance({ page: 1, pageSize: 100 });
    instances.value = response.data;
  } catch (error) {
    message.error("获取实例列表失败: " + error.message);
  }
};

// 数据库相关数据
const selectedDatabase = ref(undefined);
const availableDatabases = ref([]);

// 树形数据
const treeData = ref([]);

// 引入元数据 API
import { fetchMetaData, META_TYPES } from "../../api/meta";

// 处理实例变更时初始化树数据并加载数据库列表
const handleInstanceChange = async (instanceId) => {
  treeLoading.value = true;
  selectedDatabase.value = ""; // 重置选中的数据库
  availableDatabases.value = []; // 重置数据库列表

  try {
    // 获取选中实例的信息
    const selectedInstanceData = instances.value.find(
      (i) => i.instanceId === instanceId
    );
    if (selectedInstanceData) {
      // 创建连接节点
      treeData.value = [
        {
          title: selectedInstanceData.instanceName,
          key: `conn-${selectedInstanceData.instanceId}`,
          type: "connection",
          instanceId: selectedInstanceData.instanceId,
          dbType: selectedInstanceData.dbType,
          host: selectedInstanceData.host,
          port: selectedInstanceData.port,
          username: selectedInstanceData.username,
          children: [],
          connected: false,
          isLeaf: false,
        },
      ];

      // 重置搜索
      searchText.value = "";
      message.success(`已选择实例 ${selectedInstanceData.instanceName}`);

      // 尝试获取可用的数据库列表
      try {
        const response = await fetchMetaData(META_TYPES.SCHEMAS, {
          instanceId,
        });
        if (response && response.code === 200 && response.data) {
          // 将数据库信息转换为选择器所需的格式
          availableDatabases.value = response.data.map((db) => ({
            schemaName: db.schemaName || db.name,
            id: db.id,
          }));
          console.log("加载数据库列表成功:", availableDatabases.value);
        }
      } catch (error) {
        console.error("加载数据库列表失败:", error);
      }
    }
  } catch (error) {
    console.error("加载数据库列表失败:", error);
    message.error(`加载数据库列表失败: ${error.message || "未知错误"}`);
  } finally {
    treeLoading.value = false;
  }
};

// 处理数据库选择变更
const handleDatabaseChange = (schemaName) => {
  console.log("当前选中数据库:", schemaName);
  fetchHistoryRecords();
};

// 处理节点选择
const handleNodeSelected = (nodeData) => {
  if (nodeData) {
    // 根据节点类型执行不同操作
    if (nodeData.type === "table") {
      // 生成表查询SQL
      generateTableQuery(nodeData);
    } else if (nodeData.type === "view") {
      // 生成视图查询SQL
      generateViewQuery(nodeData);
    } else if (nodeData.type === "function" || nodeData.type === "procedure") {
      // 显示函数或存储过程定义
      showObjectDefinition(nodeData);
    }
  }
};

// SQL 编辑器
const sqlContent = ref("");

// Monaco Editor相关
const editorContainer = ref(null);
let editor = null;

// Monaco Editor配置
const monacoOptions = {
  fontSize: 14,
  tabSize: 2,
  minimap: { enabled: true },
  scrollBeyondLastLine: false,
  automaticLayout: true,
  lineNumbers: "on",
  folding: true,
  wordWrap: "on",
  suggestOnTriggerCharacters: true,
  formatOnPaste: true,
  formatOnType: true,
  snippetSuggestions: "top",
  lineDecorationsWidth: 1,
  cursorStyle: "line",
  cursorWidth: 1,
  cursorBlinking: "solid",
  scrollbar: {
    vertical: "auto",
    horizontal: "auto",
    verticalScrollbarSize: 12,
    horizontalScrollbarSize: 12,
  },
  theme: "vs",
  language: "sql",
};

// 导入 SQL 关键字和函数列表
import { sqlKeywords, sqlFunctions } from "../../utils/sqlKeywords.js";

// 注册自定义的SQL补全提供程序
const registerSqlCompletionProvider = () => {
  monaco.languages.registerCompletionItemProvider("sql", {
    provideCompletionItems: (model, position) => {
      const word = model.getWordUntilPosition(position);
      const range = {
        startLineNumber: position.lineNumber,
        endLineNumber: position.lineNumber,
        startColumn: word.startColumn,
        endColumn: word.endColumn,
      };

      // 关键字提示
      const keywordSuggestions = sqlKeywords.map((keyword) => ({
        label: keyword,
        kind: monaco.languages.CompletionItemKind.Keyword,
        insertText: keyword,
        range: range,
      }));

      // 函数提示
      const functionSuggestions = sqlFunctions.map((func) => ({
        label: func,
        kind: monaco.languages.CompletionItemKind.Function,
        insertText: func,
        range: range,
      }));

      return {
        suggestions: [...keywordSuggestions, ...functionSuggestions],
      };
    },
  });
};

// 初始化Monaco Editor
const initMonacoEditor = () => {
  if (editorContainer.value) {
    // 注册补全提供程序
    registerSqlCompletionProvider();

    // 创建编辑器
    editor = monaco.editor.create(editorContainer.value, {
      value: sqlContent.value,
      ...monacoOptions,
    });

    // 监听内容变化
    editor.onDidChangeModelContent(() => {
      sqlContent.value = editor.getValue();
    });
  }
};

// 销毁编辑器
const disposeEditor = () => {
  if (editor) {
    editor.dispose();
    editor = null;
  }
};
const selectedHistory = ref(undefined);

// 我的SQL相关数据
const savedSqlList = ref([]);

// 已保存SQL表格列定义
const savedSqlColumns = [
  {
    title: "标题",
    dataIndex: "title",
    key: "title",
    ellipsis: true,
  },
  {
    title: "创建时间",
    dataIndex: "createTime",
    key: "createTime",
    width: 180,
  },
  {
    title: "适用范围",
    dataIndex: "scope",
    key: "scope",
    width: 100,
  },
  {
    title: "操作",
    key: "action",
    width: 120,
  },
];

// 查询结果
const activeTab = ref("history");
const queryResult = ref({ time: null });
const resultColumns = ref([]);
const resultData = ref([]);
const tablePagination = {
  total: 0,
  current: 1,
  pageSize: 10,
  showSizeChanger: true,
  showQuickJumper: true,
};

// 历史记录
const queryHistory = ref([]);

// 处理标签页切换
const handleTabChange = (key) => {
  activeTab.value = key;
  console.log("标签页切换到:", key);
  if (key === "history") {
    // 切换到历史记录标签页时，确保加载历史记录数据
    fetchHistoryRecords();
  }
};

// 获取查询历史记录
const fetchHistoryRecords = async () => {
  console.log("开始获取历史记录，当前标签页:", activeTab.value);

  if (!selectedInstance.value) {
    console.log("未选择实例，清空历史记录");
    queryHistory.value = []; // 清空历史记录，避免显示旧数据
    return;
  }

  try {
    const params = {
      instanceId: selectedInstance.value,
      page: 1,
      schemaName: selectedDatabase.value,
      pageSize: 100,
    };

    console.log("请求参数:", params);
    const response = await getQueryHistory(params);
    console.log("API响应原始数据:", response);

    if (response && response.code === 200) {
      // 处理返回的数据
      const records = response.data.records || response.data;
      console.log("处理后的记录数:", records.length);
      queryHistory.value = records.map((item) => {
        return {
          key: item.id || `history-${Date.now()}-${Math.random().toString(36).substr(2, 9)}`,
          id: item.id || "",
          instanceId: item.instanceId || selectedInstance.value || "",
          sql: item.sql || "",
          createTime: item.createTime || new Date().toLocaleString("zh-CN", { hour12: false }),
          executeTime: item.executeTime || "",
          result: item.result || "",
          status: item.status || "unknown",
          schemaName: item.schemaName || selectedDatabase.value || "",
        };
      });
      console.log("更新后的queryHistory长度:", queryHistory.value.length);

    } else {
      message.error(`获取历史记录失败: ${response?.message || "未知错误"}`);
    }
  } catch (error) {
    console.error("获取历史记录出错:", error);
    message.error(`获取历史记录出错: ${error.message || "未知错误"}`);
  }
};

// 历史记录表格列定义
const historyColumns = [
  {
    title: "ID",
    dataIndex: "id",
    key: "id",
    ellipsis: true,
    width: "10%",
  },
  {
    title: "实例ID",
    dataIndex: "instanceId",
    key: "instanceId",
    ellipsis: true,
    width: "10%",
  },
  {
    title: "数据库",
    dataIndex: "schemaName",
    key: "schemaName",
    ellipsis: true,
    width: "8%",
  },
  {
    title: "查询SQL",
    dataIndex: "sql",
    key: "sql",
    ellipsis: true,
    width: "25%",
  },
  {
    title: "执行时间",
    dataIndex: "executeTime",
    key: "executeTime",
    width: "8%",
    ellipsis: true,
    align: "center",
  },
  {
    title: "状态",
    dataIndex: "status",
    key: "status",
    width: "8%",
    align: "center",
  },
  {
    title: "执行结果",
    dataIndex: "result",
    key: "result",
    width: "12%",
  },
  {
    title: "创建时间",
    dataIndex: "createTime",
    key: "createTime",
    width: "10%",
    ellipsis: true,
    align: "center",
  },
  {
    title: "操作",
    key: "action",
    width: "9%",
    align: "center",
  },
];

const historyValues = [
  {
    id: "620648db-c69a-44a0-ac24-325f40f4ab1e",
    instanceId: "i-2ze4b2t3wd7896xz1",
    schemaName: "db_assistant",
    sql: "select * from t_db_instance",
    status: "success",
    result: "query success",
    executeTime: 0.000954125,
    createTime: "2025-06-02T21:19:32+08:00",
  },
];

// 加载历史SQL到编辑器
const loadHistorySQL = (record) => {
  if (record && record.sql && editor) {
    editor.setValue(record.sql);
    sqlContent.value = record.sql; // 同步更新 sqlContent
    message.success("已加载历史SQL到编辑器");
  } else {
    console.warn('加载 SQL 失败:', { record, editorExists: !!editor });
  }
};

// 复制历史SQL到剪贴板
const copyHistorySQL = (sql) => {
  if (sql) {
    navigator.clipboard.writeText(sql).then(
      () => {
        message.success("SQL已复制到剪贴板");
      },
      () => {
        message.error("复制失败，请手动复制");
      }
    );
  }
};

// 执行查询
const runQuery = async () => {
  if (!selectedInstance.value) {
    message.warning("请先选择数据库实例");
    return;
  }

  if (!sqlContent.value || sqlContent.value.trim() === "") {
    message.warning("SQL内容不能为空");
    return;
  }

  try {
    activeTab.value = "result";
    resultData.value = [];
    resultColumns.value = [];
    queryResult.value = { time: null };

    // 显示加载状态
    const loadingMessage = message.loading("正在执行查询...", 0);

    const startTime = new Date().getTime();

    // 使用导入的API函数
    const response = await executeQuery({
      instanceId: selectedInstance.value,
      schemaName: selectedDatabase.value,
      sql: sqlContent.value,
      timeout: 30000, // 默认30秒超时
    });

    const endTime = new Date().getTime();
    let executionTime = ((endTime - startTime) / 1000).toFixed(3);

    // 关闭加载提示
    loadingMessage();

    // 添加调试日志
    console.log("查询响应数据:", response);

    if (response && response.code === 200) {
      // 如果响应中包含执行时间，使用响应中的执行时间
      executionTime = (
        response.data?.executeTime ||
        response.executeTime ||
        0
      ).toFixed(3);

      // 获取结果数据，兼容不同的响应格式
      const queryResults = response.data?.result || response.result || [];

      // 处理返回的数据
      if (queryResults && queryResults.length > 0) {
        // 从第一条记录中获取所有列名
        const firstRow = queryResults[0];
        const columnKeys = Object.keys(firstRow);

        // 生成列信息
        resultColumns.value = columnKeys.map((key) => {
          // 创建基本的列配置
          const columnConfig = {
            title: key,
            dataIndex: key,
            key: key,
            ellipsis: true,
            width: 150,
            resizable: true,
            sorter: (a, b) => {
              // 数字类型使用数字比较
              if (!isNaN(a[key]) && !isNaN(b[key])) {
                return a[key] - b[key];
              }
              // 字符串类型使用字符串比较
              return (a[key]?.toString() || "").localeCompare(
                b[key]?.toString() || ""
              );
            },
            // 添加搜索功能
            filterSearch: true,
            filterMode: "menu",
            filters: Array.from(
              new Set(resultData.value.map((item) => item[key]))
            )
              .map((value) => ({
                text: value?.toString() || "",
                value: value?.toString() || "",
              }))
              .filter((item) => item.value !== "")
              .slice(0, 50), // 限制50个选项
            onFilter: (value, record) =>
              record[key]
                ?.toString()
                .toLowerCase()
                .includes(value.toLowerCase()),
          };
          return columnConfig;
        });

        // 设置结果数据
        resultData.value = queryResults;
      } else {
        // 没有数据时清空列和结果
        resultColumns.value = [];
        resultData.value = [];
      }

      // 刷新历史记录列表
      fetchHistoryRecords();

      // 查询成功后切换到结果标签页
      nextTick(() => {
        activeTab.value = "result";
        message.success(
          `查询成功，耗时${executionTime}秒，返回${resultData.value.length}条记录`
        );
      });
    } else {
      message.error(`查询失败: ${response?.message || "未知错误"}`);

      // 刷新历史记录列表
      fetchHistoryRecords();
    }
  } catch (error) {
    message.error(`执行查询出错: ${error.message || "未知错误"}`);

    // 刷新历史记录列表
    fetchHistoryRecords();
  }
};

// 当前正在执行的查询会话 ID
const currentSessionId = ref(null);

// 停止查询
const stopQuery = async () => {
  if (!currentSessionId.value) {
    message.warning("没有正在执行的查询");
    return;
  }

  try {
    const response = await killSession({
      instanceId: selectedInstance.value,
      sessionId: currentSessionId.value,
    });

    if (response && response.code === 200) {
      message.success("查询已终止");
      currentSessionId.value = null;
    } else {
      message.error(`终止查询失败: ${response?.message || "未知错误"}`);
    }
  } catch (error) {
    message.error(`终止查询出错: ${error.message || "未知错误"}`);
  }
};

// 格式化SQL
const formatSql = () => {
  if (!sqlContent.value || sqlContent.value.trim() === "") {
    message.warning("SQL内容不能为空");
    return;
  }

  // 简单的SQL格式化逻辑
  try {
    const formattedSql = sqlContent.value
      .replace(/\s+/g, " ")
      .replace(/\s*,\s*/g, ", ")
      .replace(/\s*=\s*/g, " = ")
      .replace(/\s*>\s*/g, " > ")
      .replace(/\s*<\s*/g, " < ")
      .replace(/\s*\(\s*/g, " (")
      .replace(/\s*\)\s*/g, ") ")
      .replace(/\s+AND\s+/gi, "\nAND ")
      .replace(/\s+OR\s+/gi, "\nOR ")
      .replace(/\s+FROM\s+/gi, "\nFROM ")
      .replace(/\s+WHERE\s+/gi, "\nWHERE ")
      .replace(/\s+GROUP\s+BY\s+/gi, "\nGROUP BY ")
      .replace(/\s+HAVING\s+/gi, "\nHAVING ")
      .replace(/\s+ORDER\s+BY\s+/gi, "\nORDER BY ")
      .replace(/\s+LIMIT\s+/gi, "\nLIMIT ")
      .replace(/\s+UNION\s+/gi, "\nUNION\n")
      .replace(/\s+JOIN\s+/gi, "\nJOIN ")
      .replace(/\s+LEFT\s+JOIN\s+/gi, "\nLEFT JOIN ")
      .replace(/\s+RIGHT\s+JOIN\s+/gi, "\nRIGHT JOIN ")
      .replace(/\s+INNER\s+JOIN\s+/gi, "\nINNER JOIN ")
      .replace(/\s+ON\s+/gi, "\n  ON ")
      .replace(/^\s+SELECT\s+/gi, "SELECT ")
      .replace(/^SELECT/gi, "SELECT")
      .trim();

    sqlContent.value = formattedSql;
    message.success("SQL格式化成功");
  } catch (error) {
    message.error("SQL格式化失败: " + error.message);
  }
};

// 显示执行计划
const showExecutionPlan = async () => {
  if (!selectedInstance.value) {
    message.warning("请先选择数据库实例");
    return;
  }

  if (!sqlContent.value || sqlContent.value.trim() === "") {
    message.warning("SQL内容不能为空");
    return;
  }

  try {
    activeTab.value = "result";
    resultData.value = [];
    resultColumns.value = [];
    queryResult.value = { time: null };

    // 显示加载状态
    const loadingMessage = message.loading("正在获取执行计划...", 0);

    const startTime = new Date().getTime();

    // 使用导入的API函数
    const response = await getExecutionPlan({
      instanceId: selectedInstance.value,
      schemaName: selectedDatabase.value,
      sql: sqlContent.value,
    });

    const endTime = new Date().getTime();
    const executionTime = ((endTime - startTime) / 1000).toFixed(3);

    // 关闭加载提示
    loadingMessage();

    if (response && response.code === 200) {
      queryResult.value.time = executionTime;

      // 处理返回的列信息
      if (response.data && response.data.columns) {
        resultColumns.value = response.data.columns.map((col) => ({
          title: col.name,
          dataIndex: col.name,
          key: col.name,
          ellipsis: true,
        }));
      } else {
        // 默认列
        resultColumns.value = [
          { title: "id", dataIndex: "id", key: "id" },
          {
            title: "select_type",
            dataIndex: "select_type",
            key: "select_type",
          },
          { title: "table", dataIndex: "table", key: "table" },
          { title: "type", dataIndex: "type", key: "type" },
          {
            title: "possible_keys",
            dataIndex: "possible_keys",
            key: "possible_keys",
          },
          { title: "key", dataIndex: "key", key: "key" },
          { title: "key_len", dataIndex: "key_len", key: "key_len" },
          { title: "ref", dataIndex: "ref", key: "ref" },
          { title: "rows", dataIndex: "rows", key: "rows" },
          { title: "Extra", dataIndex: "Extra", key: "Extra" },
        ];
      }

      // 处理返回的数据
      if (response.data && response.data.rows) {
        resultData.value = response.data.rows;
      }

      message.success("执行计划获取成功");
    } else {
      message.error(`获取执行计划失败: ${response?.message || "未知错误"}`);
    }
  } catch (error) {
    message.error(`获取执行计划出错: ${error.message || "未知错误"}`);
  }
};

// 加载历史查询
const loadHistoryQuery = (record) => {
  if (editor) {
    editor.setValue(record.sql);
  } else {
    sqlContent.value = record.sql;
  }
  selectedHistory.value = record.id;
  message.success("已加载历史查询");
};

// 删除历史查询
const deleteHistoryQuery = async (record) => {
  try {
    // 注意：如果后端有删除历史查询的API，应该在这里调用
    // 目前只是前端删除
    const index = queryHistory.value.findIndex((item) => item.id === record.id);
    if (index !== -1) {
      queryHistory.value.splice(index, 1);
      message.success("历史记录删除成功");
    }
  } catch (error) {
    message.error(`删除历史记录出错: ${error.message || "未知错误"}`);
  }
};

// 获取状态颜色
const getStatusColor = (status) => {
  switch (status) {
    case "success":
      return "success";
    case "error":
      return "error";
    case "warning":
      return "warning";
    case "running":
      return "processing";
    case "pending":
      return "default";
    default:
      return "default";
  }
};

// 获取状态文本
const getStatusText = (status) => {
  switch (status) {
    case "success":
      return "成功";
    case "error":
      return "失败";
    case "warning":
      return "警告";
    case "running":
      return "执行中";
    case "pending":
      return "等待中";
    default:
      return "未知";
  }
};

// 显示对象定义
const showObjectDefinition = (nodeData) => {
  if (!nodeData || !nodeData.definition) return;

  // 在编辑器中显示对象定义
  if (editor) {
    editor.setValue(nodeData.definition);
  } else {
    sqlContent.value = nodeData.definition;
  }
};

// 实例变化时加载相关数据
const handleInstanceDataLoad = () => {
  if (selectedInstance.value) {
    // 加载已保存的SQL列表
    fetchSavedSqlList();
  }
};

// 监听实例变化
const watchSelectedInstance = () => {
  watch(
    () => selectedInstance.value,
    (newVal, oldVal) => {
      if (newVal && newVal !== oldVal) {
        handleInstanceDataLoad();
      }
    }
  );
};

// 页面加载时获取数据
onMounted(() => {
  // 获取实例列表
  fetchInstances();

  // 初始化Monaco编辑器
  setTimeout(() => {
    initMonacoEditor();
  }, 100);

  // 监听实例变化
  watchSelectedInstance();
});

onBeforeUnmount(() => {
  // 销毁编辑器
  disposeEditor();
});
</script>

<style scoped>
.query-layout {
  height: calc(100vh - 64px);
  display: flex;
  flex-direction: column;
  background: #fff;
}

.top-selectors {
  display: flex;
  align-items: center;
  padding: 12px 16px;
  background-color: #f5f5f5;
  border-bottom: 1px solid #e8e8e8;
  gap: 16px;
}

.main-content {
  display: flex;
  flex: 1;
  overflow: hidden;
}

.left-panel {
  width: 300px;
  border-right: 1px solid #f0f0f0;
  padding: 16px;
  overflow-y: auto;
  display: flex;
  flex-direction: column;
}

.panel-header {
  margin-bottom: 16px;
  padding-bottom: 12px;
  border-bottom: 1px solid #f0f0f0;
}

.panel-title {
  font-size: 16px;
  font-weight: 500;
  color: #1890ff;
  display: flex;
  align-items: center;
}

.panel-title span {
  margin-left: 8px;
}

/* 移除搜索框组件的圆角 */
:deep(.ant-input-search .ant-input-group .ant-input-affix-wrapper:not(:last-child)) {
  border-radius: 0;
}

.section-label {
  font-size: 13px;
  color: #666;
  margin-bottom: 8px;
  font-weight: 500;
}

.instance-selector {
  margin-bottom: 16px;
  position: relative;
}

:deep(.db-instance-select .ant-select-selector) {
  height: 32px !important;
  background-color: #f5f7fa !important;
  border-radius: 4px !important;
  padding-left: 12px !important;
  padding-right: 12px !important;
  transition: all 0.3s !important;
  display: flex;
  align-items: center;
  justify-content: center;
}

:deep(.db-instance-select:hover .ant-select-selector) {
  background-color: #e6f7ff !important;
}

:deep(.db-instance-select .ant-select-selection-item) {
  line-height: 30px !important;
  font-weight: 500;
  display: flex;
  align-items: center;
  justify-content: center;
  width: 100%;
}

.instance-option {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 4px 0;
  width: 100%;
}

.search-box {
  margin-bottom: 16px;
}

.instance-info {
  font-size: 11px;
}

:deep(.ant-select-selection-item .instance-info) {
  font-size: 11px;
}

/* 树节点样式 */
.tree-node {
  display: flex;
  align-items: center;
  padding: 2px 0;
}

.node-icon {
  margin-right: 6px;
  display: flex;
  align-items: center;
}

.node-content {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  flex: 1;
}

.node-title {
  font-weight: 500;
  margin-right: 4px;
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

.icon-procedure,
.icon-function {
  color: #fa8c16;
}

.icon-trigger {
  color: #f5222d;
}

/* 节点类型样式 */
.database-title {
  color: #1890ff;
}

.table-title {
  color: #52c41a;
}

.column-title {
  font-weight: normal;
}

/* 信息标签样式 */
.type-info,
.size-info {
  font-size: 12px;
  color: #999;
  margin-left: 4px;
}

.column-type {
  color: #722ed1;
}

/* 错误结果样式 */
.error-result {
  color: #f5222d;
  font-weight: 500;
}

.right-panel {
  flex: 1;
  display: flex;
  flex-direction: column;
  padding: 16px;
  overflow: hidden;
}

.sql-editor {
  margin-bottom: 16px;
}

.editor-toolbar {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 8px;
}

.toolbar-left {
  display: flex;
  align-items: center;
}

.toolbar-right {
  display: flex;
  align-items: center;
  justify-content: flex-end;
}

.editor-content {
  border: 1px solid #d9d9d9;
  border-radius: 2px;
  background-color: #ffffff;
}

.monaco-editor-container {
  width: 100%;
  height: 300px;
  overflow: hidden;
}

.query-result {
  flex: 1;
  overflow: hidden;
  display: flex;
  flex-direction: column;
  padding: 5px;
  border-top: 1px solid #f0f0f0;
}

:deep(.result-tabs) {
  display: flex;
  flex-direction: column;
  height: 100%;
}

:deep(.result-tabs .ant-tabs-content) {
  flex: 1;
  overflow: hidden;
}

:deep(.result-tabs .ant-tabs-tabpane) {
  height: 100%;
  overflow: hidden;
  display: flex;
  flex-direction: column;
}

:deep(.ant-table-wrapper) {
  margin-bottom: 0;
}

:deep(.ant-pagination) {
  margin: 8px 0 !important;
}

.result-table,
.history-table {
  flex: 1;
  display: flex;
  flex-direction: column;
}

:deep(.ant-table-wrapper) {
  flex: 1;
  display: flex;
  flex-direction: column;
  overflow: hidden;
}

:deep(.ant-spin-nested-loading) {
  flex: 1;
  display: flex;
  flex-direction: column;
  overflow: hidden;
}

:deep(.ant-spin-container) {
  flex: 1;
  display: flex;
  flex-direction: column;
  overflow: hidden;
}

:deep(.ant-table) {
  flex: 1;
  display: flex;
  flex-direction: column;
  overflow: hidden;
}

:deep(.ant-table-container) {
  flex: 1;
  display: flex;
  flex-direction: column;
  overflow: hidden;
}

:deep(.ant-table-body) {
  flex: 1;
  overflow: auto !important;
}

:deep(.ant-table-pagination) {
  flex-shrink: 0;
  margin: 16px 0 !important;
  padding: 0 16px;
}

/* 顶部选择器区域样式 */
.top-selectors {
  display: flex;
  align-items: center;
  padding: 4px 12px;
  background-color: #fff;
  border-bottom: 1px solid #e8e8e8;
  gap: 16px;
}

.selectors-wrapper {
  display: flex;
  align-items: center;
  gap: 10px;
}

.selector-item {
  display: flex;
  align-items: center;
}

.dbtype-select {
  width: 120px;
}

.instance-select {
  width: 230px;
}

.database-select {
  width: 180px;
}

:deep(.ant-select-selector) {
  height: 24px !important;
  padding: 0 8px !important;
  display: flex !important;
  align-items: center !important;
  border-radius: 2px !important;
  border: 1px solid #d9d9d9 !important;
  background-color: #fff !important;
  transition: all 0.2s !important;
  font-size: 12px !important;
}

:deep(.ant-select:hover .ant-select-selector) {
  border-color: #40a9ff !important;
}

:deep(.ant-select-focused .ant-select-selector) {
  border-color: #40a9ff !important;
  box-shadow: 0 0 0 2px rgba(24, 144, 255, 0.2) !important;
}

:deep(.ant-select-selection-search) {
  display: flex !important;
  align-items: center !important;
  height: 100% !important;
}

:deep(.ant-select-selection-item) {
  display: flex !important;
  align-items: center !important;
  height: 100% !important;
  font-size: 12px !important;
  color: rgba(0, 0, 0, 0.85) !important;
  line-height: 22px !important;
}

:deep(.ant-select-arrow) {
  color: rgba(0, 0, 0, 0.45) !important;
  font-size: 10px !important;
}

:deep(.ant-select-disabled .ant-select-selector) {
  background-color: #f5f5f5 !important;
  color: #bfbfbf !important;
}

.tree-container {
  flex: 1;
  overflow: auto;
  margin-top: 10px;
}

.instance-option {
  display: flex;
  justify-content: space-between;
  align-items: center;
  width: 100%;
}

.instance-info {
  color: #999;
  font-size: 12px;
  margin-left: 8px;
}

/* 工具栏样式 */
.toolbar-right {
  display: flex;
  align-items: center;
}

.db-select {
  margin-left: 0;
}

:deep(.db-select .ant-select-selector) {
  border-radius: 4px;
  height: 32px !important;
  background-color: #f5f5f5 !important;
  border: 1px solid #e0e0e0 !important;
  padding-left: 12px !important;
  transition: all 0.3s !important;
}

:deep(.db-select:hover .ant-select-selector) {
  background-color: #e6f7ff !important;
  border-color: #91d5ff !important;
}

:deep(.db-select.ant-select-focused .ant-select-selector) {
  box-shadow: 0 0 0 2px rgba(24, 144, 255, 0.2) !important;
  border-color: #40a9ff !important;
}

:deep(.db-select .ant-select-selection-placeholder) {
  color: #8c8c8c;
  font-size: 13px;
  opacity: 1 !important;
  line-height: 30px;
}

/* 数据库选择器标签 */
.db-selection-label {
  font-size: 14px;
  color: #595959;
  margin-right: 10px;
  display: flex;
  align-items: center;
}

:deep(.db-select .ant-select-selection-item) {
  font-size: 13px;
  font-weight: 500;
  color: #1890ff;
}

:deep(.db-select .ant-select-arrow) {
  color: #1890ff;
}

:deep(.ant-select-dropdown) {
  border-radius: 4px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.15);
}

:deep(.ant-select-item) {
  padding: 8px 12px;
  font-size: 13px;
}

:deep(.ant-select-item-option-selected) {
  font-weight: 500;
  background-color: #e6f7ff;
}

/* 下拉菜单样式 */
:deep(.ant-select-dropdown) {
  border-radius: 4px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.15);
}

:deep(.ant-select-item) {
  padding: 8px 12px;
  font-size: 13px;
}

:deep(.ant-select-item-option-selected) {
  font-weight: 500;
  background-color: #e6f7ff;
}

.result-info {
  margin-bottom: 8px;
  color: #666;
}

:deep(.result-tabs) {
  height: 100%;
  display: flex;
  flex-direction: column;
}

.query-result {
  display: flex;
  flex-direction: column;
  height: 100%;
  background: #fff;
  border-radius: 4px;
  border: 1px solid #f0f0f0;
}

.result-tabs {
  flex: 1;
  display: flex;
  flex-direction: column;
}

.result-tabs :deep(.ant-tabs-nav) {
  margin: 0;
  border-bottom: 1px solid #f0f0f0;
}

.result-tabs :deep(.ant-tabs-nav::before) {
  border: none;
}

.result-tabs :deep(.ant-tabs-tab) {
  padding: 4px 12px !important;
  margin: 0 4px 0 0 !important;
  font-size: 13px;
  border: none !important;
  background: transparent !important;
}

.result-tabs :deep(.ant-tabs-tab-active) {
  background: #fff !important;
  font-weight: 500;
}

.result-tabs :deep(.ant-tabs-content) {
  flex: 1;
  overflow: auto;
  padding: 12px;
  background-color: #fff;
}

.result-tabs :deep(.ant-tabs-content-holder) {
  flex: 1;
  overflow: hidden;
}

.result-info {
  padding: 8px 0;
  border-bottom: 1px solid #f5f5f5;
}

.result-info :deep(.ant-tag) {
  margin: 0;
  display: inline-flex;
  align-items: center;
  gap: 4px;
  height: 24px;
  padding: 0 8px;
  border: none;
}

.result-info :deep(.anticon) {
  font-size: 12px;
}

.result-info {
  margin-bottom: 12px;
}

.result-info :deep(.ant-tag) {
  margin-right: 12px;
  font-size: 12px;
  line-height: 20px;
  height: 22px;
}

.size-info {
  margin-left: 8px;
  color: #8c8c8c;
  font-size: 12px;
}

.type-info {
  margin-left: 8px;
  color: #8c8c8c;
  font-size: 12px;
}
/* 表格样式优化 */
.table-striped-row {
  background-color: #f9f9f9;
}

.error-result {
  color: #ff4d4f;
}

.time-column {
  font-family: "Consolas", "Monaco", monospace;
  color: #1890ff;
  font-weight: 500;
}

.id-column {
  font-family: "Consolas", "Monaco", monospace;
  color: #722ed1;
  font-weight: 500;
}

.number-column {
  font-family: "Consolas", "Monaco", monospace;
  color: #52c41a;
  font-weight: 500;
  text-align: right;
}

.long-text-column {
  max-width: 250px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  font-size: 12px;
  color: #595959;
  background-color: #f9f9f9;
  padding: 2px 4px;
  border-radius: 2px;
}

.history-cell-content {
  display: block;
  max-height: 60px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: pre-wrap;
  word-break: break-all;
  line-height: 1.5;
  font-size: 12px;
  padding: 2px 4px;
}

.table-toolbar {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 8px;
  padding: 4px 8px;
  background-color: #fafafa;
  border-radius: 4px;
}

.records-count {
  font-size: 12px;
  color: #666;
}

.table-actions {
  display: flex;
  gap: 8px;
}

:deep(.ant-table-cell) {
  font-size: 12px;
  padding: 4px 8px !important;
}

.result-info {
  padding: 8px 16px;
  background-color: #f5f7fa;
  margin-bottom: 12px;
  display: flex;
  align-items: center;
  font-size: 13px;
  color: #1890ff;
  font-weight: 500;
}
</style>

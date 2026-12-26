<template>
  <div class="session-manage-container">
    <div class="page-header">
      <h2>会话管理</h2>
      <div class="header-actions">
        <a-button type="primary" @click="refreshSessions">
          <reload-outlined /> 刷新会话
        </a-button>
      </div>
    </div>

    <a-card class="table-card">
      <div class="table-toolbar">
        <div class="search-area">
          <a-input-search
            v-model:value="searchKeyword"
            placeholder="请输入用户名或SQL文本搜索"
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
            v-model:value="statusFilter"
            style="width: 120px"
            placeholder="会话状态"
            @change="handleStatusFilterChange"
            allow-clear
          >
            <a-select-option value="active">活跃</a-select-option>
            <a-select-option value="sleeping">空闲</a-select-option>
            <a-select-option value="locked">锁定</a-select-option>
          </a-select>
        </div>
      </div>

      <a-table
        :columns="columns"
        :data-source="sessionList"
        :loading="loading"
        :pagination="pagination"
        @change="handleTableChange"
        row-key="id"
      >
        <template #bodyCell="{ column, record }">
          <template v-if="column.key === 'action'">
            <a-space>
              <a-button type="link" size="small" @click="showDetailModal(record)">查看详情</a-button>
              <a-popconfirm
                title="确定要终止此会话吗?"
                @confirm="handleKillSession(record.id)"
                ok-text="确定"
                cancel-text="取消"
              >
                <a-button type="link" danger size="small">终止会话</a-button>
              </a-popconfirm>
            </a-space>
          </template>
        </template>
      </a-table>
    </a-card>

    <!-- 会话详情弹窗 -->
    <a-modal
      v-model:visible="detailModalVisible"
      title="会话详情"
      width="800px"
      @cancel="handleDetailModalCancel"
      :footer="null"
    >
      <div v-if="currentSession" class="session-detail">
        <a-descriptions bordered :column="2">
          <a-descriptions-item label="会话ID">{{ currentSession.id }}</a-descriptions-item>
          <a-descriptions-item label="用户">{{ currentSession.user }}</a-descriptions-item>
          <a-descriptions-item label="主机">{{ currentSession.host }}</a-descriptions-item>
          <a-descriptions-item label="数据库">{{ currentSession.db }}</a-descriptions-item>
          <a-descriptions-item label="命令">{{ currentSession.command }}</a-descriptions-item>
          <a-descriptions-item label="状态">{{ currentSession.state }}</a-descriptions-item>
          <a-descriptions-item label="运行时间">{{ currentSession.time }}</a-descriptions-item>
          <a-descriptions-item label="客户端信息">{{ currentSession.info }}</a-descriptions-item>
        </a-descriptions>
        
        <div class="session-sql" v-if="currentSession.sql">
          <h4>当前执行的SQL</h4>
          <pre>{{ currentSession.sql }}</pre>
        </div>
        
        <div class="session-explain" v-if="currentSession.explainPlan">
          <h4>执行计划</h4>
          <pre>{{ currentSession.explainPlan }}</pre>
        </div>
      </div>
    </a-modal>
  </div>
</template>

<script>
import { ref, reactive, onMounted } from 'vue';
import { message } from 'ant-design-vue';
import { listSessions, killSession, getSessionDetail } from '../../api/diagnosis';

export default {
  setup() {
    const searchKeyword = ref('');
    const instanceFilter = ref(null);
    const statusFilter = ref(null);
    const sessionList = ref([]);
    const loading = ref(false);
    const pagination = reactive({
      current: 1,
      pageSize: 10,
      total: 0
    });
    
    const instanceOptions = ref([]);
    const detailModalVisible = ref(false);
    const currentSession = ref(null);
    
    const columns = [
      {
        title: '会话ID',
        dataIndex: 'id',
        key: 'id',
        sorter: true
      },
      {
        title: '用户',
        dataIndex: 'user',
        key: 'user'
      },
      {
        title: '主机',
        dataIndex: 'host',
        key: 'host'
      },
      {
        title: '数据库',
        dataIndex: 'db',
        key: 'db'
      },
      {
        title: '命令类型',
        dataIndex: 'command',
        key: 'command'
      },
      {
        title: '状态',
        dataIndex: 'state',
        key: 'state'
      },
      {
        title: '运行时间',
        dataIndex: 'time',
        key: 'time',
        sorter: true
      },
      {
        title: '操作',
        key: 'action'
      }
    ];
    
    // 加载会话列表
    const loadSessions = () => {
      loading.value = true;
      const params = {
        page: pagination.current,
        pageSize: pagination.pageSize,
        keyword: searchKeyword.value,
        instanceId: instanceFilter.value,
        status: statusFilter.value
      };
      
      listSessions(params)
        .then(res => {
          sessionList.value = res.data;
          pagination.total = res.total;
        })
        .finally(() => {
          loading.value = false;
        });
    };
    
    // 刷新会话列表
    const refreshSessions = () => {
      loadSessions();
    };
    
    // 搜索
    const handleSearch = () => {
      pagination.current = 1;
      loadSessions();
    };
    
    // 实例过滤变化
    const handleInstanceFilterChange = () => {
      pagination.current = 1;
      loadSessions();
    };
    
    // 状态过滤变化
    const handleStatusFilterChange = () => {
      pagination.current = 1;
      loadSessions();
    };
    
    // 表格变化
    const handleTableChange = (pag, filters, sorter) => {
      pagination.current = pag.current;
      pagination.pageSize = pag.pageSize;
      loadSessions();
    };
    
    // 查看会话详情
    const showDetailModal = (record) => {
      currentSession.value = record;
      detailModalVisible.value = true;
      
      // 加载详细信息
      getSessionDetail(record.id)
        .then(res => {
          currentSession.value = { ...record, ...res };
        });
    };
    
    // 关闭详情弹窗
    const handleDetailModalCancel = () => {
      detailModalVisible.value = false;
    };
    
    // 终止会话
    const handleKillSession = (sessionId) => {
      killSession(sessionId)
        .then(() => {
          loadSessions();
          message.success('会话已成功终止');
        })
        .catch(() => {
          message.error('终止会话失败');
        });
    };
    
    onMounted(() => {
      loadSessions();
      // 加载实例选项
      // loadInstanceOptions();
    });
    
    return {
      searchKeyword,
      instanceFilter,
      statusFilter,
      sessionList,
      loading,
      pagination,
      instanceOptions,
      columns,
      detailModalVisible,
      currentSession,
      refreshSessions,
      handleSearch,
      handleInstanceFilterChange,
      handleStatusFilterChange,
      handleTableChange,
      showDetailModal,
      handleDetailModalCancel,
      handleKillSession
    };
  }
};
</script>

<style scoped>
.session-manage-container {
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

.session-detail {
  margin-top: 16px;
}

.session-sql {
  margin-top: 16px;
}

.session-sql pre {
  background-color: #f5f5f5;
  padding: 12px;
  border-radius: 4px;
  max-height: 200px;
  overflow: auto;
}

.session-explain {
  margin-top: 16px;
}

.session-explain pre {
  background-color: #f5f5f5;
  padding: 12px;
  border-radius: 4px;
  max-height: 200px;
  overflow: auto;
}
</style>

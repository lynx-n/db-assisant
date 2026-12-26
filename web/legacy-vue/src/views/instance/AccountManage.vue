<template>
  <div class="account-manage">
    <div class="page-header">
      <div class="header-left">
        <a-button type="primary" @click="showCreateDialog">
          <template #icon><user-add-outlined /></template>
          新建账号
        </a-button>
        <a-button class="ml-3" type="primary" @click="showApplyDialog">
          <template #icon><solution-outlined /></template>
          申请账号
        </a-button>
        <a-select
          v-model:value="selectedInstance"
          style="width: 250px; margin-left: 16px;"
          placeholder="选择实例"
          size="middle"
          class="instance-select"
          @change="handleInstanceChange"
        >
        <a-select-option 
          v-for="item in instanceOptions" 
          :key="item.instanceName" 
          :value="item.instanceId"
        >
          <span >{{ item.instanceName }} - {{ item.ip }}</span>
        </a-select-option>
        </a-select>
      </div>
    </div>

    <a-tabs v-model:activeKey="AccountCategory">
      <a-tab-pane key="business"  tab="业务账号">
        <a-table
          :columns="columns"
          :data-source="accountList"
          :pagination="pagination"
          :loading="loading"
        >
          <template #bodyCell="{ column, record }">

            <template v-if="column.key === 'privileges'">
              <a-button 
                type="link" 
                @click="showPrivileges(record)" 
                class="privileges-button"
              >
                查看权限
              </a-button>
            </template>
            <template v-if="column.key === 'lifecycle'">
              <a-tag :color="getLifecycleColor(record.lifecycle)">
                {{ record.lifecycle }}
              </a-tag>
            </template>
            <template v-if="column.key === 'action'">
              <a-button type="link" @click="showGrantDialog(record)">
                <template #icon><safety-outlined /></template>
                授权
              </a-button>
            </template>
          </template>
        </a-table>
      </a-tab-pane>
      <a-tab-pane key="system" v-model:activeKey="AccountCategory"  tab="系统账号" >
      <a-table
          :columns="columns.filter(col => col.key !== 'action')"
          :data-source="accountList"
          :pagination="pagination"
          :loading="loading"
        >
          <template #bodyCell="{ column, record }">

            <template v-if="column.key === 'privileges'">
              <a-button 
                type="link" 
                @click="showPrivileges(record)" 
                class="privileges-button"
              >
                查看权限
              </a-button>
            </template>
            <template v-if="column.key === 'lifecycle'">
              <a-tag :color="getLifecycleColor(record.lifecycle)">
                {{ record.lifecycle }}
              </a-tag>
            </template>
          </template>
        </a-table>
      </a-tab-pane>
    </a-tabs>
    
<a-modal
      v-model:visible="privilegesVisible"
      :title="`${currentAccount?.username} - 账号权限`"
      width="600px"
      ok-text="确认"
      cancel-text="取消" 
      @cancel="handlePrivilegesClose"
      @ok="handlePrivilegesClose"
    >
      <div class="privileges-detail">
        <div class="privileges-section">
          <h4>全局权限：</h4>
          <template v-if="currentAccount?.privileges.globalPrivileges?.length">
            <a-tag
              v-for="globalPrivilege in currentAccount.privileges.globalPrivileges"
              :key="globalPrivilege"
              color="blue"
              class="privilege-tag"
            >
              {{ globalPrivilege }}
            </a-tag>
          </template>
          <span v-else class="no-privileges">无全局权限</span>
        </div>

        <div
          v-if="currentAccount?.privileges.schemaPrivileges && Object.keys(currentAccount.privileges.schemaPrivileges).length"
          class="privileges-section"
        >
          <h4>Schema 权限：</h4>
          <template v-if="currentAccount?.privileges.schemaPrivileges?.length">
              <a-tag
                v-for="schemaPrivilege in currentAccount.privileges.schemaPrivileges"
                :key="schemaPrivilege"
                color="blue"
                class="privilege-tag"
              >
              {{ schemaPrivilege }}
            </a-tag>
          </template>
          <span v-else class="no-privileges">无Schema权限</span>
        </div>
      </div>
    </a-modal>

    <!-- 授权对话框 -->
    <a-modal
    v-model:visible="createDialogVisible"
    title="新建账号"
    width="500px"
    ok-text="确认"
    cancel-text="取消" 
    @ok="handleCreateSubmit"
    @cancel="handleCreateClose"
  >
  <a-form :model="createForm" :label-col="{ span: 5 }":wrapper-col="{ span: 16 }">
    <a-form-item label="账号类型" required >
      <a-select  placeholder="请选择账号类型" v-model:value="createForm.accountType">
      <a-select-option value="business_r">业务只读</a-select-option>
      <a-select-option value="business_rw">业务读写</a-select-option>
      </a-select>
    </a-form-item>
    <a-form-item label="用户名" required>
      <a-input v-model:value="createForm.username" placeholder="请输入用户名" />
    </a-form-item>
    <a-form-item label="Host" required>
      <a-input v-model:value="createForm.host" placeholder="请输入Host，默认%" />
    </a-form-item>
    <a-form-item label="Schema" required>
      <a-input v-model:value="createForm.schemaName" placeholder="请输入Schema" />
    </a-form-item>
    <a-form-item label="认证插件">
      <a-select v-model:value="createForm.EncryptionPlugin" placeholder="请选择认证插件">
        <a-select-option value="defult">默认</a-select-option>
        <a-select-option value="mysql_native_password">mysql_native_password</a-select-option>
        <a-select-option value="caching_sha2_password">caching_sha2_password</a-select-option>
        <a-select-option value="sha256_password">caching_sha2_password</a-select-option>
      </a-select>
    </a-form-item>
  </a-form>
</a-modal>

<a-modal
      v-model:visible="grantDialogVisible"
      :title="`${currentAccount?.username} - 权限授权`"
      width="800px"
      @ok="handleGrantSubmit"
      @cancel="handleGrantClose"
      :confirmLoading="grantLoading"
    >
      <a-form :model="grantForm" layout="vertical">
        <a-form-item label="全局权限">
          <a-select
            v-model:value="grantForm.globalPrivileges"
            mode="multiple"
            style="width: 100%"
            placeholder="请选择全局权限"
          >
            <a-select-option v-for="priv in grantForm.schemaPrivileges" :key="priv" :value="priv">
              {{ priv }}
            </a-select-option>
          </a-select>
        </a-form-item>

        <a-form-item label="Schema 权限">
          <div v-for="(schemaPrivs, index) in grantForm.schemaPrivileges" :key="index" class="schema-privilege-item">
            <a-row :gutter="8">
              <a-col :span="8">
                <a-form-item label="Schema" :required="true">
                  <a-input v-model:value="grantForm.schemaName" placeholder="请输入 Schema 名称" />
                </a-form-item>
              </a-col>
              <a-col :span="14">
                <a-form-item label="权限" :required="true">
                  <a-select
                    v-model:value="schemaPrivs.privileges"
                    mode="multiple"
                    style="width: 100%"
                    placeholder="请选择 Schema 权限"
                  >
                    <a-select-option v-for="priv in availableSchemaPrivileges" :key="priv" :value="priv">
                      {{ priv }}
                    </a-select-option>
                  </a-select>
                </a-form-item>
              </a-col>
              <a-col :span="2" class="schema-privilege-actions">
                <minus-circle-outlined
                  v-if="grantForm.schemaPrivileges.length > 1"
                  class="dynamic-delete-button"
                  @click="removeSchemaPrivilege(index)"
                />
              </a-col>
            </a-row>
          </div>
          <a-button type="dashed" block @click="addSchemaPrivilege"  v-if="!grantForm.schemaPrivileges.some(item => item.schema)">
            <plus-outlined /> 添加 Schema 权限
          </a-button>
        </a-form-item>
      </a-form>
    </a-modal>
  </div>
</template>

<script setup>
import { listAccount,listAccountPrivileges,createAccount,grantAccountPrivileges} from '../../api/account'
import { listInstance} from '../../api/instance'
import { ref, reactive, onMounted, watch } from 'vue'
import {
  UserAddOutlined,
  SyncOutlined,
  SolutionOutlined,
  SafetyOutlined,
  PlusOutlined,
  MinusCircleOutlined
} from '@ant-design/icons-vue'
import { message } from 'ant-design-vue'

// 选中的实例
const selectedInstance = ref('mysql-prod-01')
const instanceOptions = ref([])
// 活动的标签页
const AccountCategory = ref('business')
const createDialogVisible = ref(false)
// 加载状态
const loading = ref(false)
// 权限对话框状态
const privilegesVisible = ref(false)
const currentAccount = ref(null)
// 授权对话框状态
const grantDialogVisible = ref(false)
const grantLoading = ref(false)


onMounted(() => {
  fetchInstances()
  fetchAccounts()
})

// 获取实例列表
const fetchInstances = async () => {
  try {
    const response = await listInstance({page:1, pageSize:100})
    instanceOptions.value = response.data.map(item => ({
      instanceId: item.instanceId,
      instanceName: item.instanceName,
      ip: item.ip
    }))
    if (instanceOptions.value.length > 0) {
      selectedInstance.value = instanceOptions.value[0].instanceId
      // fetchSchemas(selectedInstance.value)
      fetchAccounts()
    }
  } catch (error) {
    message.error('获取实例列表失败: ' + error.message)
  } finally{

  }
}

const createDBAccount = async () => {
  try {
    const response = await createAccount({
      instanceId: selectedInstance.value,
      accountType: createForm.accountType,
      username: createForm.username,
      host: createForm.host,
      schemaName: createForm.schema,
      EncryptionPlugin: createForm.EncryptionPlugin,
      AccountCategory: AccountCategory.value === 'business'? 'business' :'sys'
    })
    if (response.code === 200) {
      message.success('账号创建成功')
    }
  }catch (error) {
    message.error('创建账号失败:'+ error.message)
  }finally{
    createDialogVisible.value = false
    fetchAccounts()
  }
}

// 获取账号列表
const fetchAccounts = async () => {
  try {
    loading.value = true
    const res = await listAccount({
      instanceId: selectedInstance.value,
      AccountCategory: AccountCategory.value === 'business' ? 'business' : 'sys',
      page: 1,
      pageSize: 10
    })
    accountList.value = res.data
  } catch (error) {
    console.error(error)
  } finally {
    loading.value = false
  }
}



// 监听AccountCategory变化
watch(AccountCategory, () => {
  fetchAccounts()
})



// 可用的权限列表
const availableSchemaPrivileges = [
  'SELECT',
  'INSERT',
  'UPDATE',
  'DELETE',
  'CREATE',
  'DROP',
  'GRANT',
  'INDEX',
  'ALTER',
  'CREATE VIEW',
  'SHOW VIEW',
  'CREATE ROUTINE',
  'ALTER ROUTINE',
  'EVENT',
  'TRIGGER'
]

const availableGlobalPrivileges = [
  'SELECT',
  'INSERT',
  'UPDATE',
  'DELETE',
  'CREATE',
  'DROP',
  'RELOAD',
  'SHUTDOWN',
  'PROCESS',
  'FILE',
  'GRANT',
  'REFERENCES',
  'INDEX',
  'ALTER',
  'SHOW DATABASES',
  'SUPER',
  'CREATE TEMPORARY TABLES',
  'LOCK TABLES',
  'EXECUTE',
  'REPLICATION SLAVE',
  'REPLICATION CLIENT',
  'CREATE VIEW',
  'SHOW VIEW',
  'CREATE ROUTINE',
  'ALTER ROUTINE',
  'CREATE USER',
  'EVENT',
  'TRIGGER',
  'CREATE TABLESPACE',
  'CREATE ROLE',
  'DROP ROLE'
]

const availableTablePrivileges = [
  'SELECT',
  'INSERT',
  'UPDATE',
  'DELETE',
  'CREATE',
  'DROP',
  'GRANT',
  'REFERENCES',
  'INDEX',
  'ALTER',
  'CREATE VIEW',
  'SHOW VIEW',
  'TRIGGER'
]

// 授权表单
const grantForm = reactive({
  globalPrivileges: [],
  schemaPrivileges: [{ schema: '', privileges: [] }],
  tablePrivileges: [{ table: '', privileges: [] }]
})

// 表格列定义
const columns = [
  {
    title: '序号',
    dataIndex: 'id',
    key: 'id',
    width: 80
  },
  {
    title: '用户名',
    dataIndex: 'username',
    key: 'username',
    width: 150
  },

  {
    title: '类型',
    dataIndex: 'accountType',
    key: 'accountType',
    width: 100
  },
  {
    title: '账号权限',
    dataIndex: 'privileges',
    key: 'privileges',
    width: 100
  },
  {
    title: '账号host',
    dataIndex: 'host',
    key: 'host',
    width: 150
  },
  {
    title: '归属schema',
    dataIndex: 'schemaName',
    key: 'schemaName',
    width: 150
  },
  {
    title: '密码条件',
    dataIndex: 'passwordRule',
    key: 'passwordRule',
    width: 150
  },
  {
    title: '创建时间',
    dataIndex: 'createTime',
    key: 'createTime',
    width: 180
  },
  {
    title: '生命周期',
    dataIndex: 'lifecycle',
    key: 'lifecycle',
    width: 100
  },
  {
    title: '操作',
    key: 'action',
    width: 100,
    align: 'center'
  }
]

// 账号列表数据
const accountList = ref([])

// 分页配置
const pagination = {
  total: 50,
  current: 1,
  pageSize: 10,
  showSizeChanger: true,
  showQuickJumper: true
}

// 获取生命周期颜色
const getLifecycleColor = (lifecycle) => {
  switch (lifecycle) {
    case '正常':
      return 'success'
    case '即将过期':
      return 'warning'
    case '已过期':
      return 'error'
    default:
      return 'default'
  }
}

// 实例选择变化
const handleInstanceChange = (value) => {
  console.log('Selected instance:', value)
  fetchAccounts(value)
}

// 显示创建对话框
const showCreateDialog = async () => {
}


const createForm = reactive({
  accountType: '',
  username: '',
  password: '',
  confirmPassword: '',
  host: '%',
  schemaName: '',
  passwordRule: 'default'
})

const handleCreateSubmit = async () => {
  try {
    console.log('Creating account with:', createForm)
    createDBAccount()
    createDialogVisible.value = false
  } catch (error) {
    console.error('创建账号失败:', error)
  }
}

const handleCreateClose = () => {
  createDialogVisible.value = false
  createForm.accountType = 'business'
  createForm.username = ''
  createForm.password = ''
  createForm.confirmPassword = ''
  createForm.host = '%'
  createForm.schema = ''
  createForm.passwordRule = 'default'
}

// 显示同步对话框
const showSyncDialog = () => {
  // TODO: 实现同步账号对话框
}

// 显示申请对话框
const showApplyDialog = () => {
  // TODO: 实现申请账号对话框
}

// 显示权限对话框
const showPrivileges = async (record) => {
  try {
    console.log('查看权限:', record.instanceId)
    const response = await listAccountPrivileges({
      InstanceId: record.instanceId, 
      Username: record.username,
      Host: record.host,
      SchemaName: record.schemaName,
      AccountCategory: AccountCategory.value === 'business'? 'business' :'sys'
    })
    currentAccount.value = {
      ...record,
      privileges: response.data
    }
    console.log('权限信息:', currentAccount.value)
    privilegesVisible.value = true
  } catch (error) {
    message.error('获取权限信息失败: ' + error.message)
  }
}

// 关闭权限对话框
const handlePrivilegesClose = () => {
  privilegesVisible.value = false
  currentAccount.value = null
}

// 显示授权对话框
const showGrantDialog = async (record) => {
  try {
    const response = await listAccountPrivileges({
      InstanceId: record.instanceId,
      Username: record.username,
      Host: record.host,
      SchemaName: record.schemaName,
      AccountCategory: AccountCategory.value === 'business' ? 'business' : 'sys'
    });

    // 初始化授权表单
    grantForm.schemaName = record.schemaName;
    grantForm.globalPrivileges = response.data.globalPrivileges || [];
    grantForm.schemaPrivileges = Object.entries(response.data.schemaPrivileges || {}).map(
      ([schema, privileges]) => ({ schema, privileges })
    );
    currentAccount.value = record;
    grantDialogVisible.value = true;
  } catch (error) {
    message.error('获取权限信息失败: ' + error.message);
  }
}

// 关闭授权对话框
const handleGrantClose = () => {
  currentAccount.value = null
  grantDialogVisible.value = false
  // 重置表单
  grantForm.globalPrivileges = []
  grantForm.schemaPrivileges = []
}

// 添加 Schema 权限
const addSchemaPrivilege = () => {
  grantForm.schemaPrivileges.push({ schema: '', privileges: [] })
}

// 移除 Schema 权限
const removeSchemaPrivilege = (index) => {
  grantForm.schemaPrivileges.splice(index, 1)
}

// 添加表级权限
const addTablePrivilege = () => {
  grantForm.tablePrivileges.push({ table: '', privileges: [] })
}

// 移除表级权限
const removeTablePrivilege = (index) => {
  grantForm.tablePrivileges.splice(index, 1)
}

// 提交授权
const handleGrantSubmit = async () => {
  grantLoading.value = true;
  try {
    const response = await grantAccountPrivileges({
      instanceId: currentAccount.value.instanceId,
      username: currentAccount.value.username,
      host: currentAccount.value.host,
      schemaName: currentAccount.value.schemaName,
      globalPrivileges: grantForm.globalPrivileges,
      schemaPrivileges: grantForm.schemaPrivileges,
      AccountCategory: AccountCategory.value === 'business' ? 'business' : 'sys'
    });
    console.log('grant:', grantForm);
    if (response.code === 200) {
      message.success('授权成功');
      handleGrantClose();
      fetchAccounts();
    }
  } catch (error) {
    message.error('授权失败: ' + error.message);
  } finally {
    grantLoading.value = false;
  }
}
</script>

<style scoped>


:deep(.instance-select .ant-select-selection-item) {
  padding-left: 8px !important;
}

.account-manage {
  padding: 24px;
  background: #fff;
  border-radius: 2px;
}

.page-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 24px;
}

.header-left,
.header-right {
  display: flex;
  align-items: center;
}

.ml-3 {
  margin-left: 12px;
}

.privileges-button {
  padding: 0;
}

.privileges-detail {
  padding: 24px;

  .privileges-section {
    margin-bottom: 24px;

    h4 {
      font-size: 16px;
      font-weight: 500;
      color: rgba(0, 0, 0, 0.85);
      margin-bottom: 12px;
    }

    .privilege-tag {
      margin-right: 8px;
      margin-bottom: 8px;
      font-size: 14px;
    }

    .no-privileges {
      color: rgba(0, 0, 0, 0.45);
      font-size: 14px;
    }
  }
}

.schema-privilege-item,
.table-privilege-item {
  margin-bottom: 8px;

  .ant-form-item {
    margin-bottom: 0;
  }
}

.schema-privilege-actions,
.table-privilege-actions {
  display: flex;
  align-items: flex-end;
  padding-bottom: 24px;
}

.dynamic-delete-button {
  color: #ff4d4f;
  cursor: pointer;
  transition: all 0.3s;

  &:hover {
    color: #ff7875;
  }

  &[disabled] {
    cursor: not-allowed;
    opacity: 0.5;
  }
}

.privileges-section {
  margin-bottom: 16px;

  &:last-child {
    margin-bottom: 0;
  }

  h4 {
    margin-bottom: 8px;
    color: rgba(0, 0, 0, 0.85);
  }
}

.privilege-tag {
  margin: 0 4px 4px 0;
}

.schema-privileges,
.table-privileges {
  margin-bottom: 8px;

  &:last-child {
    margin-bottom: 0;
  }

  .schema-name,
.table-name {
    margin-right: 8px;
    color: rgba(0, 0, 0, 0.65);
  }
}
</style>

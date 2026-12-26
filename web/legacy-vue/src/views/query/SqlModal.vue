<template>
  <!-- 保存SQL模态框 -->
  <a-modal
    v-model:visible="saveSqlModalVisible"
    title="保存SQL"
    @ok="handleSaveSql"
    :maskClosable="false"
  >
    <a-form
      :model="saveSqlForm"
      :label-col="{ span: 4 }"
      :wrapper-col="{ span: 20 }"
    >
      <a-form-item
        label="标题"
        name="title"
        :rules="[{ required: true, message: '请输入SQL标题' }]"
      >
        <a-input
          v-model:value="saveSqlForm.title"
          placeholder="请输入SQL标题"
        />
      </a-form-item>
      <a-form-item label="适用范围" name="scope">
        <a-radio-group v-model:value="saveSqlForm.scope">
          <a-radio value="current">当前库</a-radio>
          <a-radio value="all">所有库</a-radio>
        </a-radio-group>
      </a-form-item>
      <a-form-item label="SQL内容" name="content">
        <a-textarea
          v-model:value="editSqlForm.content"
          placeholder="SQL内容"
          :auto-size="{ minRows: 3, maxRows: 8 }"
        />
      </a-form-item>
    </a-form>
  </a-modal>

  <!-- 编辑SQL模态框 -->
  <a-modal
    v-model:visible="editSqlModalVisible"
    title="编辑已保存的SQL"
    :width="700"
    :footer="null"
    :maskClosable="false"
  >
    <a-table
      :columns="savedSqlColumns"
      :data-source="savedSqlList"
      size="small"
      :pagination="{ pageSize: 5 }"
    >
      <template #bodyCell="{ column, record }">
        <template v-if="column.key === 'action'">
          <a-space>
            <a @click="editSavedSql(record)">编辑</a>
            <a-popconfirm
              title="确定要删除这条SQL吗？"
              @confirm="handleDeleteSavedSql(record)"
              ok-text="确定"
              cancel-text="取消"
            >
              <a>删除</a>
            </a-popconfirm>
          </a-space>
        </template>
        <template v-if="column.key === 'scope'">
          {{ record.scope === "current" ? "当前库" : "所有库" }}
        </template>
      </template>
    </a-table>
  </a-modal>

  <!-- 编辑单条SQL模态框 -->
  <a-modal
    v-model:visible="editSingleSqlModalVisible"
    title="编辑SQL"
    @ok="handleUpdateSavedSql"
    :maskClosable="false"
  >
    <a-form
      :model="editSqlForm"
      :label-col="{ span: 4 }"
      :wrapper-col="{ span: 20 }"
    >
      <a-form-item
        label="标题"
        name="title"
        :rules="[{ required: true, message: '请输入SQL标题' }]"
      >
        <a-input
          v-model:value="editSqlForm.title"
          placeholder="请输入SQL标题"
        />
      </a-form-item>
      <a-form-item label="适用范围" name="scope">
        <a-radio-group v-model:value="editSqlForm.scope">
          <a-radio value="current">当前库</a-radio>
          <a-radio value="all">所有库</a-radio>
        </a-radio-group>
      </a-form-item>
      <a-form-item label="SQL内容" name="content">
        <a-textarea
          v-model:value="editSqlForm.content"
          placeholder="SQL内容"
          :auto-size="{ minRows: 3, maxRows: 8 }"
        />
      </a-form-item>
    </a-form>
  </a-modal>
</template>
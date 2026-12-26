<template>
  <div class="dashboard">
    <a-row :gutter="16">
      <a-col :span="6">
        <a-card>
          <statistic
            title="数据库实例"
            :value="128"
            :precision="0"
          >
            <template #suffix>
              <span class="stat-trend positive">↑12.5% 较上月</span>
            </template>
          </statistic>
        </a-card>
      </a-col>
      <a-col :span="6">
        <a-card>
          <statistic
            title="告警事件"
            :value="24"
            :precision="0"
          >
            <template #suffix>
              <span class="stat-trend negative">↑8.3% 较昨日</span>
            </template>
          </statistic>
        </a-card>
      </a-col>
      <a-col :span="6">
        <a-card>
          <statistic
            title="特殊变更型"
            :value="15"
            :precision="0"
          >
            <template #suffix>
              <span class="stat-trend">待审批</span>
            </template>
          </statistic>
        </a-card>
      </a-col>
      <a-col :span="6">
        <a-card>
          <statistic
            title="健康评分"
            :value="92"
            :precision="0"
          >
            <template #suffix>
              <span class="stat-trend positive">运行状态</span>
            </template>
          </statistic>
        </a-card>
      </a-col>
    </a-row>

    <a-row :gutter="16" style="margin-top: 16px">
      <a-col :span="12">
        <a-card title="实例状态分布">
          <div ref="pieChart" style="height: 300px"></div>
        </a-card>
      </a-col>
      <a-col :span="12">
        <a-card title="告警趋势">
          <div ref="lineChart" style="height: 300px"></div>
        </a-card>
      </a-col>
    </a-row>

    <a-row :gutter="16" style="margin-top: 16px">
      <a-col :span="12">
        <a-card title="特殊处理任务">
          <a-list :data-source="tasks">
            <template #renderItem="{ item }">
              <a-list-item>
                <a-list-item-meta :title="item.title" :description="item.description">
                  <template #avatar>
                    <a-tag :color="item.tagColor">{{ item.tag }}</a-tag>
                  </template>
                </a-list-item-meta>
                <template #extra>
                  {{ item.time }}
                </template>
              </a-list-item>
            </template>
          </a-list>
        </a-card>
      </a-col>
      <a-col :span="12">
        <a-card title="系统公告">
          <a-list :data-source="announcements">
            <template #renderItem="{ item }">
              <a-list-item>
                <a-list-item-meta :title="item.title" :description="item.description">
                  <template #avatar>
                    <a-tag :color="item.tagColor">{{ item.tag }}</a-tag>
                  </template>
                </a-list-item-meta>
                <template #extra>
                  {{ item.time }}
                </template>
              </a-list-item>
            </template>
          </a-list>
        </a-card>
      </a-col>
    </a-row>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { Statistic } from 'ant-design-vue'
import * as echarts from 'echarts'

const pieChart = ref(null)
const lineChart = ref(null)

const tasks = ref([
  {
    title: '生产结构变更',
    description: '订单系统主表索引调整',
    tag: '待审批',
    tagColor: 'orange',
    time: '2023-12-20 14:30'
  },
  {
    title: '数据库性能告警',
    description: '用户数据库 CPU 使用率超过阈值',
    tag: '待处理',
    tagColor: 'red',
    time: '2023-12-20 15:45'
  },
  {
    title: '数据提取申请',
    description: '导出用户增长数据报表',
    tag: '进行中',
    tagColor: 'blue',
    time: '2023-12-20 16:20'
  }
])

const announcements = ref([
  {
    title: '系统升级通知',
    description: '计划于 2023 年 12 月 25 日凌晨 2:00-4:00 进行系统升级维护',
    tag: '特别提示',
    tagColor: 'orange',
    time: '2023-12-20 10:00'
  },
  {
    title: '数据库备份策略调整',
    description: '为提升系统可用性，从下周起所有生产环境数据库增加加密备份',
    tag: '待处理',
    tagColor: 'red',
    time: '2023-12-19 16:30'
  }
])

onMounted(() => {
  // 初始化饼图
  const pie = echarts.init(pieChart.value)
  pie.setOption({
    tooltip: {
      trigger: 'item'
    },
    legend: {
      orient: 'horizontal',
      bottom: 0
    },
    series: [
      {
        type: 'pie',
        radius: ['40%', '70%'],
        avoidLabelOverlap: false,
        label: {
          show: false
        },
        data: [
          { value: 60, name: '运行正常', itemStyle: { color: '#52c41a' } },
          { value: 20, name: '待重启', itemStyle: { color: '#faad14' } },
          { value: 10, name: '异常', itemStyle: { color: '#f5222d' } },
          { value: 10, name: '维护中', itemStyle: { color: '#8c8c8c' } }
        ]
      }
    ]
  })

  // 初始化折线图
  const line = echarts.init(lineChart.value)
  line.setOption({
    tooltip: {
      trigger: 'axis'
    },
    xAxis: {
      type: 'category',
      data: ['12-14', '12-15', '12-16', '12-17', '12-18', '12-19', '12-20']
    },
    yAxis: {
      type: 'value'
    },
    series: [
      {
        data: [12, 15, 8, 23, 17, 20, 24],
        type: 'line',
        smooth: true,
        areaStyle: {}
      }
    ]
  })
})
</script>

<style scoped>
.dashboard {
  padding: 24px;
  background: #f0f2f5;
}
.stat-trend {
  font-size: 12px;
  margin-left: 8px;
}
.stat-trend.positive {
  color: #52c41a;
}
.stat-trend.negative {
  color: #f5222d;
}
</style>

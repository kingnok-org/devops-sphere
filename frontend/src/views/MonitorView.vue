<template>
  <div>
    <div v-if="!embedded" class="page-header">
      <div>
        <h2 class="page-title">监控看板</h2>
        <div class="page-subtitle">资源使用率、服务健康与告警趋势</div>
      </div>
      <div>
        <el-tag type="success" effect="plain" size="small">数据源：本地采集（可替换 Prometheus）</el-tag>
        <el-button :icon="Refresh" :loading="loading" @click="load">刷新</el-button>
      </div>
    </div>
    <div v-else class="toolbar">
      <el-tag type="success" effect="plain" size="small">数据源：本地采集（可替换 Prometheus）</el-tag>
      <div style="flex: 1" />
      <el-button :icon="Refresh" :loading="loading" @click="load">刷新</el-button>
    </div>

    <el-row :gutter="14">
      <el-col :md="8" :xs="24" v-for="item in resourceItems" :key="item.name">
        <div class="page-card mb-16">
          <div class="metric-head">
            <span>{{ item.label }}</span>
            <span class="metric-value" :style="{ color: item.color }">{{ item.value.toFixed(1) }}%</span>
          </div>
          <SparkChart :points="item.points" :color="item.color" :height="110" />
          <el-progress :percentage="Math.round(item.value)" :color="item.color" :stroke-width="8" />
        </div>
      </el-col>
    </el-row>

    <el-row :gutter="14">
      <el-col :md="12" :xs="24">
        <div class="page-card">
          <div class="section-title"><span>服务健康检查</span></div>
          <el-table :data="health" size="small" empty-text="暂无数据">
            <el-table-column prop="name" label="组件" />
            <el-table-column label="状态" width="100">
              <template #default="{ row }">
                <el-tag :type="row.status === 'up' ? 'success' : 'danger'" size="small">
                  {{ row.status === 'up' ? '正常' : '异常' }}
                </el-tag>
              </template>
            </el-table-column>
            <el-table-column label="响应耗时" width="120">
              <template #default="{ row }">{{ row.latencyMs }} ms</template>
            </el-table-column>
            <el-table-column prop="message" label="详情" show-overflow-tooltip />
          </el-table>
        </div>
      </el-col>
      <el-col :md="12" :xs="24">
        <div class="page-card">
          <div class="section-title">
            <span>告警概览</span>
            <el-button link type="primary" @click="$router.push('/alerts')">告警中心</el-button>
          </div>
          <div class="alert-summary">
            <div class="alert-block danger">
              <div class="alert-num">{{ data?.stats?.firingAlerts ?? 0 }}</div>
              <div class="text-muted">告警中</div>
            </div>
            <div class="alert-block">
              <div class="alert-num">{{ data?.stats?.successRate ?? 0 }}%</div>
              <div class="text-muted">构建成功率</div>
            </div>
            <div class="alert-block">
              <div class="alert-num">{{ data?.stats?.runningRuns ?? 0 }}</div>
              <div class="text-muted">运行中构建</div>
            </div>
          </div>
          <el-divider />
          <div v-for="alert in data?.recentAlerts || []" :key="alert.id" class="alert-line">
            <el-tag :type="alert.level === 'critical' ? 'danger' : 'warning'" size="small">{{ alert.ruleName }}</el-tag>
            <span class="alert-message">{{ alert.message }}</span>
            <StatusTag :status="alert.status" />
          </div>
          <div v-if="(data?.recentAlerts || []).length === 0" class="text-muted" style="text-align: center; padding: 20px">
            暂无告警
          </div>
        </div>
      </el-col>
    </el-row>
  </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { Refresh } from '@element-plus/icons-vue'
import SparkChart from '@/components/SparkChart.vue'
import StatusTag from '@/components/StatusTag.vue'
import { fetchDashboard, fetchHealth } from '@/api/monitor'
import type { DashboardData, ServiceHealth } from '@/types'

const data = ref<DashboardData>()
const health = ref<ServiceHealth[]>([])
const loading = ref(false)
let timer: number | undefined

// 作为项目详情标签页使用时隐藏页面标题，仅保留刷新操作
const props = defineProps<{ projectId?: number }>()
const embedded = computed(() => !!props.projectId)

const resourceItems = computed(() => {
  const series = data.value?.resources?.series || []
  const color: Record<string, string> = { cpu: '#2f9df6', memory: '#22c55e', disk: '#f5a524' }
  return series.map((item) => ({
    name: item.name,
    label: item.label,
    points: item.points,
    value: item.points.length ? item.points[item.points.length - 1].value : 0,
    color: color[item.name] || '#2f9df6'
  }))
})

async function load() {
  loading.value = true
  try {
    const [dashboard, healthRes] = await Promise.all([fetchDashboard(), fetchHealth()])
    data.value = dashboard.data
    health.value = healthRes.data || []
  } finally {
    loading.value = false
  }
}

onMounted(() => {
  load()
  timer = window.setInterval(load, 15000)
})

onBeforeUnmount(() => {
  if (timer) window.clearInterval(timer)
})
</script>

<style scoped>
.metric-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  font-size: 14px;
  margin-bottom: 8px;
}

.metric-value {
  font-size: 20px;
  font-weight: 600;
}

.section-title {
  display: flex;
  align-items: center;
  justify-content: space-between;
  font-weight: 600;
  margin-bottom: 12px;
}

.alert-summary {
  display: flex;
  gap: 14px;
}

.alert-block {
  flex: 1;
  background: rgba(255, 255, 255, 0.03);
  border: 1px solid rgba(96, 170, 255, 0.1);
  border-radius: 8px;
  padding: 14px;
  text-align: center;
}

.alert-block.danger {
  background: rgba(244, 69, 107, 0.1);
  border-color: rgba(244, 69, 107, 0.28);
}

.alert-num {
  font-size: 22px;
  font-weight: 600;
}

.alert-line {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 8px 0;
  border-bottom: 1px dashed rgba(96, 170, 255, 0.14);
  font-size: 13px;
}

.alert-message {
  flex: 1;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
</style>

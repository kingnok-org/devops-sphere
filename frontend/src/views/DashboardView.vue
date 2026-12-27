<template>
  <div>
    <div class="page-header">
      <div>
        <h2 class="page-title">仪表盘</h2>
        <div class="page-subtitle">平台整体运行概览 · 更新于 {{ formatTime(data?.resources?.updatedAt) }}</div>
      </div>
      <el-button :icon="Refresh" :loading="loading" @click="load">刷新</el-button>
    </div>

    <el-row :gutter="14">
      <el-col :xs="12" :sm="8" :md="6" :lg="3" v-for="card in cards" :key="card.label">
        <StatCard
          :label="card.label"
          :value="card.value"
          :icon="card.icon"
          :color="card.color"
          :suffix="card.suffix"
          class="mb-16"
        />
      </el-col>
    </el-row>

    <el-row :gutter="14" class="mt-16">
      <el-col :md="14" :xs="24">
        <div class="page-card">
          <div class="section-title">
            <span>资源使用率</span>
            <span class="text-muted">最近 30 分钟</span>
          </div>
          <div class="resource-grid">
            <div v-for="item in resourceItems" :key="item.name" class="resource-item">
              <div class="resource-head">
                <span>{{ item.label }}</span>
                <span :style="{ color: item.color }">{{ item.value.toFixed(1) }}%</span>
              </div>
              <SparkChart :points="item.points" :color="item.color" />
              <el-progress :percentage="Math.round(item.value)" :color="item.color" :show-text="false" :stroke-width="6" />
            </div>
          </div>
        </div>
      </el-col>
      <el-col :md="10" :xs="24">
        <div class="page-card">
          <div class="section-title"><span>服务健康</span></div>
          <div v-for="service in health" :key="service.name" class="health-item">
            <div>
              <el-tag :type="service.status === 'up' ? 'success' : 'danger'" size="small" effect="plain">
                {{ service.status === 'up' ? '正常' : '异常' }}
              </el-tag>
              <span class="health-name">{{ service.name }}</span>
            </div>
            <span class="text-muted">{{ service.latencyMs }} ms</span>
          </div>
          <el-divider />
          <div class="health-item">
            <span>运行时长</span>
            <span class="text-muted">{{ formatDuration((data?.stats?.uptimeSeconds || 0) * 1000) }}</span>
          </div>
          <div class="health-item">
            <span>平均构建耗时</span>
            <span class="text-muted">{{ formatDuration(data?.stats?.avgDurationMs) }}</span>
          </div>
        </div>
      </el-col>
    </el-row>

    <el-row :gutter="14" class="mt-16">
      <el-col :md="14" :xs="24">
        <div class="page-card">
          <div class="section-title">
            <span>最近构建</span>
            <el-button link type="primary" @click="$router.push('/runs')">查看全部</el-button>
          </div>
          <el-table :data="data?.recentRuns || []" size="small" empty-text="暂无构建记录">
            <el-table-column prop="number" label="#" width="60" />
            <el-table-column label="流水线" min-width="150">
              <template #default="{ row }">{{ row.pipeline?.name || `#${row.pipelineId}` }}</template>
            </el-table-column>
            <el-table-column label="状态" width="90">
              <template #default="{ row }"><StatusTag :status="row.status" /></template>
            </el-table-column>
            <el-table-column label="耗时" width="100">
              <template #default="{ row }">{{ formatDuration(row.durationMs) }}</template>
            </el-table-column>
            <el-table-column label="触发" width="110">
              <template #default="{ row }">{{ triggerText(row.triggerType) }}</template>
            </el-table-column>
            <el-table-column label="操作" width="80">
              <template #default="{ row }">
                <el-button link type="primary" @click="$router.push(`/runs/${row.id}`)">日志</el-button>
              </template>
            </el-table-column>
          </el-table>
        </div>
      </el-col>
      <el-col :md="10" :xs="24">
        <div class="page-card">
          <div class="section-title">
            <span>最新告警</span>
            <el-button link type="primary" @click="$router.push('/alerts')">告警中心</el-button>
          </div>
          <div v-if="(data?.recentAlerts || []).length === 0" class="text-muted" style="padding: 30px 0; text-align: center">
            暂无告警记录
          </div>
          <div v-for="alert in data?.recentAlerts || []" :key="alert.id" class="alert-item">
            <div class="alert-head">
              <el-tag :type="alert.level === 'critical' ? 'danger' : 'warning'" size="small">{{ alert.ruleName }}</el-tag>
              <StatusTag :status="alert.status" />
            </div>
            <div class="alert-message">{{ alert.message }}</div>
            <div class="text-muted mono">{{ formatTime(alert.firedAt) }}</div>
          </div>
        </div>
      </el-col>
    </el-row>
  </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { Refresh } from '@element-plus/icons-vue'
import StatCard from '@/components/StatCard.vue'
import StatusTag from '@/components/StatusTag.vue'
import SparkChart from '@/components/SparkChart.vue'
import { fetchDashboard, fetchHealth } from '@/api/monitor'
import { formatDuration, formatTime, triggerText } from '@/utils/format'
import type { DashboardData, ServiceHealth } from '@/types'

const data = ref<DashboardData>()
const health = ref<ServiceHealth[]>([])
const loading = ref(false)
let timer: number | undefined

const stats = computed(() => data.value?.stats)

const cards = computed(() => [
  { label: '项目数', value: stats.value?.projects ?? 0, icon: 'Folder', color: '#2f9df6' },
  { label: '流水线', value: stats.value?.pipelines ?? 0, icon: 'Connection', color: '#22d3ee' },
  { label: '构建次数', value: stats.value?.runs ?? 0, icon: 'VideoPlay', color: '#7c6cf0' },
  { label: '构建成功率', value: stats.value?.successRate ?? 0, suffix: '%', icon: 'TrendCharts', color: '#22c55e' },
  { label: '部署次数', value: stats.value?.deployments ?? 0, icon: 'Promotion', color: '#f5a524' },
  { label: '告警中', value: stats.value?.firingAlerts ?? 0, icon: 'Bell', color: '#f4456b' },
  { label: '制品数量', value: stats.value?.artifacts ?? 0, icon: 'Box', color: '#8ba2c0' },
  { label: '用户数', value: stats.value?.users ?? 0, icon: 'User', color: '#5c9dff' }
])

const resourceItems = computed(() => {
  const resources = data.value?.resources
  const series = resources?.series || []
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
    const [dashboard, healthList] = await Promise.all([fetchDashboard(), fetchHealth()])
    data.value = dashboard.data
    health.value = healthList.data
  } catch {
    // 统一错误提示
  } finally {
    loading.value = false
  }
}

onMounted(() => {
  load()
  timer = window.setInterval(load, 30000)
})

onBeforeUnmount(() => {
  if (timer) window.clearInterval(timer)
})
</script>

<style scoped>
.section-title {
  display: flex;
  align-items: center;
  justify-content: space-between;
  font-weight: 600;
  margin-bottom: 14px;
  font-size: 15px;
}

.resource-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(180px, 1fr));
  gap: 18px;
}

.resource-head {
  display: flex;
  justify-content: space-between;
  font-size: 13px;
  margin-bottom: 4px;
}

.health-item {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 7px 0;
  font-size: 13.5px;
}

.health-name {
  margin-left: 8px;
}

.alert-item {
  border-bottom: 1px dashed rgba(96, 170, 255, 0.14);
  padding: 10px 0;
}

.alert-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 6px;
}

.alert-message {
  font-size: 13px;
  margin-bottom: 4px;
}
</style>

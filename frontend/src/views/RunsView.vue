<template>
  <div>
    <div class="page-header">
      <div>
        <h2 class="page-title">构建历史</h2>
        <div class="page-subtitle">查看构建状态、耗时与执行日志</div>
      </div>
      <el-button :icon="Refresh" @click="load">刷新</el-button>
    </div>

    <div class="page-card">
      <div class="toolbar">
        <el-select v-model="filter.projectId" placeholder="全部项目" clearable style="width: 200px" @change="load">
          <el-option v-for="p in projects" :key="p.id" :label="p.name" :value="p.id" />
        </el-select>
        <el-select v-model="filter.status" placeholder="全部状态" clearable style="width: 150px" @change="load">
          <el-option label="等待中" value="pending" />
          <el-option label="运行中" value="running" />
          <el-option label="成功" value="success" />
          <el-option label="失败" value="failed" />
          <el-option label="已取消" value="canceled" />
        </el-select>
        <el-button @click="load">查询</el-button>
      </div>

      <el-table v-loading="loading" :data="runs" empty-text="暂无构建记录">
        <el-table-column prop="number" label="#" width="70" />
        <el-table-column label="流水线" min-width="180">
          <template #default="{ row }">{{ row.pipeline?.name || `#${row.pipelineId}` }}</template>
        </el-table-column>
        <el-table-column label="状态" width="100">
          <template #default="{ row }"><StatusTag :status="row.status" /></template>
        </el-table-column>
        <el-table-column label="触发方式" width="110">
          <template #default="{ row }">{{ triggerText(row.triggerType) }}</template>
        </el-table-column>
        <el-table-column prop="triggeredBy" label="触发人" width="110" />
        <el-table-column prop="branch" label="分支" width="110" />
        <el-table-column label="耗时" width="110">
          <template #default="{ row }">{{ formatDuration(row.durationMs) }}</template>
        </el-table-column>
        <el-table-column label="开始时间" width="175">
          <template #default="{ row }">{{ formatTime(row.startedAt || row.createdAt) }}</template>
        </el-table-column>
        <el-table-column label="操作" width="120" fixed="right">
          <template #default="{ row }">
            <el-button link type="primary" @click="$router.push(`/runs/${row.id}`)">查看日志</el-button>
          </template>
        </el-table-column>
      </el-table>

      <div class="pagination-bar">
        <el-pagination
          v-model:current-page="page"
          v-model:page-size="pageSize"
          :total="total"
          :page-sizes="[10, 20, 50]"
          layout="total, sizes, prev, pager, next"
          @current-change="load"
          @size-change="load"
        />
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { useRoute } from 'vue-router'
import { Refresh } from '@element-plus/icons-vue'
import StatusTag from '@/components/StatusTag.vue'
import { listProjects } from '@/api/project'
import { listRuns } from '@/api/pipeline'
import { formatDuration, formatTime, triggerText } from '@/utils/format'
import type { PipelineRun, Project } from '@/types'

const route = useRoute()
const runs = ref<PipelineRun[]>([])
const projects = ref<Project[]>([])
const loading = ref(false)
const page = ref(1)
const pageSize = ref(10)
const total = ref(0)

const filter = reactive({
  projectId: Number(route.query.projectId) || undefined,
  pipelineId: Number(route.query.pipelineId) || undefined,
  status: ''
})

async function load() {
  loading.value = true
  try {
    const res = await listRuns({
      projectId: filter.projectId,
      pipelineId: filter.pipelineId,
      status: filter.status || undefined,
      page: page.value,
      pageSize: pageSize.value
    })
    runs.value = res.data || []
    total.value = res.meta?.total || 0
  } finally {
    loading.value = false
  }
}

onMounted(async () => {
  load()
  try {
    const res = await listProjects({ page: 1, pageSize: 200 })
    projects.value = res.data || []
  } catch {
    projects.value = []
  }
})
</script>

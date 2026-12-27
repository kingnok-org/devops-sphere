<template>
  <div v-loading="loading">
    <div class="page-header">
      <div>
        <h2 class="page-title">构建详情 #{{ run?.id }}</h2>
        <div class="page-subtitle">
          {{ run?.pipeline?.name || `流水线 #${run?.pipelineId}` }} · 构建序号 #{{ run?.number }}
        </div>
      </div>
      <div>
        <el-button :icon="Back" @click="$router.back()">返回</el-button>
        <el-button
          v-if="run && ['pending', 'running'].includes(run.status) && userStore.hasPerm('pipeline:run')"
          type="danger"
          plain
          @click="cancel"
        >
          取消构建
        </el-button>
      </div>
    </div>

    <div class="page-card mb-16">
      <el-descriptions :column="3" border size="small">
        <el-descriptions-item label="状态"><StatusTag :status="run?.status" /></el-descriptions-item>
        <el-descriptions-item label="触发方式">{{ triggerText(run?.triggerType) }}</el-descriptions-item>
        <el-descriptions-item label="触发人">{{ run?.triggeredBy || '-' }}</el-descriptions-item>
        <el-descriptions-item label="分支">{{ run?.branch || '-' }}</el-descriptions-item>
        <el-descriptions-item label="提交号">{{ run?.commit || '-' }}</el-descriptions-item>
        <el-descriptions-item label="耗时">{{ formatDuration(run?.durationMs) }}</el-descriptions-item>
        <el-descriptions-item label="开始时间">{{ formatTime(run?.startedAt) }}</el-descriptions-item>
        <el-descriptions-item label="结束时间">{{ formatTime(run?.finishedAt) }}</el-descriptions-item>
        <el-descriptions-item label="创建人">{{ run?.triggeredBy || '-' }}</el-descriptions-item>
      </el-descriptions>
    </div>

    <div class="page-card">
      <div class="section-title"><span>实时日志</span></div>
      <LogViewer v-if="run" :run-id="run.id" />
    </div>
  </div>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useRoute } from 'vue-router'
import { ElMessage } from 'element-plus'
import { Back } from '@element-plus/icons-vue'
import StatusTag from '@/components/StatusTag.vue'
import LogViewer from '@/components/LogViewer.vue'
import { useUserStore } from '@/stores/user'
import { cancelRun, getRun } from '@/api/pipeline'
import { formatDuration, formatTime, triggerText } from '@/utils/format'
import type { PipelineRun } from '@/types'

const route = useRoute()
const userStore = useUserStore()
const run = ref<PipelineRun>()
const loading = ref(false)
const runId = Number(route.params.id)

async function load() {
  loading.value = true
  try {
    const res = await getRun(runId)
    run.value = res.data
  } finally {
    loading.value = false
  }
}

async function cancel() {
  await cancelRun(runId)
  ElMessage.success('已发送取消指令')
  load()
}

onMounted(load)
</script>

<style scoped>
.section-title {
  font-weight: 600;
  margin-bottom: 12px;
}
</style>

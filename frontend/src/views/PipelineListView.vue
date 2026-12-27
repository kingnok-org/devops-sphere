<template>
  <div>
    <div v-if="!embedded" class="page-header">
      <div>
        <h2 class="page-title">流水线</h2>
        <div class="page-subtitle">可视化编排构建流程，实时查看执行日志</div>
      </div>
      <el-button v-if="userStore.hasPerm('pipeline:create')" type="primary" :icon="Plus" @click="goCreate">
        新建流水线
      </el-button>
    </div>

    <div class="page-card">
      <div class="toolbar">
        <el-select v-if="!embedded" v-model="projectId" placeholder="全部项目" clearable style="width: 220px" @change="load">
          <el-option v-for="p in projects" :key="p.id" :label="p.name" :value="p.id" />
        </el-select>
        <el-button :icon="Refresh" @click="load">刷新</el-button>
        <div style="flex: 1" />
        <el-button v-if="embedded && userStore.hasPerm('pipeline:create')" type="primary" :icon="Plus" @click="goCreate">
          新建流水线
        </el-button>
        <el-button link type="primary" @click="$router.push('/runs')">查看全部构建记录</el-button>
      </div>

      <el-table v-loading="loading" :data="pipelines" empty-text="暂无流水线">
        <el-table-column label="名称" min-width="200">
          <template #default="{ row }">
            <div class="pipeline-name">{{ row.name }}</div>
            <div class="text-muted">{{ row.description || '-' }}</div>
          </template>
        </el-table-column>
        <el-table-column v-if="!embedded" label="项目" width="140">
          <template #default="{ row }">{{ projectName(row.projectId) }}</template>
        </el-table-column>
        <el-table-column label="阶段 / 任务" width="140">
          <template #default="{ row }">
            {{ row.stages?.length || 0 }} 阶段 ·
            {{ (row.stages || []).reduce((sum: number, s: PipelineStage) => sum + (s.tasks?.length || 0), 0) }} 任务
          </template>
        </el-table-column>
        <el-table-column label="触发方式" width="110">
          <template #default="{ row }">{{ triggerText(row.triggerType) }}</template>
        </el-table-column>
        <el-table-column label="状态" width="90">
          <template #default="{ row }">
            <el-tag :type="row.enabled ? 'success' : 'info'" size="small">{{ row.enabled ? '启用' : '禁用' }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column label="更新时间" width="170">
          <template #default="{ row }">{{ formatTime(row.updatedAt) }}</template>
        </el-table-column>
        <el-table-column label="操作" width="240" fixed="right">
          <template #default="{ row }">
            <el-button
              v-if="userStore.hasPerm('pipeline:run')"
              link
              type="success"
              :loading="runningId === row.id"
              @click="run(row)"
            >
              运行
            </el-button>
            <el-button link type="primary" @click="$router.push({ path: '/runs', query: { pipelineId: row.id } })">
              记录
            </el-button>
            <el-button
              v-if="userStore.hasPerm('pipeline:update')"
              link
              type="primary"
              @click="$router.push(`/pipelines/${row.id}/edit`)"
            >
              编辑
            </el-button>
            <el-button v-if="userStore.hasPerm('pipeline:delete')" link type="danger" @click="remove(row)">
              删除
            </el-button>
          </template>
        </el-table-column>
      </el-table>
    </div>

    <el-dialog v-model="runVisible" title="触发构建" width="420px">
      <el-form label-width="80px">
        <el-form-item label="分支">
          <el-input v-model="runForm.branch" placeholder="main" />
        </el-form-item>
        <el-form-item label="提交号">
          <el-input v-model="runForm.commit" placeholder="可选，Git Commit SHA" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="runVisible = false">取消</el-button>
        <el-button type="primary" @click="submitRun">开始构建</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Plus, Refresh } from '@element-plus/icons-vue'
import { useAppStore } from '@/stores/app'
import { useUserStore } from '@/stores/user'
import { listProjects } from '@/api/project'
import { deletePipeline, listPipelines, runPipeline } from '@/api/pipeline'
import { formatTime, triggerText } from '@/utils/format'
import type { Pipeline, PipelineStage, Project } from '@/types'

const router = useRouter()
const appStore = useAppStore()
const userStore = useUserStore()

// 作为项目详情标签页使用时传入 projectId，此时不再显示项目筛选与页头
const props = defineProps<{ projectId?: number }>()
const embedded = computed(() => !!props.projectId)

const pipelines = ref<Pipeline[]>([])
const projects = ref<Project[]>([])
const projectId = ref<number | undefined>(props.projectId ?? appStore.currentProjectId ?? undefined)
const loading = ref(false)
const runningId = ref(0)
const runVisible = ref(false)
const runForm = reactive({ branch: 'main', commit: '' })
const currentPipeline = ref<Pipeline | null>(null)

function projectName(id: number) {
  return projects.value.find((p) => p.id === id)?.name || `#${id}`
}

async function load() {
  loading.value = true
  try {
    if (!embedded.value && projects.value.length === 0) {
      const res = await listProjects({ page: 1, pageSize: 200 })
      projects.value = res.data || []
    }
    const res = await listPipelines(projectId.value ? { projectId: projectId.value } : {})
    pipelines.value = res.data || []
  } finally {
    loading.value = false
  }
}

function goCreate() {
  router.push({ path: '/pipelines/new', query: projectId.value ? { projectId: projectId.value } : {} })
}

function run(row: Pipeline) {
  currentPipeline.value = row
  runForm.branch = 'main'
  runForm.commit = ''
  runVisible.value = true
}

async function submitRun() {
  if (!currentPipeline.value) return
  runningId.value = currentPipeline.value.id
  try {
    const res = await runPipeline(currentPipeline.value.id, { ...runForm })
    runVisible.value = false
    ElMessage.success('构建任务已提交')
    router.push(`/runs/${res.data.id}`)
  } finally {
    runningId.value = 0
  }
}

async function remove(row: Pipeline) {
  await ElMessageBox.confirm(`确认删除流水线「${row.name}」及其构建记录？`, '删除确认', { type: 'warning' })
  await deletePipeline(row.id)
  ElMessage.success('流水线已删除')
  load()
}

onMounted(load)

watch(
  () => props.projectId,
  (value) => {
    if (!value) return
    projectId.value = value
    load()
  }
)
</script>

<style scoped>
.pipeline-name {
  font-weight: 600;
}
</style>

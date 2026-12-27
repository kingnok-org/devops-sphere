<template>
  <div>
    <div v-if="!embedded" class="page-header">
      <div>
        <h2 class="page-title">部署管理</h2>
        <div class="page-subtitle">生产环境部署需审批，支持版本回滚</div>
      </div>
      <el-button v-if="userStore.hasPerm('deployment:create')" type="primary" :icon="Plus" @click="openCreate">
        发起部署
      </el-button>
    </div>

    <div class="page-card">
      <div class="toolbar">
        <el-select v-if="!embedded" v-model="filter.projectId" placeholder="全部项目" clearable style="width: 200px" @change="load">
          <el-option v-for="p in projects" :key="p.id" :label="p.name" :value="p.id" />
        </el-select>
        <el-select v-model="filter.status" placeholder="全部状态" clearable style="width: 150px" @change="load">
          <el-option label="待审批" value="pending" />
          <el-option label="部署中" value="deploying" />
          <el-option label="成功" value="success" />
          <el-option label="失败" value="failed" />
          <el-option label="已回滚" value="rolledback" />
        </el-select>
        <el-button :icon="Refresh" @click="load">刷新</el-button>
      </div>

      <el-table v-loading="loading" :data="deployments" empty-text="暂无部署记录">
        <el-table-column label="项目 / 环境" min-width="200">
          <template #default="{ row }">
            <div>{{ row.project?.name || `#${row.projectId}` }}</div>
            <div class="text-muted">
              {{ row.environment?.name }}（{{ envTypeText(row.environment?.type) }}）
            </div>
          </template>
        </el-table-column>
        <el-table-column prop="version" label="版本" width="120" />
        <el-table-column label="方式" width="110">
          <template #default="{ row }">{{ deployTypeText(row.deployType) }}</template>
        </el-table-column>
        <el-table-column label="状态" width="100">
          <template #default="{ row }"><StatusTag :status="row.status" /></template>
        </el-table-column>
        <el-table-column prop="operatorName" label="操作人" width="110" />
        <el-table-column label="审批人" width="110">
          <template #default="{ row }">{{ row.approverName || '-' }}</template>
        </el-table-column>
        <el-table-column label="创建时间" width="175">
          <template #default="{ row }">{{ formatTime(row.createdAt) }}</template>
        </el-table-column>
        <el-table-column label="操作" width="200" fixed="right">
          <template #default="{ row }">
            <el-button
              v-if="row.status === 'pending' && userStore.hasPerm('deployment:approve')"
              link
              type="success"
              @click="approve(row)"
            >
              审批通过
            </el-button>
            <el-button
              v-if="row.status === 'success' && userStore.hasPerm('deployment:rollback')"
              link
              type="warning"
              @click="rollback(row)"
            >
              回滚
            </el-button>
            <el-tooltip v-if="row.remark" :content="row.remark" placement="top">
              <el-button link type="info">备注</el-button>
            </el-tooltip>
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

    <el-dialog v-model="createVisible" title="发起部署" width="520px">
      <el-form :model="createForm" label-width="96px">
        <el-form-item v-if="!embedded" label="项目" required>
          <el-select v-model="createForm.projectId" placeholder="选择项目" style="width: 100%" @change="onProjectChange">
            <el-option v-for="p in projects" :key="p.id" :label="p.name" :value="p.id" />
          </el-select>
        </el-form-item>
        <el-form-item v-else label="项目">{{ projectLabel }}</el-form-item>
        <el-form-item label="环境" required>
          <el-select v-model="createForm.environmentId" placeholder="选择环境" style="width: 100%">
            <el-option
              v-for="env in environments"
              :key="env.id"
              :label="`${env.name}（${envTypeText(env.type)}）`"
              :value="env.id"
            />
          </el-select>
        </el-form-item>
        <el-form-item label="部署版本" required>
          <el-input v-model="createForm.version" placeholder="如 v1.0.0" />
        </el-form-item>
        <el-form-item label="部署方式">
          <el-radio-group v-model="createForm.deployType">
            <el-radio value="docker">Docker</el-radio>
            <el-radio value="k8s">Kubernetes</el-radio>
          </el-radio-group>
        </el-form-item>
        <el-form-item label="备注">
          <el-input v-model="createForm.remark" type="textarea" :rows="2" placeholder="部署说明" />
        </el-form-item>
        <el-alert title="生产环境部署创建后需审批通过才会执行" type="info" :closable="false" />
      </el-form>
      <template #footer>
        <el-button @click="createVisible = false">取消</el-button>
        <el-button type="primary" :loading="submitting" @click="submitCreate">确认部署</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Plus, Refresh } from '@element-plus/icons-vue'
import StatusTag from '@/components/StatusTag.vue'
import { useUserStore } from '@/stores/user'
import { getProject, listProjects } from '@/api/project'
import { approveDeployment, createDeployment, listDeployments, rollbackDeployment } from '@/api/deployment'
import { deployTypeText, envTypeText, formatTime } from '@/utils/format'
import type { Deployment, Environment, Project } from '@/types'

const userStore = useUserStore()

// 作为项目详情标签页使用时固定项目上下文
const props = defineProps<{ projectId?: number }>()
const embedded = computed(() => !!props.projectId)

const deployments = ref<Deployment[]>([])
const projects = ref<Project[]>([])
const environments = ref<Environment[]>([])
const loading = ref(false)
const page = ref(1)
const pageSize = ref(10)
const total = ref(0)

const filter = reactive({ projectId: props.projectId as number | undefined, status: '' })

const projectLabel = computed(() => projects.value.find((p) => p.id === filter.projectId)?.name || '当前项目')

const createVisible = ref(false)
const submitting = ref(false)
const createForm = reactive({
  projectId: undefined as number | undefined,
  environmentId: undefined as number | undefined,
  version: '',
  deployType: 'docker',
  remark: ''
})

async function load() {
  loading.value = true
  try {
    const res = await listDeployments({
      projectId: filter.projectId,
      status: filter.status || undefined,
      page: page.value,
      pageSize: pageSize.value
    })
    deployments.value = res.data || []
    total.value = res.meta?.total || 0
  } finally {
    loading.value = false
  }
}

function openCreate() {
  createForm.projectId = filter.projectId
  createForm.environmentId = undefined
  createForm.version = ''
  createForm.deployType = 'docker'
  createForm.remark = ''
  environments.value = []
  if (filter.projectId) onProjectChange(filter.projectId)
  createVisible.value = true
}
async function onProjectChange(projectId: number) {
  createForm.environmentId = undefined
  const res = await getProject(projectId)
  environments.value = res.data.environments || []
}

async function submitCreate() {
  if (!createForm.projectId || !createForm.environmentId || !createForm.version) {
    ElMessage.warning('请完善项目、环境与版本信息')
    return
  }
  submitting.value = true
  try {
    await createDeployment({
      projectId: createForm.projectId,
      environmentId: createForm.environmentId,
      version: createForm.version,
      deployType: createForm.deployType,
      remark: createForm.remark
    })
    ElMessage.success('部署任务已创建')
    createVisible.value = false
    load()
  } finally {
    submitting.value = false
  }
}

async function approve(row: Deployment) {
  await ElMessageBox.confirm(`确认审批通过「${row.project?.name} / ${row.version}」的部署？`, '部署审批', {
    type: 'warning'
  })
  await approveDeployment(row.id)
  ElMessage.success('审批通过，开始部署')
  load()
}

async function rollback(row: Deployment) {
  await ElMessageBox.confirm(`确认回滚「${row.project?.name}」到上一成功版本？`, '回滚确认', { type: 'warning' })
  await rollbackDeployment(row.id)
  ElMessage.success('回滚任务已创建')
  load()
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

watch(
  () => props.projectId,
  (value) => {
    if (!value) return
    filter.projectId = value
    page.value = 1
    load()
  }
)
</script>

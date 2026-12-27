<template>
  <div>
    <div v-if="!embedded" class="page-header">
      <div>
        <h2 class="page-title">配置中心</h2>
        <div class="page-subtitle">环境变量与密钥统一管理，敏感值 AES-256 加密存储</div>
      </div>
      <el-button v-if="userStore.hasPerm('config:update')" type="primary" :icon="Plus" @click="openCreate">
        新增配置
      </el-button>
    </div>

    <div class="page-card">
      <div class="toolbar">
        <el-select v-if="!embedded" v-model="projectId" placeholder="选择项目" style="width: 200px" @change="onProjectChange">
          <el-option v-for="p in projects" :key="p.id" :label="p.name" :value="p.id" />
        </el-select>
        <el-select v-model="environmentId" placeholder="全部环境" clearable style="width: 180px" @change="load">
          <el-option v-for="env in environments" :key="env.id" :label="env.name" :value="env.id" />
        </el-select>
        <el-button :icon="Refresh" @click="load">刷新</el-button>
      </div>

      <el-table v-loading="loading" :data="items" empty-text="暂无配置项">
        <el-table-column label="配置键" min-width="200">
          <template #default="{ row }"><span class="mono">{{ row.key }}</span></template>
        </el-table-column>
        <el-table-column label="配置值" min-width="220">
          <template #default="{ row }">
            <span class="mono">{{ row.isSecret ? row.value : row.value }}</span>
          </template>
        </el-table-column>
        <el-table-column label="环境" width="130">
          <template #default="{ row }">{{ envName(row.environmentId) }}</template>
        </el-table-column>
        <el-table-column label="敏感" width="90">
          <template #default="{ row }">
            <el-tag :type="row.isSecret ? 'danger' : 'info'" size="small" effect="plain">
              {{ row.isSecret ? '密钥' : '普通' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="description" label="说明" min-width="160" show-overflow-tooltip />
        <el-table-column label="更新时间" width="175">
          <template #default="{ row }">{{ formatTime(row.updatedAt) }}</template>
        </el-table-column>
        <el-table-column label="操作" width="200" fixed="right">
          <template #default="{ row }">
            <el-button v-if="row.isSecret" link type="primary" @click="reveal(row)">查看明文</el-button>
            <el-button v-if="userStore.hasPerm('config:update')" link type="primary" @click="openEdit(row)">编辑</el-button>
            <el-button v-if="userStore.hasPerm('config:update')" link type="danger" @click="remove(row)">删除</el-button>
          </template>
        </el-table-column>
      </el-table>
    </div>

    <el-dialog v-model="dialogVisible" :title="editing ? '编辑配置' : '新增配置'" width="520px">
      <el-form :model="form" label-width="90px">
        <el-form-item label="所属项目" required>
          <el-select v-model="form.projectId" style="width: 100%" disabled>
            <el-option v-for="p in projects" :key="p.id" :label="p.name" :value="p.id" />
          </el-select>
        </el-form-item>
        <el-form-item label="环境">
          <el-select v-model="form.environmentId" placeholder="全部环境" clearable style="width: 100%">
            <el-option v-for="env in environments" :key="env.id" :label="env.name" :value="env.id" />
          </el-select>
        </el-form-item>
        <el-form-item label="配置键" required>
          <el-input v-model="form.key" placeholder="如 DATABASE_URL" />
        </el-form-item>
        <el-form-item label="配置值">
          <el-input
            v-model="form.value"
            type="textarea"
            :rows="2"
            :placeholder="editing ? '留空表示不修改原值' : '配置值'"
          />
        </el-form-item>
        <el-form-item label="敏感配置">
          <el-switch v-model="form.isSecret" active-text="加密存储" inactive-text="明文展示" />
        </el-form-item>
        <el-form-item label="说明">
          <el-input v-model="form.description" placeholder="用途说明" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" :loading="submitting" @click="submit">保存</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Plus, Refresh } from '@element-plus/icons-vue'
import { useUserStore } from '@/stores/user'
import { getProject, listProjects } from '@/api/project'
import { createConfig, deleteConfig, listConfigs, revealConfig, updateConfig } from '@/api/config'
import { formatTime } from '@/utils/format'
import type { ConfigItem, Environment, Project } from '@/types'

const userStore = useUserStore()

// 作为项目详情标签页使用时固定项目上下文
const props = defineProps<{ projectId?: number }>()
const embedded = computed(() => !!props.projectId)

const projects = ref<Project[]>([])
const environments = ref<Environment[]>([])
const items = ref<ConfigItem[]>([])
const loading = ref(false)
const projectId = ref<number | undefined>(props.projectId)
const environmentId = ref<number | undefined>()

const dialogVisible = ref(false)
const submitting = ref(false)
const editing = ref<ConfigItem | null>(null)
const form = reactive({
  projectId: undefined as number | undefined,
  environmentId: undefined as number | undefined,
  key: '',
  value: '',
  isSecret: true,
  description: ''
})

function envName(id: number) {
  if (!id) return '全部环境'
  return environments.value.find((env) => env.id === id)?.name || `#${id}`
}

async function load() {
  if (!projectId.value) {
    items.value = []
    return
  }
  loading.value = true
  try {
    const res = await listConfigs({ projectId: projectId.value, environmentId: environmentId.value })
    items.value = res.data || []
  } finally {
    loading.value = false
  }
}

async function onProjectChange(value: number) {
  environmentId.value = undefined
  const res = await getProject(value)
  environments.value = res.data.environments || []
  load()
}

function openCreate() {
  if (!projectId.value) {
    ElMessage.warning('请先选择项目')
    return
  }
  editing.value = null
  form.projectId = projectId.value
  form.environmentId = environmentId.value
  form.key = ''
  form.value = ''
  form.isSecret = true
  form.description = ''
  dialogVisible.value = true
}

function openEdit(row: ConfigItem) {
  editing.value = row
  form.projectId = row.projectId
  form.environmentId = row.environmentId
  form.key = row.key
  form.value = ''
  form.isSecret = row.isSecret
  form.description = row.description
  dialogVisible.value = true
}

async function submit() {
  if (!form.key) {
    ElMessage.warning('请输入配置键')
    return
  }
  submitting.value = true
  try {
    if (editing.value) {
      await updateConfig(editing.value.id, { ...form, projectId: form.projectId as number })
      ElMessage.success('配置已更新')
    } else {
      await createConfig({ ...form, projectId: form.projectId as number })
      ElMessage.success('配置已创建')
    }
    dialogVisible.value = false
    load()
  } finally {
    submitting.value = false
  }
}

async function reveal(row: ConfigItem) {
  const res = await revealConfig(row.id)
  await ElMessageBox.alert(res.data.value, `配置明文：${row.key}`, { confirmButtonText: '关闭' })
}

async function remove(row: ConfigItem) {
  await ElMessageBox.confirm(`确认删除配置「${row.key}」？`, '提示', { type: 'warning' })
  await deleteConfig(row.id)
  ElMessage.success('配置已删除')
  load()
}

onMounted(async () => {
  const res = await listProjects({ page: 1, pageSize: 200 })
  projects.value = res.data || []
  if (embedded.value) {
    if (projectId.value) onProjectChange(projectId.value)
    return
  }
  if (projects.value.length > 0) {
    projectId.value = projects.value[0].id
    onProjectChange(projectId.value)
  }
})

watch(
  () => props.projectId,
  (value) => {
    if (!value) return
    projectId.value = value
    onProjectChange(value)
  }
)
</script>

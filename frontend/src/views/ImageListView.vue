<template>
  <div>
    <div v-if="!embedded" class="page-header">
      <div>
        <h2 class="page-title">镜像管理</h2>
        <div class="page-subtitle">项目构建产出的容器镜像版本</div>
      </div>
      <el-button v-if="userStore.hasPerm('image:create')" type="primary" :icon="Plus" @click="openCreate">
        登记镜像
      </el-button>
    </div>

    <div class="page-card">
      <div class="toolbar">
        <el-select v-if="!embedded" v-model="projectId" placeholder="选择项目" style="width: 200px" @change="load">
          <el-option v-for="p in projects" :key="p.id" :label="p.name" :value="p.id" />
        </el-select>
        <el-input
          v-model="keyword"
          placeholder="搜索镜像名称 / 仓库 / 标签"
          clearable
          style="width: 260px"
          @keyup.enter="load"
          @clear="load"
        >
          <template #prefix>
            <el-icon><Search /></el-icon>
          </template>
        </el-input>
        <el-button :icon="Refresh" @click="load">刷新</el-button>
        <div style="flex: 1" />
        <el-button v-if="embedded && userStore.hasPerm('image:create')" type="primary" :icon="Plus" @click="openCreate">
          登记镜像
        </el-button>
      </div>

      <el-table v-loading="loading" :data="images" empty-text="暂无镜像">
        <el-table-column label="镜像名称" min-width="190">
          <template #default="{ row }">
            <div class="image-name">{{ row.name }}</div>
            <div class="text-muted">{{ row.description || '-' }}</div>
          </template>
        </el-table-column>
        <el-table-column label="仓库地址" min-width="200">
          <template #default="{ row }"><span class="mono">{{ row.repository || '-' }}</span></template>
        </el-table-column>
        <el-table-column label="标签" width="110">
          <template #default="{ row }">
            <el-tag size="small" effect="plain">{{ row.tag }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column label="镜像摘要" width="160" show-overflow-tooltip>
          <template #default="{ row }"><span class="mono">{{ row.digest || '-' }}</span></template>
        </el-table-column>
        <el-table-column label="大小" width="100">
          <template #default="{ row }">{{ formatBytes(row.size) }}</template>
        </el-table-column>
        <el-table-column prop="createdBy" label="创建人" width="110" />
        <el-table-column label="创建时间" width="170">
          <template #default="{ row }">{{ formatTime(row.createdAt) }}</template>
        </el-table-column>
        <el-table-column v-if="userStore.hasPerm('image:delete')" label="操作" width="90" fixed="right">
          <template #default="{ row }">
            <el-button link type="danger" @click="remove(row)">删除</el-button>
          </template>
        </el-table-column>
      </el-table>
    </div>

    <el-dialog v-model="dialogVisible" title="登记镜像" width="520px">
      <el-form :model="form" label-width="90px">
        <el-form-item label="镜像名称" required>
          <el-input v-model="form.name" placeholder="如：order-service" />
        </el-form-item>
        <el-form-item label="仓库地址">
          <el-input v-model="form.repository" placeholder="如：registry.example.com/team" />
        </el-form-item>
        <el-form-item label="标签" required>
          <el-input v-model="form.tag" placeholder="如：v1.0.0" />
        </el-form-item>
        <el-form-item label="镜像摘要">
          <el-input v-model="form.digest" placeholder="sha256:...（可选）" />
        </el-form-item>
        <el-form-item label="大小(字节)">
          <el-input-number v-model="form.size" :min="0" style="width: 100%" />
        </el-form-item>
        <el-form-item label="说明">
          <el-input v-model="form.description" type="textarea" :rows="2" placeholder="镜像用途说明" />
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
import { Plus, Refresh, Search } from '@element-plus/icons-vue'
import { useUserStore } from '@/stores/user'
import { listProjects } from '@/api/project'
import { createImage, deleteImage, listImages } from '@/api/image'
import { formatBytes, formatTime } from '@/utils/format'
import type { Project, ProjectImage } from '@/types'

const userStore = useUserStore()

// 作为项目详情标签页使用时固定项目上下文
const props = defineProps<{ projectId?: number }>()
const embedded = computed(() => !!props.projectId)

const images = ref<ProjectImage[]>([])
const projects = ref<Project[]>([])
const projectId = ref<number | undefined>(props.projectId)
const keyword = ref('')
const loading = ref(false)

const dialogVisible = ref(false)
const submitting = ref(false)
const form = reactive({
  name: '',
  repository: '',
  tag: 'latest',
  digest: '',
  size: 0,
  description: ''
})

async function load() {
  if (!projectId.value) {
    images.value = []
    return
  }
  loading.value = true
  try {
    const res = await listImages(projectId.value, keyword.value || undefined)
    images.value = res.data || []
  } finally {
    loading.value = false
  }
}

function openCreate() {
  if (!projectId.value) {
    ElMessage.warning('请先选择项目')
    return
  }
  form.name = ''
  form.repository = ''
  form.tag = 'latest'
  form.digest = ''
  form.size = 0
  form.description = ''
  dialogVisible.value = true
}

async function submit() {
  if (!projectId.value) return
  if (!form.name.trim()) {
    ElMessage.warning('请填写镜像名称')
    return
  }
  submitting.value = true
  try {
    await createImage(projectId.value, {
      name: form.name.trim(),
      repository: form.repository.trim(),
      tag: form.tag.trim() || 'latest',
      digest: form.digest.trim(),
      size: form.size,
      description: form.description.trim()
    })
    ElMessage.success('镜像登记成功')
    dialogVisible.value = false
    load()
  } finally {
    submitting.value = false
  }
}

async function remove(row: ProjectImage) {
  await ElMessageBox.confirm(`确认删除镜像「${row.name}:${row.tag}」的记录？`, '提示', { type: 'warning' })
  await deleteImage(row.id)
  ElMessage.success('镜像已删除')
  load()
}

onMounted(async () => {
  if (embedded.value) {
    load()
    return
  }
  try {
    const res = await listProjects({ page: 1, pageSize: 200 })
    projects.value = res.data || []
  } catch {
    projects.value = []
  }
  if (projects.value.length > 0) {
    projectId.value = projects.value[0].id
    load()
  }
})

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
.image-name {
  font-weight: 600;
}
</style>

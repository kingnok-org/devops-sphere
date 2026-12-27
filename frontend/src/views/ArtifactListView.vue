<template>
  <div>
    <div class="page-header">
      <div>
        <h2 class="page-title">制品仓库</h2>
        <div class="page-subtitle">流水线归档的构建产物版本记录</div>
      </div>
    </div>

    <div class="page-card">
      <div class="toolbar">
        <el-select v-model="projectId" placeholder="全部项目" clearable style="width: 200px" @change="load">
          <el-option v-for="p in projects" :key="p.id" :label="p.name" :value="p.id" />
        </el-select>
        <el-button :icon="Refresh" @click="load">刷新</el-button>
        <div style="flex: 1" />
        <el-button v-if="userStore.hasPerm('artifact:create')" @click="openCreate">登记制品</el-button>
        <el-button v-if="userStore.hasPerm('artifact:create')" type="primary" :icon="Plus" @click="openUpload">
          创建制品
        </el-button>
      </div>

      <el-table v-loading="loading" :data="artifacts" empty-text="暂无制品">
        <el-table-column prop="name" label="制品名称" min-width="180" />
        <el-table-column prop="version" label="版本" width="110" />
        <el-table-column label="项目" width="140">
          <template #default="{ row }">{{ projectName(row.projectId) }}</template>
        </el-table-column>
        <el-table-column label="构建记录" width="110">
          <template #default="{ row }">
            <el-button v-if="row.pipelineRunId" link type="primary" @click="$router.push(`/runs/${row.pipelineRunId}`)">
              #{{ row.pipelineRunId }}
            </el-button>
            <span v-else>-</span>
          </template>
        </el-table-column>
        <el-table-column label="大小" width="100">
          <template #default="{ row }">{{ formatBytes(row.size) }}</template>
        </el-table-column>
        <el-table-column label="存储路径" min-width="220" show-overflow-tooltip>
          <template #default="{ row }"><span class="mono">{{ row.filePath || '-' }}</span></template>
        </el-table-column>
        <el-table-column prop="createdBy" label="创建人" width="110" />
        <el-table-column label="创建时间" width="175">
          <template #default="{ row }">{{ formatTime(row.createdAt) }}</template>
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

    <el-dialog v-model="createVisible" title="登记制品" width="500px">
      <el-form :model="createForm" label-width="90px">
        <el-form-item label="项目" required>
          <el-select v-model="createForm.projectId" placeholder="选择项目" style="width: 100%">
            <el-option v-for="p in projects" :key="p.id" :label="p.name" :value="p.id" />
          </el-select>
        </el-form-item>
        <el-form-item label="制品名称" required>
          <el-input v-model="createForm.name" placeholder="如：order-service" />
        </el-form-item>
        <el-form-item label="版本" required>
          <el-input v-model="createForm.version" placeholder="如 v1.0.0" />
        </el-form-item>
        <el-form-item label="文件路径">
          <el-input v-model="createForm.filePath" placeholder="制品存储路径" />
        </el-form-item>
        <el-form-item label="大小(字节)">
          <el-input-number v-model="createForm.size" :min="0" style="width: 100%" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="createVisible = false">取消</el-button>
        <el-button type="primary" @click="submitCreate">保存</el-button>
      </template>
    </el-dialog>

    <el-dialog v-model="uploadVisible" title="创建制品" width="520px">
      <el-form :model="uploadForm" label-width="90px">
        <el-form-item label="项目" required>
          <el-select v-model="uploadForm.projectId" placeholder="选择项目" style="width: 100%">
            <el-option v-for="p in projects" :key="p.id" :label="p.name" :value="p.id" />
          </el-select>
        </el-form-item>
        <el-form-item label="制品名称" required>
          <el-input v-model="uploadForm.name" placeholder="如：order-service" />
        </el-form-item>
        <el-form-item label="版本" required>
          <el-input v-model="uploadForm.version" placeholder="如 v1.0.0" />
        </el-form-item>
        <el-form-item label="制品文件" required>
          <el-upload ref="uploadRef" :auto-upload="false" :limit="1" :on-change="onFileChange" :on-remove="onFileRemove">
            <el-button :icon="Upload">选择文件</el-button>
            <template #tip>
              <div class="text-muted">单个文件不超过 200MB，上传后自动计算 SHA-256 校验和</div>
            </template>
          </el-upload>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="uploadVisible = false">取消</el-button>
        <el-button type="primary" :loading="uploading" @click="submitUpload">上传并创建</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { ElMessage, type UploadFile, type UploadInstance } from 'element-plus'
import { Plus, Refresh, Upload } from '@element-plus/icons-vue'
import { useUserStore } from '@/stores/user'
import { listProjects } from '@/api/project'
import { createArtifact, listArtifacts, uploadArtifact } from '@/api/deployment'
import { formatBytes, formatTime } from '@/utils/format'
import type { Artifact, Project } from '@/types'

const userStore = useUserStore()
const artifacts = ref<Artifact[]>([])
const projects = ref<Project[]>([])
const loading = ref(false)
const projectId = ref<number | undefined>()
const page = ref(1)
const pageSize = ref(10)
const total = ref(0)

const createVisible = ref(false)
const createForm = reactive({
  projectId: undefined as number | undefined,
  name: '',
  version: '',
  filePath: '',
  size: 0
})

// 上传文件创建制品
const uploadVisible = ref(false)
const uploading = ref(false)
const uploadFile = ref<File | null>(null)
const uploadRef = ref<UploadInstance>()
const uploadForm = reactive({
  projectId: undefined as number | undefined,
  name: '',
  version: ''
})

function projectName(id: number) {
  return projects.value.find((p) => p.id === id)?.name || `#${id}`
}

async function load() {
  loading.value = true
  try {
    const res = await listArtifacts({ projectId: projectId.value, page: page.value, pageSize: pageSize.value })
    artifacts.value = res.data || []
    total.value = res.meta?.total || 0
  } finally {
    loading.value = false
  }
}

function openCreate() {
  createForm.projectId = projectId.value
  createForm.name = ''
  createForm.version = ''
  createForm.filePath = ''
  createForm.size = 0
  createVisible.value = true
}

async function submitCreate() {
  if (!createForm.projectId || !createForm.name || !createForm.version) {
    ElMessage.warning('请填写项目、制品名称与版本')
    return
  }
  await createArtifact({ ...createForm, projectId: createForm.projectId })
  ElMessage.success('制品登记成功')
  createVisible.value = false
  load()
}

function openUpload() {
  uploadForm.projectId = projectId.value || projects.value[0]?.id
  uploadForm.name = ''
  uploadForm.version = ''
  uploadFile.value = null
  uploadRef.value?.clearFiles()
  uploadVisible.value = true
}

function onFileChange(file: UploadFile) {
  uploadFile.value = file.raw || null
}

function onFileRemove() {
  uploadFile.value = null
}

async function submitUpload() {
  if (!uploadForm.projectId || !uploadForm.name.trim() || !uploadForm.version.trim()) {
    ElMessage.warning('请填写项目、制品名称与版本')
    return
  }
  if (!uploadFile.value) {
    ElMessage.warning('请选择要上传的制品文件')
    return
  }
  uploading.value = true
  try {
    const formData = new FormData()
    formData.append('projectId', String(uploadForm.projectId))
    formData.append('name', uploadForm.name.trim())
    formData.append('version', uploadForm.version.trim())
    formData.append('file', uploadFile.value)
    await uploadArtifact(formData)
    ElMessage.success('制品创建成功')
    uploadVisible.value = false
    projectId.value = uploadForm.projectId
    load()
  } finally {
    uploading.value = false
  }
}

onMounted(async () => {  load()
  try {
    const res = await listProjects({ page: 1, pageSize: 200 })
    projects.value = res.data || []
  } catch {
    projects.value = []
  }
})
</script>

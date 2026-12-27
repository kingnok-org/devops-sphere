<template>
  <div>
    <div class="page-header">
      <div>
        <h2 class="page-title">项目管理</h2>
        <div class="page-subtitle">管理项目、成员与环境配置</div>
      </div>
      <el-button v-if="userStore.hasPerm('project:create')" type="primary" :icon="Plus" @click="openCreate">
        新建项目
      </el-button>
    </div>

    <div class="page-card">
      <div class="toolbar">
        <el-input
          v-model="keyword"
          placeholder="搜索项目名称或标识"
          clearable
          style="width: 260px"
          @keyup.enter="load"
          @clear="load"
        >
          <template #prefix><el-icon><Search /></el-icon></template>
        </el-input>
        <el-button :icon="Search" @click="load">查询</el-button>
      </div>

      <el-table v-loading="loading" :data="projects" size="default" empty-text="暂无项目">
        <el-table-column label="项目" min-width="220">
          <template #default="{ row }">
            <div class="project-cell" @click="$router.push(`/projects/${row.id}`)">
              <el-avatar :size="34" shape="square">{{ row.name.slice(0, 1) }}</el-avatar>
              <div>
                <div class="project-name">{{ row.name }}</div>
                <div class="text-muted mono">{{ row.key }}</div>
              </div>
            </div>
          </template>
        </el-table-column>
        <el-table-column prop="description" label="描述" min-width="200" show-overflow-tooltip />
        <el-table-column label="仓库" min-width="180" show-overflow-tooltip>
          <template #default="{ row }">
            <span class="mono">{{ row.gitUrl || '-' }}</span>
          </template>
        </el-table-column>
        <el-table-column label="环境" width="200">
          <template #default="{ row }">
            <el-tag v-for="env in row.environments || []" :key="env.id" size="small" class="env-tag" effect="plain">
              {{ envTypeText(env.type) }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="负责人" width="120">
          <template #default="{ row }">{{ row.owner?.nickname || row.owner?.username || '-' }}</template>
        </el-table-column>
        <el-table-column label="创建时间" width="170">
          <template #default="{ row }">{{ formatTime(row.createdAt) }}</template>
        </el-table-column>
        <el-table-column label="操作" width="190" fixed="right">
          <template #default="{ row }">
            <el-button link type="primary" @click="$router.push(`/projects/${row.id}`)">详情</el-button>
            <el-button v-if="userStore.hasPerm('project:update')" link type="primary" @click="openEdit(row)">编辑</el-button>
            <el-button v-if="userStore.hasPerm('project:delete')" link type="danger" @click="remove(row)">删除</el-button>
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

    <el-dialog v-model="dialogVisible" :title="editing ? '编辑项目' : '新建项目'" width="520px">
      <el-form ref="formRef" :model="form" :rules="rules" label-width="90px">
        <el-form-item label="项目名称" prop="name">
          <el-input v-model="form.name" placeholder="如：订单中心" />
        </el-form-item>
        <el-form-item label="项目标识" prop="key">
          <el-input v-model="form.key" placeholder="如：ORDER，唯一标识" :disabled="editing" />
        </el-form-item>
        <el-form-item label="Git 仓库">
          <el-input v-model="form.gitUrl" placeholder="https://github.com/org/repo.git" />
        </el-form-item>
        <el-form-item label="项目描述">
          <el-input v-model="form.description" type="textarea" :rows="3" placeholder="项目简介" />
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
import { onMounted, reactive, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Plus, Search } from '@element-plus/icons-vue'
import { useUserStore } from '@/stores/user'
import { createProject, deleteProject, listProjects, updateProject } from '@/api/project'
import { envTypeText, formatTime } from '@/utils/format'
import type { Project } from '@/types'

const userStore = useUserStore()
const projects = ref<Project[]>([])
const loading = ref(false)
const keyword = ref('')
const page = ref(1)
const pageSize = ref(10)
const total = ref(0)

const dialogVisible = ref(false)
const editing = ref<Project | null>(null)
const submitting = ref(false)
const formRef = ref()
const form = reactive({ name: '', key: '', gitUrl: '', description: '' })

const rules = {
  name: [{ required: true, message: '请输入项目名称', trigger: 'blur' }],
  key: [{ required: true, message: '请输入项目标识', trigger: 'blur' }]
}

async function load() {
  loading.value = true
  try {
    const res = await listProjects({ keyword: keyword.value, page: page.value, pageSize: pageSize.value })
    projects.value = res.data || []
    total.value = res.meta?.total || 0
  } catch {
    // 拦截器已提示
  } finally {
    loading.value = false
  }
}

function openCreate() {
  editing.value = null
  form.name = ''
  form.key = ''
  form.gitUrl = ''
  form.description = ''
  dialogVisible.value = true
}

function openEdit(row: Project) {
  editing.value = row
  form.name = row.name
  form.key = row.key
  form.gitUrl = row.gitUrl
  form.description = row.description
  dialogVisible.value = true
}

async function submit() {
  if (!form.name || !form.key) {
    ElMessage.warning('请填写项目名称与标识')
    return
  }
  submitting.value = true
  try {
    if (editing.value) {
      await updateProject(editing.value.id, {
        name: form.name,
        key: form.key,
        gitUrl: form.gitUrl,
        description: form.description
      })
      ElMessage.success('项目已更新')
    } else {
      await createProject(form)
      ElMessage.success('项目创建成功，已自动初始化 dev/staging/prod 环境')
    }
    dialogVisible.value = false
    load()
  } finally {
    submitting.value = false
  }
}

async function remove(row: Project) {
  await ElMessageBox.confirm(`确认删除项目「${row.name}」及其流水线、部署、配置数据？`, '删除确认', {
    type: 'warning'
  })
  await deleteProject(row.id)
  ElMessage.success('项目已删除')
  load()
}

onMounted(load)
</script>

<style scoped>
.project-cell {
  display: flex;
  align-items: center;
  gap: 10px;
  cursor: pointer;
}

.project-name {
  font-weight: 600;
}

.env-tag {
  margin-right: 4px;
}
</style>

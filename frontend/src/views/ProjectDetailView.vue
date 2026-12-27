<template>
  <div v-loading="loading">
    <div class="page-header">
      <div>
        <h2 class="page-title">{{ project?.name || '项目详情' }}</h2>
        <div class="page-subtitle">
          <span class="mono">{{ project?.key }}</span>
          <span v-if="project?.gitUrl"> · {{ project.gitUrl }}</span>
        </div>
      </div>
    </div>

    <el-tabs v-model="activeTab">
      <!-- 基础信息：概览 / 成员 / 环境 作为二级标签 -->
      <el-tab-pane label="基础信息" name="basic">
        <div class="page-card">
          <el-tabs v-model="basicTab">
            <el-tab-pane label="概览" name="overview">
          <el-descriptions :column="2" border>
            <el-descriptions-item label="项目名称">{{ project?.name }}</el-descriptions-item>
            <el-descriptions-item label="项目标识">{{ project?.key }}</el-descriptions-item>
            <el-descriptions-item label="负责人">
              {{ project?.owner?.nickname || project?.owner?.username || '-' }}
            </el-descriptions-item>
            <el-descriptions-item label="创建时间">{{ formatTime(project?.createdAt) }}</el-descriptions-item>
            <el-descriptions-item label="Git 仓库" :span="2">{{ project?.gitUrl || '-' }}</el-descriptions-item>
            <el-descriptions-item label="项目描述" :span="2">{{ project?.description || '-' }}</el-descriptions-item>
          </el-descriptions>
        </el-tab-pane>

        <el-tab-pane :label="`成员 (${project?.members?.length || 0})`" name="members">
          <div class="toolbar">
            <el-button v-if="userStore.hasPerm('project:member')" type="primary" size="small" @click="openMember">
              添加成员
            </el-button>
          </div>
          <el-table :data="project?.members || []" size="small" empty-text="暂无成员">
            <el-table-column label="成员" min-width="180">
              <template #default="{ row }">
                {{ row.user?.nickname || row.user?.username || `用户 #${row.userId}` }}
                <span class="text-muted mono">@{{ row.user?.username }}</span>
              </template>
            </el-table-column>
            <el-table-column label="项目角色" width="140">
              <template #default="{ row }">
                <el-tag size="small" effect="plain">{{ memberRoleText(row.role) }}</el-tag>
              </template>
            </el-table-column>
            <el-table-column label="加入时间" width="180">
              <template #default="{ row }">{{ formatTime(row.createdAt) }}</template>
            </el-table-column>
            <el-table-column v-if="userStore.hasPerm('project:member')" label="操作" width="100">
              <template #default="{ row }">
                <el-button link type="danger" @click="removeMember(row)">移除</el-button>
              </template>
            </el-table-column>
          </el-table>
        </el-tab-pane>

        <el-tab-pane :label="`环境 (${project?.environments?.length || 0})`" name="environments">
          <div class="toolbar">
            <el-button v-if="userStore.hasPerm('project:update')" type="primary" size="small" @click="openEnv()">
              新增环境
            </el-button>
          </div>
          <el-table :data="project?.environments || []" size="small" empty-text="暂无环境">
            <el-table-column prop="name" label="环境名称" min-width="140" />
            <el-table-column label="类型" width="100">
              <template #default="{ row }">
                <el-tag size="small" :type="row.type === 'prod' ? 'danger' : row.type === 'staging' ? 'warning' : 'success'">
                  {{ envTypeText(row.type) }}
                </el-tag>
              </template>
            </el-table-column>
            <el-table-column prop="namespace" label="命名空间" min-width="140" />
            <component :is="EnvironmentClusterColumn" v-if="EnvironmentClusterColumn" />
            <el-table-column prop="description" label="描述" min-width="160" show-overflow-tooltip />
            <el-table-column v-if="userStore.hasPerm('project:update')" label="操作" width="140">
              <template #default="{ row }">
                <el-button link type="primary" @click="openEnv(row)">编辑</el-button>
                <el-button link type="danger" @click="removeEnv(row)">删除</el-button>
              </template>
            </el-table-column>
          </el-table>
        </el-tab-pane>

          </el-tabs>
        </div>
      </el-tab-pane>

      <el-tab-pane v-if="userStore.hasPerm('pipeline:list')" label="流水线" name="pipelines" lazy>
        <PipelineListView :project-id="projectId" />
      </el-tab-pane>
      <el-tab-pane v-if="userStore.hasPerm('deployment:list')" label="部署管理" name="deployments" lazy>
        <el-tabs v-model="deployTab">
          <el-tab-pane v-if="userStore.hasPerm('image:list')" label="镜像管理" name="images" lazy>
            <ImageListView :project-id="projectId" />
          </el-tab-pane>
          <el-tab-pane label="容器部署" name="containers" lazy>
            <DeploymentListView :project-id="projectId" />
          </el-tab-pane>
        </el-tabs>
      </el-tab-pane>
      <el-tab-pane v-if="userStore.hasPerm('config:list')" label="配置中心" name="configs" lazy>
        <ConfigView :project-id="projectId" />
      </el-tab-pane>
      <el-tab-pane v-if="userStore.hasPerm('monitor:view')" label="监控看板" name="monitor" lazy>
        <MonitorView :project-id="projectId" />
      </el-tab-pane>
      <el-tab-pane v-if="userStore.hasPerm('alert:list')" label="告警中心" name="alerts" lazy>
        <AlertView :project-id="projectId" />
      </el-tab-pane>
    </el-tabs>

    <el-dialog v-model="memberVisible" title="添加项目成员" width="420px">
      <el-form label-width="90px">
        <el-form-item label="用户">
          <el-select v-model="memberForm.userId" filterable placeholder="选择用户" style="width: 100%">
            <el-option
              v-for="user in users"
              :key="user.id"
              :label="`${user.nickname || user.username} (${user.username})`"
              :value="user.id"
            />
          </el-select>
        </el-form-item>
        <el-form-item label="项目角色">
          <el-select v-model="memberForm.role" style="width: 100%">
            <el-option label="负责人" value="owner" />
            <el-option label="开发者" value="developer" />
            <el-option label="运维" value="ops" />
            <el-option label="只读" value="viewer" />
          </el-select>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="memberVisible = false">取消</el-button>
        <el-button type="primary" @click="submitMember">添加</el-button>
      </template>
    </el-dialog>

    <el-dialog v-model="envVisible" :title="envEditing ? '编辑环境' : '新增环境'" width="480px">
      <el-form :model="envForm" label-width="90px">
        <el-form-item label="名称">
          <el-input v-model="envForm.name" placeholder="如：预发环境" />
        </el-form-item>
        <el-form-item label="类型">
          <el-select v-model="envForm.type" style="width: 100%">
            <el-option label="开发" value="dev" />
            <el-option label="预发" value="staging" />
            <el-option label="生产" value="prod" />
          </el-select>
        </el-form-item>
        <component
          :is="EnvironmentClusterField"
          v-if="EnvironmentClusterField && envVisible"
          v-model="envForm.cluster"
        />
        <el-form-item label="命名空间">
          <el-input v-model="envForm.namespace" placeholder="namespace" />
        </el-form-item>
        <el-form-item label="描述">
          <el-input v-model="envForm.description" type="textarea" :rows="2" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="envVisible = false">取消</el-button>
        <el-button type="primary" @click="submitEnv">保存</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref, type Component } from 'vue'
import { useRoute } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import { useUserStore } from '@/stores/user'
import {
  addProjectMember,
  createEnvironment,
  deleteEnvironment,
  getProject,
  listUsers,
  removeProjectMember,
  updateEnvironment
} from '@/api/project'
import PipelineListView from '@/views/PipelineListView.vue'
import DeploymentListView from '@/views/DeploymentListView.vue'
import ImageListView from '@/views/ImageListView.vue'
import ConfigView from '@/views/ConfigView.vue'
import MonitorView from '@/views/MonitorView.vue'
import AlertView from '@/views/AlertView.vue'
import { envTypeText, formatTime } from '@/utils/format'
import type { Environment, Project, ProjectMember, UserInfo } from '@/types'

const route = useRoute()
const userStore = useUserStore()

const projectId = Number(route.params.id)
const project = ref<Project>()
const users = ref<UserInfo[]>([])
const loading = ref(false)
const activeTab = ref('basic')
const basicTab = ref('overview')
// 部署管理内的二级标签：镜像管理 / 容器部署
const deployTab = ref(userStore.hasPerm('image:list') ? 'images' : 'containers')

const memberVisible = ref(false)
const memberForm = reactive({ userId: undefined as number | undefined, role: 'developer' })

const envVisible = ref(false)
const envEditing = ref<Environment | null>(null)
const envForm = reactive({ name: '', type: 'dev', cluster: '', namespace: '', description: '' })

const memberRoleText = (role: string) =>
  ({ owner: '负责人', developer: '开发者', ops: '运维', viewer: '只读' } as Record<string, string>)[role] || role

// 环境扩展组件：核心仅保留通用环境数据，扩展 UI 由扩展目录注入
const environmentExtensions = import.meta.glob<{ default: Component }>(
  '../*/components/EnvironmentCluster*.vue',
  { eager: true }
)
const findEnvironmentExtension = (name: string): Component | undefined =>
  Object.entries(environmentExtensions).find(([path]) => path.endsWith(`/components/${name}.vue`))?.[1]?.default
const EnvironmentClusterColumn = findEnvironmentExtension('EnvironmentClusterColumn')
const EnvironmentClusterField = findEnvironmentExtension('EnvironmentClusterField')

async function load() {
  loading.value = true
  try {
    const res = await getProject(projectId)
    project.value = res.data
  } finally {
    loading.value = false
  }
}

async function loadUsers() {
  if (users.value.length > 0) return
  try {
    const res = await listUsers({ page: 1, pageSize: 200 })
    users.value = res.data || []
  } catch {
    users.value = []
  }
}

function openMember() {
  memberForm.userId = undefined
  memberForm.role = 'developer'
  memberVisible.value = true
  loadUsers()
}

async function submitMember() {
  if (!memberForm.userId) {
    ElMessage.warning('请选择用户')
    return
  }
  await addProjectMember(projectId, { userId: memberForm.userId, role: memberForm.role })
  ElMessage.success('成员已添加')
  memberVisible.value = false
  load()
}

async function removeMember(row: ProjectMember) {
  await ElMessageBox.confirm(`确认移除成员「${row.user?.username || row.userId}」？`, '提示', { type: 'warning' })
  await removeProjectMember(projectId, row.userId)
  ElMessage.success('成员已移除')
  load()
}

function openEnv(env?: Environment) {
  envEditing.value = env || null
  envForm.name = env?.name || ''
  envForm.type = env?.type || 'dev'
  envForm.cluster = env?.cluster || ''
  envForm.namespace = env?.namespace || ''
  envForm.description = env?.description || ''
  envVisible.value = true
}

async function submitEnv() {
  if (!envForm.name) {
    ElMessage.warning('请输入环境名称')
    return
  }
  if (envEditing.value) {
    await updateEnvironment(envEditing.value.id, envForm)
    ElMessage.success('环境已更新')
  } else {
    await createEnvironment(projectId, envForm)
    ElMessage.success('环境创建成功')
  }
  envVisible.value = false
  load()
}

async function removeEnv(env: Environment) {
  await ElMessageBox.confirm(`确认删除环境「${env.name}」？`, '提示', { type: 'warning' })
  await deleteEnvironment(env.id)
  ElMessage.success('环境已删除')
  load()
}

onMounted(load)
</script>

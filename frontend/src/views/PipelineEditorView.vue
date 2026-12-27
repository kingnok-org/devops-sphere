<template>
  <div v-loading="loading">
    <div class="page-header">
      <div>
        <h2 class="page-title">{{ isEdit ? '编辑流水线' : '新建流水线' }}</h2>
        <div class="page-subtitle">阶段之间串行执行，阶段内任务可配置并发</div>
      </div>
      <div>
        <el-button :icon="Back" @click="$router.push('/pipelines')">返回</el-button>
        <el-button type="primary" :loading="saving" @click="save">保存流水线</el-button>
      </div>
    </div>

    <div class="page-card mb-16">
      <el-form :model="form" label-width="96px">
        <el-row :gutter="16">
          <el-col :md="12" :xs="24">
            <el-form-item label="所属项目" required>
              <el-select v-model="form.projectId" placeholder="选择项目" :disabled="isEdit" style="width: 100%">
                <el-option v-for="p in projects" :key="p.id" :label="p.name" :value="p.id" />
              </el-select>
            </el-form-item>
          </el-col>
          <el-col :md="12" :xs="24">
            <el-form-item label="流水线名称" required>
              <el-input v-model="form.name" placeholder="如：主分支构建" />
            </el-form-item>
          </el-col>
          <el-col :md="12" :xs="24">
            <el-form-item label="触发方式">
              <el-select v-model="form.triggerType" style="width: 100%">
                <el-option label="手动触发" value="manual" />
                <el-option label="Webhook（Git push）" value="webhook" />
                <el-option label="定时任务（Cron）" value="cron" />
              </el-select>
            </el-form-item>
          </el-col>
          <el-col :md="12" :xs="24">
            <el-form-item label="Cron 表达式">
              <el-input v-model="form.cronExpr" placeholder="0 0 * * *（定时触发时填写）" :disabled="form.triggerType !== 'cron'" />
            </el-form-item>
          </el-col>
          <el-col :md="12" :xs="24">
            <el-form-item label="启用状态">
              <el-switch v-model="form.enabled" active-text="启用" inactive-text="禁用" />
            </el-form-item>
          </el-col>
          <el-col :md="12" :xs="24">
            <el-form-item label="描述">
              <el-input v-model="form.description" placeholder="流水线用途说明" />
            </el-form-item>
          </el-col>
        </el-row>
        <el-alert
          v-if="isEdit && form.webhookToken"
          :title="`Webhook 触发地址：POST /api/v1/webhook/pipelines/${pipelineId}?token=${form.webhookToken}`"
          type="info"
          :closable="false"
          class="mono"
        />
      </el-form>
    </div>

    <div v-for="(stage, stageIndex) in form.stages" :key="stageIndex" class="page-card stage-card">
      <div class="stage-head">
        <div class="stage-title">
          <span class="stage-badge">{{ stageIndex + 1 }}</span>
          <el-input v-model="stage.name" placeholder="阶段名称" style="width: 220px" />
          <el-checkbox v-model="stage.parallel">任务并发执行</el-checkbox>
        </div>
        <div>
          <el-button size="small" :disabled="stageIndex === 0" @click="moveStage(stageIndex, -1)">上移</el-button>
          <el-button size="small" :disabled="stageIndex === form.stages.length - 1" @click="moveStage(stageIndex, 1)">
            下移
          </el-button>
          <el-button size="small" type="danger" plain @click="removeStage(stageIndex)">删除阶段</el-button>
        </div>
      </div>

      <div v-for="(task, taskIndex) in stage.tasks" :key="taskIndex" class="task-card">
        <div class="task-head">
          <span class="task-title">任务 {{ taskIndex + 1 }}</span>
          <el-button link type="danger" @click="stage.tasks.splice(taskIndex, 1)">删除任务</el-button>
        </div>
        <el-row :gutter="12">
          <el-col :md="8" :xs="24">
            <el-form-item label="任务名称" label-width="80px">
              <el-input v-model="task.name" placeholder="如：编译代码" />
            </el-form-item>
          </el-col>
          <el-col :md="8" :xs="24">
            <el-form-item label="任务类型" label-width="80px">
              <el-select v-model="task.type" style="width: 100%">
                <el-option label="Shell 脚本" value="shell" />
                <el-option label="Git 拉取" value="git_clone" />
                <el-option label="Docker 构建" value="docker_build" />
                <el-option label="制品归档" value="artifact_upload" />
              </el-select>
            </el-form-item>
          </el-col>
          <el-col :md="8" :xs="24">
            <el-form-item label="工作目录" label-width="80px">
              <el-input v-model="task.workDir" placeholder="相对工作目录，可选" />
            </el-form-item>
          </el-col>
          <el-col :span="24" v-if="task.type !== 'artifact_upload'">
            <el-form-item label="执行命令" label-width="80px">
              <el-input
                v-model="task.command"
                type="textarea"
                :rows="2"
                :placeholder="commandPlaceholder(task.type)"
                class="mono"
              />
            </el-form-item>
          </el-col>
          <el-col :md="12" :xs="24" v-if="task.type === 'docker_build'">
            <el-form-item label="镜像名称" label-width="80px">
              <el-input v-model="task.image" placeholder="如：registry.local/demo:v1" />
            </el-form-item>
          </el-col>
          <el-col :md="12" :xs="24" v-if="task.type === 'artifact_upload'">
            <el-form-item label="归档目录" label-width="80px">
              <el-input v-model="task.workDir" placeholder="默认归档整个工作目录" />
            </el-form-item>
          </el-col>
          <el-col :md="12" :xs="24">
            <el-form-item label=" " label-width="80px">
              <el-checkbox v-model="task.allowFailure">允许失败（不中断流水线）</el-checkbox>
            </el-form-item>
          </el-col>
        </el-row>
      </div>

      <el-button size="small" :icon="Plus" @click="addTask(stage)">添加任务</el-button>
    </div>

    <div class="page-card add-stage">
      <el-button type="primary" plain :icon="Plus" @click="addStage">添加阶段</el-button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { Back, Plus } from '@element-plus/icons-vue'
import { listProjects } from '@/api/project'
import { createPipeline, getPipeline, updatePipeline } from '@/api/pipeline'
import type { PipelineStage, PipelineTask, Project } from '@/types'

const route = useRoute()
const router = useRouter()

const isEdit = computed(() => !!route.params.id)
const pipelineId = Number(route.params.id) || 0
const loading = ref(false)
const saving = ref(false)
const projects = ref<Project[]>([])

const form = reactive({
  projectId: Number(route.query.projectId) || undefined,
  name: '',
  description: '',
  triggerType: 'manual',
  cronExpr: '',
  enabled: true,
  webhookToken: '',
  stages: [] as PipelineStage[]
})

function newTask(): PipelineTask {
  return { name: '', type: 'shell', command: '', workDir: '', image: '', allowFailure: false }
}

function newStage(): PipelineStage {
  return { name: `阶段 ${form.stages.length + 1}`, parallel: false, tasks: [newTask()] }
}

function addStage() {
  form.stages.push(newStage())
}

function addTask(stage: PipelineStage) {
  stage.tasks.push(newTask())
}

function removeStage(index: number) {
  form.stages.splice(index, 1)
}

function moveStage(index: number, direction: number) {
  const target = index + direction
  if (target < 0 || target >= form.stages.length) return
  const [stage] = form.stages.splice(index, 1)
  form.stages.splice(target, 0, stage)
}

function commandPlaceholder(type: string) {
  if (type === 'git_clone') return '仓库地址，如 https://github.com/org/repo.git'
  if (type === 'docker_build') return 'docker build -t demo:v1 .（留空则自动生成）'
  return '如：npm ci && npm run build'
}

async function load() {
  loading.value = true
  try {
    const res = await listProjects({ page: 1, pageSize: 200 })
    projects.value = res.data || []
    if (isEdit.value) {
      const detail = await getPipeline(pipelineId)
      const pipeline = detail.data
      form.projectId = pipeline.projectId
      form.name = pipeline.name
      form.description = pipeline.description
      form.triggerType = pipeline.triggerType || 'manual'
      form.cronExpr = pipeline.cronExpr
      form.enabled = pipeline.enabled
      form.webhookToken = pipeline.webhookToken
      form.stages = (pipeline.stages || []).map((stage) => ({
        name: stage.name,
        parallel: stage.parallel,
        tasks: (stage.tasks || []).map((task) => ({
          name: task.name,
          type: task.type,
          command: task.command,
          workDir: task.workDir,
          image: task.image,
          allowFailure: task.allowFailure
        }))
      }))
    }
    if (form.stages.length === 0) {
      form.stages.push(newStage())
    }
  } finally {
    loading.value = false
  }
}

async function save() {
  if (!form.projectId) {
    ElMessage.warning('请选择所属项目')
    return
  }
  if (!form.name) {
    ElMessage.warning('请输入流水线名称')
    return
  }
  if (form.stages.length === 0) {
    ElMessage.warning('至少配置一个阶段')
    return
  }
  for (const stage of form.stages) {
    if (!stage.name) {
      ElMessage.warning('阶段名称不能为空')
      return
    }
    if (stage.tasks.length === 0) {
      ElMessage.warning(`阶段「${stage.name}」至少需要一个任务`)
      return
    }
  }

  const payload = {
    name: form.name,
    description: form.description,
    triggerType: form.triggerType,
    cronExpr: form.cronExpr,
    enabled: form.enabled,
    stages: form.stages.map((stage) => ({
      name: stage.name,
      parallel: stage.parallel,
      tasks: stage.tasks.map((task) => ({
        name: task.name,
        type: task.type,
        command: task.command,
        workDir: task.workDir,
        image: task.image,
        allowFailure: task.allowFailure
      }))
    }))
  }

  saving.value = true
  try {
    if (isEdit.value) {
      await updatePipeline(pipelineId, payload)
      ElMessage.success('流水线已更新')
    } else {
      await createPipeline(form.projectId as number, payload)
      ElMessage.success('流水线已创建')
    }
    router.push('/pipelines')
  } finally {
    saving.value = false
  }
}

onMounted(load)
</script>

<style scoped>
.stage-card {
  margin-bottom: 16px;
}

.stage-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 14px;
  flex-wrap: wrap;
  gap: 10px;
}

.stage-title {
  display: flex;
  align-items: center;
  gap: 10px;
  flex-wrap: wrap;
}

.stage-badge {
  width: 24px;
  height: 24px;
  border-radius: 50%;
  background: linear-gradient(135deg, #22d3ee, #2f9df6 60%, #6d6bf5);
  color: #041320;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 12px;
  font-weight: 700;
  box-shadow: 0 0 14px -3px rgba(34, 211, 238, 0.8);
}

.task-card {
  border: 1px dashed rgba(96, 170, 255, 0.24);
  border-radius: 8px;
  padding: 12px 14px 0;
  margin-bottom: 12px;
  background: rgba(255, 255, 255, 0.02);
}

.task-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 10px;
}

.task-title {
  font-size: 13px;
  font-weight: 600;
  color: var(--ds-text-soft);
}

.add-stage {
  text-align: center;
  padding: 16px;
}
</style>

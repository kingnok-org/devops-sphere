<template>
  <div>
    <div v-if="!embedded" class="page-header">
      <div>
        <h2 class="page-title">告警中心</h2>
        <div class="page-subtitle">告警规则配置与触发记录</div>
      </div>
      <el-button v-if="userStore.hasPerm('alert:update')" type="primary" :icon="Plus" @click="openCreate">
        新建规则
      </el-button>
    </div>

    <div class="page-card">
      <el-tabs v-model="activeTab" @tab-change="onTabChange">
        <el-tab-pane label="告警规则" name="rules">
          <div class="toolbar">
            <el-select v-if="!embedded" v-model="projectFilter" placeholder="全部项目" clearable style="width: 200px" @change="loadRules">
              <el-option v-for="p in projects" :key="p.id" :label="p.name" :value="p.id" />
            </el-select>
            <el-button :icon="Refresh" @click="loadRules">刷新</el-button>
          </div>
          <el-table v-loading="loadingRules" :data="rules" empty-text="暂无告警规则">
            <el-table-column prop="name" label="规则名称" min-width="170" />
            <el-table-column v-if="!embedded" label="项目" width="140">
              <template #default="{ row }">{{ projectName(row.projectId) }}</template>
            </el-table-column>
            <el-table-column label="监控指标" width="130">
              <template #default="{ row }">{{ metricText(row.metric) }}</template>
            </el-table-column>
            <el-table-column label="触发条件" width="140">
              <template #default="{ row }">{{ operatorText(row.operator) }} {{ row.threshold }}</template>
            </el-table-column>
            <el-table-column label="级别" width="100">
              <template #default="{ row }">
                <el-tag :type="row.level === 'critical' ? 'danger' : 'warning'" size="small">{{ statusText(row.level) }}</el-tag>
              </template>
            </el-table-column>
            <el-table-column prop="channels" label="通知渠道" min-width="150" />
            <el-table-column label="状态" width="90">
              <template #default="{ row }">
                <el-tag :type="row.enabled ? 'success' : 'info'" size="small">{{ row.enabled ? '启用' : '禁用' }}</el-tag>
              </template>
            </el-table-column>
            <el-table-column v-if="userStore.hasPerm('alert:update')" label="操作" width="140" fixed="right">
              <template #default="{ row }">
                <el-button link type="primary" @click="openEdit(row)">编辑</el-button>
                <el-button link type="danger" @click="removeRule(row)">删除</el-button>
              </template>
            </el-table-column>
          </el-table>
        </el-tab-pane>

        <el-tab-pane label="告警记录" name="records">
          <div class="toolbar">
            <el-select v-model="recordStatus" placeholder="全部状态" clearable style="width: 160px" @change="loadRecords">
              <el-option label="告警中" value="firing" />
              <el-option label="已恢复" value="resolved" />
            </el-select>
            <el-button :icon="Refresh" @click="loadRecords">刷新</el-button>
          </div>
          <el-table v-loading="loadingRecords" :data="records" empty-text="暂无告警记录">
            <el-table-column prop="ruleName" label="规则" min-width="160" />
            <el-table-column prop="message" label="告警内容" min-width="260" show-overflow-tooltip />
            <el-table-column label="级别" width="90">
              <template #default="{ row }">
                <el-tag :type="row.level === 'critical' ? 'danger' : 'warning'" size="small">{{ statusText(row.level) }}</el-tag>
              </template>
            </el-table-column>
            <el-table-column label="状态" width="100">
              <template #default="{ row }"><StatusTag :status="row.status" /></template>
            </el-table-column>
            <el-table-column label="触发时间" width="175">
              <template #default="{ row }">{{ formatTime(row.firedAt) }}</template>
            </el-table-column>
            <el-table-column label="恢复时间" width="175">
              <template #default="{ row }">{{ formatTime(row.resolvedAt) }}</template>
            </el-table-column>
          </el-table>
          <div class="pagination-bar">
            <el-pagination
              v-model:current-page="recordPage"
              v-model:page-size="recordPageSize"
              :total="recordTotal"
              layout="total, prev, pager, next"
              @current-change="loadRecords"
            />
          </div>
        </el-tab-pane>
      </el-tabs>
    </div>

    <el-dialog v-model="dialogVisible" :title="editing ? '编辑告警规则' : '新建告警规则'" width="520px">
      <el-form :model="form" label-width="100px">
        <el-form-item v-if="!embedded" label="所属项目" required>
          <el-select v-model="form.projectId" placeholder="选择项目" style="width: 100%">
            <el-option v-for="p in projects" :key="p.id" :label="p.name" :value="p.id" />
          </el-select>
        </el-form-item>
        <el-form-item v-else label="所属项目">{{ projectName(form.projectId || 0) }}</el-form-item>
        <el-form-item label="规则名称" required>
          <el-input v-model="form.name" placeholder="如：CPU 使用率过高" />
        </el-form-item>
        <el-form-item label="监控指标">
          <el-select v-model="form.metric" style="width: 100%">
            <el-option label="CPU 使用率" value="cpu" />
            <el-option label="内存使用率" value="memory" />
            <el-option label="磁盘使用率" value="disk" />
            <el-option label="服务存活" value="service_down" />
          </el-select>
        </el-form-item>
        <el-form-item label="触发条件">
          <div style="display: flex; gap: 8px; width: 100%">
            <el-select v-model="form.operator" style="width: 120px">
              <el-option label="大于" value="gt" />
              <el-option label="大于等于" value="gte" />
              <el-option label="小于" value="lt" />
              <el-option label="小于等于" value="lte" />
              <el-option label="等于" value="eq" />
            </el-select>
            <el-input-number v-model="form.threshold" :min="0" :max="1000" style="flex: 1" />
          </div>
        </el-form-item>
        <el-form-item label="告警级别">
          <el-radio-group v-model="form.level">
            <el-radio value="warning">警告</el-radio>
            <el-radio value="critical">严重</el-radio>
          </el-radio-group>
        </el-form-item>
        <el-form-item label="通知渠道">
          <el-checkbox-group v-model="channels">
            <el-checkbox value="email">邮件</el-checkbox>
            <el-checkbox value="webhook">Webhook</el-checkbox>
            <el-checkbox value="dingtalk">钉钉</el-checkbox>
          </el-checkbox-group>
        </el-form-item>
        <el-form-item label="启用">
          <el-switch v-model="form.enabled" />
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
import StatusTag from '@/components/StatusTag.vue'
import { useUserStore } from '@/stores/user'
import { listProjects } from '@/api/project'
import {
  createAlertRule,
  deleteAlertRule,
  listAlertRecords,
  listAlertRules,
  updateAlertRule
} from '@/api/config'
import { formatTime, metricText, statusText } from '@/utils/format'
import type { AlertRecord, AlertRule, Project } from '@/types'

const userStore = useUserStore()

// 作为项目详情标签页使用时固定项目上下文
const props = defineProps<{ projectId?: number }>()
const embedded = computed(() => !!props.projectId)

const projects = ref<Project[]>([])
const rules = ref<AlertRule[]>([])
const records = ref<AlertRecord[]>([])
const loadingRules = ref(false)
const loadingRecords = ref(false)
const activeTab = ref('rules')
const projectFilter = ref<number | undefined>(props.projectId)
const recordStatus = ref('')
const recordPage = ref(1)
const recordPageSize = ref(10)
const recordTotal = ref(0)

const dialogVisible = ref(false)
const submitting = ref(false)
const editing = ref<AlertRule | null>(null)
const channels = ref<string[]>(['email'])
const form = reactive({
  projectId: undefined as number | undefined,
  name: '',
  metric: 'cpu',
  operator: 'gt',
  threshold: 80,
  level: 'warning',
  enabled: true
})

function projectName(id: number) {
  return projects.value.find((p) => p.id === id)?.name || `#${id}`
}

function operatorText(operator: string) {
  return ({ gt: '>', gte: '≥', lt: '<', lte: '≤', eq: '=' } as Record<string, string>)[operator] || operator
}

async function loadRules() {
  loadingRules.value = true
  try {
    const res = await listAlertRules({ projectId: projectFilter.value })
    rules.value = res.data || []
  } finally {
    loadingRules.value = false
  }
}

async function loadRecords() {
  loadingRecords.value = true
  try {
    const res = await listAlertRecords({
      status: recordStatus.value || undefined,
      page: recordPage.value,
      pageSize: recordPageSize.value
    })
    records.value = res.data || []
    recordTotal.value = res.meta?.total || 0
  } finally {
    loadingRecords.value = false
  }
}

function onTabChange(name: string) {
  if (name === 'records' && records.value.length === 0) loadRecords()
}

function openCreate() {
  editing.value = null
  form.projectId = projectFilter.value || projects.value[0]?.id
  form.name = ''
  form.metric = 'cpu'
  form.operator = 'gt'
  form.threshold = 80
  form.level = 'warning'
  form.enabled = true
  channels.value = ['email']
  dialogVisible.value = true
}

function openEdit(row: AlertRule) {
  editing.value = row
  form.projectId = row.projectId
  form.name = row.name
  form.metric = row.metric
  form.operator = row.operator
  form.threshold = row.threshold
  form.level = row.level
  form.enabled = row.enabled
  channels.value = row.channels ? row.channels.split(',').filter(Boolean) : []
  dialogVisible.value = true
}

async function submit() {
  if (!form.projectId || !form.name) {
    ElMessage.warning('请选择项目并填写规则名称')
    return
  }
  const payload = { ...form, channels: channels.value.join(',') }
  submitting.value = true
  try {
    if (editing.value) {
      await updateAlertRule(editing.value.id, payload)
      ElMessage.success('规则已更新')
    } else {
      await createAlertRule({ ...payload, projectId: form.projectId as number })
      ElMessage.success('规则已创建')
    }
    dialogVisible.value = false
    loadRules()
  } finally {
    submitting.value = false
  }
}

async function removeRule(row: AlertRule) {
  await ElMessageBox.confirm(`确认删除告警规则「${row.name}」？`, '提示', { type: 'warning' })
  await deleteAlertRule(row.id)
  ElMessage.success('规则已删除')
  loadRules()
}

onMounted(async () => {
  loadRules()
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
    projectFilter.value = value
    loadRules()
  }
)
</script>

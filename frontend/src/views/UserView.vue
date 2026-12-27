<template>
  <div>
    <div class="page-header">
      <div>
        <h2 class="page-title">用户管理</h2>
        <div class="page-subtitle">平台账号与角色分配</div>
      </div>
      <el-button v-if="userStore.hasPerm('user:create')" type="primary" :icon="Plus" @click="openCreate">
        新建用户
      </el-button>
    </div>

    <div class="page-card">
      <div class="toolbar">
        <el-input
          v-model="keyword"
          placeholder="搜索用户名 / 昵称 / 邮箱"
          clearable
          style="width: 260px"
          @keyup.enter="load"
          @clear="load"
        >
          <template #prefix><el-icon><Search /></el-icon></template>
        </el-input>
        <el-button @click="load">查询</el-button>
      </div>

      <el-table v-loading="loading" :data="users" empty-text="暂无用户">
        <el-table-column label="用户" min-width="200">
          <template #default="{ row }">
            <div class="user-cell">
              <el-avatar :size="32">{{ (row.nickname || row.username).slice(0, 1) }}</el-avatar>
              <div>
                <div class="user-name">{{ row.nickname || row.username }}</div>
                <div class="text-muted mono">{{ row.username }}</div>
              </div>
            </div>
          </template>
        </el-table-column>
        <el-table-column prop="email" label="邮箱" min-width="180" />
        <el-table-column label="角色" min-width="200">
          <template #default="{ row }">
            <el-tag v-for="role in row.roles || []" :key="role.id" size="small" class="mr-4" effect="plain">
              {{ role.name }}
            </el-tag>
            <span v-if="!(row.roles || []).length" class="text-muted">未分配</span>
          </template>
        </el-table-column>
        <el-table-column label="状态" width="100">
          <template #default="{ row }">
            <el-tag :type="row.status === 1 ? 'success' : 'info'" size="small">
              {{ row.status === 1 ? '启用' : '禁用' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="最近登录" width="175">
          <template #default="{ row }">{{ formatTime(row.lastLoginAt) }}</template>
        </el-table-column>
        <el-table-column v-if="canManage" label="操作" width="240" fixed="right">
          <template #default="{ row }">
            <el-button link type="primary" @click="openEdit(row)">编辑</el-button>
            <el-button link type="primary" @click="openRoles(row)">角色</el-button>
            <el-button link type="warning" @click="toggleStatus(row)">{{ row.status === 1 ? '禁用' : '启用' }}</el-button>
            <el-button link type="danger" @click="remove(row)">删除</el-button>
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

    <el-dialog v-model="dialogVisible" :title="editing ? '编辑用户' : '新建用户'" width="500px">
      <el-form :model="form" label-width="90px">
        <el-form-item label="用户名" required>
          <el-input v-model="form.username" :disabled="!!editing" placeholder="登录账号" />
        </el-form-item>
        <el-form-item label="昵称">
          <el-input v-model="form.nickname" placeholder="显示名称" />
        </el-form-item>
        <el-form-item label="邮箱">
          <el-input v-model="form.email" placeholder="name@example.com" />
        </el-form-item>
        <el-form-item :label="editing ? '重置密码' : '密码'">
          <el-input
            v-model="form.password"
            type="password"
            show-password
            :placeholder="editing ? '留空表示不修改' : '至少 6 位'"
          />
        </el-form-item>
        <el-form-item v-if="!editing" label="角色">
          <el-select v-model="form.roleIds" multiple style="width: 100%" placeholder="选择角色">
            <el-option v-for="role in roles" :key="role.id" :label="role.name" :value="role.id" />
          </el-select>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" :loading="submitting" @click="submit">保存</el-button>
      </template>
    </el-dialog>

    <el-dialog v-model="roleVisible" title="分配角色" width="460px">
      <div class="text-muted mb-16">用户：{{ currentUser?.nickname || currentUser?.username }}</div>
      <el-checkbox-group v-model="selectedRoleIds">
        <el-checkbox v-for="role in roles" :key="role.id" :value="role.id" class="role-checkbox">
          {{ role.name }}（{{ role.description || role.code }}）
        </el-checkbox>
      </el-checkbox-group>
      <template #footer>
        <el-button @click="roleVisible = false">取消</el-button>
        <el-button type="primary" :loading="submitting" @click="submitRoles">保存</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Plus, Search } from '@element-plus/icons-vue'
import { useUserStore } from '@/stores/user'
import {
  assignUserRoles,
  createUser,
  deleteUser,
  listRoles,
  listUsers,
  updateUser
} from '@/api/project'
import { formatTime } from '@/utils/format'
import type { Role, UserInfo } from '@/types'

const userStore = useUserStore()
const users = ref<UserInfo[]>([])
const roles = ref<Role[]>([])
const loading = ref(false)
const keyword = ref('')
const page = ref(1)
const pageSize = ref(10)
const total = ref(0)

const canManage = computed(() => userStore.hasPerm('user:update'))

const dialogVisible = ref(false)
const roleVisible = ref(false)
const submitting = ref(false)
const editing = ref<UserInfo | null>(null)
const currentUser = ref<UserInfo | null>(null)
const selectedRoleIds = ref<number[]>([])

const form = reactive({ username: '', nickname: '', email: '', password: '', roleIds: [] as number[] })

async function load() {
  loading.value = true
  try {
    const res = await listUsers({ keyword: keyword.value, page: page.value, pageSize: pageSize.value })
    users.value = res.data || []
    total.value = res.meta?.total || 0
  } finally {
    loading.value = false
  }
}

function openCreate() {
  editing.value = null
  form.username = ''
  form.nickname = ''
  form.email = ''
  form.password = ''
  form.roleIds = []
  dialogVisible.value = true
}

function openEdit(row: UserInfo) {
  editing.value = row
  form.username = row.username
  form.nickname = row.nickname
  form.email = row.email
  form.password = ''
  form.roleIds = (row.roles || []).map((role) => role.id)
  dialogVisible.value = true
}

async function submit() {
  if (!form.username) {
    ElMessage.warning('请输入用户名')
    return
  }
  submitting.value = true
  try {
    if (editing.value) {
      await updateUser(editing.value.id, {
        nickname: form.nickname,
        email: form.email,
        password: form.password || undefined
      })
      ElMessage.success('用户已更新')
    } else {
      if (!form.password) {
        ElMessage.warning('请输入密码')
        return
      }
      await createUser({ ...form })
      ElMessage.success('用户已创建')
    }
    dialogVisible.value = false
    load()
  } finally {
    submitting.value = false
  }
}

function openRoles(row: UserInfo) {
  currentUser.value = row
  selectedRoleIds.value = (row.roles || []).map((role) => role.id)
  roleVisible.value = true
}

async function submitRoles() {
  if (!currentUser.value) return
  submitting.value = true
  try {
    await assignUserRoles(currentUser.value.id, selectedRoleIds.value)
    ElMessage.success('角色已更新')
    roleVisible.value = false
    load()
  } finally {
    submitting.value = false
  }
}

async function toggleStatus(row: UserInfo) {
  await updateUser(row.id, { status: row.status === 1 ? 0 : 1 })
  ElMessage.success('用户状态已更新')
  load()
}

async function remove(row: UserInfo) {
  await ElMessageBox.confirm(`确认删除用户「${row.username}」？`, '删除确认', { type: 'warning' })
  await deleteUser(row.id)
  ElMessage.success('用户已删除')
  load()
}

onMounted(async () => {
  load()
  try {
    const res = await listRoles()
    roles.value = res.data || []
  } catch {
    roles.value = []
  }
})
</script>

<style scoped>
.user-cell {
  display: flex;
  align-items: center;
  gap: 10px;
}

.user-name {
  font-weight: 600;
}

.mr-4 {
  margin-right: 4px;
}

.role-checkbox {
  display: block;
  margin: 8px 0;
}
</style>

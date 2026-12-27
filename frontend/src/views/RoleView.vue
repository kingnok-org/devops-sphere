<template>
  <div>
    <div class="page-header">
      <div>
        <h2 class="page-title">角色权限</h2>
        <div class="page-subtitle">RBAC 角色与权限点绑定，管理员拥有全部权限</div>
      </div>
      <el-button v-if="userStore.hasPerm('role:create')" type="primary" :icon="Plus" @click="openCreate">
        新建角色
      </el-button>
    </div>

    <div class="page-card">
      <el-table v-loading="loading" :data="roles" empty-text="暂无角色">
        <el-table-column prop="name" label="角色名称" width="160" />
        <el-table-column label="角色编码" width="140">
          <template #default="{ row }"><span class="mono">{{ row.code }}</span></template>
        </el-table-column>
        <el-table-column prop="description" label="描述" min-width="200" show-overflow-tooltip />
        <el-table-column label="权限点" min-width="260">
          <template #default="{ row }">
            <span v-if="row.code === 'admin'" class="text-muted">全部权限（内置）</span>
            <template v-else>
              <el-tag v-for="perm in (row.permissions || []).slice(0, 6)" :key="perm.id" size="small" class="mr-4" effect="plain">
                {{ perm.name }}
              </el-tag>
              <span v-if="(row.permissions || []).length > 6" class="text-muted">
                等 {{ (row.permissions || []).length }} 项
              </span>
            </template>
          </template>
        </el-table-column>
        <el-table-column label="操作" width="160" fixed="right">
          <template #default="{ row }">
            <el-button v-if="userStore.hasPerm('role:update')" link type="primary" @click="openEdit(row)">编辑</el-button>
            <el-button
              v-if="userStore.hasPerm('role:delete') && row.code !== 'admin'"
              link
              type="danger"
              @click="remove(row)"
            >
              删除
            </el-button>
          </template>
        </el-table-column>
      </el-table>
    </div>

    <el-dialog v-model="dialogVisible" :title="editing ? '编辑角色' : '新建角色'" width="640px">
      <el-form :model="form" label-width="90px">
        <el-form-item label="角色名称" required>
          <el-input v-model="form.name" placeholder="如：发布管理员" />
        </el-form-item>
        <el-form-item label="角色编码" required>
          <el-input v-model="form.code" placeholder="如：release-manager" :disabled="!!editing" />
        </el-form-item>
        <el-form-item label="描述">
          <el-input v-model="form.description" placeholder="角色职责说明" />
        </el-form-item>
        <el-form-item label="权限配置">
          <div class="perm-groups">
            <div v-for="group in permissionGroups" :key="group.label" class="perm-group">
              <div class="perm-group-title">{{ group.label }}</div>
              <el-checkbox-group v-model="form.permissionIds">
                <el-checkbox v-for="perm in group.items" :key="perm.id" :value="perm.id" class="perm-checkbox">
                  {{ perm.name }}
                </el-checkbox>
              </el-checkbox-group>
            </div>
          </div>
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
import { computed, onMounted, reactive, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Plus } from '@element-plus/icons-vue'
import { useUserStore } from '@/stores/user'
import { createRole, deleteRole, listPermissions, listRoles, updateRole } from '@/api/project'
import type { Permission, Role } from '@/types'

const userStore = useUserStore()
const roles = ref<Role[]>([])
const permissions = ref<Permission[]>([])
const loading = ref(false)
const dialogVisible = ref(false)
const submitting = ref(false)
const editing = ref<Role | null>(null)

const form = reactive({ name: '', code: '', description: '', permissionIds: [] as number[] })

const permissionGroups = computed(() => [
  { label: '菜单权限', items: permissions.value.filter((perm) => perm.type === 'menu') },
  { label: '操作权限', items: permissions.value.filter((perm) => perm.type !== 'menu') }
])

async function load() {
  loading.value = true
  try {
    const res = await listRoles()
    roles.value = res.data || []
  } finally {
    loading.value = false
  }
}

function openCreate() {
  editing.value = null
  form.name = ''
  form.code = ''
  form.description = ''
  form.permissionIds = []
  dialogVisible.value = true
}

function openEdit(row: Role) {
  editing.value = row
  form.name = row.name
  form.code = row.code
  form.description = row.description
  form.permissionIds = (row.permissions || []).map((perm) => perm.id)
  dialogVisible.value = true
}

async function submit() {
  if (!form.name || !form.code) {
    ElMessage.warning('请填写角色名称与编码')
    return
  }
  submitting.value = true
  try {
    if (editing.value) {
      await updateRole(editing.value.id, {
        name: form.name,
        description: form.description,
        permissionIds: form.permissionIds
      })
      ElMessage.success('角色已更新')
    } else {
      await createRole({ ...form })
      ElMessage.success('角色已创建')
    }
    dialogVisible.value = false
    load()
  } finally {
    submitting.value = false
  }
}

async function remove(row: Role) {
  await ElMessageBox.confirm(`确认删除角色「${row.name}」？`, '提示', { type: 'warning' })
  await deleteRole(row.id)
  ElMessage.success('角色已删除')
  load()
}

onMounted(async () => {
  load()
  try {
    const res = await listPermissions()
    permissions.value = res.data || []
  } catch {
    permissions.value = []
  }
})
</script>

<style scoped>
.mr-4 {
  margin-right: 4px;
}

.perm-groups {
  width: 100%;
}

.perm-group {
  border: 1px solid rgba(96, 170, 255, 0.12);
  border-radius: 8px;
  padding: 10px 12px;
  margin-bottom: 10px;
}

.perm-group-title {
  font-weight: 600;
  font-size: 13px;
  margin-bottom: 8px;
  color: var(--ds-text-soft);
}

.perm-checkbox {
  width: 150px;
  margin-right: 0;
}
</style>

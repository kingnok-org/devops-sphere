<template>
  <el-container class="layout">
    <el-aside :width="appStore.collapsed ? '64px' : '220px'" class="aside">
      <div class="logo">
        <span class="logo-mark">DS</span>
        <span v-if="!appStore.collapsed" class="logo-text">DevOps Sphere</span>
      </div>
      <el-menu :default-active="activeMenu" :collapse="appStore.collapsed" router class="menu">
        <el-menu-item v-for="item in visibleMenus" :key="item.path" :index="item.path">
          <el-icon>
            <component :is="item.icon || 'Menu'" />
          </el-icon>
          <template #title>{{ item.name }}</template>
        </el-menu-item>
      </el-menu>
    </el-aside>

    <el-container>
      <el-header class="header">
        <div class="header-left">
          <el-icon class="collapse-btn" @click="appStore.toggleSidebar()">
            <component :is="appStore.collapsed ? 'Expand' : 'Fold'" />
          </el-icon>
          <el-breadcrumb separator="/">
            <el-breadcrumb-item :to="{ path: '/dashboard' }">首页</el-breadcrumb-item>
            <el-breadcrumb-item v-if="route.meta.title">{{ route.meta.title }}</el-breadcrumb-item>
          </el-breadcrumb>
        </div>
        <div class="header-right">
          <el-tag v-if="userStore.isAdmin" type="danger" effect="plain" size="small">管理员</el-tag>
          <el-dropdown trigger="click">
            <span class="user-info">
              <el-avatar :size="30">{{ avatarText }}</el-avatar>
              <span class="username">{{ userStore.profile?.nickname || userStore.profile?.username }}</span>
              <el-icon><ArrowDown /></el-icon>
            </span>
            <template #dropdown>
              <el-dropdown-menu>
                <el-dropdown-item disabled>{{ userStore.profile?.username }}</el-dropdown-item>
                <el-dropdown-item divided @click="passwordVisible = true">修改密码</el-dropdown-item>
                <el-dropdown-item @click="handleLogout">退出登录</el-dropdown-item>
              </el-dropdown-menu>
            </template>
          </el-dropdown>
        </div>
      </el-header>

      <el-main class="main">
        <router-view v-slot="{ Component }">
          <transition name="fade" mode="out-in">
            <component :is="Component" />
          </transition>
        </router-view>
      </el-main>
    </el-container>

    <el-dialog v-model="passwordVisible" title="修改密码" width="420px">
      <el-form :model="passwordForm" label-width="90px">
        <el-form-item label="原密码">
          <el-input v-model="passwordForm.oldPassword" type="password" show-password placeholder="请输入原密码" />
        </el-form-item>
        <el-form-item label="新密码">
          <el-input v-model="passwordForm.newPassword" type="password" show-password placeholder="至少 6 位" />
        </el-form-item>
        <el-form-item label="确认密码">
          <el-input v-model="passwordForm.confirmPassword" type="password" show-password placeholder="再次输入新密码" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="passwordVisible = false">取消</el-button>
        <el-button type="primary" :loading="passwordSubmitting" @click="submitPassword">确认修改</el-button>
      </template>
    </el-dialog>
  </el-container>
</template>

<script setup lang="ts">
import { computed, reactive, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { useAppStore } from '@/stores/app'
import { useUserStore } from '@/stores/user'
import { changePassword } from '@/api/auth'

const route = useRoute()
const router = useRouter()
const appStore = useAppStore()
const userStore = useUserStore()

const passwordVisible = ref(false)
const passwordSubmitting = ref(false)
const passwordForm = reactive({ oldPassword: '', newPassword: '', confirmPassword: '' })

// 仅展示当前已注册路由的菜单，过滤旧数据库中残留的权限菜单
const visibleMenus = computed(() =>
  userStore.menus.filter((menu) => router.resolve(menu.path).name !== 'not-found')
)

// 当前高亮菜单：取匹配到的最长路径
const activeMenu = computed(() => {
  const matched = visibleMenus.value
    .filter((menu) => route.path === menu.path || route.path.startsWith(`${menu.path}/`))
    .sort((a, b) => b.path.length - a.path.length)
  return matched[0]?.path || route.path
})

const avatarText = computed(() => {
  const name = userStore.profile?.nickname || userStore.profile?.username || 'U'
  return name.slice(0, 1).toUpperCase()
})

function handleLogout() {
  userStore.logout()
  router.push('/login')
}

async function submitPassword() {
  if (!passwordForm.oldPassword || !passwordForm.newPassword) {
    ElMessage.warning('请填写完整密码信息')
    return
  }
  if (passwordForm.newPassword !== passwordForm.confirmPassword) {
    ElMessage.warning('两次输入的新密码不一致')
    return
  }
  passwordSubmitting.value = true
  try {
    await changePassword(passwordForm.oldPassword, passwordForm.newPassword)
    ElMessage.success('密码修改成功，请重新登录')
    passwordVisible.value = false
    handleLogout()
  } finally {
    passwordSubmitting.value = false
  }
}
</script>

<style scoped>
.layout {
  height: 100vh;
}

.aside {
  position: relative;
  background:
    radial-gradient(420px 240px at 50% -40px, rgba(34, 211, 238, 0.18), transparent 70%),
    linear-gradient(180deg, #0a1424 0%, #060b14 100%);
  border-right: 1px solid rgba(96, 170, 255, 0.14);
  transition: width 0.22s ease;
  display: flex;
  flex-direction: column;
  overflow: hidden;
}

/* 侧边栏顶部霓虹高光线 */
.aside::after {
  content: '';
  position: absolute;
  top: 0;
  left: 0;
  right: 0;
  height: 1px;
  background: linear-gradient(90deg, transparent, rgba(34, 211, 238, 0.75), transparent);
}

.logo {
  height: 64px;
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 0 16px;
  flex-shrink: 0;
  border-bottom: 1px solid rgba(96, 170, 255, 0.08);
}

.logo-mark {
  width: 32px;
  height: 32px;
  border-radius: 9px;
  background: linear-gradient(135deg, #22d3ee 0%, #2f9df6 55%, #6d6bf5 100%);
  color: #041320;
  display: flex;
  align-items: center;
  justify-content: center;
  font-weight: 800;
  font-size: 13px;
  flex-shrink: 0;
  box-shadow: 0 0 18px rgba(34, 211, 238, 0.55), inset 0 0 0 1px rgba(255, 255, 255, 0.35);
}

.logo-text {
  font-size: 15.5px;
  font-weight: 600;
  letter-spacing: 0.6px;
  white-space: nowrap;
  background: linear-gradient(92deg, #eafcff, #9fe8ff 55%, #b6bdff);
  -webkit-background-clip: text;
  background-clip: text;
  color: transparent;
}

.menu {
  border-right: none;
  background: transparent;
  --el-menu-bg-color: transparent;
  --el-menu-text-color: #8ea5c4;
  --el-menu-hover-bg-color: rgba(47, 157, 246, 0.14);
  --el-menu-active-color: #61e6ff;
  flex: 1;
  overflow-y: auto;
}

.menu :deep(.el-menu-item) {
  position: relative;
  height: 42px;
  margin: 2px 8px;
  border-radius: 9px;
  transition: color 0.18s ease, background 0.18s ease;
}

.menu :deep(.el-menu-item:hover) {
  color: #cfe9ff;
  background: rgba(47, 157, 246, 0.12);
}

.menu :deep(.el-menu-item.is-active) {
  background: linear-gradient(90deg, rgba(34, 211, 238, 0.22), rgba(47, 157, 246, 0.05));
  box-shadow: inset 0 0 0 1px rgba(34, 211, 238, 0.28), 0 0 20px -10px rgba(34, 211, 238, 0.9);
}

.menu :deep(.el-menu-item.is-active)::before {
  content: '';
  position: absolute;
  left: 0;
  top: 50%;
  transform: translateY(-50%);
  width: 3px;
  height: 18px;
  border-radius: 0 3px 3px 0;
  background: linear-gradient(180deg, #22d3ee, #6d6bf5);
  box-shadow: 0 0 12px rgba(34, 211, 238, 0.95);
}

.header {
  position: relative;
  height: 60px;
  background: rgba(8, 14, 25, 0.74);
  backdrop-filter: blur(16px) saturate(140%);
  border-bottom: 1px solid rgba(96, 170, 255, 0.12);
  display: flex;
  align-items: center;
  justify-content: space-between;
}

/* 顶栏底部的渐变分界线 */
.header::after {
  content: '';
  position: absolute;
  left: 0;
  right: 0;
  bottom: -1px;
  height: 1px;
  background: linear-gradient(90deg, rgba(34, 211, 238, 0.4), rgba(109, 107, 245, 0.28) 40%, transparent 80%);
  pointer-events: none;
}

.header-left {
  display: flex;
  align-items: center;
  gap: 14px;
}

.collapse-btn {
  font-size: 18px;
  cursor: pointer;
  color: #8ea5c4;
  padding: 6px;
  border-radius: 8px;
  transition: all 0.18s ease;
}

.collapse-btn:hover {
  color: #61e6ff;
  background: rgba(34, 211, 238, 0.1);
  box-shadow: 0 0 16px -6px rgba(34, 211, 238, 0.8);
}

.header-right {
  display: flex;
  align-items: center;
  gap: 14px;
}

.user-info {
  display: flex;
  align-items: center;
  gap: 8px;
  cursor: pointer;
  color: #c3d5ea;
  padding: 4px 8px 4px 4px;
  border-radius: 20px;
  transition: background 0.18s ease;
}

.user-info:hover {
  background: rgba(255, 255, 255, 0.05);
}

.user-info :deep(.el-avatar) {
  background: linear-gradient(135deg, #22d3ee, #2f9df6 60%, #6d6bf5);
  color: #041320;
  font-weight: 700;
  box-shadow: 0 0 16px -3px rgba(34, 211, 238, 0.8);
}

.username {
  font-size: 14px;
}

.main {
  padding: 20px;
  background: transparent;
  overflow-y: auto;
}

.fade-enter-active,
.fade-leave-active {
  transition: opacity 0.18s ease, transform 0.18s ease;
}

.fade-enter-from {
  opacity: 0;
  transform: translateY(6px);
}

.fade-leave-to {
  opacity: 0;
  transform: translateY(-4px);
}
</style>

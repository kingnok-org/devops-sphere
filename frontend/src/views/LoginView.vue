<template>
  <div class="login-page">
    <div class="bg-grid"></div>
    <div class="bg-glow glow-a"></div>
    <div class="bg-glow glow-b"></div>

    <div class="login-card">
      <div class="brand">
        <div class="brand-mark">DS</div>
        <div>
          <h1>DevOps Sphere</h1>
          <p>一站式研发效能与持续交付平台</p>
        </div>
      </div>

      <el-form ref="formRef" :model="form" :rules="rules" label-position="top" @submit.prevent="submit">
        <el-form-item label="用户名" prop="username">
          <el-input v-model="form.username" size="large" placeholder="请输入用户名" :prefix-icon="User" />
        </el-form-item>
        <el-form-item label="密码" prop="password">
          <el-input
            v-model="form.password"
            type="password"
            size="large"
            show-password
            placeholder="请输入密码"
            :prefix-icon="Lock"
            @keyup.enter="submit"
          />
        </el-form-item>
        <el-button type="primary" size="large" class="submit-btn" :loading="loading" @click="submit">
          登 录
        </el-button>
      </el-form>

      <div class="login-footer">
        <span class="text-muted">默认管理员：admin / admin123</span>
        <el-button link type="primary" @click="registerVisible = true">注册账号</el-button>
      </div>
    </div>

    <el-dialog v-model="registerVisible" title="注册账号" width="420px">
      <el-form :model="registerForm" label-width="80px">
        <el-form-item label="用户名">
          <el-input v-model="registerForm.username" placeholder="3-32 位字符" />
        </el-form-item>
        <el-form-item label="昵称">
          <el-input v-model="registerForm.nickname" placeholder="可选" />
        </el-form-item>
        <el-form-item label="邮箱">
          <el-input v-model="registerForm.email" placeholder="可选" />
        </el-form-item>
        <el-form-item label="密码">
          <el-input v-model="registerForm.password" type="password" show-password placeholder="至少 6 位" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="registerVisible = false">取消</el-button>
        <el-button type="primary" :loading="registerLoading" @click="submitRegister">注册</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { reactive, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { Lock, User } from '@element-plus/icons-vue'
import { useUserStore } from '@/stores/user'
import { register } from '@/api/auth'

const router = useRouter()
const route = useRoute()
const userStore = useUserStore()

const formRef = ref()
const loading = ref(false)
const registerVisible = ref(false)
const registerLoading = ref(false)

const form = reactive({ username: '', password: '' })
const registerForm = reactive({ username: '', nickname: '', email: '', password: '' })

const rules = {
  username: [{ required: true, message: '请输入用户名', trigger: 'blur' }],
  password: [{ required: true, message: '请输入密码', trigger: 'blur' }]
}

async function submit() {
  if (!form.username || !form.password) {
    ElMessage.warning('请输入用户名和密码')
    return
  }
  loading.value = true
  try {
    await userStore.login(form.username, form.password)
    ElMessage.success('登录成功')
    const redirect = (route.query.redirect as string) || '/dashboard'
    router.push(redirect)
  } catch {
    // 错误提示已由请求拦截器统一处理
  } finally {
    loading.value = false
  }
}

async function submitRegister() {
  if (!registerForm.username || !registerForm.password) {
    ElMessage.warning('请输入用户名和密码')
    return
  }
  registerLoading.value = true
  try {
    await register(registerForm)
    ElMessage.success('注册成功，请使用新账号登录')
    registerVisible.value = false
    form.username = registerForm.username
    form.password = ''
  } finally {
    registerLoading.value = false
  }
}
</script>

<style scoped>
.login-page {
  position: relative;
  height: 100vh;
  display: flex;
  align-items: center;
  justify-content: center;
  overflow: hidden;
  background: radial-gradient(1000px 620px at 50% -10%, #0d2136 0%, #060b15 55%, #03060b 100%);
}

/* 缓慢漂移的网格背景 */
.bg-grid {
  position: absolute;
  inset: 0;
  background-image:
    linear-gradient(rgba(88, 168, 255, 0.12) 1px, transparent 1px),
    linear-gradient(90deg, rgba(88, 168, 255, 0.12) 1px, transparent 1px);
  background-size: 46px 46px;
  -webkit-mask-image: radial-gradient(circle at 50% 42%, #000 0%, transparent 72%);
  mask-image: radial-gradient(circle at 50% 42%, #000 0%, transparent 72%);
  animation: grid-drift 22s linear infinite;
}

@keyframes grid-drift {
  from {
    background-position: 0 0, 0 0;
  }
  to {
    background-position: 46px 46px, 46px 46px;
  }
}

/* 环境光晕 */
.bg-glow {
  position: absolute;
  width: 520px;
  height: 520px;
  border-radius: 50%;
  filter: blur(100px);
  opacity: 0.5;
  pointer-events: none;
}

.glow-a {
  top: -180px;
  left: -140px;
  background: #0ea5e9;
  animation: float-a 16s ease-in-out infinite;
}

.glow-b {
  right: -160px;
  bottom: -200px;
  background: #6d6bf5;
  animation: float-b 20s ease-in-out infinite;
}

@keyframes float-a {
  0%,
  100% {
    transform: translate3d(0, 0, 0);
  }
  50% {
    transform: translate3d(40px, 30px, 0);
  }
}

@keyframes float-b {
  0%,
  100% {
    transform: translate3d(0, 0, 0);
  }
  50% {
    transform: translate3d(-50px, -30px, 0);
  }
}

.login-card {
  position: relative;
  width: 420px;
  padding: 38px 34px 26px;
  border-radius: 18px;
  background: linear-gradient(165deg, rgba(18, 30, 50, 0.92), rgba(8, 14, 25, 0.96));
  border: 1px solid rgba(96, 170, 255, 0.22);
  box-shadow: 0 40px 90px -40px #000, 0 0 70px -34px rgba(34, 211, 238, 0.55),
    inset 0 1px 0 rgba(255, 255, 255, 0.06);
  backdrop-filter: blur(18px) saturate(130%);
  animation: card-in 0.45s ease-out both;
}

@keyframes card-in {
  from {
    opacity: 0;
    transform: translateY(14px) scale(0.98);
  }
  to {
    opacity: 1;
    transform: none;
  }
}

/* 卡片顶部高光线 */
.login-card::before {
  content: '';
  position: absolute;
  top: 0;
  left: 26px;
  right: 26px;
  height: 1px;
  background: linear-gradient(90deg, transparent, rgba(34, 211, 238, 0.85), rgba(109, 107, 245, 0.7), transparent);
}

/* 四角科技描边 */
.login-card::after {
  content: '';
  position: absolute;
  inset: 12px;
  border-radius: 12px;
  pointer-events: none;
  background:
    linear-gradient(90deg, rgba(34, 211, 238, 0.55), transparent) left top / 30px 1px no-repeat,
    linear-gradient(180deg, rgba(34, 211, 238, 0.55), transparent) left top / 1px 30px no-repeat,
    linear-gradient(270deg, rgba(109, 107, 245, 0.55), transparent) right bottom / 30px 1px no-repeat,
    linear-gradient(0deg, rgba(109, 107, 245, 0.55), transparent) right bottom / 1px 30px no-repeat;
}

.brand {
  display: flex;
  align-items: center;
  gap: 14px;
  margin-bottom: 28px;
}

.brand-mark {
  width: 48px;
  height: 48px;
  border-radius: 13px;
  background: linear-gradient(135deg, #22d3ee, #2f9df6 55%, #6d6bf5);
  color: #041320;
  font-weight: 800;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 17px;
  box-shadow: 0 0 24px rgba(34, 211, 238, 0.5), inset 0 0 0 1px rgba(255, 255, 255, 0.35);
}

.brand h1 {
  font-size: 20px;
  margin: 0;
  letter-spacing: 0.4px;
  background: linear-gradient(92deg, #f2fbff, #a9e9ff 55%, #bcc3ff);
  -webkit-background-clip: text;
  background-clip: text;
  color: transparent;
}

.brand p {
  margin: 5px 0 0;
  color: var(--ds-muted);
  font-size: 12.5px;
}

.login-card :deep(.el-form-item__label) {
  color: #9db6d6;
  font-size: 12.5px;
  letter-spacing: 0.4px;
}

.submit-btn {
  width: 100%;
  height: 44px;
  margin-top: 6px;
  font-size: 15px;
  letter-spacing: 4px;
  border-radius: 10px;
  border: none;
  background-image: linear-gradient(135deg, #0e9fd9 0%, #2f9df6 55%, #6d6bf5 100%);
  box-shadow: 0 16px 34px -18px rgba(34, 211, 238, 0.9);
}

.submit-btn:hover {
  filter: brightness(1.08);
  box-shadow: 0 18px 38px -16px rgba(34, 211, 238, 1);
}

.login-footer {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-top: 22px;
  padding-top: 14px;
  font-size: 12.5px;
  border-top: 1px solid rgba(96, 170, 255, 0.1);
}
</style>

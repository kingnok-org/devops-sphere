import { defineStore } from 'pinia'
import { computed, ref } from 'vue'
import * as authApi from '@/api/auth'
import { clearTokens, getAccessToken, getRefreshToken, setTokens } from '@/utils/token'
import type { MenuNode, UserInfo } from '@/types'

// 用户状态：令牌、资料、权限、动态菜单
export const useUserStore = defineStore('user', () => {
  const token = ref(getAccessToken())
  const profile = ref<UserInfo | null>(null)
  const permissions = ref<string[]>([])
  const menus = ref<MenuNode[]>([])
  const loaded = ref(false)

  const isLoggedIn = computed(() => !!token.value)
  const isAdmin = computed(() => permissions.value.includes('*'))

  // 判断是否具备某个权限
  function hasPerm(code?: string): boolean {
    if (!code) return true
    return isAdmin.value || permissions.value.includes(code)
  }

  // 登录并保存令牌
  async function login(username: string, password: string) {
    const res = await authApi.login(username, password)
    if (res.data.tokens) {
      token.value = res.data.tokens.accessToken
      setTokens(res.data.tokens.accessToken, res.data.tokens.refreshToken)
    }
    profile.value = res.data.user
    permissions.value = res.data.permissions || []
    menus.value = res.data.menus || []
    loaded.value = true
  }

  // 拉取当前用户信息（刷新页面后恢复状态）
  async function fetchProfile() {
    const res = await authApi.fetchProfile()
    profile.value = res.data.user
    permissions.value = res.data.permissions || []
    menus.value = res.data.menus || []
    loaded.value = true
  }

  // 使用 refresh token 换取新令牌
  async function refreshToken() {
    const refresh = getRefreshToken()
    if (!refresh) throw new Error('缺少刷新令牌')
    const res = await authApi.refreshToken(refresh)
    token.value = res.data.accessToken
    setTokens(res.data.accessToken, res.data.refreshToken)
    return res.data.accessToken
  }

  // 退出登录
  function logout() {
    token.value = ''
    profile.value = null
    permissions.value = []
    menus.value = []
    loaded.value = false
    clearTokens()
  }

  return {
    token,
    profile,
    permissions,
    menus,
    loaded,
    isLoggedIn,
    isAdmin,
    hasPerm,
    login,
    fetchProfile,
    refreshToken,
    logout
  }
})

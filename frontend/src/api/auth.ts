import { http } from '@/utils/request'
import type { LoginResult, TokenPair, UserInfo } from '@/types'

// 登录
export function login(username: string, password: string) {
  return http.post<LoginResult>('/auth/login', { username, password })
}

// 注册
export function register(payload: { username: string; password: string; email?: string; nickname?: string }) {
  return http.post<UserInfo>('/auth/register', payload)
}

// 刷新令牌
export function refreshToken(refreshToken: string) {
  return http.post<TokenPair>('/auth/refresh', { refreshToken })
}

// 当前用户信息（含权限与菜单）
export function fetchProfile() {
  return http.get<LoginResult>('/auth/profile')
}

// 修改密码
export function changePassword(oldPassword: string, newPassword: string) {
  return http.put<{ updated: boolean }>('/auth/password', { oldPassword, newPassword })
}

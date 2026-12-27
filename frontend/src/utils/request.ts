import axios, { type AxiosRequestConfig } from 'axios'
import { ElMessage } from 'element-plus'
import { clearTokens, getAccessToken, getRefreshToken, setTokens } from '@/utils/token'
import type { ApiResponse, TokenPair } from '@/types'

// 统一的 Axios 实例
const service = axios.create({
  baseURL: '/api/v1',
  timeout: 30000
})

service.interceptors.request.use((config) => {
  const token = getAccessToken()
  if (token) {
    config.headers = (config.headers || {}) as any
    config.headers.Authorization = `Bearer ${token}`
  }
  return config
})

// 令牌刷新并发控制：同一时间只发起一次刷新请求
let refreshing: Promise<string> | null = null

async function refreshAccessToken(): Promise<string> {
  const refreshToken = getRefreshToken()
  if (!refreshToken) {
    throw new Error('缺少刷新令牌')
  }
  const resp = await axios.post<ApiResponse<TokenPair>>('/api/v1/auth/refresh', { refreshToken })
  const body = resp.data
  if (body.code !== 0 || !body.data?.accessToken) {
    throw new Error(body.message || '刷新令牌失败')
  }
  setTokens(body.data.accessToken, body.data.refreshToken)
  return body.data.accessToken
}

service.interceptors.response.use(
  (response) => {
    const body = response.data as ApiResponse<unknown>
    // 后端统一格式：code=0 表示成功
    if (body && typeof body.code === 'number' && body.code !== 0) {
      ElMessage.error(body.message || '请求失败')
      return Promise.reject(new Error(body.message || '请求失败'))
    }
    return body as any
  },
  async (error) => {
    const { response, config } = error
    if (response?.status === 401 && config && !config._retry) {
      config._retry = true
      try {
        refreshing = refreshing || refreshAccessToken()
        const token = await refreshing
        refreshing = null
        config.headers.Authorization = `Bearer ${token}`
        return service(config)
      } catch (refreshError) {
        refreshing = null
        clearTokens()
        if (location.pathname !== '/login') {
          location.href = '/login'
        }
        return Promise.reject(refreshError)
      }
    }
    const message = response?.data?.message || '网络请求失败，请稍后重试'
    ElMessage.error(message)
    return Promise.reject(error)
  }
)

// 类型化的请求方法，返回统一响应体
export const http = {
  get<T>(url: string, params?: Record<string, unknown>, config?: AxiosRequestConfig) {
    return service.get(url, { params, ...config }) as unknown as Promise<ApiResponse<T>>
  },
  post<T>(url: string, data?: unknown, config?: AxiosRequestConfig) {
    return service.post(url, data, config) as unknown as Promise<ApiResponse<T>>
  },
  put<T>(url: string, data?: unknown) {
    return service.put(url, data) as unknown as Promise<ApiResponse<T>>
  },
  delete<T>(url: string, config?: AxiosRequestConfig) {
    return service.delete(url, config) as unknown as Promise<ApiResponse<T>>
  }
}

export default service

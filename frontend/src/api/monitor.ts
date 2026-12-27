import { http } from '@/utils/request'
import type { DashboardData, ResourceMetrics, ServiceHealth } from '@/types'

// 监控看板
export function fetchDashboard() {
  return http.get<DashboardData>('/monitor/dashboard')
}

export function fetchResources() {
  return http.get<ResourceMetrics>('/monitor/resources')
}

export function fetchHealth() {
  return http.get<ServiceHealth[]>('/monitor/health')
}

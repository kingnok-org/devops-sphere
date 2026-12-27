import { http } from '@/utils/request'
import type { AlertRecord, AlertRule, ConfigItem } from '@/types'

// 配置中心
export function listConfigs(params: { projectId?: number; environmentId?: number }) {
  return http.get<ConfigItem[]>('/configs', params)
}

export function createConfig(payload: {
  projectId: number
  environmentId?: number
  key: string
  value: string
  isSecret: boolean
  description?: string
}) {
  return http.post<ConfigItem>('/configs', payload)
}

export function updateConfig(
  id: number,
  payload: { projectId: number; environmentId?: number; key: string; value?: string; isSecret: boolean; description?: string }
) {
  return http.put<{ updated: boolean }>(`/configs/${id}`, payload)
}

export function deleteConfig(id: number) {
  return http.delete<{ deleted: boolean }>(`/configs/${id}`)
}

export function revealConfig(id: number) {
  return http.get<{ value: string }>(`/configs/${id}/reveal`)
}

// 告警
export function listAlertRules(params: { projectId?: number } = {}) {
  return http.get<AlertRule[]>('/alert-rules', params)
}

export function createAlertRule(payload: {
  projectId: number
  name: string
  metric: string
  operator: string
  threshold: number
  level: string
  channels: string
  enabled: boolean
}) {
  return http.post<AlertRule>('/alert-rules', payload)
}

export function updateAlertRule(id: number, payload: unknown) {
  return http.put<{ updated: boolean }>(`/alert-rules/${id}`, payload)
}

export function deleteAlertRule(id: number) {
  return http.delete<{ deleted: boolean }>(`/alert-rules/${id}`)
}

export function listAlertRecords(params: { projectId?: number; status?: string; page?: number; pageSize?: number }) {
  return http.get<AlertRecord[]>('/alert-records', params)
}

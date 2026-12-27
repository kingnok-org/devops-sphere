import { http } from '@/utils/request'
import type { BuildLog, Pipeline, PipelineRun } from '@/types'

// 流水线
export function listPipelines(params: { projectId?: number } = {}) {
  return http.get<Pipeline[]>('/pipelines', params)
}

export function getPipeline(id: number) {
  return http.get<Pipeline>(`/pipelines/${id}`)
}

export function createPipeline(projectId: number, payload: unknown) {
  return http.post<Pipeline>(`/projects/${projectId}/pipelines`, payload)
}

export function updatePipeline(id: number, payload: unknown) {
  return http.put<{ updated: boolean }>(`/pipelines/${id}`, payload)
}

export function deletePipeline(id: number) {
  return http.delete<{ deleted: boolean }>(`/pipelines/${id}`)
}

// 触发构建
export function runPipeline(id: number, payload: { branch?: string; commit?: string } = {}) {
  return http.post<PipelineRun>(`/pipelines/${id}/run`, payload)
}

// 构建记录
export function listRuns(params: { projectId?: number; pipelineId?: number; status?: string; page?: number; pageSize?: number }) {
  return http.get<PipelineRun[]>('/runs', params)
}

export function getRun(id: number) {
  return http.get<PipelineRun>(`/runs/${id}`)
}

export function cancelRun(id: number) {
  return http.post<{ canceled: boolean }>(`/runs/${id}/cancel`)
}

export function listRunLogs(id: number, afterId = 0) {
  return http.get<BuildLog[]>(`/runs/${id}/logs`, { afterId })
}

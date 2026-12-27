import { http } from '@/utils/request'
import type { Artifact, Deployment } from '@/types'

// 部署记录
export function listDeployments(params: {
  projectId?: number
  environmentId?: number
  status?: string
  page?: number
  pageSize?: number
}) {
  return http.get<Deployment[]>('/deployments', params)
}

export function getDeployment(id: number) {
  return http.get<Deployment>(`/deployments/${id}`)
}

export function createDeployment(payload: {
  projectId: number
  environmentId: number
  version: string
  deployType?: string
  pipelineRunId?: number
  artifactId?: number
  remark?: string
}) {
  return http.post<Deployment>('/deployments', payload)
}

export function approveDeployment(id: number) {
  return http.post<{ approved: boolean }>(`/deployments/${id}/approve`)
}

export function rollbackDeployment(id: number) {
  return http.post<Deployment>(`/deployments/${id}/rollback`)
}

// 制品
export function listArtifacts(params: { projectId?: number; page?: number; pageSize?: number }) {
  return http.get<Artifact[]>('/artifacts', params)
}

export function createArtifact(payload: {
  projectId: number
  name: string
  version: string
  filePath?: string
  size?: number
  checksum?: string
}) {
  return http.post<Artifact>('/artifacts', payload)
}

// 上传文件创建制品
export function uploadArtifact(formData: FormData) {
  return http.post<Artifact>('/artifacts/upload', formData, { timeout: 300000 })
}

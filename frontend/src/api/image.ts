import { http } from '@/utils/request'
import type { ProjectImage } from '@/types'

// 查询项目镜像
export function listImages(projectId: number, keyword?: string) {
  return http.get<ProjectImage[]>(`/projects/${projectId}/images`, keyword ? { keyword } : undefined)
}

// 登记镜像
export function createImage(
  projectId: number,
  payload: {
    name: string
    repository?: string
    tag?: string
    digest?: string
    size?: number
    description?: string
    pipelineRunId?: number
  }
) {
  return http.post<ProjectImage>(`/projects/${projectId}/images`, payload)
}

// 删除镜像记录
export function deleteImage(id: number) {
  return http.delete<{ id: number }>(`/images/${id}`)
}

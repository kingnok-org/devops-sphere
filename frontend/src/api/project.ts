import { http } from '@/utils/request'
import type { Environment, Permission, Project, Role, UserInfo } from '@/types'

// 项目
export function listProjects(params: { keyword?: string; page?: number; pageSize?: number }) {
  return http.get<Project[]>('/projects', params)
}

export function getProject(id: number) {
  return http.get<Project>(`/projects/${id}`)
}

export function createProject(payload: { name: string; key: string; description?: string; gitUrl?: string }) {
  return http.post<Project>('/projects', payload)
}

export function updateProject(id: number, payload: { name: string; description?: string; gitUrl?: string; key?: string }) {
  return http.put<{ updated: boolean }>(`/projects/${id}`, payload)
}

export function deleteProject(id: number) {
  return http.delete<{ deleted: boolean }>(`/projects/${id}`)
}

export function addProjectMember(projectId: number, payload: { userId: number; role: string }) {
  return http.post<{ added: boolean }>(`/projects/${projectId}/members`, payload)
}

export function removeProjectMember(projectId: number, userId: number) {
  return http.delete<{ removed: boolean }>(`/projects/${projectId}/members/${userId}`)
}

export function createEnvironment(projectId: number, payload: Partial<Environment>) {
  return http.post<Environment>(`/projects/${projectId}/environments`, payload)
}

export function updateEnvironment(id: number, payload: Partial<Environment>) {
  return http.put<{ updated: boolean }>(`/environments/${id}`, payload)
}

export function deleteEnvironment(id: number) {
  return http.delete<{ deleted: boolean }>(`/environments/${id}`)
}

// 用户与角色
export function listUsers(params: { keyword?: string; page?: number; pageSize?: number }) {
  return http.get<UserInfo[]>('/users', params)
}

export function createUser(payload: {
  username: string
  password: string
  email?: string
  nickname?: string
  roleIds?: number[]
  status?: number
}) {
  return http.post<UserInfo>('/users', payload)
}

export function updateUser(id: number, payload: { email?: string; nickname?: string; password?: string; status?: number }) {
  return http.put<{ updated: boolean }>(`/users/${id}`, payload)
}

export function deleteUser(id: number) {
  return http.delete<{ deleted: boolean }>(`/users/${id}`)
}

export function assignUserRoles(id: number, roleIds: number[]) {
  return http.post<{ updated: boolean }>(`/users/${id}/roles`, { roleIds })
}

export function listRoles() {
  return http.get<Role[]>('/roles')
}

export function createRole(payload: { name: string; code: string; description?: string; permissionIds?: number[] }) {
  return http.post<Role>('/roles', payload)
}

export function updateRole(id: number, payload: { name: string; description?: string; permissionIds?: number[] }) {
  return http.put<{ updated: boolean }>(`/roles/${id}`, payload)
}

export function deleteRole(id: number) {
  return http.delete<{ deleted: boolean }>(`/roles/${id}`)
}

export function listPermissions() {
  return http.get<Permission[]>('/permissions')
}

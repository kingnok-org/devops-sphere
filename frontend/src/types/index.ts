// 与后端模型对应的 TypeScript 类型定义

export interface ApiResponse<T> {
  code: number
  message: string
  data: T
  meta?: PageMeta
}

export interface PageMeta {
  total: number
  page: number
  pageSize: number
}

export interface TokenPair {
  accessToken: string
  refreshToken: string
  expiresIn: number
}

export interface Permission {
  id: number
  code: string
  name: string
  type: string
  path: string
  icon: string
  parentId: number
  sort: number
}

export interface Role {
  id: number
  name: string
  code: string
  description: string
  permissions?: Permission[]
  createdAt?: string
}

export interface UserInfo {
  id: number
  username: string
  email: string
  nickname: string
  status: number
  lastLoginAt?: string
  createdAt?: string
  roles?: Role[]
}

export interface MenuNode {
  id: number
  code: string
  name: string
  path: string
  icon: string
}

export interface LoginResult {
  tokens: TokenPair | null
  user: UserInfo
  permissions: string[]
  menus: MenuNode[]
}

export interface ProjectMember {
  id: number
  projectId: number
  userId: number
  role: string
  user?: UserInfo
}

export interface Environment {
  id: number
  projectId: number
  name: string
  type: string
  cluster: string
  namespace: string
  description: string
}

export interface Project {
  id: number
  name: string
  key: string
  description: string
  gitUrl: string
  ownerId: number
  owner?: UserInfo
  members?: ProjectMember[]
  environments?: Environment[]
  createdAt: string
  updatedAt: string
}

export interface PipelineTask {
  id?: number
  name: string
  type: string
  command: string
  workDir: string
  image: string
  sort?: number
  allowFailure: boolean
}

export interface PipelineStage {
  id?: number
  name: string
  sort?: number
  parallel: boolean
  tasks: PipelineTask[]
}

export interface Pipeline {
  id: number
  projectId: number
  name: string
  description: string
  triggerType: string
  cronExpr: string
  webhookToken: string
  enabled: boolean
  stages?: PipelineStage[]
  createdAt: string
  updatedAt: string
}

export interface PipelineRun {
  id: number
  pipelineId: number
  projectId: number
  number: number
  status: string
  triggerType: string
  triggeredBy: string
  branch: string
  commit: string
  startedAt?: string
  finishedAt?: string
  durationMs: number
  createdAt: string
  pipeline?: Pipeline
}

export interface BuildLog {
  id: number
  runId: number
  stage: string
  task: string
  stream: string
  content: string
  createdAt: string
}

export interface Deployment {
  id: number
  projectId: number
  environmentId: number
  pipelineRunId: number
  artifactId: number
  version: string
  deployType: string
  status: string
  operatorName: string
  approverName: string
  approvedAt?: string
  rollbackFrom: number
  remark: string
  createdAt: string
  project?: Project
  environment?: Environment
}

export interface Artifact {
  id: number
  projectId: number
  pipelineRunId: number
  name: string
  version: string
  filePath: string
  size: number
  checksum: string
  createdBy: string
  createdAt: string
}

export interface ProjectImage {
  id: number
  projectId: number
  pipelineRunId?: number
  name: string
  repository: string
  tag: string
  digest: string
  size: number
  description: string
  createdBy: string
  createdAt: string
}

export interface ConfigItem {
  id: number
  projectId: number
  environmentId: number
  key: string
  value: string
  isSecret: boolean
  description: string
  createdAt: string
  updatedAt: string
}

export interface AlertRule {
  id: number
  projectId: number
  name: string
  metric: string
  operator: string
  threshold: number
  level: string
  channels: string
  enabled: boolean
  createdAt: string
}

export interface AlertRecord {
  id: number
  ruleId: number
  projectId: number
  ruleName: string
  metric: string
  level: string
  message: string
  value: number
  status: string
  firedAt: string
  resolvedAt?: string
}

export interface MetricPoint {
  time: string
  value: number
}

export interface MetricSeries {
  name: string
  label: string
  unit: string
  points: MetricPoint[]
}

export interface ResourceMetrics {
  cpu: number
  memory: number
  disk: number
  series: MetricSeries[]
  updatedAt: string
}

export interface DashboardStats {
  projects: number
  pipelines: number
  runs: number
  runningRuns: number
  successRate: number
  deployments: number
  firingAlerts: number
  users: number
  artifacts: number
  configs: number
  avgDurationMs: number
  uptimeSeconds: number
}

export interface DashboardData {
  stats: DashboardStats
  resources: ResourceMetrics
  recentRuns: PipelineRun[]
  recentAlerts: AlertRecord[]
}

export interface ServiceHealth {
  name: string
  status: string
  latencyMs: number
  message?: string
}

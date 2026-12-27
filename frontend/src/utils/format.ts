// 通用格式化工具
import dayjs from 'dayjs'

export function formatTime(value?: string | null, template = 'YYYY-MM-DD HH:mm:ss'): string {
  if (!value) return '-'
  return dayjs(value).format(template)
}

// 毫秒转可读时长
export function formatDuration(ms?: number | null): string {
  if (!ms || ms <= 0) return '-'
  if (ms < 1000) return `${ms} ms`
  const seconds = Math.floor(ms / 1000)
  if (seconds < 60) return `${seconds} s`
  const minutes = Math.floor(seconds / 60)
  const rest = seconds % 60
  if (minutes < 60) return `${minutes} 分 ${rest} 秒`
  const hours = Math.floor(minutes / 60)
  return `${hours} 小时 ${minutes % 60} 分`
}

// 字节数转可读大小
export function formatBytes(size?: number | null): string {
  if (!size || size <= 0) return '0 B'
  const units = ['B', 'KB', 'MB', 'GB', 'TB']
  let value = size
  let index = 0
  while (value >= 1024 && index < units.length - 1) {
    value /= 1024
    index += 1
  }
  return `${value.toFixed(index === 0 ? 0 : 1)} ${units[index]}`
}

// 状态文案与颜色映射
const statusMap: Record<string, { text: string; type: 'success' | 'info' | 'warning' | 'danger' | 'primary' }> = {
  pending: { text: '等待中', type: 'info' },
  running: { text: '运行中', type: 'primary' },
  success: { text: '成功', type: 'success' },
  failed: { text: '失败', type: 'danger' },
  canceled: { text: '已取消', type: 'warning' },
  approved: { text: '已审批', type: 'success' },
  deploying: { text: '部署中', type: 'primary' },
  rolledback: { text: '已回滚', type: 'warning' },
  firing: { text: '告警中', type: 'danger' },
  resolved: { text: '已恢复', type: 'success' },
  enabled: { text: '启用', type: 'success' },
  disabled: { text: '禁用', type: 'info' },
  critical: { text: '严重', type: 'danger' },
  warning: { text: '警告', type: 'warning' }
}

export function statusText(status?: string): string {
  return statusMap[status || '']?.text || status || '-'
}

export function statusType(status?: string) {
  return statusMap[status || '']?.type || 'info'
}

// 触发方式文案
export function triggerText(type?: string): string {
  return { manual: '手动触发', webhook: 'Webhook', cron: '定时任务' }[type || ''] || type || '-'
}

// 环境类型文案
export function envTypeText(type?: string): string {
  return { dev: '开发', staging: '预发', prod: '生产' }[type || ''] || type || '-'
}

// 监控指标文案
export function metricText(metric?: string): string {
  return { cpu: 'CPU 使用率', memory: '内存使用率', disk: '磁盘使用率', service_down: '服务存活' }[metric || ''] || metric || '-'
}

// 部署方式文案
export function deployTypeText(type?: string): string {
  return { docker: 'Docker', k8s: 'Kubernetes' }[type || ''] || type || '-'
}

<template>
  <div class="log-viewer">
    <div class="log-toolbar">
      <el-input v-model="keyword" placeholder="搜索日志内容" clearable size="small" style="width: 220px">
        <template #prefix>
          <el-icon><Search /></el-icon>
        </template>
      </el-input>
      <el-checkbox v-model="autoScroll">自动滚动</el-checkbox>
      <el-tag size="small" :type="connected ? 'success' : 'info'" effect="plain">
        {{ connected ? '实时连接中' : '连接已断开' }}
      </el-tag>
      <span class="text-muted">共 {{ lines.length }} 行</span>
      <div style="flex: 1" />
      <el-button size="small" @click="clear">清空</el-button>
      <el-button size="small" @click="download">下载日志</el-button>
    </div>
    <div ref="container" class="log-body">
      <div v-for="(line, index) in filteredLines" :key="index" :class="['log-line', line.stream]">
        <span v-if="line.stage" class="log-stage">[{{ line.stage }}]</span>
        <span v-if="line.task" class="log-task">{{ line.task }}</span>
        <span class="log-content">{{ line.content }}</span>
      </div>
      <div v-if="filteredLines.length === 0" class="log-empty">暂无日志输出</div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { getAccessToken } from '@/utils/token'

interface LogLine {
  stage?: string
  task?: string
  stream: string
  content: string
}

const props = defineProps<{ runId: number | string }>()

const lines = ref<LogLine[]>([])
const keyword = ref('')
const autoScroll = ref(true)
const connected = ref(false)
const container = ref<HTMLElement>()
let socket: WebSocket | null = null

const filteredLines = computed(() =>
  keyword.value ? lines.value.filter((line) => (line.content || '').includes(keyword.value)) : lines.value
)

function append(line: LogLine) {
  lines.value.push(line)
  // 限制内存占用，超出后丢弃早期日志
  if (lines.value.length > 5000) {
    lines.value.splice(0, 1000)
  }
}

function connect() {
  const protocol = location.protocol === 'https:' ? 'wss' : 'ws'
  const url = `${protocol}://${location.host}/api/v1/ws/runs/${props.runId}?token=${encodeURIComponent(getAccessToken())}`
  socket = new WebSocket(url)
  socket.onopen = () => {
    connected.value = true
  }
  socket.onmessage = (event) => {
    try {
      const message = JSON.parse(event.data)
      if (message.type === 'log') {
        append({ stage: message.stage, task: message.task, stream: message.stream || 'stdout', content: message.content })
      } else if (message.type === 'status') {
        append({ stream: 'status', content: `构建状态变更为：${message.status}` })
      } else if (message.type === 'stage') {
        append({ stream: 'status', content: `阶段「${message.stage}」状态：${message.status}` })
      }
    } catch {
      // 忽略非 JSON 消息
    }
  }
  socket.onclose = () => {
    connected.value = false
  }
  socket.onerror = () => {
    connected.value = false
  }
}

function clear() {
  lines.value = []
}

function download() {
  const text = lines.value.map((line) => `[${line.stage || '-'}][${line.task || '-'}] ${line.content}`).join('\n')
  const blob = new Blob([text], { type: 'text/plain;charset=utf-8' })
  const url = URL.createObjectURL(blob)
  const link = document.createElement('a')
  link.href = url
  link.download = `run-${props.runId}.log`
  link.click()
  URL.revokeObjectURL(url)
}

watch(
  lines,
  async () => {
    if (!autoScroll.value) return
    await nextTick()
    if (container.value) {
      container.value.scrollTop = container.value.scrollHeight
    }
  },
  { deep: true }
)

onMounted(connect)
onBeforeUnmount(() => socket?.close())
</script>

<style scoped>
.log-viewer {
  border: 1px solid rgba(96, 170, 255, 0.14);
  border-radius: 10px;
  overflow: hidden;
  display: flex;
  flex-direction: column;
  height: 100%;
  background: rgba(6, 11, 21, 0.6);
}

.log-toolbar {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 10px 12px;
  background: rgba(16, 26, 44, 0.85);
  border-bottom: 1px solid rgba(96, 170, 255, 0.12);
  flex-wrap: wrap;
}

.log-body {
  flex: 1;
  min-height: 320px;
  max-height: 560px;
  overflow-y: auto;
  background: #060b15;
  background-image: linear-gradient(rgba(88, 168, 255, 0.035) 1px, transparent 1px);
  background-size: 100% 26px;
  padding: 12px 14px;
  font-family: 'JetBrains Mono', 'Cascadia Code', Consolas, Menlo, monospace;
  font-size: 12.5px;
  line-height: 1.7;
  color-scheme: dark;
}

.log-line {
  color: #cdd6e0;
  white-space: pre-wrap;
  word-break: break-all;
}

.log-line.system {
  color: #7f9cbf;
}

.log-line.status {
  color: #e6c07b;
}

.log-line.stderr {
  color: #ff7875;
}

.log-stage {
  color: #4aa8ff;
  margin-right: 6px;
}

.log-task {
  color: #8fd3b6;
  margin-right: 6px;
}

.log-empty {
  color: var(--ds-muted);
  text-align: center;
  padding: 40px 0;
}
</style>

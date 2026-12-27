<template>
  <svg :viewBox="`0 0 ${width} ${height}`" class="spark" preserveAspectRatio="none">
    <defs>
      <linearGradient :id="gradientId" x1="0" y1="0" x2="0" y2="1">
        <stop offset="0%" :stop-color="color" stop-opacity="0.35" />
        <stop offset="100%" :stop-color="color" stop-opacity="0" />
      </linearGradient>
    </defs>
    <polygon :points="areaPoints" :fill="`url(#${gradientId})`" />
    <polyline :points="linePoints" fill="none" :stroke="color" stroke-width="2" stroke-linejoin="round" />
  </svg>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import type { MetricPoint } from '@/types'

const props = withDefaults(
  defineProps<{ points: MetricPoint[]; color?: string; width?: number; height?: number }>(),
  { color: '#22d3ee', width: 320, height: 80 }
)

const gradientId = `spark-${Math.random().toString(36).slice(2, 9)}`

// 计算坐标点，留出上下内边距避免曲线被裁剪
const coords = computed(() => {
  const values = props.points.map((p) => p.value)
  if (values.length === 0) return []
  const max = Math.max(...values, 1)
  const min = Math.min(...values, 0)
  const range = max - min || 1
  const padding = 6
  const innerHeight = props.height - padding * 2
  return props.points.map((point, index) => {
    const x = props.points.length === 1 ? props.width / 2 : (index / (props.points.length - 1)) * props.width
    const y = padding + innerHeight - ((point.value - min) / range) * innerHeight
    return `${x.toFixed(1)},${y.toFixed(1)}`
  })
})

const linePoints = computed(() => coords.value.join(' '))

const areaPoints = computed(() => {
  if (coords.value.length === 0) return ''
  return `0,${props.height} ${coords.value.join(' ')} ${props.width},${props.height}`
})
</script>

<style scoped>
.spark {
  width: 100%;
  height: 80px;
  display: block;
}
</style>

<template>
  <div class="stat-card">
    <div class="stat-icon" :style="{ background: bgColor, color: color }">
      <el-icon :size="22"><component :is="icon" /></el-icon>
    </div>
    <div class="stat-body">
      <div class="stat-value">{{ value }}<span v-if="suffix" class="stat-suffix">{{ suffix }}</span></div>
      <div class="stat-label">{{ label }}</div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'

const props = withDefaults(
  defineProps<{
    label: string
    value: string | number
    icon?: string
    color?: string
    suffix?: string
  }>(),
  { icon: 'DataLine', color: '#22d3ee', suffix: '' }
)

const bgColor = computed(() => `${props.color}1a`)
</script>

<style scoped>
.stat-card {
  position: relative;
  display: flex;
  align-items: center;
  gap: 14px;
  background: linear-gradient(150deg, rgba(21, 34, 56, 0.9), rgba(10, 16, 29, 0.92));
  border: 1px solid rgba(96, 170, 255, 0.14);
  border-radius: 12px;
  padding: 18px;
  box-shadow: 0 18px 36px -30px rgba(0, 0, 0, 0.95);
  height: 100%;
  overflow: hidden;
  transition: transform 0.2s ease, border-color 0.2s ease, box-shadow 0.2s ease;
}

/* 右上角环境光，悬停时更亮 */
.stat-card::after {
  content: '';
  position: absolute;
  top: -46px;
  right: -34px;
  width: 112px;
  height: 112px;
  border-radius: 50%;
  background: radial-gradient(circle, rgba(34, 211, 238, 0.24), transparent 70%);
  opacity: 0.6;
  transition: opacity 0.2s ease;
  pointer-events: none;
}

.stat-card:hover {
  transform: translateY(-2px);
  border-color: rgba(34, 211, 238, 0.42);
  box-shadow: 0 22px 42px -26px rgba(0, 0, 0, 0.95), 0 0 26px -12px rgba(34, 211, 238, 0.7);
}

.stat-card:hover::after {
  opacity: 1;
}

.stat-icon {
  width: 46px;
  height: 46px;
  border-radius: 12px;
  display: flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
  box-shadow: inset 0 0 0 1px rgba(255, 255, 255, 0.07);
}

.stat-value {
  font-size: 22px;
  font-weight: 600;
  line-height: 1.2;
  color: #f2f9ff;
  font-variant-numeric: tabular-nums;
  text-shadow: 0 0 20px rgba(34, 211, 238, 0.2);
}

.stat-suffix {
  font-size: 13px;
  color: var(--ds-muted);
  margin-left: 4px;
  font-weight: 400;
}

.stat-label {
  color: var(--ds-muted);
  font-size: 13px;
  margin-top: 4px;
}
</style>

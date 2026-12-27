<template>
  <span class="status-tag">
    <el-tag :type="statusType(status)" size="small" effect="light">{{ statusText(status) }}</el-tag>
  </span>
</template>

<script setup lang="ts">
import { statusText, statusType } from '@/utils/format'

defineProps<{ status?: string }>()
</script>

<style scoped>
.status-tag :deep(.el-tag) {
  border-radius: 4px;
}
</style>

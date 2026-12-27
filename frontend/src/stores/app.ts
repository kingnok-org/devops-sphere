import { defineStore } from 'pinia'
import { ref } from 'vue'

// 应用级 UI 状态
export const useAppStore = defineStore('app', () => {
  const collapsed = ref(false)
  const currentProjectId = ref<number>(Number(localStorage.getItem('devops_current_project') || 0))

  function toggleSidebar() {
    collapsed.value = !collapsed.value
  }

  // 记住当前选中的项目，跨页面联动
  function setCurrentProject(id: number) {
    currentProjectId.value = id
    localStorage.setItem('devops_current_project', String(id))
  }

  return { collapsed, currentProjectId, toggleSidebar, setCurrentProject }
})

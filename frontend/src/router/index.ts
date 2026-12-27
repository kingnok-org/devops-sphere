import { createRouter, createWebHistory, type RouteRecordRaw } from 'vue-router'
import { useUserStore } from '@/stores/user'

// 可选扩展路由：所在目录被 .gitignore 忽略，
// 目录不存在时 glob 返回空对象，仍可照常构建运行。
interface ExtensionRoutes {
  children?: RouteRecordRaw[]
  routes?: RouteRecordRaw[]
}
const extensionModules = import.meta.glob<ExtensionRoutes>('../ext/routes.ts', { eager: true })
const extension = Object.values(extensionModules)[0]

// 主布局内的基础路由：meta.permission 对应后端权限编码，用于菜单与访问控制
const layoutChildren: RouteRecordRaw[] = [
  {
    path: 'dashboard',
    name: 'dashboard',
    component: () => import('@/views/DashboardView.vue'),
    meta: { title: '仪表盘', permission: 'dashboard:view' }
  },
  {
    path: 'projects',
    name: 'projects',
    component: () => import('@/views/ProjectListView.vue'),
    meta: { title: '项目管理', permission: 'project:list' }
  },
  {
    path: 'projects/:id',
    name: 'project-detail',
    component: () => import('@/views/ProjectDetailView.vue'),
    meta: { title: '项目详情', permission: 'project:list', hidden: true }
  },
  {
    path: 'pipelines',
    name: 'pipelines',
    component: () => import('@/views/PipelineListView.vue'),
    meta: { title: '流水线', permission: 'pipeline:list' }
  },
  {
    path: 'pipelines/new',
    name: 'pipeline-create',
    component: () => import('@/views/PipelineEditorView.vue'),
    meta: { title: '新建流水线', permission: 'pipeline:create', hidden: true }
  },
  {
    path: 'pipelines/:id/edit',
    name: 'pipeline-edit',
    component: () => import('@/views/PipelineEditorView.vue'),
    meta: { title: '编辑流水线', permission: 'pipeline:update', hidden: true }
  },
  {
    path: 'runs',
    name: 'runs',
    component: () => import('@/views/RunsView.vue'),
    meta: { title: '构建历史', permission: 'pipeline:list', hidden: true }
  },
  {
    path: 'runs/:id',
    name: 'run-detail',
    component: () => import('@/views/RunDetailView.vue'),
    meta: { title: '构建详情', permission: 'pipeline:list', hidden: true }
  },
  {
    path: 'deployments',
    name: 'deployments',
    component: () => import('@/views/DeploymentListView.vue'),
    meta: { title: '部署管理', permission: 'deployment:list' }
  },
  {
    path: 'artifacts',
    name: 'artifacts',
    component: () => import('@/views/ArtifactListView.vue'),
    meta: { title: '制品仓库', permission: 'artifact:list' }
  },
  {
    path: 'configs',
    name: 'configs',
    component: () => import('@/views/ConfigView.vue'),
    meta: { title: '配置中心', permission: 'config:list' }
  },
  {
    path: 'monitor',
    name: 'monitor',
    component: () => import('@/views/MonitorView.vue'),
    meta: { title: '监控看板', permission: 'monitor:view' }
  },
  {
    path: 'alerts',
    name: 'alerts',
    component: () => import('@/views/AlertView.vue'),
    meta: { title: '告警中心', permission: 'alert:list' }
  },
  {
    path: 'users',
    name: 'users',
    component: () => import('@/views/UserView.vue'),
    meta: { title: '用户管理', permission: 'user:list' }
  },
  {
    path: 'roles',
    name: 'roles',
    component: () => import('@/views/RoleView.vue'),
    meta: { title: '角色权限', permission: 'role:list' }
  }
]

// 路由表：基础路由 + 扩展路由（存在时装配）
const routes: RouteRecordRaw[] = [
  {
    path: '/login',
    name: 'login',
    component: () => import('@/views/LoginView.vue'),
    meta: { public: true, title: '登录' }
  },
  {
    path: '/',
    component: () => import('@/layouts/AppLayout.vue'),
    redirect: '/dashboard',
    children: [...layoutChildren, ...(extension?.children ?? [])]
  },
  ...(extension?.routes ?? []),
  {
    path: '/:pathMatch(.*)*',
    name: 'not-found',
    component: () => import('@/views/NotFoundView.vue'),
    meta: { public: true, title: '页面不存在' }
  }
]

const router = createRouter({
  history: createWebHistory(),
  routes,
  scrollBehavior: () => ({ top: 0 })
})

// 全局守卫：登录态校验 + 权限校验 + 动态资料加载
router.beforeEach(async (to) => {
  const userStore = useUserStore()

  if (to.meta.public) {
    if (to.path === '/login' && userStore.isLoggedIn) {
      return { path: '/dashboard' }
    }
    return true
  }

  if (!userStore.isLoggedIn) {
    return { path: '/login', query: { redirect: to.fullPath } }
  }

  if (!userStore.loaded) {
    try {
      await userStore.fetchProfile()
    } catch {
      userStore.logout()
      return { path: '/login' }
    }
  }

  if (to.meta.permission && !userStore.hasPerm(to.meta.permission as string)) {
    return { path: '/dashboard' }
  }
  return true
})

router.afterEach((to) => {
  document.title = to.meta.title ? `${to.meta.title} · DevOps Sphere` : 'DevOps Sphere'
})

export default router

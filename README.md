***

## DevOps 平台（Go + Vue3）

### 界面预览

| 仪表盘 | 项目管理 |
| --- | --- |
| ![仪表盘](images/1.png) | ![项目管理](images/2.png) |
| 用户管理 | 角色权限 |
| ![用户管理](images/3.png) | ![角色权限](images/4.png) |

### 一、项目概述

请帮我设计并实现一个 DevOps 平台，采用前后端分离架构：

- **后端**：Go（Gin 框架），RESTful API + WebSocket 实时推送
- **前端**：Vue3 + TypeScript + Vite + Pinia + Element Plus / Ant Design Vue
- **数据库**：PostgreSQL（主库）+ Redis（缓存/会话/任务队列）
- **认证**：JWT + RBAC 权限模型
- **部署**：Docker Compose 一键启动，支持 Kubernetes 部署

### 二、核心功能模块

**1. 用户与权限**

- 用户注册/登录、JWT 鉴权、刷新令牌
- RBAC：角色（管理员/开发者/运维/只读）、权限点、菜单动态路由

**2. 项目管理**

- 项目 CRUD、成员管理、环境（dev/staging/prod）配置
- 项目与 Git 仓库关联

**3. CI/CD 流水线**

- 流水线可视化编排（阶段、任务、并行/串行）
- 支持 Shell 脚本、Docker 构建、Git 拉取、制品上传
- 流水线触发：手动、Webhook（Git push）、定时（Cron）
- 构建日志实时输出（WebSocket 流式推送）
- 构建历史、状态、耗时统计

**4. 环境与部署**

- 环境管理、部署记录、回滚
- 支持 Docker / Kubernetes 部署方式（可先 mock，预留接口）
- 部署审批流（可选）

**5. 监控与告警**

- 服务健康检查、资源使用率看板（CPU/内存/磁盘）
- 告警规则配置、告警通知（邮件/Webhook/钉钉）
- 日志查询（可按项目/环境/时间过滤）

**6. 制品与配置**

- 制品仓库管理（构建产物版本记录）
- 配置中心：环境变量、密钥管理（加密存储）

### 三、技术规范要求

**后端规范**

- 目录结构：`cmd/`、`internal/`（handler/service/repository/model）、`pkg/`、`configs/`、`migrations/`
- 分层架构：Handler → Service → Repository，禁止跨层调用
- 统一响应格式：`{code, message, data}`
- 统一错误处理中间件、请求日志中间件、CORS、限流
- 使用 GORM 做 ORM，数据库迁移用 golang-migrate
- 任务队列用 Asynq（基于 Redis）处理异步构建任务
- 配置用 Viper 加载（支持环境变量覆盖）
- 单元测试覆盖核心 Service 层，接口文档用 Swagger（swaggo）

**前端规范**

- 目录结构：`src/api`、`src/views`、`src/components`、`src/stores`、`src/router`、`src/utils`
- 使用 Composition API + `<script setup>`
- Axios 封装：请求/响应拦截、Token 自动刷新、统一错误提示
- 路由守卫：登录态校验、权限校验、动态菜单
- 状态管理用 Pinia，按模块拆分 store
- 构建日志用 WebSocket 组件实时渲染，支持自动滚动和日志搜索
- 流水线编排用可视化拖拽组件（可用 vue-flow 或自定义）

### 四、数据库表设计（核心表）

- `users`、`roles`、`permissions`、`user_roles`、`role_permissions`
- `projects`、`project_members`、`environments`
- `pipelines`、`pipeline_stages`、`pipeline_tasks`、`pipeline_runs`、`build_logs`
- `deployments`、`artifacts`、`config_items`
- `alert_rules`、`alert_records`

### 五、交付要求

1. 先输出**完整项目目录结构**和**数据库 ER 设计**
2. 按模块分阶段实现，每个阶段给出：后端 API 定义（含请求/响应示例）、前端页面组件、关键代码
3. 提供 Docker Compose 配置文件（Go + PostgreSQL + Redis + Vue 前端 Nginx）
4. 提供 README：本地开发启动步骤、环境变量说明、API 文档地址
5. 代码需含中文注释，关键逻辑附说明

### 六、约束与优先级

- 优先实现：认证权限 → 项目管理 → 流水线（核心）→ 部署记录 → 监控看板
- 构建执行器先用本地 Shell 执行 + 日志流式推送跑通闭环，K8s 部署作为扩展接口预留
- 安全要求：密码 bcrypt 加密、密钥 AES 加密存储、防 SQL 注入、接口限流

***

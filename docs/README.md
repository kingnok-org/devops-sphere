# DevOps Sphere

基于 Go（Gin + GORM）与 Vue3（TypeScript + Vite + Pinia + Element Plus）的 DevOps 平台，
覆盖用户权限、项目管理、CI/CD 流水线、环境部署、监控告警、制品与配置中心。

- 前端代码：`frontend/`
- 后端代码：`backend/`
- 一键启动：根目录 `docker-compose.yml`

默认账号：`admin / admin123`（首次启动自动创建，并初始化演示项目与示例流水线）

---

## 一、目录结构

```text
devops-sphere/
├── docker-compose.yml          # Go + PostgreSQL + Redis + Nginx 一键启动
├── deploy/k8s.yaml             # Kubernetes 部署清单（可选）
├── backend/
│   ├── cmd/server/main.go      # 服务入口：配置、数据库、执行器、HTTP 启动
│   ├── configs/config.yaml     # 默认配置（支持环境变量覆盖）
│   ├── internal/
│   │   ├── bootstrap/          # 权限点、角色、管理员、演示数据初始化
│   │   ├── config/             # Viper 配置加载
│   │   ├── handler/            # HTTP 接口层（参数解析 + 统一响应）
│   │   ├── middleware/         # 认证、权限、CORS、日志、限流
│   │   ├── model/              # GORM 数据模型
│   │   ├── repository/         # 数据访问层
│   │   ├── router/             # 路由注册
│   │   └── service/            # 业务逻辑层（含流水线执行器、部署、监控）
│   ├── migrations/             # PostgreSQL 建表 / 回滚 SQL
│   ├── pkg/
│   │   ├── crypto/             # AES-256-GCM 加解密
│   │   ├── errs/               # 业务错误
│   │   ├── jwt/                # JWT 签发与解析
│   │   ├── response/           # 统一响应 {code,message,data,meta}
│   │   └── ws/                 # WebSocket 日志发布订阅中心
│   └── Dockerfile
└── frontend/
    ├── src/api/                # 接口封装
    ├── src/components/         # 通用组件（日志查看器、状态标签、图表）
    ├── src/layouts/            # 主框架布局（侧边菜单、用户菜单）
    ├── src/router/             # 路由与登录/权限守卫
    ├── src/stores/             # Pinia 状态（用户、应用）
    ├── src/types/              # TypeScript 类型
    ├── src/utils/              # Axios 封装、令牌、格式化
    ├── src/views/              # 页面
    ├── nginx.conf              # SPA 回退 + API / WebSocket 反向代理
    └── Dockerfile
```

分层约束：Handler → Service → Repository，禁止跨层调用；统一错误与响应格式由中间件与
`pkg/response` 保证。

---

## 二、数据库设计（核心表）

| 表 | 说明 | 关键关系 |
| --- | --- | --- |
| `users` | 用户（bcrypt 密码） | 多对多 `user_roles` → `roles` |
| `roles` | 角色（admin/developer/ops/viewer） | 多对多 `role_permissions` → `permissions` |
| `permissions` | 权限点（`menu` 菜单 / `api` 接口） | 前端动态菜单来源 |
| `projects` | 项目 | 1:N `project_members`、`environments`、`pipelines` |
| `project_members` | 项目成员与项目内角色 | 关联 `users` |
| `environments` | 环境（dev/staging/prod） | 部署、配置项按环境隔离 |
| `pipelines` | 流水线（触发方式、Webhook 令牌） | 1:N `pipeline_stages` |
| `pipeline_stages` | 阶段（串行，可并行任务） | 1:N `pipeline_tasks` |
| `pipeline_tasks` | 任务（shell/git_clone/docker_build/artifact_upload） | 属于阶段 |
| `pipeline_runs` | 构建记录（状态、耗时、触发信息） | 1:N `build_logs` |
| `build_logs` | 构建日志（阶段、任务、stdout/stderr） | WebSocket 实时推送 + 落库 |
| `deployments` | 部署记录（审批、回滚、流水线/制品关联） | 关联项目、环境 |
| `artifacts` | 制品版本记录 | 关联项目、构建记录 |
| `project_images` | 项目镜像（仓库地址、标签、摘要、大小） | 项目维度，部署管理 → 镜像管理 |
| `config_items` | 配置中心（AES 加密存储） | 项目 + 环境维度 |
| `alert_rules` / `alert_records` | 告警规则与触发记录 | 规则 1:N 记录 |

ER 关系概览：

```text
users ──< user_roles >── roles ──< role_permissions >── permissions
projects ──< project_members >── users
projects ──< environments ──< deployments
projects ──< pipelines ──< pipeline_stages ──< pipeline_tasks
pipelines ──< pipeline_runs ──< build_logs
projects ──< artifacts / config_items / alert_rules ──< alert_records
```

PostgreSQL 建表脚本见 `backend/migrations/000001_init.up.sql`。开发态默认使用 GORM
AutoMigrate 自动建表，生产可用 golang-migrate 执行迁移脚本。

---

## 三、本地开发启动

### 1. 后端

```bash
cd backend

# 方式 A：本地零依赖（SQLite 文件库，推荐首次体验）
# Windows PowerShell
$env:DEVOPS_DATABASE_DRIVER="sqlite"; $env:DEVOPS_DATABASE_DSN="./devops.db"; go run ./cmd/server
# macOS / Linux
DEVOPS_DATABASE_DRIVER=sqlite DEVOPS_DATABASE_DSN=./devops.db go run ./cmd/server

# 方式 B：使用 PostgreSQL（默认配置）
go run ./cmd/server
```
```powersherr
or /f "tokens=5" %a in ('netstat -ano ^| findstr :8080 ^| findstr LISTENING') do taskkill /PID %a /F
```
启动后日志会输出：`DevOps 平台服务已启动 addr=:8080`，并自动完成权限、角色、
管理员与演示数据初始化。

端口：`8080`；健康检查：`GET /api/v1/health`。

### 2. 前端

```bash
cd frontend
npm install
npm run dev      # http://localhost:5173，/api 已代理到 127.0.0.1:8080（含 WebSocket）
```

生产构建：`npm run build`（产物在 `frontend/dist`），类型检查：`npm run type-check`。

### 3. Docker Compose 一键启动

```bash
docker compose up -d --build
```

- 前端：http://localhost:8081
- 后端：http://localhost:8080
- PostgreSQL：5432，Redis：6379

Compose 中已开启 `DEVOPS_REDIS_ENABLED=true`，构建任务通过 Asynq（Redis）异步执行；
若关闭 Redis，则自动退化为进程内队列。

### 4. Kubernetes（可选）

`deploy/k8s.yaml` 提供了后端/前端 Deployment 与 Service、ConfigMap/Secret 以及
PostgreSQL、Redis 的最小可用清单，构建镜像后按需替换镜像地址即可部署：

```bash
docker build -t your-registry/devops-backend:latest ./backend
docker build -t your-registry/devops-frontend:latest ./frontend
kubectl apply -f deploy/k8s.yaml
```

---

## 四、环境变量说明

配置加载顺序：`configs/config.yaml` → 环境变量（前缀 `DEVOPS_`，`.` 替换为 `_`）。

| 变量 | 默认值 | 说明 |
| --- | --- | --- |
| `DEVOPS_SERVER_ADDR` | `:8080` | HTTP 监听地址 |
| `DEVOPS_SERVER_MODE` | `debug` | Gin 模式：debug / release |
| `DEVOPS_SERVER_CORS_ORIGINS` | `http://localhost:5173` | 允许跨域来源，逗号分隔 |
| `DEVOPS_DATABASE_DRIVER` | `postgres` | `postgres` 或 `sqlite` |
| `DEVOPS_DATABASE_DSN` | 见 config.yaml | 数据库连接串 |
| `DEVOPS_REDIS_ENABLED` | `false` | 是否启用 Asynq 异步队列 |
| `DEVOPS_REDIS_ADDR` | `localhost:6379` | Redis 地址 |
| `DEVOPS_REDIS_PASSWORD` | 空 | Redis 密码 |
| `DEVOPS_REDIS_DB` | `0` | Redis 库序号 |
| `DEVOPS_JWT_SECRET` | 开发默认值 | JWT 签名密钥（生产必须替换） |
| `DEVOPS_JWT_ACCESS_TTL` | `2h` | access token 有效期 |
| `DEVOPS_JWT_REFRESH_TTL` | `168h` | refresh token 有效期 |
| `DEVOPS_SECURITY_AES_KEY` | 开发默认值 | 配置中心 AES-256 密钥（生产必须替换） |
| `DEVOPS_WORKSPACE_ROOT` | `./workspace` | 流水线任务执行根目录 |
| `DEVOPS_LOG_LEVEL` | `info` | 日志级别 debug/info/warn/error |

---

## 五、API 说明

统一前缀 `/api/v1`，响应格式：

```json
{ "code": 0, "message": "success", "data": {}, "meta": { "total": 1, "page": 1, "pageSize": 10 } }
```

`code` 为 0 表示成功，非 0 时与 HTTP 状态码一致（400/401/403/404/409/500）。

主要接口：

| 模块 | 接口 |
| --- | --- |
| 认证 | `POST /auth/register`、`POST /auth/login`、`POST /auth/refresh`、`GET /auth/profile`、`PUT /auth/password` |
| 用户/角色 | `GET/POST /users`、`PUT/DELETE /users/:id`、`POST /users/:id/roles`、`GET /roles`、`POST /roles`、`PUT/DELETE /roles/:id`、`GET /permissions` |
| 项目 | `GET/POST /projects`、`GET/PUT/DELETE /projects/:id`、`POST /projects/:id/members`、`DELETE /projects/:id/members/:userId`、环境 CRUD |
| 流水线 | `GET/POST /projects/:id/pipelines`、`GET/PUT/DELETE /pipelines/:id`、`POST /pipelines/:id/run`、`GET /runs`、`GET /runs/:id`、`POST /runs/:id/cancel`、`GET /runs/:id/logs` |
| 实时日志 | `WS /api/v1/ws/runs/:id?token=<accessToken>` |
| Webhook | `POST /api/v1/webhook/pipelines/:id?token=<webhookToken>&branch=main&commit=xxx` |
| 部署/制品 | `GET/POST /deployments`、`POST /deployments/:id/approve`、`POST /deployments/:id/rollback`、`GET/POST /artifacts`、`POST /artifacts/upload`（multipart 上传文件创建制品） |
| 镜像管理 | `GET/POST /projects/:id/images`、`DELETE /images/:id` |
| 配置中心 | `GET/POST /configs`、`PUT/DELETE /configs/:id`、`GET /configs/:id/reveal` |
| 监控告警 | `GET /monitor/dashboard`、`GET /monitor/resources`、`GET /monitor/health`、告警规则与记录接口 |

Swagger：Handler 已按 swaggo 规范添加注解，可在 `backend` 目录执行
`swag init -g cmd/server/main.go -o docs` 生成文档后接入 `gin-swagger` 访问 `/swagger/index.html`。

---

## 六、关键实现说明

- **认证与权限**：JWT（access + refresh），响应携带权限编码与动态菜单；中间件按
  `RequirePerm("pipeline:run")` 做接口级 RBAC 校验；前端路由守卫同步做权限过滤。
- **项目内导航**：流水线、部署管理、配置中心、监控看板、告警中心均以项目为上下文，
  不再作为侧边栏一级菜单，而是进入「项目管理 → 项目详情」后的一级标签页；
  概览、成员、环境收拢在「基础信息」标签内的二级标签中。部署管理内再分
  「镜像管理」（登记/查询/删除项目镜像）与「容器部署」（部署记录、审批与回滚）两个二级标签。
- **流水线执行器**：阶段串行、阶段内任务可并发；支持 shell、git clone、Docker 构建、
  制品归档；命令在独立工作目录执行，stdout/stderr 逐行采集。
- **日志实时推送**：执行器通过 WebSocket Hub 按 runID 广播日志，同时批量落库；
  页面刷新后 WebSocket 会回放历史日志，支持搜索、自动滚动与下载。
- **异步队列**：启用 Redis 时使用 Asynq 投递构建任务，否则使用进程内协程池，
  保证本地无 Redis 也能跑通闭环。
- **部署与回滚**：生产环境部署进入待审批状态，审批后异步执行；部署执行通过
  `Deployer` 接口抽象（默认 mock，可替换 Docker/K8s 实现）；回滚会基于最近成功版本
  创建新的部署记录。
- **安全**：bcrypt 密码哈希、配置值 AES-256-GCM 加密、GORM 参数化查询防注入、
  基于 IP 的令牌桶限流。
- **制品上传**：制品仓库支持「登记制品」（手工填写路径与大小）与「创建制品」
  （上传文件，单个不超过 200MB）；文件保存至 `workspace/artifacts/project-<id>/`，
  服务端流式写入并计算 SHA-256 校验和，便于后续追溯与部署校验。

---

## 七、验证命令

```bash
# 后端单元测试（认证/权限、JWT）
cd backend && go test ./...

# 前端类型检查与构建
cd frontend && npm run type-check && npm run build
```

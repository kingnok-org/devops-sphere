// Package router 注册全部 HTTP / WebSocket 路由。
package router

import (
	"github.com/gin-gonic/gin"

	"devops-sphere/backend/internal/config"
	"devops-sphere/backend/internal/extension"
	"devops-sphere/backend/internal/handler"
	"devops-sphere/backend/internal/middleware"
	"devops-sphere/backend/internal/repository"
	"devops-sphere/backend/internal/service"
	"devops-sphere/backend/pkg/errs"
	"devops-sphere/backend/pkg/jwt"
	"devops-sphere/backend/pkg/response"
	"devops-sphere/backend/pkg/ws"
)

// Deps 路由依赖
type Deps struct {
	Config     *config.Config
	JWT        *jwt.Manager
	Repo       *repository.Repository
	Auth       *service.AuthService
	User       *service.UserService
	Project    *service.ProjectService
	Pipeline   *service.PipelineService
	Deployment *service.DeploymentService
	Artifact   *service.ArtifactService
	ConfigItem *service.ConfigService
	Monitor    *service.MonitorService
	Image      *service.ImageService
	Hub        *ws.Hub
	// Ext 扩展能力：中间件、权限点与路由，默认零值
	Ext extension.Extension
}

// New 构建 Gin 引擎并注册路由
func New(deps Deps) *gin.Engine {
	gin.SetMode(deps.Config.Server.Mode)
	engine := gin.New()
	engine.Use(
		middleware.Recovery(),
		middleware.RequestLogger(),
		middleware.CORS(deps.Config.Server.CorsOrigins),
		middleware.RateLimit(50, 100),
	)
	engine.NoRoute(func(c *gin.Context) {
		response.Fail(c, errs.NotFound("接口不存在"))
	})

	authH := handler.NewAuthHandler(deps.Auth)
	userH := handler.NewUserHandler(deps.User)
	projectH := handler.NewProjectHandler(deps.Project)
	pipelineH := handler.NewPipelineHandler(deps.Pipeline, deps.Hub)
	deployH := handler.NewDeploymentHandler(deps.Deployment)
	artifactH := handler.NewArtifactHandler(deps.Artifact)
	configH := handler.NewConfigHandler(deps.ConfigItem)
	monitorH := handler.NewMonitorHandler(deps.Monitor)
	imageH := handler.NewImageHandler(deps.Image)

	perm := func(codes ...string) gin.HandlerFunc {
		return middleware.RequirePerm(deps.Repo, codes...)
	}

	api := engine.Group("/api/v1")
	api.GET("/health", monitorH.Health)
	api.POST("/auth/register", authH.Register)
	api.POST("/auth/login", authH.Login)
	api.POST("/auth/refresh", authH.Refresh)
	// Webhook 触发使用流水线令牌鉴权，不限流以外不做 JWT 校验
	api.POST("/webhook/pipelines/:id", middleware.RateLimit(5, 10), pipelineH.Webhook)

	// WebSocket 日志流：token 通过 query 传递
	api.GET("/ws/runs/:id", middleware.Auth(deps.JWT), pipelineH.StreamLogs)

	// 已登录业务路由：可追加扩展中间件
	authHandlers := []gin.HandlerFunc{middleware.Auth(deps.JWT)}
	authHandlers = append(authHandlers, deps.Ext.Middlewares...)
	authorized := api.Group("", authHandlers...)
	{
		authorized.GET("/auth/profile", authH.Profile)
		authorized.PUT("/auth/password", authH.ChangePassword)

		// 用户与角色
		authorized.GET("/users", perm("user:list"), userH.List)
		authorized.POST("/users", perm("user:create"), userH.Create)
		authorized.PUT("/users/:id", perm("user:update"), userH.Update)
		authorized.DELETE("/users/:id", perm("user:delete"), userH.Delete)
		authorized.POST("/users/:id/roles", perm("user:update"), userH.AssignRoles)
		authorized.GET("/roles", perm("role:list"), userH.Roles)
		authorized.POST("/roles", perm("role:create"), userH.CreateRole)
		authorized.PUT("/roles/:id", perm("role:update"), userH.UpdateRole)
		authorized.DELETE("/roles/:id", perm("role:delete"), userH.DeleteRole)
		authorized.GET("/permissions", perm("role:list"), userH.Permissions)

		// 项目与环境
		authorized.GET("/projects", perm("project:list"), projectH.List)
		authorized.POST("/projects", perm("project:create"), projectH.Create)
		authorized.GET("/projects/:id", perm("project:list"), projectH.Get)
		authorized.PUT("/projects/:id", perm("project:update"), projectH.Update)
		authorized.DELETE("/projects/:id", perm("project:delete"), projectH.Delete)
		authorized.POST("/projects/:id/members", perm("project:member"), projectH.AddMember)
		authorized.DELETE("/projects/:id/members/:userId", perm("project:member"), projectH.RemoveMember)
		authorized.POST("/projects/:id/environments", perm("project:update"), projectH.CreateEnvironment)
		authorized.PUT("/environments/:id", perm("project:update"), projectH.UpdateEnvironment)
		authorized.DELETE("/environments/:id", perm("project:update"), projectH.DeleteEnvironment)

		// 流水线
		authorized.GET("/projects/:id/pipelines", perm("pipeline:list"), pipelineH.List)
		authorized.POST("/projects/:id/pipelines", perm("pipeline:create"), pipelineH.Create)
		authorized.GET("/pipelines", perm("pipeline:list"), pipelineH.List)
		authorized.GET("/pipelines/:id", perm("pipeline:list"), pipelineH.Get)
		authorized.PUT("/pipelines/:id", perm("pipeline:update"), pipelineH.Update)
		authorized.DELETE("/pipelines/:id", perm("pipeline:delete"), pipelineH.Delete)
		authorized.POST("/pipelines/:id/run", perm("pipeline:run"), pipelineH.Run)
		authorized.GET("/pipelines/:id/runs", perm("pipeline:list"), pipelineH.Runs)
		authorized.GET("/runs", perm("pipeline:list"), pipelineH.Runs)
		authorized.GET("/runs/:id", perm("pipeline:list"), pipelineH.GetRun)
		authorized.POST("/runs/:id/cancel", perm("pipeline:run"), pipelineH.CancelRun)
		authorized.GET("/runs/:id/logs", perm("pipeline:list"), pipelineH.Logs)

		// 部署与制品
		authorized.GET("/deployments", perm("deployment:list"), deployH.List)
		authorized.GET("/deployments/:id", perm("deployment:list"), deployH.Get)
		authorized.POST("/deployments", perm("deployment:create"), deployH.Create)
		authorized.POST("/deployments/:id/approve", perm("deployment:approve"), deployH.Approve)
		authorized.POST("/deployments/:id/rollback", perm("deployment:rollback"), deployH.Rollback)
		authorized.GET("/artifacts", perm("artifact:list"), artifactH.List)
		authorized.POST("/artifacts", perm("artifact:create"), artifactH.Create)
		authorized.POST("/artifacts/upload", perm("artifact:create"), artifactH.Upload)

		// 镜像管理（部署管理 → 镜像管理）
		authorized.GET("/projects/:id/images", perm("image:list"), imageH.List)
		authorized.POST("/projects/:id/images", perm("image:create"), imageH.Create)
		authorized.DELETE("/images/:id", perm("image:delete"), imageH.Delete)

		// 配置中心
		authorized.GET("/configs", perm("config:list"), configH.List)
		authorized.POST("/configs", perm("config:update"), configH.Create)
		authorized.PUT("/configs/:id", perm("config:update"), configH.Update)
		authorized.DELETE("/configs/:id", perm("config:update"), configH.Delete)
		authorized.GET("/configs/:id/reveal", perm("config:list"), configH.Reveal)

		// 监控与告警
		authorized.GET("/monitor/dashboard", perm("monitor:view"), monitorH.Dashboard)
		authorized.GET("/monitor/resources", perm("monitor:view"), monitorH.Resources)
		authorized.GET("/monitor/health", perm("monitor:view"), monitorH.Health)
		authorized.GET("/alert-rules", perm("alert:list"), monitorH.AlertRules)
		authorized.POST("/alert-rules", perm("alert:update"), monitorH.CreateAlertRule)
		authorized.PUT("/alert-rules/:id", perm("alert:update"), monitorH.UpdateAlertRule)
		authorized.DELETE("/alert-rules/:id", perm("alert:update"), monitorH.DeleteAlertRule)
		authorized.GET("/alert-records", perm("alert:list"), monitorH.AlertRecords)
	}

	// 扩展路由：由已注册的扩展模块提供
	if deps.Ext.RegisterRoutes != nil {
		deps.Ext.RegisterRoutes(api, authorized, perm)
	}

	return engine
}

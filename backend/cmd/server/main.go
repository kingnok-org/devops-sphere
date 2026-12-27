// DevOps 平台后端入口
package main

import (
	"context"
	"errors"
	"flag"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"devops-sphere/backend/internal/bootstrap"
	"devops-sphere/backend/internal/config"
	"devops-sphere/backend/internal/extension"
	"devops-sphere/backend/internal/repository"
	"devops-sphere/backend/internal/router"
	"devops-sphere/backend/internal/service"
	"devops-sphere/backend/pkg/crypto"
	"devops-sphere/backend/pkg/jwt"
	"devops-sphere/backend/pkg/ws"
)

func main() {
	configPath := flag.String("config", "", "配置文件路径，默认 configs/config.yaml")
	flag.Parse()

	cfg, err := config.Load(*configPath)
	if err != nil {
		slog.Error("加载配置失败", "error", err)
		os.Exit(1)
	}
	setupLogger(cfg.Log.Level)

	// 数据库连接
	db, err := repository.Open(cfg)
	if err != nil {
		slog.Error("数据库连接失败", "error", err)
		os.Exit(1)
	}
	repo := repository.New(db)

	cipher, err := crypto.NewCipher(cfg.Security.AESKey)
	if err != nil {
		slog.Error("初始化 AES 加密器失败", "error", err)
		os.Exit(1)
	}
	jwtMgr := jwt.New(cfg.JWT.Secret, cfg.JWT.AccessTTL, cfg.JWT.RefreshTTL, cfg.JWT.Issuer)
	hub := ws.NewHub()

	// 扩展装配：未启用扩展时为零值
	ext := extension.Build(repo, cipher, jwtMgr)

	// 表结构同步：核心模型 + 扩展模型
	if err := repository.AutoMigrate(db); err != nil {
		slog.Error("数据库表结构同步失败", "error", err)
		os.Exit(1)
	}
	if err := ext.Migrate(db); err != nil {
		slog.Error("扩展表结构同步失败", "error", err)
		os.Exit(1)
	}

	// 初始化权限、角色、管理员与演示数据（含扩展权限点与角色授权）
	if err := bootstrap.Seed(repo, ext.PermissionDefs, ext.RoleGrants); err != nil {
		slog.Error("初始化基础数据失败", "error", err)
		os.Exit(1)
	}

	if err := os.MkdirAll(filepath.Clean(cfg.Workspace.Root), 0o755); err != nil {
		slog.Error("创建流水线工作目录失败", "error", err)
		os.Exit(1)
	}

	// 业务服务
	authSvc := service.NewAuthService(repo, jwtMgr, cfg)
	userSvc := service.NewUserService(repo)
	projectSvc := service.NewProjectService(repo)
	runner := service.NewRunner(repo, hub, cfg.Workspace.Root, cfg)
	pipelineSvc := service.NewPipelineService(repo, runner)
	artifactSvc := service.NewArtifactService(repo, cfg.Workspace.Root)
	deploymentSvc := service.NewDeploymentService(repo, nil)
	configSvc := service.NewConfigService(repo, cipher)
	monitorSvc := service.NewMonitorService(repo)
	imageSvc := service.NewImageService(repo)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// 启动构建执行器与告警评估器
	runner.Start(ctx, 4)
	go monitorSvc.StartEvaluator(ctx, 30*time.Second)

	engine := router.New(router.Deps{
		Config:     cfg,
		JWT:        jwtMgr,
		Repo:       repo,
		Auth:       authSvc,
		User:       userSvc,
		Project:    projectSvc,
		Pipeline:   pipelineSvc,
		Deployment: deploymentSvc,
		Artifact:   artifactSvc,
		ConfigItem: configSvc,
		Monitor:    monitorSvc,
		Image:      imageSvc,
		Hub:        hub,
		Ext:        ext,
	})

	server := &http.Server{
		Addr:              cfg.Server.Addr,
		Handler:           engine,
		ReadHeaderTimeout: 10 * time.Second,
	}
	go func() {
		slog.Info("DevOps 平台服务已启动",
			"addr", cfg.Server.Addr,
			"mode", cfg.Server.Mode,
			"database", cfg.Database.Driver,
			"redisQueue", cfg.Redis.Enabled,
		)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("HTTP 服务异常退出", "error", err)
			stop()
		}
	}()

	<-ctx.Done()
	slog.Info("收到退出信号，正在关闭服务...")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		slog.Error("服务关闭失败", "error", err)
	}
	slog.Info("服务已退出")
}

// setupLogger 初始化结构化日志
func setupLogger(level string) {
	var lv slog.Level
	switch level {
	case "debug":
		lv = slog.LevelDebug
	case "warn":
		lv = slog.LevelWarn
	case "error":
		lv = slog.LevelError
	default:
		lv = slog.LevelInfo
	}
	handler := slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: lv})
	slog.SetDefault(slog.New(handler))
}

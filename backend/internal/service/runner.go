package service

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/hibiken/asynq"

	"devops-sphere/backend/internal/config"
	"devops-sphere/backend/internal/model"
	"devops-sphere/backend/internal/repository"
	"devops-sphere/backend/pkg/ws"
)

// 构建任务在 Asynq 中的任务名
const taskPipelineRun = "pipeline:run"

// Runner 本地构建执行器：按阶段串行、阶段内任务可并发，日志实时推送到 WebSocket
type Runner struct {
	repo        *repository.Repository
	hub         *ws.Hub
	cfg         *config.Config
	workRoot    string
	queue       chan uint
	cancels     sync.Map // runID -> context.CancelFunc
	asynqClient *asynq.Client
}

// NewRunner 创建执行器；配置启用 Redis 时使用 Asynq 异步队列
func NewRunner(repo *repository.Repository, hub *ws.Hub, workRoot string, cfg *config.Config) *Runner {
	return &Runner{repo: repo, hub: hub, cfg: cfg, workRoot: workRoot, queue: make(chan uint, 256)}
}

// Start 启动工作协程池（Redis 启用时同时启动 Asynq 消费者）
func (r *Runner) Start(ctx context.Context, workers int) {
	if workers <= 0 {
		workers = 2
	}
	for i := 0; i < workers; i++ {
		go r.worker(ctx)
	}
	if r.cfg != nil && r.cfg.Redis.Enabled {
		opt := asynq.RedisClientOpt{
			Addr: r.cfg.Redis.Addr, Password: r.cfg.Redis.Password, DB: r.cfg.Redis.DB,
		}
		server := asynq.NewServer(opt, asynq.Config{Concurrency: workers})
		mux := asynq.NewServeMux()
		mux.HandleFunc(taskPipelineRun, func(taskCtx context.Context, task *asynq.Task) error {
			var payload struct {
				RunID uint `json:"runId"`
			}
			if err := json.Unmarshal(task.Payload(), &payload); err != nil {
				return err
			}
			r.execute(taskCtx, payload.RunID)
			return nil
		})
		r.asynqClient = asynq.NewClient(opt)
		go func() {
			if err := server.Run(mux); err != nil {
				slog.Error("Asynq 消费者退出", "error", err)
			}
		}()
		slog.Info("Asynq 异步队列已启用", "addr", r.cfg.Redis.Addr)
	}
	slog.Info("流水线执行器已启动", "workers", workers, "workRoot", r.workRoot)
}

// Enqueue 入队构建任务
func (r *Runner) Enqueue(runID uint) {
	if r.asynqClient != nil {
		payload, _ := json.Marshal(map[string]uint{"runId": runID})
		if _, err := r.asynqClient.Enqueue(asynq.NewTask(taskPipelineRun, payload)); err == nil {
			return
		} else {
			slog.Warn("Asynq 入队失败，回退到本地队列", "error", err)
		}
	}
	go func() { r.queue <- runID }()
}

// Cancel 取消执行中的构建
func (r *Runner) Cancel(runID uint) bool {
	if v, ok := r.cancels.Load(runID); ok {
		if cancel, ok := v.(context.CancelFunc); ok {
			cancel()
			return true
		}
	}
	return false
}

func (r *Runner) worker(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case runID := <-r.queue:
			r.execute(ctx, runID)
		}
	}
}

// execute 执行一次完整构建
func (r *Runner) execute(parent context.Context, runID uint) {
	run, err := r.repo.FindRun(runID)
	if err != nil {
		slog.Error("构建记录不存在", "runId", runID, "error", err)
		return
	}
	pipeline, err := r.repo.FindPipeline(run.PipelineID)
	if err != nil {
		logger := newRunLogger(r.repo, r.hub, runID)
		defer logger.Close()
		logger.Log("", "", "system", "流水线配置不存在，构建终止")
		r.finish(run, logger, model.RunStatusFailed)
		return
	}

	ctx, cancel := context.WithCancel(parent)
	r.cancels.Store(runID, cancel)
	defer func() {
		cancel()
		r.cancels.Delete(runID)
	}()

	logger := newRunLogger(r.repo, r.hub, runID)
	defer logger.Close()

	startedAt := time.Now()
	run.Status = model.RunStatusRunning
	run.StartedAt = &startedAt
	if err := r.repo.SaveRun(run); err != nil {
		slog.Error("更新构建状态失败", "runId", runID, "error", err)
	}
	logger.Publish(ws.Message{Type: "status", Status: model.RunStatusRunning})
	logger.Log("", "", "system", fmt.Sprintf("===== 流水线「%s」开始构建 #%d =====", pipeline.Name, run.Number))

	runDir := filepath.Join(r.workRoot, "run-"+strconv.Itoa(int(run.ID)))
	if err := os.MkdirAll(runDir, 0o755); err != nil {
		logger.Log("", "", "system", "创建工作目录失败: "+err.Error())
		r.finish(run, logger, model.RunStatusFailed)
		return
	}

	failed := false
	for _, stage := range pipeline.Stages {
		if ctx.Err() != nil {
			break
		}
		logger.Publish(ws.Message{Type: "stage", Stage: stage.Name, Status: model.RunStatusRunning})
		logger.Log(stage.Name, "", "system", fmt.Sprintf("----- 阶段「%s」开始 -----", stage.Name))

		var stageErr error
		if stage.Parallel {
			stageErr = r.runParallel(ctx, logger, run, pipeline, stage, runDir)
		} else {
			for _, task := range stage.Tasks {
				if err := r.runTask(ctx, logger, run, pipeline, stage.Name, task, runDir); err != nil {
					if task.AllowFailure {
						logger.Log(stage.Name, task.Name, "system", "任务失败但已配置忽略失败: "+err.Error())
						continue
					}
					stageErr = err
					break
				}
			}
		}

		if stageErr != nil {
			logger.Log(stage.Name, "", "system", fmt.Sprintf("----- 阶段「%s」失败: %s -----", stage.Name, stageErr.Error()))
			logger.Publish(ws.Message{Type: "stage", Stage: stage.Name, Status: model.RunStatusFailed})
			failed = true
			break
		}
		logger.Log(stage.Name, "", "system", fmt.Sprintf("----- 阶段「%s」完成 -----", stage.Name))
		logger.Publish(ws.Message{Type: "stage", Stage: stage.Name, Status: model.RunStatusSuccess})
	}

	status := model.RunStatusSuccess
	if failed {
		status = model.RunStatusFailed
	}
	if ctx.Err() != nil && !failed {
		status = model.RunStatusCanceled
	}
	r.finish(run, logger, status)
}

// finish 收尾：写入最终状态、耗时并广播
func (r *Runner) finish(run *model.PipelineRun, logger *runLogger, status string) {
	now := time.Now()
	run.Status = status
	run.FinishedAt = &now
	if run.StartedAt != nil {
		run.DurationMs = now.Sub(*run.StartedAt).Milliseconds()
	}
	logger.Log("", "", "system", fmt.Sprintf("===== 构建结束，状态: %s，耗时: %s =====", status, time.Duration(run.DurationMs)*time.Millisecond))
	if err := r.repo.SaveRun(run); err != nil {
		slog.Error("保存构建结果失败", "runId", run.ID, "error", err)
	}
	logger.Publish(ws.Message{Type: "status", Status: status})
}

// runParallel 并发执行阶段内的所有任务
func (r *Runner) runParallel(ctx context.Context, logger *runLogger, run *model.PipelineRun,
	pipeline *model.Pipeline, stage model.PipelineStage, runDir string) error {
	var (
		wg       sync.WaitGroup
		errMu    sync.Mutex
		firstErr error
	)
	stageCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	for _, task := range stage.Tasks {
		task := task
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := r.runTask(stageCtx, logger, run, pipeline, stage.Name, task, runDir); err != nil {
				if task.AllowFailure {
					logger.Log(stage.Name, task.Name, "system", "任务失败但已配置忽略失败: "+err.Error())
					return
				}
				errMu.Lock()
				if firstErr == nil {
					firstErr = err
					cancel()
				}
				errMu.Unlock()
			}
		}()
	}
	wg.Wait()
	return firstErr
}

// runTask 执行单个任务
func (r *Runner) runTask(ctx context.Context, logger *runLogger, run *model.PipelineRun,
	pipeline *model.Pipeline, stageName string, task model.PipelineTask, runDir string) error {
	workDir := runDir
	if task.WorkDir != "" {
		workDir = filepath.Join(runDir, filepath.Clean(task.WorkDir))
	}
	if err := os.MkdirAll(workDir, 0o755); err != nil {
		return fmt.Errorf("创建工作目录失败: %w", err)
	}

	logger.Log(stageName, task.Name, "system", fmt.Sprintf(">>> 执行任务「%s」[%s]", task.Name, task.Type))
	if ctx.Err() != nil {
		return ctx.Err()
	}

	switch task.Type {
	case model.TaskArtifactUpload:
		return r.uploadArtifact(logger, run, pipeline, stageName, task, workDir)
	case model.TaskGitClone:
		command := task.Command
		if !strings.Contains(command, "git clone") {
			command = "git clone " + command + " " + filepath.Join(workDir, "repo")
		}
		return r.runCommand(ctx, logger, run, stageName, task.Name, workDir, command)
	case model.TaskDockerBuild:
		image := task.Image
		if image == "" {
			image = fmt.Sprintf("%s:%d", pipeline.Name, run.Number)
		}
		command := task.Command
		if command == "" {
			command = "docker build -t " + image + " ."
		}
		return r.runCommand(ctx, logger, run, stageName, task.Name, workDir, command)
	default:
		return r.runCommand(ctx, logger, run, stageName, task.Name, workDir, task.Command)
	}
}

// uploadArtifact 制品上传：本地场景下登记工作目录产物信息
func (r *Runner) uploadArtifact(logger *runLogger, run *model.PipelineRun, pipeline *model.Pipeline,
	stageName string, task model.PipelineTask, workDir string) error {
	var size int64
	_ = filepath.Walk(workDir, func(_ string, info os.FileInfo, err error) error {
		if err == nil && info != nil && !info.IsDir() {
			size += info.Size()
		}
		return nil
	})
	artifact := &model.Artifact{
		ProjectID:     run.ProjectID,
		PipelineRunID: run.ID,
		Name:          pipeline.Name,
		Version:       fmt.Sprintf("v%d", run.Number),
		FilePath:      workDir,
		Size:          size,
		CreatedBy:     run.TriggeredBy,
	}
	if err := r.repo.CreateArtifact(artifact); err != nil {
		return fmt.Errorf("登记制品失败: %w", err)
	}
	logger.Log(stageName, task.Name, "stdout",
		fmt.Sprintf("制品已登记: %s %s，大小 %d bytes", artifact.Name, artifact.Version, artifact.Size))
	return nil
}

// runCommand 执行 Shell 命令并流式输出日志
func (r *Runner) runCommand(ctx context.Context, logger *runLogger, run *model.PipelineRun,
	stageName, taskName, dir, command string) error {
	var cmd *exec.Cmd
	if runtime.GOOS == "windows" {
		cmd = exec.CommandContext(ctx, "cmd", "/C", command)
	} else {
		cmd = exec.CommandContext(ctx, "sh", "-c", command)
	}
	cmd.Dir = dir
	cmd.Env = append(os.Environ(),
		fmt.Sprintf("DEVOPS_RUN_ID=%d", run.ID),
		fmt.Sprintf("DEVOPS_PROJECT_ID=%d", run.ProjectID),
		fmt.Sprintf("DEVOPS_BUILD_NUMBER=%d", run.Number),
	)

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		return err
	}
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("启动命令失败: %w", err)
	}

	var wg sync.WaitGroup
	stream := func(reader io.Reader, name string) {
		defer wg.Done()
		scanner := bufio.NewScanner(reader)
		scanner.Buffer(make([]byte, 64*1024), 1024*1024)
		for scanner.Scan() {
			logger.Log(stageName, taskName, name, scanner.Text())
		}
	}
	wg.Add(2)
	go stream(stdout, "stdout")
	go stream(stderr, "stderr")

	err = cmd.Wait()
	wg.Wait()
	if err != nil {
		return err
	}
	return nil
}

// runLogger 构建日志记录器：批量落库 + 实时推送
type runLogger struct {
	repo  *repository.Repository
	hub   *ws.Hub
	runID uint
	mu    sync.Mutex
	buf   []model.BuildLog
	stop  chan struct{}
	once  sync.Once
}

func newRunLogger(repo *repository.Repository, hub *ws.Hub, runID uint) *runLogger {
	l := &runLogger{repo: repo, hub: hub, runID: runID, stop: make(chan struct{})}
	go l.loop()
	return l
}

func (l *runLogger) loop() {
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			l.Flush()
		case <-l.stop:
			return
		}
	}
}

// Log 写入一行日志
func (l *runLogger) Log(stage, task, stream, content string) {
	content = strings.TrimRight(content, "\r\n")
	if strings.TrimSpace(content) == "" {
		return
	}
	l.Publish(ws.Message{Type: "log", Stage: stage, Task: task, Stream: stream, Content: content})

	l.mu.Lock()
	l.buf = append(l.buf, model.BuildLog{
		RunID: l.runID, Stage: stage, Task: task, Stream: stream, Content: content,
	})
	if len(l.buf) >= 20 {
		l.flushLocked()
	}
	l.mu.Unlock()
}

// Publish 推送非日志类消息
func (l *runLogger) Publish(msg ws.Message) {
	msg.RunID = l.runID
	if msg.Timestamp == 0 {
		msg.Timestamp = time.Now().UnixMilli()
	}
	payload, err := json.Marshal(msg)
	if err != nil {
		return
	}
	l.hub.Publish(l.runID, payload)
}

// Flush 强制落库
func (l *runLogger) Flush() {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.flushLocked()
}

func (l *runLogger) flushLocked() {
	if len(l.buf) == 0 {
		return
	}
	logs := l.buf
	l.buf = nil
	if err := l.repo.AppendLogs(logs); err != nil {
		slog.Error("写入构建日志失败", "runId", l.runID, "error", err)
	}
}

// Close 停止定时器并落库
func (l *runLogger) Close() {
	l.once.Do(func() {
		close(l.stop)
		l.Flush()
	})
}

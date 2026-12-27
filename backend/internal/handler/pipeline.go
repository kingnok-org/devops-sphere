package handler

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"

	"devops-sphere/backend/internal/model"
	"devops-sphere/backend/internal/repository"
	"devops-sphere/backend/internal/service"
	"devops-sphere/backend/pkg/errs"
	"devops-sphere/backend/pkg/response"
	"devops-sphere/backend/pkg/ws"
)

// PipelineHandler 流水线接口
type PipelineHandler struct {
	svc *service.PipelineService
	hub *ws.Hub
}

// NewPipelineHandler 创建流水线 Handler
func NewPipelineHandler(svc *service.PipelineService, hub *ws.Hub) *PipelineHandler {
	return &PipelineHandler{svc: svc, hub: hub}
}

// List 流水线列表
func (h *PipelineHandler) List(c *gin.Context) {
	projectID := queryUint(c, "projectId")
	if id, err := paramID(c, "id"); err == nil {
		projectID = id
	}
	list, err := h.svc.List(projectID)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, list)
}

type pipelineReq struct {
	Name        string     `json:"name" binding:"required"`
	Description string     `json:"description"`
	TriggerType string     `json:"triggerType"`
	CronExpr    string     `json:"cronExpr"`
	Enabled     *bool      `json:"enabled"`
	Stages      []stageReq `json:"stages"`
}

type stageReq struct {
	Name     string    `json:"name"`
	Parallel bool      `json:"parallel"`
	Tasks    []taskReq `json:"tasks"`
}

type taskReq struct {
	Name         string `json:"name"`
	Type         string `json:"type"`
	Command      string `json:"command"`
	WorkDir      string `json:"workDir"`
	Image        string `json:"image"`
	AllowFailure bool   `json:"allowFailure"`
}

func (r pipelineReq) toInput() service.PipelineInput {
	stages := make([]service.PipelineStageInput, 0, len(r.Stages))
	for _, stage := range r.Stages {
		tasks := make([]service.PipelineTaskInput, 0, len(stage.Tasks))
		for _, task := range stage.Tasks {
			tasks = append(tasks, service.PipelineTaskInput{
				Name: task.Name, Type: task.Type, Command: task.Command,
				WorkDir: task.WorkDir, Image: task.Image, AllowFailure: task.AllowFailure,
			})
		}
		stages = append(stages, service.PipelineStageInput{Name: stage.Name, Parallel: stage.Parallel, Tasks: tasks})
	}
	return service.PipelineInput{
		Name: r.Name, Description: r.Description, TriggerType: r.TriggerType,
		CronExpr: r.CronExpr, Enabled: r.Enabled, Stages: stages,
	}
}

// Create 创建流水线
func (h *PipelineHandler) Create(c *gin.Context) {
	projectID, err := paramID(c, "id")
	if err != nil {
		response.Fail(c, err)
		return
	}
	var req pipelineReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, errs.BadRequest("参数校验失败: "+err.Error()))
		return
	}
	pipeline, err := h.svc.Create(projectID, req.toInput())
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, pipeline)
}

// Get 流水线详情
func (h *PipelineHandler) Get(c *gin.Context) {
	id, err := paramID(c, "id")
	if err != nil {
		response.Fail(c, err)
		return
	}
	pipeline, err := h.svc.Get(id)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, pipeline)
}

// Update 更新流水线
func (h *PipelineHandler) Update(c *gin.Context) {
	id, err := paramID(c, "id")
	if err != nil {
		response.Fail(c, err)
		return
	}
	var req pipelineReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, errs.BadRequest("参数校验失败"))
		return
	}
	if err := h.svc.Update(id, req.toInput()); err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, gin.H{"updated": true})
}

// Delete 删除流水线
func (h *PipelineHandler) Delete(c *gin.Context) {
	id, err := paramID(c, "id")
	if err != nil {
		response.Fail(c, err)
		return
	}
	if err := h.svc.Delete(id); err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, gin.H{"deleted": true})
}

type runReq struct {
	Branch string `json:"branch"`
	Commit string `json:"commit"`
}

// Run 手动触发构建
// @Summary 触发流水线构建，日志通过 /api/v1/ws/runs/{id} 实时推送
// @Tags 流水线
// @Accept json
// @Produce json
// @Success 200 {object} response.Body
// @Router /api/v1/pipelines/{id}/run [post]
func (h *PipelineHandler) Run(c *gin.Context) {
	id, err := paramID(c, "id")
	if err != nil {
		response.Fail(c, err)
		return
	}
	var req runReq
	_ = c.ShouldBindJSON(&req)
	run, err := h.svc.Trigger(id, service.TriggerInput{
		TriggerType: model.TriggerManual,
		TriggeredBy: currentUsername(c),
		Branch:      req.Branch,
		Commit:      req.Commit,
	})
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, run)
}

// Webhook Git push 触发构建
func (h *PipelineHandler) Webhook(c *gin.Context) {
	id, err := paramID(c, "id")
	if err != nil {
		response.Fail(c, err)
		return
	}
	run, err := h.svc.TriggerWebhook(id, c.Query("token"), c.Query("branch"), c.Query("commit"))
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, run)
}

// Runs 构建历史
func (h *PipelineHandler) Runs(c *gin.Context) {
	page, size := pageQuery(c)
	filter := repository.RunFilter{
		ProjectID:  queryUint(c, "projectId"),
		PipelineID: queryUint(c, "pipelineId"),
		Status:     c.Query("status"),
		Page:       page,
		Size:       size,
	}
	if id, err := paramID(c, "id"); err == nil && filter.PipelineID == 0 {
		filter.PipelineID = id
	}
	runs, total, err := h.svc.ListRuns(filter)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OKPage(c, runs, response.Page{Total: total, Page: page, PageSize: size})
}

// GetRun 构建详情
func (h *PipelineHandler) GetRun(c *gin.Context) {
	id, err := paramID(c, "id")
	if err != nil {
		response.Fail(c, err)
		return
	}
	run, err := h.svc.GetRun(id)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, run)
}

// CancelRun 取消构建
func (h *PipelineHandler) CancelRun(c *gin.Context) {
	id, err := paramID(c, "id")
	if err != nil {
		response.Fail(c, err)
		return
	}
	if err := h.svc.CancelRun(id); err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, gin.H{"canceled": true})
}

// Logs 拉取构建日志（HTTP 兜底，增量拉取）
func (h *PipelineHandler) Logs(c *gin.Context) {
	id, err := paramID(c, "id")
	if err != nil {
		response.Fail(c, err)
		return
	}
	logs, err := h.svc.ListLogs(id, queryUint(c, "afterId"))
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, logs)
}

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	// Token 已在中间件校验，这里放开 Origin 方便前端开发环境连接
	CheckOrigin: func(_ *http.Request) bool { return true },
}

// StreamLogs WebSocket 实时推送构建日志
func (h *PipelineHandler) StreamLogs(c *gin.Context) {
	runID, err := paramID(c, "id")
	if err != nil {
		response.Fail(c, err)
		return
	}
	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		slog.Warn("WebSocket 升级失败", "error", err)
		return
	}
	defer conn.Close()

	messages, unsubscribe := h.hub.Subscribe(runID)
	defer unsubscribe()

	// 先回放历史日志，保证刷新页面后仍可看到完整输出
	if logs, err := h.svc.ListLogs(runID, 0); err == nil {
		for _, item := range logs {
			payload, _ := json.Marshal(ws.Message{
				Type: "log", RunID: runID, Stage: item.Stage, Task: item.Task,
				Stream: item.Stream, Content: item.Content, Timestamp: item.CreatedAt.UnixMilli(),
			})
			if err := conn.WriteMessage(websocket.TextMessage, payload); err != nil {
				return
			}
		}
	}

	// 客户端关闭检测
	done := make(chan struct{})
	go func() {
		defer close(done)
		for {
			if _, _, err := conn.ReadMessage(); err != nil {
				return
			}
		}
	}()

	ping := time.NewTicker(30 * time.Second)
	defer ping.Stop()
	for {
		select {
		case <-done:
			return
		case <-ping.C:
			_ = conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if err := conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		case payload, ok := <-messages:
			if !ok {
				return
			}
			_ = conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if err := conn.WriteMessage(websocket.TextMessage, payload); err != nil {
				return
			}
		}
	}
}

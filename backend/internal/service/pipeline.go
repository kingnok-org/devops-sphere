package service

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"strings"

	"devops-sphere/backend/internal/model"
	"devops-sphere/backend/internal/repository"
	"devops-sphere/backend/pkg/errs"
)

// PipelineService 流水线管理与触发
type PipelineService struct {
	repo   *repository.Repository
	runner *Runner
}

// NewPipelineService 创建流水线服务
func NewPipelineService(repo *repository.Repository, runner *Runner) *PipelineService {
	return &PipelineService{repo: repo, runner: runner}
}

// PipelineTaskInput 任务参数
type PipelineTaskInput struct {
	Name         string
	Type         string
	Command      string
	WorkDir      string
	Image        string
	AllowFailure bool
}

// PipelineStageInput 阶段参数
type PipelineStageInput struct {
	Name     string
	Parallel bool
	Tasks    []PipelineTaskInput
}

// PipelineInput 流水线参数
type PipelineInput struct {
	Name        string
	Description string
	TriggerType string
	CronExpr    string
	Enabled     *bool
	Stages      []PipelineStageInput
}

// List 查询项目下的流水线
func (s *PipelineService) List(projectID uint) ([]model.Pipeline, error) {
	return s.repo.ListPipelines(projectID)
}

// Get 查询流水线详情
func (s *PipelineService) Get(id uint) (*model.Pipeline, error) {
	p, err := s.repo.FindPipeline(id)
	if err != nil {
		return nil, errs.NotFound("流水线不存在")
	}
	return p, nil
}

// Create 创建流水线
func (s *PipelineService) Create(projectID uint, in PipelineInput) (*model.Pipeline, error) {
	if _, err := s.repo.FindProject(projectID); err != nil {
		return nil, errs.NotFound("项目不存在")
	}
	if strings.TrimSpace(in.Name) == "" {
		return nil, errs.BadRequest("流水线名称不能为空")
	}
	stages, err := buildStages(in.Stages)
	if err != nil {
		return nil, err
	}
	enabled := true
	if in.Enabled != nil {
		enabled = *in.Enabled
	}
	pipeline := &model.Pipeline{
		ProjectID:    projectID,
		Name:         in.Name,
		Description:  in.Description,
		TriggerType:  normalizeTrigger(in.TriggerType),
		CronExpr:     in.CronExpr,
		Enabled:      enabled,
		WebhookToken: randomToken(),
		Stages:       stages,
	}
	if err := s.repo.CreatePipeline(pipeline); err != nil {
		return nil, errs.Internal("创建流水线失败", err)
	}
	return s.repo.FindPipeline(pipeline.ID)
}

// Update 更新流水线（阶段与任务整体替换）
func (s *PipelineService) Update(id uint, in PipelineInput) error {
	pipeline, err := s.repo.FindPipeline(id)
	if err != nil {
		return errs.NotFound("流水线不存在")
	}
	stages, err := buildStages(in.Stages)
	if err != nil {
		return err
	}
	if in.Name != "" {
		pipeline.Name = in.Name
	}
	pipeline.Description = in.Description
	pipeline.TriggerType = normalizeTrigger(in.TriggerType)
	pipeline.CronExpr = in.CronExpr
	if in.Enabled != nil {
		pipeline.Enabled = *in.Enabled
	}
	pipeline.Stages = stages
	if err := s.repo.UpdatePipeline(pipeline); err != nil {
		return errs.Internal("更新流水线失败", err)
	}
	return nil
}

// Delete 删除流水线
func (s *PipelineService) Delete(id uint) error {
	if err := s.repo.DeletePipeline(id); err != nil {
		return errs.Internal("删除流水线失败", err)
	}
	return nil
}

// TriggerInput 触发参数
type TriggerInput struct {
	TriggerType string
	TriggeredBy string
	Branch      string
	Commit      string
}

// Trigger 触发一次构建
func (s *PipelineService) Trigger(pipelineID uint, in TriggerInput) (*model.PipelineRun, error) {
	pipeline, err := s.repo.FindPipeline(pipelineID)
	if err != nil {
		return nil, errs.NotFound("流水线不存在")
	}
	if !pipeline.Enabled {
		return nil, errs.BadRequest("流水线已禁用，无法触发")
	}
	number, err := s.repo.NextRunNumber(pipelineID)
	if err != nil {
		return nil, errs.Internal("生成构建序号失败", err)
	}
	run := &model.PipelineRun{
		PipelineID:  pipelineID,
		ProjectID:   pipeline.ProjectID,
		Number:      number,
		Status:      model.RunStatusPending,
		TriggerType: normalizeTrigger(in.TriggerType),
		TriggeredBy: in.TriggeredBy,
		Branch:      defaultString(in.Branch, "main"),
		Commit:      in.Commit,
	}
	if err := s.repo.CreateRun(run); err != nil {
		return nil, errs.Internal("创建构建记录失败", err)
	}
	s.runner.Enqueue(run.ID)
	return run, nil
}

// TriggerWebhook Webhook 触发（Git push）
func (s *PipelineService) TriggerWebhook(pipelineID uint, token, branch, commit string) (*model.PipelineRun, error) {
	pipeline, err := s.repo.FindPipeline(pipelineID)
	if err != nil {
		return nil, errs.NotFound("流水线不存在")
	}
	if token == "" || token != pipeline.WebhookToken {
		return nil, errs.Unauthorized("Webhook 令牌无效")
	}
	return s.Trigger(pipelineID, TriggerInput{
		TriggerType: model.TriggerWebhook,
		TriggeredBy: "webhook",
		Branch:      branch,
		Commit:      commit,
	})
}

// CancelRun 取消构建
func (s *PipelineService) CancelRun(runID uint) error {
	run, err := s.repo.FindRun(runID)
	if err != nil {
		return errs.NotFound("构建记录不存在")
	}
	if run.Status != model.RunStatusRunning && run.Status != model.RunStatusPending {
		return errs.BadRequest("当前状态下无法取消构建")
	}
	s.runner.Cancel(runID)
	return nil
}

// ListRuns 查询构建历史
func (s *PipelineService) ListRuns(filter repository.RunFilter) ([]model.PipelineRun, int64, error) {
	return s.repo.ListRuns(filter)
}

// GetRun 查询构建详情
func (s *PipelineService) GetRun(id uint) (*model.PipelineRun, error) {
	run, err := s.repo.FindRun(id)
	if err != nil {
		return nil, errs.NotFound("构建记录不存在")
	}
	return run, nil
}

// ListLogs 查询构建日志
func (s *PipelineService) ListLogs(runID, afterID uint) ([]model.BuildLog, error) {
	return s.repo.ListLogs(runID, afterID, 2000)
}

// buildStages 校验并转换阶段任务结构
func buildStages(in []PipelineStageInput) ([]model.PipelineStage, error) {
	if len(in) == 0 {
		return nil, errs.BadRequest("至少需要配置一个流水线阶段")
	}
	stages := make([]model.PipelineStage, 0, len(in))
	for i, stageIn := range in {
		if strings.TrimSpace(stageIn.Name) == "" {
			return nil, errs.BadRequest(fmt.Sprintf("第 %d 个阶段名称不能为空", i+1))
		}
		if len(stageIn.Tasks) == 0 {
			return nil, errs.BadRequest(fmt.Sprintf("阶段「%s」至少需要一个任务", stageIn.Name))
		}
		stage := model.PipelineStage{Name: stageIn.Name, Sort: i + 1, Parallel: stageIn.Parallel}
		for j, taskIn := range stageIn.Tasks {
			taskType := taskIn.Type
			if taskType == "" {
				taskType = model.TaskShell
			}
			switch taskType {
			case model.TaskShell, model.TaskGitClone, model.TaskDockerBuild, model.TaskArtifactUpload:
			default:
				return nil, errs.BadRequest("不支持的任务类型: " + taskType)
			}
			if taskType != model.TaskArtifactUpload && strings.TrimSpace(taskIn.Command) == "" {
				return nil, errs.BadRequest(fmt.Sprintf("阶段「%s」的任务「%s」缺少执行命令", stageIn.Name, taskIn.Name))
			}
			name := taskIn.Name
			if strings.TrimSpace(name) == "" {
				name = fmt.Sprintf("任务-%d", j+1)
			}
			stage.Tasks = append(stage.Tasks, model.PipelineTask{
				Name:         name,
				Type:         taskType,
				Command:      taskIn.Command,
				WorkDir:      taskIn.WorkDir,
				Image:        taskIn.Image,
				Sort:         j + 1,
				AllowFailure: taskIn.AllowFailure,
			})
		}
		stages = append(stages, stage)
	}
	return stages, nil
}

func normalizeTrigger(trigger string) string {
	switch trigger {
	case model.TriggerWebhook, model.TriggerCron:
		return trigger
	default:
		return model.TriggerManual
	}
}

func defaultString(value, fallback string) string {
	if strings.TrimSpace(value) == "" {
		return fallback
	}
	return value
}

// randomToken 生成 Webhook 令牌
func randomToken() string {
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		return "devops-webhook-token"
	}
	return hex.EncodeToString(buf)
}

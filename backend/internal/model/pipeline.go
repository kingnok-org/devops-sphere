package model

import "time"

// 流水线触发方式
const (
	TriggerManual  = "manual"
	TriggerWebhook = "webhook"
	TriggerCron    = "cron"
)

// 任务类型
const (
	TaskShell          = "shell"
	TaskGitClone       = "git_clone"
	TaskDockerBuild    = "docker_build"
	TaskArtifactUpload = "artifact_upload"
)

// Pipeline 流水线
type Pipeline struct {
	ID           uint            `gorm:"primaryKey" json:"id"`
	ProjectID    uint            `gorm:"index;not null" json:"projectId"`
	Name         string          `gorm:"size:128;not null" json:"name"`
	Description  string          `gorm:"size:512" json:"description"`
	TriggerType  string          `gorm:"size:16;default:manual" json:"triggerType"`
	CronExpr     string          `gorm:"size:64" json:"cronExpr"`
	WebhookToken string          `gorm:"size:64" json:"webhookToken"`
	Enabled      bool            `gorm:"default:true" json:"enabled"`
	Stages       []PipelineStage `gorm:"foreignKey:PipelineID" json:"stages,omitempty"`
	CreatedAt    time.Time       `json:"createdAt"`
	UpdatedAt    time.Time       `json:"updatedAt"`
}

// TableName 指定表名
func (Pipeline) TableName() string { return "pipelines" }

// PipelineStage 流水线阶段（阶段之间串行执行）
type PipelineStage struct {
	ID         uint           `gorm:"primaryKey" json:"id"`
	PipelineID uint           `gorm:"index;not null" json:"pipelineId"`
	Name       string         `gorm:"size:64;not null" json:"name"`
	Sort       int            `gorm:"default:0" json:"sort"`
	Parallel   bool           `gorm:"default:false" json:"parallel"`
	Tasks      []PipelineTask `gorm:"foreignKey:StageID" json:"tasks,omitempty"`
}

// TableName 指定表名
func (PipelineStage) TableName() string { return "pipeline_stages" }

// PipelineTask 阶段内的任务（同阶段内按 sort 执行，parallel=true 时并发）
type PipelineTask struct {
	ID           uint   `gorm:"primaryKey" json:"id"`
	StageID      uint   `gorm:"index;not null" json:"stageId"`
	Name         string `gorm:"size:64;not null" json:"name"`
	Type         string `gorm:"size:32;default:shell" json:"type"`
	Command      string `gorm:"type:text" json:"command"`
	WorkDir      string `gorm:"size:255" json:"workDir"`
	Image        string `gorm:"size:128" json:"image"`
	Sort         int    `gorm:"default:0" json:"sort"`
	AllowFailure bool   `gorm:"default:false" json:"allowFailure"`
}

// TableName 指定表名
func (PipelineTask) TableName() string { return "pipeline_tasks" }

// 构建状态
const (
	RunStatusPending  = "pending"
	RunStatusRunning  = "running"
	RunStatusSuccess  = "success"
	RunStatusFailed   = "failed"
	RunStatusCanceled = "canceled"
)

// PipelineRun 构建记录
type PipelineRun struct {
	ID          uint       `gorm:"primaryKey" json:"id"`
	PipelineID  uint       `gorm:"index;not null" json:"pipelineId"`
	ProjectID   uint       `gorm:"index;not null" json:"projectId"`
	Number      int        `gorm:"not null" json:"number"`
	Status      string     `gorm:"size:16;default:pending;index" json:"status"`
	TriggerType string     `gorm:"size:16;default:manual" json:"triggerType"`
	TriggeredBy string     `gorm:"size:64" json:"triggeredBy"`
	Branch      string     `gorm:"size:64" json:"branch"`
	Commit      string     `gorm:"size:64" json:"commit"`
	StartedAt   *time.Time `json:"startedAt"`
	FinishedAt  *time.Time `json:"finishedAt"`
	DurationMs  int64      `gorm:"default:0" json:"durationMs"`
	CreatedAt   time.Time  `json:"createdAt"`
	Pipeline    *Pipeline  `gorm:"foreignKey:PipelineID" json:"pipeline,omitempty"`
}

// TableName 指定表名
func (PipelineRun) TableName() string { return "pipeline_runs" }

// BuildLog 构建日志
type BuildLog struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	RunID     uint      `gorm:"index;not null" json:"runId"`
	Stage     string    `gorm:"size:64" json:"stage"`
	Task      string    `gorm:"size:64" json:"task"`
	Stream    string    `gorm:"size:16" json:"stream"`
	Content   string    `gorm:"type:text" json:"content"`
	CreatedAt time.Time `json:"createdAt"`
}

// TableName 指定表名
func (BuildLog) TableName() string { return "build_logs" }

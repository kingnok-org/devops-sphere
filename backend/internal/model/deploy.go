package model

import "time"

// 部署方式
const (
	DeployTypeDocker = "docker"
	DeployTypeK8s    = "k8s"
)

// 部署状态
const (
	DeployStatusPending    = "pending"
	DeployStatusApproved   = "approved"
	DeployStatusDeploying  = "deploying"
	DeployStatusSuccess    = "success"
	DeployStatusFailed     = "failed"
	DeployStatusRolledBack = "rolledback"
)

// Deployment 部署记录
type Deployment struct {
	ID            uint         `gorm:"primaryKey" json:"id"`
	ProjectID     uint         `gorm:"index;not null" json:"projectId"`
	EnvironmentID uint         `gorm:"index;not null" json:"environmentId"`
	PipelineRunID uint         `gorm:"index" json:"pipelineRunId"`
	ArtifactID    uint         `json:"artifactId"`
	Version       string       `gorm:"size:64" json:"version"`
	DeployType    string       `gorm:"size:16;default:docker" json:"deployType"`
	Status        string       `gorm:"size:16;default:pending;index" json:"status"`
	OperatorID    uint         `json:"operatorId"`
	OperatorName  string       `gorm:"size:64" json:"operatorName"`
	ApproverID    uint         `json:"approverId"`
	ApproverName  string       `gorm:"size:64" json:"approverName"`
	ApprovedAt    *time.Time   `json:"approvedAt"`
	RollbackFrom  uint         `json:"rollbackFrom"`
	Remark        string       `gorm:"size:512" json:"remark"`
	CreatedAt     time.Time    `json:"createdAt"`
	UpdatedAt     time.Time    `json:"updatedAt"`
	Project       *Project     `gorm:"foreignKey:ProjectID" json:"project,omitempty"`
	Environment   *Environment `gorm:"foreignKey:EnvironmentID" json:"environment,omitempty"`
}

// TableName 指定表名
func (Deployment) TableName() string { return "deployments" }

// Artifact 制品
type Artifact struct {
	ID            uint      `gorm:"primaryKey" json:"id"`
	ProjectID     uint      `gorm:"index;not null" json:"projectId"`
	PipelineRunID uint      `gorm:"index" json:"pipelineRunId"`
	Name          string    `gorm:"size:128;not null" json:"name"`
	Version       string    `gorm:"size:64" json:"version"`
	FilePath      string    `gorm:"size:255" json:"filePath"`
	Size          int64     `json:"size"`
	Checksum      string    `gorm:"size:64" json:"checksum"`
	CreatedBy     string    `gorm:"size:64" json:"createdBy"`
	CreatedAt     time.Time `json:"createdAt"`
}

// TableName 指定表名
func (Artifact) TableName() string { return "artifacts" }

// ConfigItem 配置项（值使用 AES-GCM 加密存储）
type ConfigItem struct {
	ID            uint      `gorm:"primaryKey" json:"id"`
	ProjectID     uint      `gorm:"index;not null" json:"projectId"`
	EnvironmentID uint      `gorm:"index" json:"environmentId"`
	Key           string    `gorm:"column:config_key;size:128;not null" json:"key"`
	Value         string    `gorm:"column:config_value;type:text" json:"-"`
	IsSecret      bool      `gorm:"default:true" json:"isSecret"`
	Description   string    `gorm:"size:255" json:"description"`
	CreatedAt     time.Time `json:"createdAt"`
	UpdatedAt     time.Time `json:"updatedAt"`
	// MaskedValue 仅用于接口输出，不落库
	MaskedValue string `gorm:"-" json:"value"`
}

// TableName 指定表名
func (ConfigItem) TableName() string { return "config_items" }

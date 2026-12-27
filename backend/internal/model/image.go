package model

import "time"

// ProjectImage 项目镜像：记录流水线产出的容器镜像地址与标签
type ProjectImage struct {
	ID            uint      `gorm:"primaryKey" json:"id"`
	ProjectID     uint      `gorm:"index;not null" json:"projectId"`
	PipelineRunID uint      `gorm:"index" json:"pipelineRunId"`
	Name          string    `gorm:"size:128;not null" json:"name"`
	Repository    string    `gorm:"size:255" json:"repository"`
	Tag           string    `gorm:"size:64;not null" json:"tag"`
	Digest        string    `gorm:"size:128" json:"digest"`
	Size          int64     `json:"size"`
	Description   string    `gorm:"size:255" json:"description"`
	CreatedBy     string    `gorm:"size:64" json:"createdBy"`
	CreatedAt     time.Time `json:"createdAt"`
}

// TableName 指定表名
func (ProjectImage) TableName() string { return "project_images" }

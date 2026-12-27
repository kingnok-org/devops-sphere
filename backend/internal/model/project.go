package model

import "time"

// Project 项目
type Project struct {
	ID           uint          `gorm:"primaryKey" json:"id"`
	Name         string        `gorm:"size:128;not null" json:"name"`
	Key          string        `gorm:"size:64;uniqueIndex;not null" json:"key"`
	Description  string        `gorm:"size:512" json:"description"`
	GitURL       string        `gorm:"size:255" json:"gitUrl"`
	OwnerID      uint          `json:"ownerId"`
	Owner        *User         `gorm:"foreignKey:OwnerID" json:"owner,omitempty"`
	Members      []ProjectMember `gorm:"foreignKey:ProjectID" json:"members,omitempty"`
	Environments []Environment `gorm:"foreignKey:ProjectID" json:"environments,omitempty"`
	CreatedAt    time.Time     `json:"createdAt"`
	UpdatedAt    time.Time     `json:"updatedAt"`
}

// TableName 指定表名
func (Project) TableName() string { return "projects" }

// 项目成员角色
const (
	ProjectRoleOwner      = "owner"
	ProjectRoleDeveloper  = "developer"
	ProjectRoleOps        = "ops"
	ProjectRoleViewer     = "viewer"
)

// ProjectMember 项目成员
type ProjectMember struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	ProjectID uint      `gorm:"index;not null" json:"projectId"`
	UserID    uint      `gorm:"index;not null" json:"userId"`
	Role      string    `gorm:"size:32;default:developer" json:"role"`
	CreatedAt time.Time `json:"createdAt"`
	User      *User     `gorm:"foreignKey:UserID" json:"user,omitempty"`
}

// TableName 指定表名
func (ProjectMember) TableName() string { return "project_members" }

// 环境类型
const (
	EnvTypeDev     = "dev"
	EnvTypeStaging = "staging"
	EnvTypeProd    = "prod"
)

// Environment 环境
type Environment struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	ProjectID   uint      `gorm:"index;not null" json:"projectId"`
	Name        string    `gorm:"size:64;not null" json:"name"`
	Type        string    `gorm:"size:16;default:dev" json:"type"`
	Cluster     string    `gorm:"size:128" json:"cluster"`
	Namespace   string    `gorm:"size:128" json:"namespace"`
	Description string    `gorm:"size:255" json:"description"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

// TableName 指定表名
func (Environment) TableName() string { return "environments" }

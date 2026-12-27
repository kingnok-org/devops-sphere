package model

import "time"

// UserStatus 启用状态
const (
	UserStatusDisabled = 0
	UserStatusEnabled  = 1
)

// User 用户
type User struct {
	ID          uint       `gorm:"primaryKey" json:"id"`
	Username    string     `gorm:"size:64;uniqueIndex;not null" json:"username"`
	Email       string     `gorm:"size:128;index" json:"email"`
	Nickname    string     `gorm:"size:64" json:"nickname"`
	Password    string     `gorm:"size:255;not null" json:"-"`
	Status      int        `gorm:"default:1" json:"status"`
	LastLoginAt *time.Time `json:"lastLoginAt"`
	CreatedAt   time.Time  `json:"createdAt"`
	UpdatedAt   time.Time  `json:"updatedAt"`
	Roles       []Role     `gorm:"many2many:user_roles;" json:"roles,omitempty"`
}

// TableName 指定表名
func (User) TableName() string { return "users" }

// Role 角色
type Role struct {
	ID          uint         `gorm:"primaryKey" json:"id"`
	Name        string       `gorm:"size:64;not null" json:"name"`
	Code        string       `gorm:"size:64;uniqueIndex;not null" json:"code"`
	Description string       `gorm:"size:255" json:"description"`
	CreatedAt   time.Time    `json:"createdAt"`
	UpdatedAt   time.Time    `json:"updatedAt"`
	Permissions []Permission `gorm:"many2many:role_permissions;" json:"permissions,omitempty"`
}

// TableName 指定表名
func (Role) TableName() string { return "roles" }

// Permission 权限点：type=menu 时作为菜单项，type=api 时作为接口权限
type Permission struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Code      string    `gorm:"size:64;uniqueIndex;not null" json:"code"`
	Name      string    `gorm:"size:64;not null" json:"name"`
	Type      string    `gorm:"size:16;default:api" json:"type"`
	Path      string    `gorm:"size:128" json:"path"`
	Icon      string    `gorm:"size:64" json:"icon"`
	ParentID  uint      `gorm:"default:0" json:"parentId"`
	Sort      int       `gorm:"default:0" json:"sort"`
	CreatedAt time.Time `json:"createdAt"`
}

// TableName 指定表名
func (Permission) TableName() string { return "permissions" }

// MenuNode 前端动态菜单节点
type MenuNode struct {
	ID       uint       `json:"id"`
	Code     string     `json:"code"`
	Name     string     `json:"name"`
	Path     string     `json:"path"`
	Icon     string     `json:"icon"`
	Children []MenuNode `json:"children,omitempty"`
}

// Package extension 定义可选功能的扩展装配点。
// 核心代码只依赖本包的抽象，扩展实现位于可选模块目录中。
package extension

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"devops-sphere/backend/internal/bootstrap"
)

// Extension 扩展能力集合，零值表示不启用任何扩展
type Extension struct {
	// Models 参与表结构同步的扩展数据模型
	Models []any
	// Middlewares 仅作用于已登录业务路由的中间件
	Middlewares []gin.HandlerFunc
	// PermissionDefs 扩展权限点
	PermissionDefs []bootstrap.PermDef
	// RoleGrants 内置角色追加的权限编码
	RoleGrants map[string][]string
	// RegisterRoutes 注册扩展路由（含 WebSocket）
	RegisterRoutes func(api, authorized *gin.RouterGroup, perm func(codes ...string) gin.HandlerFunc)
}

// Migrate 同步扩展数据表
func (e Extension) Migrate(db *gorm.DB) error {
	if len(e.Models) == 0 {
		return nil
	}
	return db.AutoMigrate(e.Models...)
}

// Noop 空实现
func Noop() Extension {
	return Extension{}
}

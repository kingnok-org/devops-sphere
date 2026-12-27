// Package middleware 请求中间件：认证、权限、CORS、日志、限流。
package middleware

import (
	"log/slog"
	"strings"

	"github.com/gin-gonic/gin"

	"devops-sphere/backend/internal/model"
	"devops-sphere/backend/internal/repository"
	"devops-sphere/backend/internal/service"
	"devops-sphere/backend/pkg/errs"
	"devops-sphere/backend/pkg/jwt"
	"devops-sphere/backend/pkg/response"
)

const (
	// ContextUserID 当前登录用户 ID
	ContextUserID = "auth.userID"
	// ContextUsername 当前登录用户名
	ContextUsername = "auth.username"
)

// Auth 校验 access token，WebSocket 场景支持 ?token= 传递
func Auth(mgr *jwt.Manager) gin.HandlerFunc {
	return func(c *gin.Context) {
		token := extractToken(c)
		if token == "" {
			response.Fail(c, errs.Unauthorized("未登录，请先登录"))
			c.Abort()
			return
		}
		claims, err := mgr.Parse(token, jwt.TypeAccess)
		if err != nil {
			slog.Warn("令牌校验失败", "error", err, "tokenLength", len(token))
			response.Fail(c, errs.Unauthorized("登录状态已失效，请重新登录"))
			c.Abort()
			return
		}
		c.Set(ContextUserID, claims.UserID)
		c.Set(ContextUsername, claims.Username)
		c.Next()
	}
}

// RequirePerm 校验接口权限，满足任意一个编码即可通过
func RequirePerm(repo *repository.Repository, codes ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID := CurrentUserID(c)
		if userID == 0 {
			response.Fail(c, errs.Unauthorized("未登录，请先登录"))
			c.Abort()
			return
		}
		user, err := repo.FindUserByID(userID)
		if err != nil {
			response.Fail(c, errs.Unauthorized("用户不存在"))
			c.Abort()
			return
		}
		if user.Status != model.UserStatusEnabled {
			response.Fail(c, errs.Forbidden("账号已被禁用"))
			c.Abort()
			return
		}
		granted := service.PermissionCodes(user)
		for _, grant := range granted {
			if grant == "*" {
				c.Next()
				return
			}
			for _, code := range codes {
				if grant == code {
					c.Next()
					return
				}
			}
		}
		response.Fail(c, errs.Forbidden("没有操作权限"))
		c.Abort()
	}
}

// CurrentUserID 读取上下文中的用户 ID
func CurrentUserID(c *gin.Context) uint {
	v, ok := c.Get(ContextUserID)
	if !ok {
		return 0
	}
	id, _ := v.(uint)
	return id
}

// CurrentUsername 读取上下文中的用户名
func CurrentUsername(c *gin.Context) string {
	v, ok := c.Get(ContextUsername)
	if !ok {
		return ""
	}
	name, _ := v.(string)
	return name
}

func extractToken(c *gin.Context) string {
	header := c.GetHeader("Authorization")
	if strings.HasPrefix(strings.ToLower(header), "bearer ") {
		return strings.TrimSpace(header[7:])
	}
	if token := c.Query("token"); token != "" {
		return token
	}
	return ""
}

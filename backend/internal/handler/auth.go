package handler

import (
	"github.com/gin-gonic/gin"

	"devops-sphere/backend/internal/service"
	"devops-sphere/backend/pkg/errs"
	"devops-sphere/backend/pkg/response"
)

// AuthHandler 认证接口
type AuthHandler struct {
	svc *service.AuthService
}

// NewAuthHandler 创建认证 Handler
func NewAuthHandler(svc *service.AuthService) *AuthHandler {
	return &AuthHandler{svc: svc}
}

type registerReq struct {
	Username string `json:"username" binding:"required"`
	Email    string `json:"email"`
	Password string `json:"password" binding:"required"`
	Nickname string `json:"nickname"`
}

// Register 用户注册
// @Summary 用户注册
// @Tags 认证
// @Accept json
// @Produce json
// @Success 200 {object} response.Body
// @Router /api/v1/auth/register [post]
func (h *AuthHandler) Register(c *gin.Context) {
	var req registerReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, errs.BadRequest("参数校验失败: "+err.Error()))
		return
	}
	user, err := h.svc.Register(service.RegisterInput{
		Username: req.Username, Email: req.Email, Password: req.Password, Nickname: req.Nickname,
	})
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, user)
}

type loginReq struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// Login 用户登录
// @Summary 用户登录，返回 access/refresh 令牌、权限与菜单
// @Tags 认证
// @Accept json
// @Produce json
// @Success 200 {object} response.Body
// @Router /api/v1/auth/login [post]
func (h *AuthHandler) Login(c *gin.Context) {
	var req loginReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, errs.BadRequest("请输入用户名和密码"))
		return
	}
	result, err := h.svc.Login(req.Username, req.Password)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, result)
}

type refreshReq struct {
	RefreshToken string `json:"refreshToken" binding:"required"`
}

// Refresh 刷新令牌
// @Summary 使用 refresh token 换取新的令牌对
// @Tags 认证
// @Accept json
// @Produce json
// @Router /api/v1/auth/refresh [post]
func (h *AuthHandler) Refresh(c *gin.Context) {
	var req refreshReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, errs.BadRequest("refreshToken 不能为空"))
		return
	}
	pair, err := h.svc.Refresh(req.RefreshToken)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, pair)
}

// Profile 当前用户信息
// @Summary 获取当前用户信息、权限与动态菜单
// @Tags 认证
// @Produce json
// @Router /api/v1/auth/profile [get]
func (h *AuthHandler) Profile(c *gin.Context) {
	result, err := h.svc.Profile(currentUserID(c))
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, result)
}

type changePasswordReq struct {
	OldPassword string `json:"oldPassword" binding:"required"`
	NewPassword string `json:"newPassword" binding:"required"`
}

// ChangePassword 修改密码
// @Summary 修改当前用户密码
// @Tags 认证
// @Accept json
// @Produce json
// @Router /api/v1/auth/password [put]
func (h *AuthHandler) ChangePassword(c *gin.Context) {
	var req changePasswordReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, errs.BadRequest("参数校验失败"))
		return
	}
	if err := h.svc.ChangePassword(currentUserID(c), req.OldPassword, req.NewPassword); err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, gin.H{"updated": true})
}

package handler

import (
	"github.com/gin-gonic/gin"

	"devops-sphere/backend/internal/service"
	"devops-sphere/backend/pkg/errs"
	"devops-sphere/backend/pkg/response"
)

// UserHandler 用户与角色接口
type UserHandler struct {
	svc *service.UserService
}

// NewUserHandler 创建用户 Handler
func NewUserHandler(svc *service.UserService) *UserHandler {
	return &UserHandler{svc: svc}
}

// List 用户列表
func (h *UserHandler) List(c *gin.Context) {
	page, size := pageQuery(c)
	users, total, err := h.svc.ListUsers(c.Query("keyword"), page, size)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OKPage(c, users, response.Page{Total: total, Page: page, PageSize: size})
}

type createUserReq struct {
	Username string `json:"username" binding:"required"`
	Email    string `json:"email"`
	Password string `json:"password" binding:"required"`
	Nickname string `json:"nickname"`
	RoleIDs  []uint `json:"roleIds"`
	Status   *int   `json:"status"`
}

// Create 创建用户
func (h *UserHandler) Create(c *gin.Context) {
	var req createUserReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, errs.BadRequest("参数校验失败: "+err.Error()))
		return
	}
	user, err := h.svc.CreateUser(service.CreateUserInput{
		Username: req.Username, Email: req.Email, Password: req.Password,
		Nickname: req.Nickname, RoleIDs: req.RoleIDs, Status: req.Status,
	})
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, user)
}

type updateUserReq struct {
	Email    *string `json:"email"`
	Nickname *string `json:"nickname"`
	Password *string `json:"password"`
	Status   *int    `json:"status"`
}

// Update 更新用户
func (h *UserHandler) Update(c *gin.Context) {
	id, err := paramID(c, "id")
	if err != nil {
		response.Fail(c, err)
		return
	}
	var req updateUserReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, errs.BadRequest("参数校验失败"))
		return
	}
	if err := h.svc.UpdateUser(id, service.UpdateUserInput{
		Email: req.Email, Nickname: req.Nickname, Password: req.Password, Status: req.Status,
	}); err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, gin.H{"updated": true})
}

// Delete 删除用户
func (h *UserHandler) Delete(c *gin.Context) {
	id, err := paramID(c, "id")
	if err != nil {
		response.Fail(c, err)
		return
	}
	if err := h.svc.DeleteUser(id); err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, gin.H{"deleted": true})
}

type assignRolesReq struct {
	RoleIDs []uint `json:"roleIds"`
}

// AssignRoles 分配角色
func (h *UserHandler) AssignRoles(c *gin.Context) {
	id, err := paramID(c, "id")
	if err != nil {
		response.Fail(c, err)
		return
	}
	var req assignRolesReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, errs.BadRequest("参数校验失败"))
		return
	}
	if err := h.svc.AssignRoles(id, req.RoleIDs); err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, gin.H{"updated": true})
}

// Roles 角色列表
func (h *UserHandler) Roles(c *gin.Context) {
	roles, err := h.svc.ListRoles()
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, roles)
}

type roleReq struct {
	Name          string `json:"name" binding:"required"`
	Code          string `json:"code"`
	Description   string `json:"description"`
	PermissionIDs []uint `json:"permissionIds"`
}

// CreateRole 创建角色
func (h *UserHandler) CreateRole(c *gin.Context) {
	var req roleReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, errs.BadRequest("参数校验失败"))
		return
	}
	role, err := h.svc.CreateRole(service.RoleInput{
		Name: req.Name, Code: req.Code, Description: req.Description, PermissionIDs: req.PermissionIDs,
	})
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, role)
}

// UpdateRole 更新角色
func (h *UserHandler) UpdateRole(c *gin.Context) {
	id, err := paramID(c, "id")
	if err != nil {
		response.Fail(c, err)
		return
	}
	var req roleReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, errs.BadRequest("参数校验失败"))
		return
	}
	if err := h.svc.UpdateRole(id, service.RoleInput{
		Name: req.Name, Code: req.Code, Description: req.Description, PermissionIDs: req.PermissionIDs,
	}); err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, gin.H{"updated": true})
}

// DeleteRole 删除角色
func (h *UserHandler) DeleteRole(c *gin.Context) {
	id, err := paramID(c, "id")
	if err != nil {
		response.Fail(c, err)
		return
	}
	if err := h.svc.DeleteRole(id); err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, gin.H{"deleted": true})
}

// Permissions 权限点列表
func (h *UserHandler) Permissions(c *gin.Context) {
	perms, err := h.svc.ListPermissions()
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, perms)
}

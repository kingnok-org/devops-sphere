package handler

import (
	"github.com/gin-gonic/gin"

	"devops-sphere/backend/internal/service"
	"devops-sphere/backend/pkg/errs"
	"devops-sphere/backend/pkg/response"
)

// ProjectHandler 项目接口
type ProjectHandler struct {
	svc *service.ProjectService
}

// NewProjectHandler 创建项目 Handler
func NewProjectHandler(svc *service.ProjectService) *ProjectHandler {
	return &ProjectHandler{svc: svc}
}

// List 项目列表
func (h *ProjectHandler) List(c *gin.Context) {
	page, size := pageQuery(c)
	projects, total, err := h.svc.ListProjects(c.Query("keyword"), page, size)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OKPage(c, projects, response.Page{Total: total, Page: page, PageSize: size})
}

type projectReq struct {
	Name        string `json:"name" binding:"required"`
	Key         string `json:"key" binding:"required"`
	Description string `json:"description"`
	GitURL      string `json:"gitUrl"`
}

// Create 创建项目
func (h *ProjectHandler) Create(c *gin.Context) {
	var req projectReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, errs.BadRequest("参数校验失败: "+err.Error()))
		return
	}
	project, err := h.svc.CreateProject(service.ProjectInput{
		Name: req.Name, Key: req.Key, Description: req.Description, GitURL: req.GitURL,
	}, currentUserID(c))
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, project)
}

// Get 项目详情
func (h *ProjectHandler) Get(c *gin.Context) {
	id, err := paramID(c, "id")
	if err != nil {
		response.Fail(c, err)
		return
	}
	project, err := h.svc.GetProject(id)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, project)
}

// Update 更新项目
func (h *ProjectHandler) Update(c *gin.Context) {
	id, err := paramID(c, "id")
	if err != nil {
		response.Fail(c, err)
		return
	}
	var req projectReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, errs.BadRequest("参数校验失败"))
		return
	}
	if err := h.svc.UpdateProject(id, service.ProjectInput{
		Name: req.Name, Key: req.Key, Description: req.Description, GitURL: req.GitURL,
	}); err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, gin.H{"updated": true})
}

// Delete 删除项目
func (h *ProjectHandler) Delete(c *gin.Context) {
	id, err := paramID(c, "id")
	if err != nil {
		response.Fail(c, err)
		return
	}
	if err := h.svc.DeleteProject(id); err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, gin.H{"deleted": true})
}

type memberReq struct {
	UserID uint   `json:"userId" binding:"required"`
	Role   string `json:"role" binding:"required"`
}

// AddMember 添加项目成员
func (h *ProjectHandler) AddMember(c *gin.Context) {
	id, err := paramID(c, "id")
	if err != nil {
		response.Fail(c, err)
		return
	}
	var req memberReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, errs.BadRequest("参数校验失败"))
		return
	}
	if err := h.svc.AddMember(id, service.MemberInput{UserID: req.UserID, Role: req.Role}); err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, gin.H{"added": true})
}

// RemoveMember 移除项目成员
func (h *ProjectHandler) RemoveMember(c *gin.Context) {
	id, err := paramID(c, "id")
	if err != nil {
		response.Fail(c, err)
		return
	}
	userID, err := paramID(c, "userId")
	if err != nil {
		response.Fail(c, err)
		return
	}
	if err := h.svc.RemoveMember(id, userID); err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, gin.H{"removed": true})
}

type envReq struct {
	Name        string `json:"name" binding:"required"`
	Type        string `json:"type"`
	Cluster     string `json:"cluster"`
	Namespace   string `json:"namespace"`
	Description string `json:"description"`
}

// CreateEnvironment 创建环境
func (h *ProjectHandler) CreateEnvironment(c *gin.Context) {
	id, err := paramID(c, "id")
	if err != nil {
		response.Fail(c, err)
		return
	}
	var req envReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, errs.BadRequest("参数校验失败"))
		return
	}
	env, err := h.svc.CreateEnvironment(id, service.EnvironmentInput{
		Name: req.Name, Type: req.Type, Cluster: req.Cluster, Namespace: req.Namespace, Description: req.Description,
	})
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, env)
}

// UpdateEnvironment 更新环境
func (h *ProjectHandler) UpdateEnvironment(c *gin.Context) {
	id, err := paramID(c, "id")
	if err != nil {
		response.Fail(c, err)
		return
	}
	var req envReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, errs.BadRequest("参数校验失败"))
		return
	}
	if err := h.svc.UpdateEnvironment(id, service.EnvironmentInput{
		Name: req.Name, Type: req.Type, Cluster: req.Cluster, Namespace: req.Namespace, Description: req.Description,
	}); err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, gin.H{"updated": true})
}

// DeleteEnvironment 删除环境
func (h *ProjectHandler) DeleteEnvironment(c *gin.Context) {
	id, err := paramID(c, "id")
	if err != nil {
		response.Fail(c, err)
		return
	}
	if err := h.svc.DeleteEnvironment(id); err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, gin.H{"deleted": true})
}

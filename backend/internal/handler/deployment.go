package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"devops-sphere/backend/internal/repository"
	"devops-sphere/backend/internal/service"
	"devops-sphere/backend/pkg/errs"
	"devops-sphere/backend/pkg/response"
)

// DeploymentHandler 部署接口
type DeploymentHandler struct {
	svc *service.DeploymentService
}

// NewDeploymentHandler 创建部署 Handler
func NewDeploymentHandler(svc *service.DeploymentService) *DeploymentHandler {
	return &DeploymentHandler{svc: svc}
}

// List 部署记录列表
func (h *DeploymentHandler) List(c *gin.Context) {
	page, size := pageQuery(c)
	list, total, err := h.svc.List(repository.DeploymentFilter{
		ProjectID:     queryUint(c, "projectId"),
		EnvironmentID: queryUint(c, "environmentId"),
		Status:        c.Query("status"),
		Page:          page,
		Size:          size,
	})
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OKPage(c, list, response.Page{Total: total, Page: page, PageSize: size})
}

type deploymentReq struct {
	ProjectID     uint   `json:"projectId" binding:"required"`
	EnvironmentID uint   `json:"environmentId" binding:"required"`
	PipelineRunID uint   `json:"pipelineRunId"`
	ArtifactID    uint   `json:"artifactId"`
	Version       string `json:"version" binding:"required"`
	DeployType    string `json:"deployType"`
	Remark        string `json:"remark"`
}

// Create 发起部署
func (h *DeploymentHandler) Create(c *gin.Context) {
	var req deploymentReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, errs.BadRequest("参数校验失败: "+err.Error()))
		return
	}
	deployment, err := h.svc.Create(service.DeploymentInput{
		ProjectID: req.ProjectID, EnvironmentID: req.EnvironmentID, PipelineRunID: req.PipelineRunID,
		ArtifactID: req.ArtifactID, Version: req.Version, DeployType: req.DeployType, Remark: req.Remark,
	}, currentUserID(c), currentUsername(c))
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, deployment)
}

// Approve 审批通过
func (h *DeploymentHandler) Approve(c *gin.Context) {
	id, err := paramID(c, "id")
	if err != nil {
		response.Fail(c, err)
		return
	}
	if err := h.svc.Approve(id, currentUserID(c), currentUsername(c)); err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, gin.H{"approved": true})
}

// Rollback 回滚
func (h *DeploymentHandler) Rollback(c *gin.Context) {
	id, err := paramID(c, "id")
	if err != nil {
		response.Fail(c, err)
		return
	}
	deployment, err := h.svc.Rollback(id, currentUserID(c), currentUsername(c))
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, deployment)
}

// Get 部署详情
func (h *DeploymentHandler) Get(c *gin.Context) {
	id, err := paramID(c, "id")
	if err != nil {
		response.Fail(c, err)
		return
	}
	deployment, err := h.svc.Get(id)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, deployment)
}

// ArtifactHandler 制品接口
type ArtifactHandler struct {
	svc *service.ArtifactService
}

// NewArtifactHandler 创建制品 Handler
func NewArtifactHandler(svc *service.ArtifactService) *ArtifactHandler {
	return &ArtifactHandler{svc: svc}
}

// List 制品列表
func (h *ArtifactHandler) List(c *gin.Context) {
	page, size := pageQuery(c)
	list, total, err := h.svc.List(queryUint(c, "projectId"), page, size)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OKPage(c, list, response.Page{Total: total, Page: page, PageSize: size})
}

type artifactReq struct {
	ProjectID     uint   `json:"projectId" binding:"required"`
	PipelineRunID uint   `json:"pipelineRunId"`
	Name          string `json:"name" binding:"required"`
	Version       string `json:"version" binding:"required"`
	FilePath      string `json:"filePath"`
	Size          int64  `json:"size"`
	Checksum      string `json:"checksum"`
}

// Create 登记制品
func (h *ArtifactHandler) Create(c *gin.Context) {
	var req artifactReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, errs.BadRequest("参数校验失败: "+err.Error()))
		return
	}
	artifact, err := h.svc.Create(service.ArtifactInput{
		ProjectID: req.ProjectID, PipelineRunID: req.PipelineRunID, Name: req.Name, Version: req.Version,
		FilePath: req.FilePath, Size: req.Size, Checksum: req.Checksum, CreatedBy: currentUsername(c),
	})
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, artifact)
}

// Upload 上传文件创建制品（单个文件不超过 200MB）
func (h *ArtifactHandler) Upload(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 200<<20)
	fileHeader, err := c.FormFile("file")
	if err != nil {
		response.Fail(c, errs.BadRequest("请选择要上传的文件（单个文件不超过 200MB）"))
		return
	}
	projectID, _ := strconv.ParseUint(c.PostForm("projectId"), 10, 64)
	if projectID == 0 {
		response.Fail(c, errs.BadRequest("缺少项目参数"))
		return
	}
	file, err := fileHeader.Open()
	if err != nil {
		response.Fail(c, errs.Internal("读取上传文件失败", err))
		return
	}
	defer file.Close()

	artifact, err := h.svc.Upload(uint(projectID), c.PostForm("name"), c.PostForm("version"),
		fileHeader.Filename, file, currentUsername(c))
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, artifact)
}

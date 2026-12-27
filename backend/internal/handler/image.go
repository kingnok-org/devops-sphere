package handler

import (
	"github.com/gin-gonic/gin"

	"devops-sphere/backend/internal/service"
	"devops-sphere/backend/pkg/errs"
	"devops-sphere/backend/pkg/response"
)

// ImageHandler 项目镜像接口
type ImageHandler struct {
	svc *service.ImageService
}

// NewImageHandler 创建镜像 Handler
func NewImageHandler(svc *service.ImageService) *ImageHandler {
	return &ImageHandler{svc: svc}
}

// List 查询项目镜像
func (h *ImageHandler) List(c *gin.Context) {
	projectID, err := paramID(c, "id")
	if err != nil {
		response.Fail(c, err)
		return
	}
	images, err := h.svc.List(projectID, c.Query("keyword"))
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, images)
}

type imageReq struct {
	Name          string `json:"name" binding:"required"`
	Repository    string `json:"repository"`
	Tag           string `json:"tag"`
	Digest        string `json:"digest"`
	Size          int64  `json:"size"`
	Description   string `json:"description"`
	PipelineRunID uint   `json:"pipelineRunId"`
}

// Create 登记镜像
func (h *ImageHandler) Create(c *gin.Context) {
	projectID, err := paramID(c, "id")
	if err != nil {
		response.Fail(c, err)
		return
	}
	var req imageReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, errs.BadRequest("参数校验失败: "+err.Error()))
		return
	}
	image, err := h.svc.Create(projectID, service.ImageInput{
		Name: req.Name, Repository: req.Repository, Tag: req.Tag, Digest: req.Digest,
		Size: req.Size, Description: req.Description, PipelineRunID: req.PipelineRunID,
		CreatedBy: currentUsername(c),
	})
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, image)
}

// Delete 删除镜像记录
func (h *ImageHandler) Delete(c *gin.Context) {
	id, err := paramID(c, "id")
	if err != nil {
		response.Fail(c, err)
		return
	}
	if err := h.svc.Delete(id); err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, gin.H{"id": id})
}

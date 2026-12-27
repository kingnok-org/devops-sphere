package service

import (
	"strings"

	"devops-sphere/backend/internal/model"
	"devops-sphere/backend/internal/repository"
	"devops-sphere/backend/pkg/errs"
)

// ImageService 项目镜像管理
type ImageService struct {
	repo *repository.Repository
}

// NewImageService 创建镜像服务
func NewImageService(repo *repository.Repository) *ImageService {
	return &ImageService{repo: repo}
}

// ImageInput 镜像登记参数
type ImageInput struct {
	Name          string
	Repository    string
	Tag           string
	Digest        string
	Size          int64
	Description   string
	PipelineRunID uint
	CreatedBy     string
}

// List 查询项目镜像
func (s *ImageService) List(projectID uint, keyword string) ([]model.ProjectImage, error) {
	if projectID == 0 {
		return nil, errs.BadRequest("缺少项目参数")
	}
	return s.repo.ListProjectImages(projectID, strings.TrimSpace(keyword))
}

// Create 登记镜像
func (s *ImageService) Create(projectID uint, in ImageInput) (*model.ProjectImage, error) {
	if projectID == 0 {
		return nil, errs.BadRequest("缺少项目参数")
	}
	in.Name = strings.TrimSpace(in.Name)
	in.Repository = strings.TrimSpace(in.Repository)
	in.Tag = strings.TrimSpace(in.Tag)
	in.Digest = strings.TrimSpace(in.Digest)
	if in.Name == "" {
		return nil, errs.BadRequest("请填写镜像名称")
	}
	if in.Tag == "" {
		in.Tag = "latest"
	}
	if in.Size < 0 {
		in.Size = 0
	}
	image := &model.ProjectImage{
		ProjectID:     projectID,
		PipelineRunID: in.PipelineRunID,
		Name:          in.Name,
		Repository:    in.Repository,
		Tag:           in.Tag,
		Digest:        in.Digest,
		Size:          in.Size,
		Description:   in.Description,
		CreatedBy:     in.CreatedBy,
	}
	if err := s.repo.CreateProjectImage(image); err != nil {
		return nil, errs.Internal("登记镜像失败", err)
	}
	return image, nil
}

// Delete 删除镜像记录
func (s *ImageService) Delete(id uint) error {
	if _, err := s.repo.FindProjectImage(id); err != nil {
		return errs.NotFound("镜像不存在")
	}
	if err := s.repo.DeleteProjectImage(id); err != nil {
		return errs.Internal("删除镜像失败", err)
	}
	return nil
}

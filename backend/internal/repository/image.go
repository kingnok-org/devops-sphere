package repository

import (
	"devops-sphere/backend/internal/model"
)

// ListProjectImages 查询项目镜像（按创建时间倒序）
func (r *Repository) ListProjectImages(projectID uint, keyword string) ([]model.ProjectImage, error) {
	q := r.DB.Model(&model.ProjectImage{}).Where("project_id = ?", projectID)
	if keyword != "" {
		like := "%" + keyword + "%"
		q = q.Where("name LIKE ? OR repository LIKE ? OR tag LIKE ?", like, like, like)
	}
	var images []model.ProjectImage
	err := q.Order("id desc").Find(&images).Error
	return images, err
}

// FindProjectImage 查询镜像
func (r *Repository) FindProjectImage(id uint) (*model.ProjectImage, error) {
	var image model.ProjectImage
	if err := r.DB.First(&image, id).Error; err != nil {
		return nil, err
	}
	return &image, nil
}

// CreateProjectImage 创建镜像记录
func (r *Repository) CreateProjectImage(image *model.ProjectImage) error {
	return r.DB.Create(image).Error
}

// DeleteProjectImage 删除镜像记录
func (r *Repository) DeleteProjectImage(id uint) error {
	return r.DB.Delete(&model.ProjectImage{}, id).Error
}

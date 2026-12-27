package repository

import (
	"devops-sphere/backend/internal/model"
)

// CreateArtifact 创建制品记录
func (r *Repository) CreateArtifact(a *model.Artifact) error {
	return r.DB.Create(a).Error
}

// ListArtifacts 分页查询制品
func (r *Repository) ListArtifacts(projectID uint, page, size int) ([]model.Artifact, int64, error) {
	limit, offset := paginate(page, size)
	q := r.DB.Model(&model.Artifact{})
	if projectID > 0 {
		q = q.Where("project_id = ?", projectID)
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var list []model.Artifact
	err := q.Order("id desc").Limit(limit).Offset(offset).Find(&list).Error
	return list, total, err
}

// FindArtifact 查询制品
func (r *Repository) FindArtifact(id uint) (*model.Artifact, error) {
	var a model.Artifact
	if err := r.DB.First(&a, id).Error; err != nil {
		return nil, err
	}
	return &a, nil
}

// CountArtifacts 制品总数
func (r *Repository) CountArtifacts() (int64, error) {
	var total int64
	err := r.DB.Model(&model.Artifact{}).Count(&total).Error
	return total, err
}

// CreateDeployment 创建部署记录
func (r *Repository) CreateDeployment(d *model.Deployment) error {
	return r.DB.Omit("Project", "Environment").Create(d).Error
}

// SaveDeployment 更新部署记录
func (r *Repository) SaveDeployment(d *model.Deployment) error {
	return r.DB.Model(d).Omit("Project", "Environment", "CreatedAt").Save(d).Error
}

// UpdateDeploymentFields 按字段更新部署记录
func (r *Repository) UpdateDeploymentFields(id uint, fields map[string]any) error {
	return r.DB.Model(&model.Deployment{}).Where("id = ?", id).Updates(fields).Error
}

// FindDeployment 查询部署记录
func (r *Repository) FindDeployment(id uint) (*model.Deployment, error) {
	var d model.Deployment
	err := r.DB.Preload("Project").Preload("Environment").First(&d, id).Error
	if err != nil {
		return nil, err
	}
	return &d, nil
}

// DeploymentFilter 部署记录查询条件
type DeploymentFilter struct {
	ProjectID     uint
	EnvironmentID uint
	Status        string
	Page          int
	Size          int
}

// ListDeployments 分页查询部署记录
func (r *Repository) ListDeployments(f DeploymentFilter) ([]model.Deployment, int64, error) {
	limit, offset := paginate(f.Page, f.Size)
	q := r.DB.Model(&model.Deployment{})
	if f.ProjectID > 0 {
		q = q.Where("project_id = ?", f.ProjectID)
	}
	if f.EnvironmentID > 0 {
		q = q.Where("environment_id = ?", f.EnvironmentID)
	}
	if f.Status != "" {
		q = q.Where("status = ?", f.Status)
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var list []model.Deployment
	err := q.Preload("Project").Preload("Environment").
		Order("id desc").Limit(limit).Offset(offset).Find(&list).Error
	return list, total, err
}

// CountDeployments 部署总数
func (r *Repository) CountDeployments() (int64, error) {
	var total int64
	err := r.DB.Model(&model.Deployment{}).Count(&total).Error
	return total, err
}

// ListConfigItems 查询配置项
func (r *Repository) ListConfigItems(projectID, environmentID uint) ([]model.ConfigItem, error) {
	var list []model.ConfigItem
	q := r.DB.Model(&model.ConfigItem{})
	if projectID > 0 {
		q = q.Where("project_id = ?", projectID)
	}
	if environmentID > 0 {
		q = q.Where("environment_id = ?", environmentID)
	}
	err := q.Order("id desc").Find(&list).Error
	return list, err
}

// FindConfigItem 查询配置项
func (r *Repository) FindConfigItem(id uint) (*model.ConfigItem, error) {
	var item model.ConfigItem
	if err := r.DB.First(&item, id).Error; err != nil {
		return nil, err
	}
	return &item, nil
}

// CreateConfigItem 创建配置项
func (r *Repository) CreateConfigItem(item *model.ConfigItem) error {
	return r.DB.Create(item).Error
}

// SaveConfigItem 更新配置项
func (r *Repository) SaveConfigItem(item *model.ConfigItem) error {
	return r.DB.Model(item).Omit("CreatedAt").Save(item).Error
}

// UpdateConfigItemFields 按字段更新配置项
func (r *Repository) UpdateConfigItemFields(id uint, fields map[string]any) error {
	return r.DB.Model(&model.ConfigItem{}).Where("id = ?", id).Updates(fields).Error
}

// DeleteConfigItem 删除配置项
func (r *Repository) DeleteConfigItem(id uint) error {
	return r.DB.Delete(&model.ConfigItem{}, id).Error
}

// CountConfigItems 配置项数量
func (r *Repository) CountConfigItems() (int64, error) {
	var total int64
	err := r.DB.Model(&model.ConfigItem{}).Count(&total).Error
	return total, err
}

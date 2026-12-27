package repository

import (
	"gorm.io/gorm"

	"devops-sphere/backend/internal/model"
)

// CreateProject 创建项目（同时写入环境）
func (r *Repository) CreateProject(project *model.Project) error {
	return r.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Omit("Members", "Environments", "Owner").Create(project).Error; err != nil {
			return err
		}
		for i := range project.Environments {
			project.Environments[i].ProjectID = project.ID
		}
		if len(project.Environments) > 0 {
			if err := tx.Create(&project.Environments).Error; err != nil {
				return err
			}
		}
		// 创建者自动成为 owner
		if project.OwnerID != 0 {
			member := model.ProjectMember{ProjectID: project.ID, UserID: project.OwnerID, Role: model.ProjectRoleOwner}
			if err := tx.Create(&member).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

// ListProjects 分页查询项目
func (r *Repository) ListProjects(keyword string, page, size int) ([]model.Project, int64, error) {
	limit, offset := paginate(page, size)
	q := r.DB.Model(&model.Project{})
	if keyword != "" {
		like := "%" + keyword + "%"
		q = q.Where("name LIKE ? OR key LIKE ?", like, like)
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var projects []model.Project
	err := q.Preload("Owner").Preload("Environments").
		Order("id desc").Limit(limit).Offset(offset).Find(&projects).Error
	return projects, total, err
}

// FindProject 查询项目详情（含成员、环境）
func (r *Repository) FindProject(id uint) (*model.Project, error) {
	var project model.Project
	err := r.DB.Preload("Owner").Preload("Members.User").Preload("Environments").
		First(&project, id).Error
	if err != nil {
		return nil, err
	}
	return &project, nil
}

// SaveProject 更新项目
func (r *Repository) SaveProject(project *model.Project) error {
	return r.DB.Model(project).Omit("Members", "Environments", "Owner", "CreatedAt").Save(project).Error
}

// DeleteProject 删除项目及其关联资源
func (r *Repository) DeleteProject(id uint) error {
	return r.DB.Transaction(func(tx *gorm.DB) error {
		// 构建日志通过 run_id 关联，需在删除构建记录之前清理
		var runIDs []uint
		if err := tx.Model(&model.PipelineRun{}).Where("project_id = ?", id).Pluck("id", &runIDs).Error; err != nil {
			return err
		}
		if len(runIDs) > 0 {
			if err := tx.Where("run_id IN ?", runIDs).Delete(&model.BuildLog{}).Error; err != nil {
				return err
			}
		}
		var pipelineIDs []uint
		if err := tx.Model(&model.Pipeline{}).Where("project_id = ?", id).Pluck("id", &pipelineIDs).Error; err != nil {
			return err
		}
		if len(pipelineIDs) > 0 {
			var stageIDs []uint
			if err := tx.Model(&model.PipelineStage{}).Where("pipeline_id IN ?", pipelineIDs).Pluck("id", &stageIDs).Error; err != nil {
				return err
			}
			if len(stageIDs) > 0 {
				if err := tx.Where("stage_id IN ?", stageIDs).Delete(&model.PipelineTask{}).Error; err != nil {
					return err
				}
			}
			if err := tx.Where("pipeline_id IN ?", pipelineIDs).Delete(&model.PipelineStage{}).Error; err != nil {
				return err
			}
			if err := tx.Where("pipeline_id IN ?", pipelineIDs).Delete(&model.PipelineRun{}).Error; err != nil {
				return err
			}
			if err := tx.Where("id IN ?", pipelineIDs).Delete(&model.Pipeline{}).Error; err != nil {
				return err
			}
		}
		if err := tx.Where("project_id = ?", id).Delete(&model.Deployment{}).Error; err != nil {
			return err
		}
		if err := tx.Where("project_id = ?", id).Delete(&model.Artifact{}).Error; err != nil {
			return err
		}
		if err := tx.Where("project_id = ?", id).Delete(&model.ConfigItem{}).Error; err != nil {
			return err
		}
		if err := tx.Where("project_id = ?", id).Delete(&model.ProjectMember{}).Error; err != nil {
			return err
		}
		if err := tx.Where("project_id = ?", id).Delete(&model.Environment{}).Error; err != nil {
			return err
		}
		return tx.Delete(&model.Project{}, id).Error
	})
}

// AddProjectMember 添加/更新项目成员
func (r *Repository) AddProjectMember(member *model.ProjectMember) error {
	var existing model.ProjectMember
	err := r.DB.Where("project_id = ? AND user_id = ?", member.ProjectID, member.UserID).First(&existing).Error
	if err == nil {
		existing.Role = member.Role
		return r.DB.Save(&existing).Error
	}
	if err != gorm.ErrRecordNotFound {
		return err
	}
	return r.DB.Create(member).Error
}

// RemoveProjectMember 移除项目成员
func (r *Repository) RemoveProjectMember(projectID, userID uint) error {
	return r.DB.Where("project_id = ? AND user_id = ?", projectID, userID).Delete(&model.ProjectMember{}).Error
}

// CreateEnvironment 创建环境
func (r *Repository) CreateEnvironment(env *model.Environment) error {
	return r.DB.Create(env).Error
}

// SaveEnvironment 更新环境
func (r *Repository) SaveEnvironment(env *model.Environment) error {
	return r.DB.Save(env).Error
}

// DeleteEnvironment 删除环境
func (r *Repository) DeleteEnvironment(id uint) error {
	return r.DB.Delete(&model.Environment{}, id).Error
}

// FindEnvironment 查询环境
func (r *Repository) FindEnvironment(id uint) (*model.Environment, error) {
	var env model.Environment
	if err := r.DB.First(&env, id).Error; err != nil {
		return nil, err
	}
	return &env, nil
}

// CountProjects 项目总数
func (r *Repository) CountProjects() (int64, error) {
	var total int64
	err := r.DB.Model(&model.Project{}).Count(&total).Error
	return total, err
}

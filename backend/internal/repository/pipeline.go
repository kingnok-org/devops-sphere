package repository

import (
	"gorm.io/gorm"

	"devops-sphere/backend/internal/model"
)

func pipelinePreload(db *gorm.DB) *gorm.DB {
	return db.
		Preload("Stages", func(tx *gorm.DB) *gorm.DB { return tx.Order("sort asc") }).
		Preload("Stages.Tasks", func(tx *gorm.DB) *gorm.DB { return tx.Order("sort asc") })
}

// CreatePipeline 创建流水线（含阶段与任务）
func (r *Repository) CreatePipeline(p *model.Pipeline) error {
	return r.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Omit("Stages").Create(p).Error; err != nil {
			return err
		}
		for i := range p.Stages {
			p.Stages[i].PipelineID = p.ID
			if err := tx.Create(&p.Stages[i]).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

// ListPipelines 查询项目的流水线
func (r *Repository) ListPipelines(projectID uint) ([]model.Pipeline, error) {
	var list []model.Pipeline
	q := r.DB.Model(&model.Pipeline{})
	if projectID > 0 {
		q = q.Where("project_id = ?", projectID)
	}
	err := pipelinePreload(q).Order("id desc").Find(&list).Error
	return list, err
}

// FindPipeline 查询流水线详情
func (r *Repository) FindPipeline(id uint) (*model.Pipeline, error) {
	var p model.Pipeline
	if err := pipelinePreload(r.DB).First(&p, id).Error; err != nil {
		return nil, err
	}
	return &p, nil
}

// UpdatePipeline 更新流水线并重建阶段任务
func (r *Repository) UpdatePipeline(p *model.Pipeline) error {
	return r.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(p).Omit("Stages", "CreatedAt").Save(p).Error; err != nil {
			return err
		}
		var stageIDs []uint
		if err := tx.Model(&model.PipelineStage{}).Where("pipeline_id = ?", p.ID).Pluck("id", &stageIDs).Error; err != nil {
			return err
		}
		if len(stageIDs) > 0 {
			if err := tx.Where("stage_id IN ?", stageIDs).Delete(&model.PipelineTask{}).Error; err != nil {
				return err
			}
			if err := tx.Where("id IN ?", stageIDs).Delete(&model.PipelineStage{}).Error; err != nil {
				return err
			}
		}
		for i := range p.Stages {
			p.Stages[i].ID = 0
			p.Stages[i].PipelineID = p.ID
			if err := tx.Create(&p.Stages[i]).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

// DeletePipeline 删除流水线及其阶段任务、构建记录
func (r *Repository) DeletePipeline(id uint) error {
	return r.DB.Transaction(func(tx *gorm.DB) error {
		var stageIDs []uint
		if err := tx.Model(&model.PipelineStage{}).Where("pipeline_id = ?", id).Pluck("id", &stageIDs).Error; err != nil {
			return err
		}
		if len(stageIDs) > 0 {
			if err := tx.Where("stage_id IN ?", stageIDs).Delete(&model.PipelineTask{}).Error; err != nil {
				return err
			}
			if err := tx.Where("id IN ?", stageIDs).Delete(&model.PipelineStage{}).Error; err != nil {
				return err
			}
		}
		var runIDs []uint
		if err := tx.Model(&model.PipelineRun{}).Where("pipeline_id = ?", id).Pluck("id", &runIDs).Error; err != nil {
			return err
		}
		if len(runIDs) > 0 {
			if err := tx.Where("run_id IN ?", runIDs).Delete(&model.BuildLog{}).Error; err != nil {
				return err
			}
			if err := tx.Where("id IN ?", runIDs).Delete(&model.PipelineRun{}).Error; err != nil {
				return err
			}
		}
		return tx.Delete(&model.Pipeline{}, id).Error
	})
}

// NextRunNumber 获取下一个构建序号
func (r *Repository) NextRunNumber(pipelineID uint) (int, error) {
	var maxNumber int
	err := r.DB.Model(&model.PipelineRun{}).Where("pipeline_id = ?", pipelineID).
		Select("COALESCE(MAX(number), 0)").Scan(&maxNumber).Error
	return maxNumber + 1, err
}

// CreateRun 创建构建记录
func (r *Repository) CreateRun(run *model.PipelineRun) error {
	return r.DB.Create(run).Error
}

// SaveRun 更新构建记录
func (r *Repository) SaveRun(run *model.PipelineRun) error {
	return r.DB.Model(run).Omit("Pipeline", "CreatedAt").Save(run).Error
}

// FindRun 查询构建记录
func (r *Repository) FindRun(id uint) (*model.PipelineRun, error) {
	var run model.PipelineRun
	if err := r.DB.First(&run, id).Error; err != nil {
		return nil, err
	}
	return &run, nil
}

// RunFilter 构建记录查询条件
type RunFilter struct {
	ProjectID  uint
	PipelineID uint
	Status     string
	Page       int
	Size       int
}

// ListRuns 分页查询构建记录
func (r *Repository) ListRuns(f RunFilter) ([]model.PipelineRun, int64, error) {
	limit, offset := paginate(f.Page, f.Size)
	q := r.DB.Model(&model.PipelineRun{})
	if f.ProjectID > 0 {
		q = q.Where("project_id = ?", f.ProjectID)
	}
	if f.PipelineID > 0 {
		q = q.Where("pipeline_id = ?", f.PipelineID)
	}
	if f.Status != "" {
		q = q.Where("status = ?", f.Status)
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var runs []model.PipelineRun
	err := q.Preload("Pipeline").Order("id desc").Limit(limit).Offset(offset).Find(&runs).Error
	return runs, total, err
}

// AppendLogs 批量写入构建日志
func (r *Repository) AppendLogs(logs []model.BuildLog) error {
	if len(logs) == 0 {
		return nil
	}
	return r.DB.CreateInBatches(logs, 100).Error
}

// ListLogs 查询构建日志（afterID 用于增量拉取）
func (r *Repository) ListLogs(runID, afterID uint, limit int) ([]model.BuildLog, error) {
	var logs []model.BuildLog
	if limit <= 0 || limit > 2000 {
		limit = 1000
	}
	q := r.DB.Where("run_id = ?", runID)
	if afterID > 0 {
		q = q.Where("id > ?", afterID)
	}
	err := q.Order("id asc").Limit(limit).Find(&logs).Error
	return logs, err
}

// CountPipelines 流水线总数
func (r *Repository) CountPipelines() (int64, error) {
	var total int64
	err := r.DB.Model(&model.Pipeline{}).Count(&total).Error
	return total, err
}

// CountRunsByStatus 统计构建状态数量
func (r *Repository) CountRunsByStatus(status string) (int64, error) {
	var total int64
	q := r.DB.Model(&model.PipelineRun{})
	if status != "" {
		q = q.Where("status = ?", status)
	}
	err := q.Count(&total).Error
	return total, err
}

// RecentRuns 最近构建记录
func (r *Repository) RecentRuns(limit int) ([]model.PipelineRun, error) {
	var runs []model.PipelineRun
	err := r.DB.Preload("Pipeline").Order("id desc").Limit(limit).Find(&runs).Error
	return runs, err
}

// AvgDurationMs 成功构建平均耗时
func (r *Repository) AvgDurationMs() (float64, error) {
	var avg float64
	err := r.DB.Model(&model.PipelineRun{}).Where("status = ?", model.RunStatusSuccess).
		Select("COALESCE(AVG(duration_ms), 0)").Scan(&avg).Error
	return avg, err
}

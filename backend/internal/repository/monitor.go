package repository

import (
	"time"

	"devops-sphere/backend/internal/model"
)

// ListAlertRules 查询告警规则
func (r *Repository) ListAlertRules(projectID uint) ([]model.AlertRule, error) {
	var list []model.AlertRule
	q := r.DB.Model(&model.AlertRule{})
	if projectID > 0 {
		q = q.Where("project_id = ?", projectID)
	}
	err := q.Order("id desc").Find(&list).Error
	return list, err
}

// FindAlertRule 查询告警规则
func (r *Repository) FindAlertRule(id uint) (*model.AlertRule, error) {
	var rule model.AlertRule
	if err := r.DB.First(&rule, id).Error; err != nil {
		return nil, err
	}
	return &rule, nil
}

// ListEnabledAlertRules 查询启用的告警规则
func (r *Repository) ListEnabledAlertRules() ([]model.AlertRule, error) {
	var list []model.AlertRule
	err := r.DB.Where("enabled = ?", true).Find(&list).Error
	return list, err
}

// CreateAlertRule 创建告警规则
func (r *Repository) CreateAlertRule(rule *model.AlertRule) error {
	return r.DB.Create(rule).Error
}

// SaveAlertRule 更新告警规则
func (r *Repository) SaveAlertRule(rule *model.AlertRule) error {
	return r.DB.Model(rule).Omit("CreatedAt").Save(rule).Error
}

// DeleteAlertRule 删除告警规则
func (r *Repository) DeleteAlertRule(id uint) error {
	return r.DB.Delete(&model.AlertRule{}, id).Error
}

// CreateAlertRecord 创建告警记录
func (r *Repository) CreateAlertRecord(record *model.AlertRecord) error {
	return r.DB.Create(record).Error
}

// FiringRecord 查询规则当前未恢复的告警
func (r *Repository) FiringRecord(ruleID uint) (*model.AlertRecord, error) {
	var record model.AlertRecord
	err := r.DB.Where("rule_id = ? AND status = ?", ruleID, model.AlertStatusFiring).
		Order("id desc").First(&record).Error
	if err != nil {
		return nil, err
	}
	return &record, nil
}

// ResolveAlertRecord 恢复告警
func (r *Repository) ResolveAlertRecord(id uint, at time.Time) error {
	return r.DB.Model(&model.AlertRecord{}).Where("id = ?", id).
		Updates(map[string]any{"status": model.AlertStatusResolved, "resolved_at": at}).Error
}

// AlertFilter 告警记录查询条件
type AlertFilter struct {
	ProjectID uint
	Status    string
	Page      int
	Size      int
}

// ListAlertRecords 分页查询告警记录
func (r *Repository) ListAlertRecords(f AlertFilter) ([]model.AlertRecord, int64, error) {
	limit, offset := paginate(f.Page, f.Size)
	q := r.DB.Model(&model.AlertRecord{})
	if f.ProjectID > 0 {
		q = q.Where("project_id = ?", f.ProjectID)
	}
	if f.Status != "" {
		q = q.Where("status = ?", f.Status)
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var list []model.AlertRecord
	err := q.Order("id desc").Limit(limit).Offset(offset).Find(&list).Error
	return list, total, err
}

// CountFiringAlerts 未恢复告警数量
func (r *Repository) CountFiringAlerts() (int64, error) {
	var total int64
	err := r.DB.Model(&model.AlertRecord{}).Where("status = ?", model.AlertStatusFiring).Count(&total).Error
	return total, err
}

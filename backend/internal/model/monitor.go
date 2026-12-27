package model

import "time"

// 告警指标
const (
	MetricCPU         = "cpu"
	MetricMemory      = "memory"
	MetricDisk        = "disk"
	MetricServiceDown = "service_down"
)

// 告警状态
const (
	AlertStatusFiring   = "firing"
	AlertStatusResolved = "resolved"
)

// 告警级别
const (
	AlertLevelWarning  = "warning"
	AlertLevelCritical = "critical"
)

// AlertRule 告警规则
type AlertRule struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	ProjectID uint      `gorm:"index;not null" json:"projectId"`
	Name      string    `gorm:"size:128;not null" json:"name"`
	Metric    string    `gorm:"size:32;not null" json:"metric"`
	Operator  string    `gorm:"size:8;default:gt" json:"operator"`
	Threshold float64   `json:"threshold"`
	Level     string    `gorm:"size:16;default:warning" json:"level"`
	Channels  string    `gorm:"size:255" json:"channels"` // 逗号分隔：email,webhook,dingtalk
	Enabled   bool      `gorm:"default:true" json:"enabled"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

// TableName 指定表名
func (AlertRule) TableName() string { return "alert_rules" }

// AlertRecord 告警记录
type AlertRecord struct {
	ID         uint       `gorm:"primaryKey" json:"id"`
	RuleID     uint       `gorm:"index" json:"ruleId"`
	ProjectID  uint       `gorm:"index" json:"projectId"`
	RuleName   string     `gorm:"size:128" json:"ruleName"`
	Metric     string     `gorm:"size:32" json:"metric"`
	Level      string     `gorm:"size:16" json:"level"`
	Message    string     `gorm:"size:512" json:"message"`
	Value      float64    `json:"value"`
	Status     string     `gorm:"size:16;default:firing" json:"status"`
	FiredAt    time.Time  `json:"firedAt"`
	ResolvedAt *time.Time `json:"resolvedAt"`
}

// TableName 指定表名
func (AlertRecord) TableName() string { return "alert_records" }

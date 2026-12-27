package service

import (
	"context"
	"fmt"
	"log/slog"
	"math"
	"math/rand"
	"time"

	"devops-sphere/backend/internal/model"
	"devops-sphere/backend/internal/repository"
	"devops-sphere/backend/pkg/errs"
)

// MonitorService 监控看板与告警
type MonitorService struct {
	repo      *repository.Repository
	startedAt time.Time
}

// NewMonitorService 创建监控服务
func NewMonitorService(repo *repository.Repository) *MonitorService {
	return &MonitorService{repo: repo, startedAt: time.Now()}
}

// DashboardStats 看板统计
type DashboardStats struct {
	Projects      int64   `json:"projects"`
	Pipelines     int64   `json:"pipelines"`
	Runs          int64   `json:"runs"`
	RunningRuns   int64   `json:"runningRuns"`
	SuccessRate   float64 `json:"successRate"`
	Deployments   int64   `json:"deployments"`
	FiringAlerts  int64   `json:"firingAlerts"`
	Users         int64   `json:"users"`
	Artifacts     int64   `json:"artifacts"`
	Configs       int64   `json:"configs"`
	AvgDurationMs float64 `json:"avgDurationMs"`
	UptimeSeconds int64   `json:"uptimeSeconds"`
}

// MetricPoint 指标点
type MetricPoint struct {
	Time  string  `json:"time"`
	Value float64 `json:"value"`
}

// MetricSeries 指标时序
type MetricSeries struct {
	Name   string        `json:"name"`
	Label  string        `json:"label"`
	Unit   string        `json:"unit"`
	Points []MetricPoint `json:"points"`
}

// ResourceMetrics 资源使用率
type ResourceMetrics struct {
	CPU       float64        `json:"cpu"`
	Memory    float64        `json:"memory"`
	Disk      float64        `json:"disk"`
	Series    []MetricSeries `json:"series"`
	UpdatedAt time.Time      `json:"updatedAt"`
}

// Dashboard 看板数据
type Dashboard struct {
	Stats        DashboardStats      `json:"stats"`
	Resources    ResourceMetrics     `json:"resources"`
	RecentRuns   []model.PipelineRun `json:"recentRuns"`
	RecentAlerts []model.AlertRecord `json:"recentAlerts"`
}

// GetDashboard 聚合看板数据
func (s *MonitorService) GetDashboard() (*Dashboard, error) {
	stats := DashboardStats{UptimeSeconds: int64(time.Since(s.startedAt).Seconds())}
	stats.Projects, _ = s.repo.CountProjects()
	stats.Pipelines, _ = s.repo.CountPipelines()
	stats.Runs, _ = s.repo.CountRunsByStatus("")
	stats.RunningRuns, _ = s.repo.CountRunsByStatus(model.RunStatusRunning)
	stats.Deployments, _ = s.repo.CountDeployments()
	stats.FiringAlerts, _ = s.repo.CountFiringAlerts()
	stats.Users, _ = s.repo.CountUsers()
	stats.Artifacts, _ = s.repo.CountArtifacts()
	stats.Configs, _ = s.repo.CountConfigItems()
	stats.AvgDurationMs, _ = s.repo.AvgDurationMs()

	success, _ := s.repo.CountRunsByStatus(model.RunStatusSuccess)
	if stats.Runs > 0 {
		stats.SuccessRate = math.Round(float64(success)/float64(stats.Runs)*1000) / 10
	}

	recentRuns, _ := s.repo.RecentRuns(8)
	recentAlerts, _, _ := s.repo.ListAlertRecords(repository.AlertFilter{Page: 1, Size: 5})

	return &Dashboard{
		Stats:        stats,
		Resources:    s.GetResources(),
		RecentRuns:   recentRuns,
		RecentAlerts: recentAlerts,
	}, nil
}

// GetResources 生成最近 30 分钟资源使用率时序（本地演示数据，可替换为 Prometheus 数据源）
func (s *MonitorService) GetResources() ResourceMetrics {
	now := time.Now()
	metrics := []struct {
		name, label string
		base, amp   float64
	}{
		{"cpu", "CPU 使用率", 42, 16},
		{"memory", "内存使用率", 63, 8},
		{"disk", "磁盘使用率", 55, 3},
	}

	series := make([]MetricSeries, 0, len(metrics))
	latest := make(map[string]float64, len(metrics))
	for _, m := range metrics {
		points := make([]MetricPoint, 0, 30)
		for i := 29; i >= 0; i-- {
			t := now.Add(-time.Duration(i) * time.Minute)
			wave := m.amp * math.Sin(float64(t.Unix())/600+m.base)
			value := m.base + wave + rand.Float64()*4
			value = math.Round(math.Max(1, math.Min(99, value))*10) / 10
			latest[m.name] = value
			points = append(points, MetricPoint{Time: t.Format("15:04"), Value: value})
		}
		series = append(series, MetricSeries{Name: m.name, Label: m.label, Unit: "%", Points: points})
	}

	return ResourceMetrics{
		CPU:       latest["cpu"],
		Memory:    latest["memory"],
		Disk:      latest["disk"],
		Series:    series,
		UpdatedAt: now,
	}
}

// ServiceHealth 组件健康状态
type ServiceHealth struct {
	Name      string `json:"name"`
	Status    string `json:"status"`
	LatencyMs int64  `json:"latencyMs"`
	Message   string `json:"message,omitempty"`
}

// Health 检查平台关键组件状态
func (s *MonitorService) Health(ctx context.Context) []ServiceHealth {
	items := make([]ServiceHealth, 0, 3)
	start := time.Now()
	status, message := "up", ""
	sqlDB, err := s.repo.DB.DB()
	if err != nil {
		status, message = "down", "数据库连接不可用"
	} else if pingErr := sqlDB.PingContext(ctx); pingErr != nil {
		status, message = "down", pingErr.Error()
	}
	dbName := "PostgreSQL"
	if s.repo.DB.Dialector.Name() == "sqlite" {
		dbName = "SQLite"
	}
	items = append(items, ServiceHealth{Name: dbName, Status: status, LatencyMs: time.Since(start).Milliseconds(), Message: message})
	items = append(items, ServiceHealth{Name: "API 服务", Status: "up", LatencyMs: 0})
	items = append(items, ServiceHealth{Name: "构建执行器", Status: "up", LatencyMs: 0})
	return items
}

// AlertRuleInput 告警规则参数
type AlertRuleInput struct {
	ProjectID uint
	Name      string
	Metric    string
	Operator  string
	Threshold float64
	Level     string
	Channels  string
	Enabled   bool
}

// ListAlertRules 查询告警规则
func (s *MonitorService) ListAlertRules(projectID uint) ([]model.AlertRule, error) {
	return s.repo.ListAlertRules(projectID)
}

// CreateAlertRule 创建告警规则
func (s *MonitorService) CreateAlertRule(in AlertRuleInput) (*model.AlertRule, error) {
	if err := validateAlertRule(&in); err != nil {
		return nil, err
	}
	if _, err := s.repo.FindProject(in.ProjectID); err != nil {
		return nil, errs.NotFound("项目不存在")
	}
	rule := &model.AlertRule{
		ProjectID: in.ProjectID,
		Name:      in.Name,
		Metric:    in.Metric,
		Operator:  in.Operator,
		Threshold: in.Threshold,
		Level:     in.Level,
		Channels:  in.Channels,
		Enabled:   in.Enabled,
	}
	if err := s.repo.CreateAlertRule(rule); err != nil {
		return nil, errs.Internal("创建告警规则失败", err)
	}
	return rule, nil
}

// UpdateAlertRule 更新告警规则
func (s *MonitorService) UpdateAlertRule(id uint, in AlertRuleInput) error {
	rule, err := s.repo.FindAlertRule(id)
	if err != nil {
		return errs.NotFound("告警规则不存在")
	}
	if err := validateAlertRule(&in); err != nil {
		return err
	}
	rule.Name = in.Name
	rule.Metric = in.Metric
	rule.Operator = in.Operator
	rule.Threshold = in.Threshold
	rule.Level = in.Level
	rule.Channels = in.Channels
	rule.Enabled = in.Enabled
	if err := s.repo.SaveAlertRule(rule); err != nil {
		return errs.Internal("更新告警规则失败", err)
	}
	return nil
}

// DeleteAlertRule 删除告警规则
func (s *MonitorService) DeleteAlertRule(id uint) error {
	if err := s.repo.DeleteAlertRule(id); err != nil {
		return errs.Internal("删除告警规则失败", err)
	}
	return nil
}

// ListAlertRecords 查询告警记录
func (s *MonitorService) ListAlertRecords(filter repository.AlertFilter) ([]model.AlertRecord, int64, error) {
	return s.repo.ListAlertRecords(filter)
}

// StartEvaluator 启动告警规则评估循环
func (s *MonitorService) StartEvaluator(ctx context.Context, interval time.Duration) {
	if interval <= 0 {
		interval = 30 * time.Second
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			s.evaluateRules()
		}
	}
}

// evaluateRules 评估所有启用的告警规则
func (s *MonitorService) evaluateRules() {
	rules, err := s.repo.ListEnabledAlertRules()
	if err != nil {
		slog.Error("加载告警规则失败", "error", err)
		return
	}
	resources := s.GetResources()
	values := map[string]float64{
		model.MetricCPU:    resources.CPU,
		model.MetricMemory: resources.Memory,
		model.MetricDisk:   resources.Disk,
	}
	for _, rule := range rules {
		value, ok := values[rule.Metric]
		if !ok {
			continue // service_down 等外部探测指标暂不自动评估
		}
		breach := compareMetric(value, rule.Operator, rule.Threshold)
		record, err := s.repo.FiringRecord(rule.ID)
		if breach && err != nil {
			fired := &model.AlertRecord{
				RuleID:    rule.ID,
				ProjectID: rule.ProjectID,
				RuleName:  rule.Name,
				Metric:    rule.Metric,
				Level:     rule.Level,
				Message: fmt.Sprintf("%s 当前值 %.1f%%，触发阈值 %s %.1f%%",
					rule.Metric, value, rule.Operator, rule.Threshold),
				Value:   value,
				Status:  model.AlertStatusFiring,
				FiredAt: time.Now(),
			}
			if err := s.repo.CreateAlertRecord(fired); err != nil {
				slog.Error("写入告警记录失败", "error", err)
				continue
			}
			s.notify(rule, fired)
		} else if !breach && err == nil {
			_ = s.repo.ResolveAlertRecord(record.ID, time.Now())
		}
	}
}

// notify 告警通知，预留邮件 / Webhook / 钉钉渠道
func (s *MonitorService) notify(rule model.AlertRule, record *model.AlertRecord) {
	slog.Warn("触发告警通知",
		"rule", rule.Name,
		"level", rule.Level,
		"metric", rule.Metric,
		"value", record.Value,
		"threshold", rule.Threshold,
		"channels", rule.Channels,
	)
}

// compareMetric 比较指标与阈值
func compareMetric(value float64, operator string, threshold float64) bool {
	switch operator {
	case "gt":
		return value > threshold
	case "gte":
		return value >= threshold
	case "lt":
		return value < threshold
	case "lte":
		return value <= threshold
	case "eq":
		return math.Abs(value-threshold) < 0.001
	default:
		return value > threshold
	}
}

// validateAlertRule 校验并归一化告警规则参数
func validateAlertRule(in *AlertRuleInput) error {
	if in.Name == "" {
		return errs.BadRequest("规则名称不能为空")
	}
	switch in.Metric {
	case model.MetricCPU, model.MetricMemory, model.MetricDisk, model.MetricServiceDown:
	default:
		return errs.BadRequest("不支持的监控指标")
	}
	switch in.Operator {
	case "gt", "gte", "lt", "lte", "eq":
	default:
		in.Operator = "gt"
	}
	if in.Level != model.AlertLevelWarning && in.Level != model.AlertLevelCritical {
		in.Level = model.AlertLevelWarning
	}
	return nil
}

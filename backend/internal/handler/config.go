package handler

import (
	"github.com/gin-gonic/gin"

	"devops-sphere/backend/internal/repository"
	"devops-sphere/backend/internal/service"
	"devops-sphere/backend/pkg/errs"
	"devops-sphere/backend/pkg/response"
)

// ConfigHandler 配置中心接口
type ConfigHandler struct {
	svc *service.ConfigService
}

// NewConfigHandler 创建配置 Handler
func NewConfigHandler(svc *service.ConfigService) *ConfigHandler {
	return &ConfigHandler{svc: svc}
}

// List 配置列表（敏感值脱敏）
func (h *ConfigHandler) List(c *gin.Context) {
	items, err := h.svc.List(queryUint(c, "projectId"), queryUint(c, "environmentId"))
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, items)
}

type configReq struct {
	ProjectID     uint   `json:"projectId" binding:"required"`
	EnvironmentID uint   `json:"environmentId"`
	Key           string `json:"key" binding:"required"`
	Value         string `json:"value"`
	IsSecret      bool   `json:"isSecret"`
	Description   string `json:"description"`
}

// Create 创建配置
func (h *ConfigHandler) Create(c *gin.Context) {
	var req configReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, errs.BadRequest("参数校验失败: "+err.Error()))
		return
	}
	item, err := h.svc.Create(service.ConfigInput{
		ProjectID: req.ProjectID, EnvironmentID: req.EnvironmentID, Key: req.Key,
		Value: req.Value, IsSecret: req.IsSecret, Description: req.Description,
	})
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, item)
}

// Update 更新配置
func (h *ConfigHandler) Update(c *gin.Context) {
	id, err := paramID(c, "id")
	if err != nil {
		response.Fail(c, err)
		return
	}
	var req configReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, errs.BadRequest("参数校验失败"))
		return
	}
	if err := h.svc.Update(id, service.ConfigInput{
		ProjectID: req.ProjectID, EnvironmentID: req.EnvironmentID, Key: req.Key,
		Value: req.Value, IsSecret: req.IsSecret, Description: req.Description,
	}); err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, gin.H{"updated": true})
}

// Delete 删除配置
func (h *ConfigHandler) Delete(c *gin.Context) {
	id, err := paramID(c, "id")
	if err != nil {
		response.Fail(c, err)
		return
	}
	if err := h.svc.Delete(id); err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, gin.H{"deleted": true})
}

// Reveal 查看明文
func (h *ConfigHandler) Reveal(c *gin.Context) {
	id, err := paramID(c, "id")
	if err != nil {
		response.Fail(c, err)
		return
	}
	value, err := h.svc.Reveal(id)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, gin.H{"value": value})
}

// MonitorHandler 监控接口
type MonitorHandler struct {
	svc *service.MonitorService
}

// NewMonitorHandler 创建监控 Handler
func NewMonitorHandler(svc *service.MonitorService) *MonitorHandler {
	return &MonitorHandler{svc: svc}
}

// Dashboard 监控看板
func (h *MonitorHandler) Dashboard(c *gin.Context) {
	dashboard, err := h.svc.GetDashboard()
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, dashboard)
}

// Resources 资源使用率
func (h *MonitorHandler) Resources(c *gin.Context) {
	response.OK(c, h.svc.GetResources())
}

// Health 健康检查
func (h *MonitorHandler) Health(c *gin.Context) {
	response.OK(c, h.svc.Health(c.Request.Context()))
}

// AlertRules 告警规则列表
func (h *MonitorHandler) AlertRules(c *gin.Context) {
	rules, err := h.svc.ListAlertRules(queryUint(c, "projectId"))
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, rules)
}

type alertRuleReq struct {
	ProjectID uint    `json:"projectId" binding:"required"`
	Name      string  `json:"name" binding:"required"`
	Metric    string  `json:"metric" binding:"required"`
	Operator  string  `json:"operator"`
	Threshold float64 `json:"threshold"`
	Level     string  `json:"level"`
	Channels  string  `json:"channels"`
	Enabled   bool    `json:"enabled"`
}

func (r alertRuleReq) toInput() service.AlertRuleInput {
	return service.AlertRuleInput{
		ProjectID: r.ProjectID, Name: r.Name, Metric: r.Metric, Operator: r.Operator,
		Threshold: r.Threshold, Level: r.Level, Channels: r.Channels, Enabled: r.Enabled,
	}
}

// CreateAlertRule 创建告警规则
func (h *MonitorHandler) CreateAlertRule(c *gin.Context) {
	var req alertRuleReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, errs.BadRequest("参数校验失败: "+err.Error()))
		return
	}
	rule, err := h.svc.CreateAlertRule(req.toInput())
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, rule)
}

// UpdateAlertRule 更新告警规则
func (h *MonitorHandler) UpdateAlertRule(c *gin.Context) {
	id, err := paramID(c, "id")
	if err != nil {
		response.Fail(c, err)
		return
	}
	var req alertRuleReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, errs.BadRequest("参数校验失败"))
		return
	}
	if err := h.svc.UpdateAlertRule(id, req.toInput()); err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, gin.H{"updated": true})
}

// DeleteAlertRule 删除告警规则
func (h *MonitorHandler) DeleteAlertRule(c *gin.Context) {
	id, err := paramID(c, "id")
	if err != nil {
		response.Fail(c, err)
		return
	}
	if err := h.svc.DeleteAlertRule(id); err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, gin.H{"deleted": true})
}

// AlertRecords 告警记录列表
func (h *MonitorHandler) AlertRecords(c *gin.Context) {
	page, size := pageQuery(c)
	list, total, err := h.svc.ListAlertRecords(repository.AlertFilter{
		ProjectID: queryUint(c, "projectId"),
		Status:    c.Query("status"),
		Page:      page,
		Size:      size,
	})
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OKPage(c, list, response.Page{Total: total, Page: page, PageSize: size})
}

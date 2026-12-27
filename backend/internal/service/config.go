package service

import (
	"strings"

	"devops-sphere/backend/internal/model"
	"devops-sphere/backend/internal/repository"
	"devops-sphere/backend/pkg/crypto"
	"devops-sphere/backend/pkg/errs"
)

// ConfigService 配置中心，敏感值使用 AES-256-GCM 加密存储
type ConfigService struct {
	repo   *repository.Repository
	cipher *crypto.Cipher
}

// NewConfigService 创建配置服务
func NewConfigService(repo *repository.Repository, cipher *crypto.Cipher) *ConfigService {
	return &ConfigService{repo: repo, cipher: cipher}
}

// List 查询配置项（敏感值脱敏返回）
func (s *ConfigService) List(projectID, environmentID uint) ([]model.ConfigItem, error) {
	items, err := s.repo.ListConfigItems(projectID, environmentID)
	if err != nil {
		return nil, errs.Internal("查询配置失败", err)
	}
	for i := range items {
		items[i].MaskedValue = s.displayValue(&items[i])
	}
	return items, nil
}

// ConfigInput 配置项参数
type ConfigInput struct {
	ProjectID     uint
	EnvironmentID uint
	Key           string
	Value         string
	IsSecret      bool
	Description   string
}

// Create 创建配置项
func (s *ConfigService) Create(in ConfigInput) (*model.ConfigItem, error) {
	if strings.TrimSpace(in.Key) == "" {
		return nil, errs.BadRequest("配置键不能为空")
	}
	if _, err := s.repo.FindProject(in.ProjectID); err != nil {
		return nil, errs.NotFound("项目不存在")
	}
	encrypted, err := s.cipher.Encrypt(in.Value)
	if err != nil {
		return nil, errs.Internal("配置加密失败", err)
	}
	item := &model.ConfigItem{
		ProjectID:     in.ProjectID,
		EnvironmentID: in.EnvironmentID,
		Key:           in.Key,
		Value:         encrypted,
		IsSecret:      in.IsSecret,
		Description:   in.Description,
	}
	if err := s.repo.CreateConfigItem(item); err != nil {
		return nil, errs.Internal("创建配置失败", err)
	}
	item.MaskedValue = s.displayValue(item)
	return item, nil
}

// Update 更新配置项，Value 为空时保持原值
func (s *ConfigService) Update(id uint, in ConfigInput) error {
	item, err := s.repo.FindConfigItem(id)
	if err != nil {
		return errs.NotFound("配置项不存在")
	}
	fields := map[string]any{
		"config_key":  in.Key,
		"description": in.Description,
		"is_secret":   in.IsSecret,
	}
	if in.Value != "" {
		encrypted, err := s.cipher.Encrypt(in.Value)
		if err != nil {
			return errs.Internal("配置加密失败", err)
		}
		fields["config_value"] = encrypted
	}
	if err := s.repo.UpdateConfigItemFields(item.ID, fields); err != nil {
		return errs.Internal("更新配置失败", err)
	}
	return nil
}

// Delete 删除配置项
func (s *ConfigService) Delete(id uint) error {
	if _, err := s.repo.FindConfigItem(id); err != nil {
		return errs.NotFound("配置项不存在")
	}
	if err := s.repo.DeleteConfigItem(id); err != nil {
		return errs.Internal("删除配置失败", err)
	}
	return nil
}

// Reveal 解密并返回明文（需要配置查看权限）
func (s *ConfigService) Reveal(id uint) (string, error) {
	item, err := s.repo.FindConfigItem(id)
	if err != nil {
		return "", errs.NotFound("配置项不存在")
	}
	plain, err := s.cipher.Decrypt(item.Value)
	if err != nil {
		return "", errs.Internal("配置解密失败", err)
	}
	return plain, nil
}

// displayValue 敏感配置脱敏展示
func (s *ConfigService) displayValue(item *model.ConfigItem) string {
	plain, err := s.cipher.Decrypt(item.Value)
	if err != nil {
		return "****"
	}
	if item.IsSecret {
		return crypto.Mask(plain)
	}
	return plain
}

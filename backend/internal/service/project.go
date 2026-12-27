package service

import (
	"strings"

	"devops-sphere/backend/internal/model"
	"devops-sphere/backend/internal/repository"
	"devops-sphere/backend/pkg/errs"
)

// ProjectService 项目管理
type ProjectService struct {
	repo *repository.Repository
}

// NewProjectService 创建项目服务
func NewProjectService(repo *repository.Repository) *ProjectService {
	return &ProjectService{repo: repo}
}

// ProjectInput 项目创建/更新参数
type ProjectInput struct {
	Name        string
	Key         string
	Description string
	GitURL      string
}

// ListProjects 分页查询项目
func (s *ProjectService) ListProjects(keyword string, page, size int) ([]model.Project, int64, error) {
	return s.repo.ListProjects(strings.TrimSpace(keyword), page, size)
}

// CreateProject 创建项目，默认初始化 dev/staging/prod 三套环境
func (s *ProjectService) CreateProject(in ProjectInput, ownerID uint) (*model.Project, error) {
	in.Name = strings.TrimSpace(in.Name)
	in.Key = strings.TrimSpace(in.Key)
	if in.Name == "" || in.Key == "" {
		return nil, errs.BadRequest("项目名称与标识不能为空")
	}
	project := &model.Project{
		Name:        in.Name,
		Key:         strings.ToUpper(in.Key),
		Description: in.Description,
		GitURL:      in.GitURL,
		OwnerID:     ownerID,
		Environments: []model.Environment{
			{Name: "开发环境", Type: model.EnvTypeDev, Namespace: in.Key + "-dev", Description: "开发联调环境"},
			{Name: "预发环境", Type: model.EnvTypeStaging, Namespace: in.Key + "-staging", Description: "预发布验证环境"},
			{Name: "生产环境", Type: model.EnvTypeProd, Namespace: in.Key + "-prod", Description: "生产环境，部署需审批"},
		},
	}
	if err := s.repo.CreateProject(project); err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "unique") {
			return nil, errs.Conflict("项目标识已存在")
		}
		return nil, errs.Internal("创建项目失败", err)
	}
	return s.repo.FindProject(project.ID)
}

// GetProject 查询项目详情
func (s *ProjectService) GetProject(id uint) (*model.Project, error) {
	project, err := s.repo.FindProject(id)
	if err != nil {
		return nil, errs.NotFound("项目不存在")
	}
	return project, nil
}

// UpdateProject 更新项目
func (s *ProjectService) UpdateProject(id uint, in ProjectInput) error {
	project, err := s.repo.FindProject(id)
	if err != nil {
		return errs.NotFound("项目不存在")
	}
	if in.Name != "" {
		project.Name = in.Name
	}
	project.Description = in.Description
	project.GitURL = in.GitURL
	if err := s.repo.SaveProject(project); err != nil {
		return errs.Internal("更新项目失败", err)
	}
	return nil
}

// DeleteProject 删除项目
func (s *ProjectService) DeleteProject(id uint) error {
	if _, err := s.repo.FindProject(id); err != nil {
		return errs.NotFound("项目不存在")
	}
	if err := s.repo.DeleteProject(id); err != nil {
		return errs.Internal("删除项目失败", err)
	}
	return nil
}

// MemberInput 成员参数
type MemberInput struct {
	UserID uint
	Role   string
}

// AddMember 添加项目成员
func (s *ProjectService) AddMember(projectID uint, in MemberInput) error {
	if _, err := s.repo.FindProject(projectID); err != nil {
		return errs.NotFound("项目不存在")
	}
	if _, err := s.repo.FindUserByID(in.UserID); err != nil {
		return errs.NotFound("用户不存在")
	}
	switch in.Role {
	case model.ProjectRoleOwner, model.ProjectRoleDeveloper, model.ProjectRoleOps, model.ProjectRoleViewer:
	default:
		return errs.BadRequest("非法的成员角色")
	}
	member := &model.ProjectMember{ProjectID: projectID, UserID: in.UserID, Role: in.Role}
	if err := s.repo.AddProjectMember(member); err != nil {
		return errs.Internal("添加成员失败", err)
	}
	return nil
}

// RemoveMember 移除项目成员
func (s *ProjectService) RemoveMember(projectID, userID uint) error {
	if err := s.repo.RemoveProjectMember(projectID, userID); err != nil {
		return errs.Internal("移除成员失败", err)
	}
	return nil
}

// EnvironmentInput 环境参数
type EnvironmentInput struct {
	Name        string
	Type        string
	Cluster     string
	Namespace   string
	Description string
}

// CreateEnvironment 创建环境
func (s *ProjectService) CreateEnvironment(projectID uint, in EnvironmentInput) (*model.Environment, error) {
	if _, err := s.repo.FindProject(projectID); err != nil {
		return nil, errs.NotFound("项目不存在")
	}
	if strings.TrimSpace(in.Name) == "" {
		return nil, errs.BadRequest("环境名称不能为空")
	}
	env := &model.Environment{
		ProjectID:   projectID,
		Name:        in.Name,
		Type:        in.Type,
		Cluster:     in.Cluster,
		Namespace:   in.Namespace,
		Description: in.Description,
	}
	if env.Type == "" {
		env.Type = model.EnvTypeDev
	}
	if err := s.repo.CreateEnvironment(env); err != nil {
		return nil, errs.Internal("创建环境失败", err)
	}
	return env, nil
}

// UpdateEnvironment 更新环境
func (s *ProjectService) UpdateEnvironment(id uint, in EnvironmentInput) error {
	env, err := s.repo.FindEnvironment(id)
	if err != nil {
		return errs.NotFound("环境不存在")
	}
	env.Name = in.Name
	env.Type = in.Type
	env.Cluster = in.Cluster
	env.Namespace = in.Namespace
	env.Description = in.Description
	if err := s.repo.SaveEnvironment(env); err != nil {
		return errs.Internal("更新环境失败", err)
	}
	return nil
}

// DeleteEnvironment 删除环境
func (s *ProjectService) DeleteEnvironment(id uint) error {
	if err := s.repo.DeleteEnvironment(id); err != nil {
		return errs.Internal("删除环境失败", err)
	}
	return nil
}

// Package bootstrap 初始化系统内置数据：权限点、角色、管理员账号与演示数据。
package bootstrap

import (
	"log/slog"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"devops-sphere/backend/internal/model"
	"devops-sphere/backend/internal/repository"
)

// PermDef 权限点定义
type PermDef struct {
	Code string
	Name string
	Type string
	Path string
	Icon string
	Sort int
}

// 权限点定义：menu 类型作为前端菜单，api 类型用于接口鉴权
var permissionDefs = []PermDef{
	{"dashboard:view", "仪表盘", "menu", "/dashboard", "Odometer", 1},
	{"project:list", "项目管理", "menu", "/projects", "Folder", 2},
	{"project:create", "创建项目", "api", "", "", 0},
	{"project:update", "编辑项目", "api", "", "", 0},
	{"project:delete", "删除项目", "api", "", "", 0},
	{"project:member", "项目成员管理", "api", "", "", 0},
	{"pipeline:list", "流水线", "api", "", "", 0},
	{"pipeline:create", "创建流水线", "api", "", "", 0},
	{"pipeline:update", "编辑流水线", "api", "", "", 0},
	{"pipeline:delete", "删除流水线", "api", "", "", 0},
	{"pipeline:run", "触发构建", "api", "", "", 0},
	{"deployment:list", "部署管理", "api", "", "", 0},
	{"deployment:create", "发起部署", "api", "", "", 0},
	{"deployment:approve", "部署审批", "api", "", "", 0},
	{"deployment:rollback", "部署回滚", "api", "", "", 0},
	{"artifact:list", "制品仓库", "menu", "/artifacts", "Box", 5},
	{"artifact:create", "登记制品", "api", "", "", 0},
	{"image:list", "镜像管理", "api", "", "", 0},
	{"image:create", "登记镜像", "api", "", "", 0},
	{"image:delete", "删除镜像", "api", "", "", 0},
	{"config:list", "配置中心", "api", "", "", 0},
	{"config:update", "配置变更", "api", "", "", 0},
	{"monitor:view", "监控看板", "api", "", "", 0},
	{"alert:list", "告警中心", "api", "", "", 0},
	{"alert:update", "告警规则维护", "api", "", "", 0},
	{"user:list", "用户管理", "menu", "/users", "User", 9},
	{"user:create", "创建用户", "api", "", "", 0},
	{"user:update", "编辑用户", "api", "", "", 0},
	{"user:delete", "删除用户", "api", "", "", 0},
	{"role:list", "角色权限", "menu", "/roles", "UserFilled", 10},
	{"role:create", "创建角色", "api", "", "", 0},
	{"role:update", "编辑角色", "api", "", "", 0},
	{"role:delete", "删除角色", "api", "", "", 0},
}

type roleDef struct {
	Name  string
	Code  string
	Desc  string
	Perms []string // 为空表示拥有全部权限
}

var roleDefs = []roleDef{
	{"管理员", "admin", "平台超级管理员，拥有全部权限", nil},
	{"开发者", "developer", "可创建项目与流水线、触发构建", []string{
		"dashboard:view", "project:list", "project:create", "project:update", "project:member",
		"pipeline:list", "pipeline:create", "pipeline:update", "pipeline:run",
		"deployment:list", "deployment:create", "artifact:list", "artifact:create",
		"image:list", "image:create",
		"config:list", "config:update", "monitor:view", "alert:list",
	}},
	{"运维", "ops", "负责部署、审批、告警处理与集群接入", []string{
		"dashboard:view", "project:list", "pipeline:list", "pipeline:run",
		"deployment:list", "deployment:create", "deployment:approve", "deployment:rollback",
		"image:list", "image:create", "image:delete",
		"artifact:list", "config:list", "config:update",
		"monitor:view", "alert:list", "alert:update",
	}},
	{"只读", "viewer", "仅可查看平台数据", []string{
		"dashboard:view", "project:list", "pipeline:list", "deployment:list",
		"image:list", "artifact:list", "monitor:view", "alert:list",
	}},
}

// Seed 执行初始化，可重复执行（幂等）。extraPerms 与 roleGrants 由扩展注入。
func Seed(repo *repository.Repository, extraPerms []PermDef, roleGrants map[string][]string) error {
	perms, err := seedPermissions(repo, extraPerms)
	if err != nil {
		return err
	}
	if err := seedRoles(repo, perms, roleGrants); err != nil {
		return err
	}
	admin, err := seedAdmin(repo)
	if err != nil {
		return err
	}
	if admin != nil {
		if err := seedDemo(repo, admin); err != nil {
			slog.Warn("初始化演示数据失败", "error", err)
		}
	}
	return nil
}

func seedPermissions(repo *repository.Repository, extraPerms []PermDef) (map[string]model.Permission, error) {
	result := make(map[string]model.Permission)
	defs := make([]PermDef, 0, len(permissionDefs)+len(extraPerms))
	defs = append(defs, permissionDefs...)
	defs = append(defs, extraPerms...)
	for _, def := range defs {
		perm := model.Permission{
			Code: def.Code, Name: def.Name, Type: def.Type,
			Path: def.Path, Icon: def.Icon, Sort: def.Sort,
		}
		var existing model.Permission
		err := repo.DB.Where("code = ?", def.Code).First(&existing).Error
		if err == nil {
			// 内置权限点以代码定义为准，同步类型与菜单配置（如菜单项改为项目内标签后清空 path）
			if existing.Name != def.Name || existing.Type != def.Type || existing.Path != def.Path ||
				existing.Icon != def.Icon || existing.Sort != def.Sort {
				existing.Name, existing.Type = def.Name, def.Type
				existing.Path, existing.Icon, existing.Sort = def.Path, def.Icon, def.Sort
				if err := repo.DB.Save(&existing).Error; err != nil {
					return nil, err
				}
			}
			result[def.Code] = existing
			continue
		}
		if err != gorm.ErrRecordNotFound {
			return nil, err
		}
		if err := repo.DB.Create(&perm).Error; err != nil {
			return nil, err
		}
		result[def.Code] = perm
	}
	slog.Info("权限点初始化完成", "count", len(result))
	return result, nil
}

func seedRoles(repo *repository.Repository, perms map[string]model.Permission, roleGrants map[string][]string) error {
	all := make([]model.Permission, 0, len(perms))
	for _, perm := range perms {
		all = append(all, perm)
	}

	for _, def := range roleDefs {
		// 计算该角色应具备的权限：Perms 为空表示全部权限（管理员）
		desired := all
		if len(def.Perms) > 0 {
			codes := make([]string, 0, len(def.Perms)+len(roleGrants[def.Code]))
			codes = append(codes, def.Perms...)
			codes = append(codes, roleGrants[def.Code]...)
			seen := make(map[string]struct{}, len(codes))
			desired = make([]model.Permission, 0, len(codes))
			for _, code := range codes {
				if _, ok := seen[code]; ok {
					continue
				}
				seen[code] = struct{}{}
				if perm, ok := perms[code]; ok {
					desired = append(desired, perm)
				}
			}
		}

		var existing model.Role
		err := repo.DB.Preload("Permissions").Where("code = ?", def.Code).First(&existing).Error
		if err == nil {
			// 已存在的内置角色：仅补齐新增权限点，不覆盖管理员的自定义配置
			granted := make(map[uint]struct{}, len(existing.Permissions))
			for _, perm := range existing.Permissions {
				granted[perm.ID] = struct{}{}
			}
			missing := make([]model.Permission, 0)
			for _, perm := range desired {
				if _, ok := granted[perm.ID]; !ok {
					missing = append(missing, perm)
				}
			}
			if len(missing) > 0 {
				if err := repo.DB.Model(&existing).Association("Permissions").Append(missing); err != nil {
					return err
				}
			}
			continue
		}
		if err != gorm.ErrRecordNotFound {
			return err
		}
		role := model.Role{Name: def.Name, Code: def.Code, Description: def.Desc, Permissions: desired}
		if err := repo.DB.Create(&role).Error; err != nil {
			return err
		}
		slog.Info("角色初始化完成", "code", def.Code, "permissions", len(desired))
	}
	return nil
}

func seedAdmin(repo *repository.Repository) (*model.User, error) {
	var admin model.User
	err := repo.DB.Preload("Roles").Where("username = ?", "admin").First(&admin).Error
	if err == nil {
		return &admin, nil
	}
	if err != gorm.ErrRecordNotFound {
		return nil, err
	}
	hash, err := bcrypt.GenerateFromPassword([]byte("admin123"), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	var adminRole model.Role
	if err := repo.DB.Where("code = ?", "admin").First(&adminRole).Error; err != nil {
		return nil, err
	}
	admin = model.User{
		Username: "admin",
		Email:    "admin@devops.local",
		Nickname: "平台管理员",
		Password: string(hash),
		Status:   model.UserStatusEnabled,
		Roles:    []model.Role{adminRole},
	}
	if err := repo.DB.Create(&admin).Error; err != nil {
		return nil, err
	}
	slog.Info("管理员账号已创建", "username", "admin", "password", "admin123")
	return &admin, nil
}

// seedDemo 初始化演示项目与流水线，便于首次启动直接体验
func seedDemo(repo *repository.Repository, admin *model.User) error {
	var count int64
	if err := repo.DB.Model(&model.Project{}).Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return nil
	}

	project := model.Project{
		Name:        "示例应用",
		Key:         "DEMO",
		Description: "内置演示项目：包含一套可运行的示例流水线",
		GitURL:      "https://github.com/example/demo-app.git",
		OwnerID:     admin.ID,
	}
	project.Environments = []model.Environment{
		{Name: "开发环境", Type: model.EnvTypeDev, Namespace: "demo-dev", Description: "开发联调环境"},
		{Name: "预发环境", Type: model.EnvTypeStaging, Namespace: "demo-staging", Description: "预发布验证环境"},
		{Name: "生产环境", Type: model.EnvTypeProd, Namespace: "demo-prod", Description: "生产环境，部署需审批"},
	}
	if err := repo.CreateProject(&project); err != nil {
		return err
	}

	pipeline := model.Pipeline{
		ProjectID:   project.ID,
		Name:        "示例流水线",
		Description: "构建 → 测试 → 归档，演示日志实时推送",
		TriggerType: model.TriggerManual,
		Enabled:     true,
		Stages: []model.PipelineStage{
			{Name: "构建", Sort: 1, Tasks: []model.PipelineTask{
				{Name: "安装依赖", Type: model.TaskShell, Command: "echo 正在安装依赖...", Sort: 1},
				{Name: "编译代码", Type: model.TaskShell, Command: "echo 编译完成，生成可执行文件", Sort: 2},
			}},
			{Name: "测试", Sort: 2, Tasks: []model.PipelineTask{
				{Name: "单元测试", Type: model.TaskShell, Command: "echo 运行单元测试... 全部通过", Sort: 1},
			}},
			{Name: "归档", Sort: 3, Tasks: []model.PipelineTask{
				{Name: "上传制品", Type: model.TaskArtifactUpload, Sort: 1},
			}},
		},
	}
	pipeline.WebhookToken = "demo-webhook-token"
	if err := repo.CreatePipeline(&pipeline); err != nil {
		return err
	}

	rule := model.AlertRule{
		ProjectID: project.ID,
		Name:      "CPU 使用率过高",
		Metric:    model.MetricCPU,
		Operator:  "gt",
		Threshold: 80,
		Level:     model.AlertLevelWarning,
		Channels:  "email,dingtalk",
		Enabled:   true,
	}
	if err := repo.CreateAlertRule(&rule); err != nil {
		return err
	}
	slog.Info("演示项目初始化完成", "project", project.Name)
	return nil
}

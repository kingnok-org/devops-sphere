package service

import (
	"strings"

	"golang.org/x/crypto/bcrypt"

	"devops-sphere/backend/internal/model"
	"devops-sphere/backend/internal/repository"
	"devops-sphere/backend/pkg/errs"
)

// UserService 用户与角色管理
type UserService struct {
	repo *repository.Repository
}

// NewUserService 创建用户服务
func NewUserService(repo *repository.Repository) *UserService {
	return &UserService{repo: repo}
}

// ListUsers 分页查询用户
func (s *UserService) ListUsers(keyword string, page, size int) ([]model.User, int64, error) {
	return s.repo.ListUsers(strings.TrimSpace(keyword), page, size)
}

// CreateUserInput 创建用户参数
type CreateUserInput struct {
	Username string
	Email    string
	Password string
	Nickname string
	RoleIDs  []uint
	Status   *int
}

// CreateUser 管理员创建用户
func (s *UserService) CreateUser(in CreateUserInput) (*model.User, error) {
	if len(in.Username) < 3 {
		return nil, errs.BadRequest("用户名长度不能少于 3 位")
	}
	if len(in.Password) < 6 {
		return nil, errs.BadRequest("密码长度不能少于 6 位")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(in.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, errs.Internal("密码加密失败", err)
	}
	status := model.UserStatusEnabled
	if in.Status != nil {
		status = *in.Status
	}
	user := &model.User{
		Username: in.Username,
		Email:    in.Email,
		Nickname: in.Nickname,
		Password: string(hash),
		Status:   status,
	}
	if user.Nickname == "" {
		user.Nickname = in.Username
	}
	if len(in.RoleIDs) > 0 {
		roles, err := s.findRoles(in.RoleIDs)
		if err != nil {
			return nil, err
		}
		user.Roles = roles
	}
	if err := s.repo.CreateUser(user); err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "unique") {
			return nil, errs.Conflict("用户名或邮箱已存在")
		}
		return nil, errs.Internal("创建用户失败", err)
	}
	return user, nil
}

// UpdateUserInput 更新用户参数
type UpdateUserInput struct {
	Email    *string
	Nickname *string
	Password *string
	Status   *int
}

// UpdateUser 更新用户信息
func (s *UserService) UpdateUser(id uint, in UpdateUserInput) error {
	if _, err := s.repo.FindUserByID(id); err != nil {
		return errs.NotFound("用户不存在")
	}
	fields := map[string]any{}
	if in.Email != nil {
		fields["email"] = *in.Email
	}
	if in.Nickname != nil {
		fields["nickname"] = *in.Nickname
	}
	if in.Status != nil {
		fields["status"] = *in.Status
	}
	if in.Password != nil && *in.Password != "" {
		if len(*in.Password) < 6 {
			return errs.BadRequest("密码长度不能少于 6 位")
		}
		hash, err := bcrypt.GenerateFromPassword([]byte(*in.Password), bcrypt.DefaultCost)
		if err != nil {
			return errs.Internal("密码加密失败", err)
		}
		fields["password"] = string(hash)
	}
	if len(fields) == 0 {
		return nil
	}
	if err := s.repo.UpdateUserFields(id, fields); err != nil {
		return errs.Internal("更新用户失败", err)
	}
	return nil
}

// DeleteUser 删除用户
func (s *UserService) DeleteUser(id uint) error {
	if _, err := s.repo.FindUserByID(id); err != nil {
		return errs.NotFound("用户不存在")
	}
	if err := s.repo.DeleteUser(id); err != nil {
		return errs.Internal("删除用户失败", err)
	}
	return nil
}

// AssignRoles 分配用户角色
func (s *UserService) AssignRoles(id uint, roleIDs []uint) error {
	user, err := s.repo.FindUserByID(id)
	if err != nil {
		return errs.NotFound("用户不存在")
	}
	roles, err := s.findRoles(roleIDs)
	if err != nil {
		return err
	}
	if err := s.repo.ReplaceUserRoles(user, roles); err != nil {
		return errs.Internal("分配角色失败", err)
	}
	return nil
}

func (s *UserService) findRoles(ids []uint) ([]model.Role, error) {
	roles := make([]model.Role, 0, len(ids))
	for _, id := range ids {
		role, err := s.repo.FindRoleByID(id)
		if err != nil {
			return nil, errs.BadRequest("角色不存在")
		}
		roles = append(roles, *role)
	}
	return roles, nil
}

// ListRoles 角色列表
func (s *UserService) ListRoles() ([]model.Role, error) {
	return s.repo.ListRoles()
}

// RoleInput 角色创建/更新参数
type RoleInput struct {
	Name          string
	Code          string
	Description   string
	PermissionIDs []uint
}

// CreateRole 创建角色
func (s *UserService) CreateRole(in RoleInput) (*model.Role, error) {
	if in.Name == "" || in.Code == "" {
		return nil, errs.BadRequest("角色名称与编码不能为空")
	}
	perms, err := s.repo.FindPermissionsByIDs(in.PermissionIDs)
	if err != nil {
		return nil, errs.Internal("查询权限失败", err)
	}
	role := &model.Role{Name: in.Name, Code: in.Code, Description: in.Description, Permissions: perms}
	if err := s.repo.CreateRole(role); err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "unique") {
			return nil, errs.Conflict("角色编码已存在")
		}
		return nil, errs.Internal("创建角色失败", err)
	}
	return role, nil
}

// UpdateRole 更新角色
func (s *UserService) UpdateRole(id uint, in RoleInput) error {
	role, err := s.repo.FindRoleByID(id)
	if err != nil {
		return errs.NotFound("角色不存在")
	}
	if in.Name != "" {
		role.Name = in.Name
	}
	role.Description = in.Description
	perms, err := s.repo.FindPermissionsByIDs(in.PermissionIDs)
	if err != nil {
		return errs.Internal("查询权限失败", err)
	}
	if err := s.repo.SaveRoleWithPermissions(role, perms); err != nil {
		return errs.Internal("更新角色失败", err)
	}
	return nil
}

// DeleteRole 删除角色
func (s *UserService) DeleteRole(id uint) error {
	role, err := s.repo.FindRoleByID(id)
	if err != nil {
		return errs.NotFound("角色不存在")
	}
	if role.Code == "admin" {
		return errs.Forbidden("内置管理员角色不允许删除")
	}
	if err := s.repo.DeleteRole(id); err != nil {
		return errs.Internal("删除角色失败", err)
	}
	return nil
}

// ListPermissions 权限点列表
func (s *UserService) ListPermissions() ([]model.Permission, error) {
	return s.repo.ListPermissions()
}

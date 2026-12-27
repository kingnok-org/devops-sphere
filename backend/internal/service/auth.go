// Package service 业务逻辑层，负责编排 Repository，Handler 不得直接访问 Repository。
package service

import (
	"errors"
	"sort"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"devops-sphere/backend/internal/config"
	"devops-sphere/backend/internal/model"
	"devops-sphere/backend/internal/repository"
	"devops-sphere/backend/pkg/errs"
	"devops-sphere/backend/pkg/jwt"
)

// AuthService 认证与授权服务
type AuthService struct {
	repo *repository.Repository
	jwt  *jwt.Manager
	cfg  *config.Config
}

// NewAuthService 创建认证服务
func NewAuthService(repo *repository.Repository, jwtMgr *jwt.Manager, cfg *config.Config) *AuthService {
	return &AuthService{repo: repo, jwt: jwtMgr, cfg: cfg}
}

// RegisterInput 注册参数
type RegisterInput struct {
	Username string
	Email    string
	Password string
	Nickname string
}

// LoginResult 登录结果
type LoginResult struct {
	Tokens      *jwt.TokenPair  `json:"tokens"`
	User        *model.User     `json:"user"`
	Permissions []string        `json:"permissions"`
	Menus       []model.MenuNode `json:"menus"`
}

// Register 注册用户，默认赋予只读角色
func (s *AuthService) Register(in RegisterInput) (*model.User, error) {
	in.Username = strings.TrimSpace(in.Username)
	if len(in.Username) < 3 || len(in.Username) > 32 {
		return nil, errs.BadRequest("用户名长度需为 3-32 个字符")
	}
	if len(in.Password) < 6 {
		return nil, errs.BadRequest("密码长度不能少于 6 位")
	}
	if _, err := s.repo.FindUserByUsername(in.Username); err == nil {
		return nil, errs.Conflict("用户名已存在")
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, errs.Internal("查询用户失败", err)
	}
	if in.Email != "" {
		if _, err := s.repo.FindUserByEmail(in.Email); err == nil {
			return nil, errs.Conflict("邮箱已被占用")
		} else if !errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errs.Internal("查询用户失败", err)
		}
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(in.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, errs.Internal("密码加密失败", err)
	}
	user := &model.User{
		Username: in.Username,
		Email:    in.Email,
		Nickname: in.Nickname,
		Password: string(hash),
		Status:   model.UserStatusEnabled,
	}
	if user.Nickname == "" {
		user.Nickname = in.Username
	}
	if role, err := s.repo.FindRoleByCode("viewer"); err == nil {
		user.Roles = []model.Role{*role}
	}
	if err := s.repo.CreateUser(user); err != nil {
		return nil, errs.Internal("创建用户失败", err)
	}
	return user, nil
}

// Login 用户登录，返回令牌、用户信息、权限与菜单
func (s *AuthService) Login(username, password string) (*LoginResult, error) {
	user, err := s.repo.FindUserByUsername(strings.TrimSpace(username))
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errs.Unauthorized("用户名或密码错误")
		}
		return nil, errs.Internal("查询用户失败", err)
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		return nil, errs.Unauthorized("用户名或密码错误")
	}
	if user.Status != model.UserStatusEnabled {
		return nil, errs.Forbidden("账号已被禁用，请联系管理员")
	}
	tokens, err := s.jwt.GeneratePair(user.ID, user.Username)
	if err != nil {
		return nil, errs.Internal("生成令牌失败", err)
	}
	_ = s.repo.UpdateLastLogin(user.ID, time.Now())

	return &LoginResult{
		Tokens:      tokens,
		User:        user,
		Permissions: PermissionCodes(user),
		Menus:       BuildMenus(user),
	}, nil
}

// Refresh 使用 refresh token 换取新的令牌对
func (s *AuthService) Refresh(refreshToken string) (*jwt.TokenPair, error) {
	claims, err := s.jwt.Parse(refreshToken, jwt.TypeRefresh)
	if err != nil {
		return nil, errs.Unauthorized("刷新令牌无效或已过期")
	}
	user, err := s.repo.FindUserByID(claims.UserID)
	if err != nil {
		return nil, errs.Unauthorized("用户不存在")
	}
	if user.Status != model.UserStatusEnabled {
		return nil, errs.Forbidden("账号已被禁用")
	}
	pair, err := s.jwt.GeneratePair(user.ID, user.Username)
	if err != nil {
		return nil, errs.Internal("生成令牌失败", err)
	}
	return pair, nil
}

// Profile 用户信息 + 权限 + 菜单
func (s *AuthService) Profile(userID uint) (*LoginResult, error) {
	user, err := s.repo.FindUserByID(userID)
	if err != nil {
		return nil, errs.NotFound("用户不存在")
	}
	return &LoginResult{
		User:        user,
		Permissions: PermissionCodes(user),
		Menus:       BuildMenus(user),
	}, nil
}

// ChangePassword 修改本人密码
func (s *AuthService) ChangePassword(userID uint, oldPassword, newPassword string) error {
	if len(newPassword) < 6 {
		return errs.BadRequest("新密码长度不能少于 6 位")
	}
	user, err := s.repo.FindUserByID(userID)
	if err != nil {
		return errs.NotFound("用户不存在")
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(oldPassword)); err != nil {
		return errs.BadRequest("原密码错误")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return errs.Internal("密码加密失败", err)
	}
	return s.repo.UpdateUserFields(userID, map[string]any{"password": string(hash)})
}

// PermissionCodes 汇总用户权限编码，管理员返回通配符 *
func PermissionCodes(user *model.User) []string {
	for _, role := range user.Roles {
		if role.Code == "admin" {
			return []string{"*"}
		}
	}
	set := make(map[string]struct{})
	for _, role := range user.Roles {
		for _, perm := range role.Permissions {
			set[perm.Code] = struct{}{}
		}
	}
	codes := make([]string, 0, len(set))
	for code := range set {
		codes = append(codes, code)
	}
	sort.Strings(codes)
	return codes
}

// BuildMenus 根据权限构建前端动态菜单
func BuildMenus(user *model.User) []model.MenuNode {
	allowed := make(map[string]bool)
	isAdmin := false
	for _, role := range user.Roles {
		if role.Code == "admin" {
			isAdmin = true
		}
		for _, perm := range role.Permissions {
			allowed[perm.Code] = true
		}
	}

	menuPerms := collectMenuPermissions(user)
	nodes := make([]model.MenuNode, 0, len(menuPerms))
	for _, perm := range menuPerms {
		if !isAdmin && !allowed[perm.Code] {
			continue
		}
		nodes = append(nodes, model.MenuNode{
			ID:   perm.ID,
			Code: perm.Code,
			Name: perm.Name,
			Path: perm.Path,
			Icon: perm.Icon,
		})
	}
	return nodes
}

// collectMenuPermissions 从用户权限中提取菜单项并排序
func collectMenuPermissions(user *model.User) []model.Permission {
	seen := make(map[uint]model.Permission)
	for _, role := range user.Roles {
		for _, perm := range role.Permissions {
			if perm.Type == "menu" {
				seen[perm.ID] = perm
			}
		}
	}
	menus := make([]model.Permission, 0, len(seen))
	for _, perm := range seen {
		menus = append(menus, perm)
	}
	sort.Slice(menus, func(i, j int) bool { return menus[i].Sort < menus[j].Sort })
	return menus
}

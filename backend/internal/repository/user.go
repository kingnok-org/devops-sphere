package repository

import (
	"time"

	"gorm.io/gorm"

	"devops-sphere/backend/internal/model"
)

// FindUserByUsername 按用户名查询用户（含角色与权限）
func (r *Repository) FindUserByUsername(username string) (*model.User, error) {
	var user model.User
	err := r.DB.Preload("Roles.Permissions").Where("username = ?", username).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// FindUserByID 按 ID 查询用户（含角色与权限）
func (r *Repository) FindUserByID(id uint) (*model.User, error) {
	var user model.User
	err := r.DB.Preload("Roles.Permissions").First(&user, id).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// FindUserByEmail 按邮箱查询
func (r *Repository) FindUserByEmail(email string) (*model.User, error) {
	if email == "" {
		return nil, gorm.ErrRecordNotFound
	}
	var user model.User
	err := r.DB.Preload("Roles.Permissions").Where("email = ?", email).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// CreateUser 创建用户
func (r *Repository) CreateUser(user *model.User) error {
	return r.DB.Create(user).Error
}

// SaveUser 更新用户基础信息
func (r *Repository) SaveUser(user *model.User) error {
	return r.DB.Save(user).Error
}

// UpdateUserFields 按字段更新用户
func (r *Repository) UpdateUserFields(id uint, fields map[string]any) error {
	return r.DB.Model(&model.User{}).Where("id = ?", id).Updates(fields).Error
}

// ReplaceUserRoles 重置用户角色
func (r *Repository) ReplaceUserRoles(user *model.User, roles []model.Role) error {
	return r.DB.Model(user).Association("Roles").Replace(roles)
}

// ListUsers 分页查询用户
func (r *Repository) ListUsers(keyword string, page, size int) ([]model.User, int64, error) {
	limit, offset := paginate(page, size)
	q := r.DB.Model(&model.User{})
	if keyword != "" {
		like := "%" + keyword + "%"
		q = q.Where("username LIKE ? OR email LIKE ? OR nickname LIKE ?", like, like, like)
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var users []model.User
	err := q.Preload("Roles").Order("id desc").Limit(limit).Offset(offset).Find(&users).Error
	return users, total, err
}

// DeleteUser 删除用户并清理关联
func (r *Repository) DeleteUser(id uint) error {
	return r.DB.Transaction(func(tx *gorm.DB) error {
		user := model.User{ID: id}
		if err := tx.Model(&user).Association("Roles").Clear(); err != nil {
			return err
		}
		if err := tx.Where("user_id = ?", id).Delete(&model.ProjectMember{}).Error; err != nil {
			return err
		}
		return tx.Delete(&model.User{}, id).Error
	})
}

// UpdateLastLogin 记录登录时间
func (r *Repository) UpdateLastLogin(id uint, at time.Time) error {
	return r.DB.Model(&model.User{}).Where("id = ?", id).Update("last_login_at", at).Error
}

// ListRoles 查询全部角色
func (r *Repository) ListRoles() ([]model.Role, error) {
	var roles []model.Role
	err := r.DB.Preload("Permissions").Order("id asc").Find(&roles).Error
	return roles, err
}

// FindRoleByID 查询角色
func (r *Repository) FindRoleByID(id uint) (*model.Role, error) {
	var role model.Role
	if err := r.DB.Preload("Permissions").First(&role, id).Error; err != nil {
		return nil, err
	}
	return &role, nil
}

// FindRoleByCode 按编码查询角色
func (r *Repository) FindRoleByCode(code string) (*model.Role, error) {
	var role model.Role
	if err := r.DB.Preload("Permissions").Where("code = ?", code).First(&role).Error; err != nil {
		return nil, err
	}
	return &role, nil
}

// CreateRole 创建角色并绑定权限
func (r *Repository) CreateRole(role *model.Role) error {
	return r.DB.Create(role).Error
}

// SaveRoleWithPermissions 更新角色并重置权限
func (r *Repository) SaveRoleWithPermissions(role *model.Role, perms []model.Permission) error {
	return r.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(role).Omit("Permissions").Save(role).Error; err != nil {
			return err
		}
		return tx.Model(role).Association("Permissions").Replace(perms)
	})
}

// DeleteRole 删除角色
func (r *Repository) DeleteRole(id uint) error {
	return r.DB.Transaction(func(tx *gorm.DB) error {
		role := model.Role{ID: id}
		if err := tx.Model(&role).Association("Permissions").Clear(); err != nil {
			return err
		}
		if err := tx.Exec("DELETE FROM user_roles WHERE role_id = ?", id).Error; err != nil {
			return err
		}
		return tx.Delete(&model.Role{}, id).Error
	})
}

// ListPermissions 查询全部权限点
func (r *Repository) ListPermissions() ([]model.Permission, error) {
	var perms []model.Permission
	err := r.DB.Order("sort asc, id asc").Find(&perms).Error
	return perms, err
}

// FindPermissionsByIDs 按 ID 批量查询权限
func (r *Repository) FindPermissionsByIDs(ids []uint) ([]model.Permission, error) {
	var perms []model.Permission
	if len(ids) == 0 {
		return perms, nil
	}
	err := r.DB.Where("id IN ?", ids).Find(&perms).Error
	return perms, err
}

// CountUsers 用户总数
func (r *Repository) CountUsers() (int64, error) {
	var total int64
	err := r.DB.Model(&model.User{}).Count(&total).Error
	return total, err
}

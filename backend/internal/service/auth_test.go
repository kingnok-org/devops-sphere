package service

import (
	"reflect"
	"testing"

	"devops-sphere/backend/internal/model"
)

// 验证角色权限合并与管理员通配符
func TestPermissionCodes(t *testing.T) {
	user := &model.User{Roles: []model.Role{
		{Code: "developer", Permissions: []model.Permission{
			{Code: "project:list"}, {Code: "pipeline:run"},
		}},
		{Code: "viewer", Permissions: []model.Permission{
			{Code: "project:list"}, {Code: "alert:list"},
		}},
	}}
	got := PermissionCodes(user)
	want := []string{"alert:list", "pipeline:run", "project:list"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("权限合并结果不正确，期望 %v，实际 %v", want, got)
	}

	admin := &model.User{Roles: []model.Role{{Code: "admin"}}}
	if codes := PermissionCodes(admin); !reflect.DeepEqual(codes, []string{"*"}) {
		t.Fatalf("管理员应返回通配权限，实际 %v", codes)
	}
}

// 验证动态菜单仅包含菜单类型权限并按 sort 排序
func TestBuildMenus(t *testing.T) {
	user := &model.User{Roles: []model.Role{{Code: "viewer", Permissions: []model.Permission{
		{ID: 2, Code: "project:list", Name: "项目管理", Type: "menu", Path: "/projects", Sort: 2},
		{ID: 1, Code: "dashboard:view", Name: "仪表盘", Type: "menu", Path: "/dashboard", Sort: 1},
		{ID: 3, Code: "project:create", Name: "创建项目", Type: "api"},
	}}}}

	menus := BuildMenus(user)
	if len(menus) != 2 {
		t.Fatalf("菜单数量不正确，期望 2，实际 %d", len(menus))
	}
	if menus[0].Path != "/dashboard" || menus[1].Path != "/projects" {
		t.Fatalf("菜单排序不正确: %+v", menus)
	}
}

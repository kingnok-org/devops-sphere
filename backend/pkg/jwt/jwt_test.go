package jwt

import (
	"testing"
	"time"
)

func TestGenerateAndParse(t *testing.T) {
	mgr := New("devops-sphere-secret-change-me", 2*time.Hour, 168*time.Hour, "devops-sphere")
	pair, err := mgr.GeneratePair(1, "admin")
	if err != nil {
		t.Fatalf("生成令牌失败: %v", err)
	}
	claims, err := mgr.Parse(pair.AccessToken, TypeAccess)
	if err != nil {
		t.Fatalf("解析 access 令牌失败: %v", err)
	}
	if claims.UserID != 1 || claims.Username != "admin" {
		t.Fatalf("令牌载荷不正确: %+v", claims)
	}
	if _, err := mgr.Parse(pair.RefreshToken, TypeAccess); err == nil {
		t.Fatal("refresh 令牌不应通过 access 校验")
	}
}

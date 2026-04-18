package jwt

// 本文件验证 JWT 管理器的核心行为。

import (
	"testing"
	"time"
)

// TestManagerRoundTrip 验证认证相关逻辑是否符合预期。
func TestManagerRoundTrip(t *testing.T) {
	manager := NewManager("secretsecretsecretsecretsecretse", "gotribe", time.Hour)
	token, _, err := manager.GenerateAccessToken(123, "tester", "demo")
	if err != nil {
		t.Fatalf("GenerateAccessToken() error = %v", err)
	}

	claims, err := manager.ParseAccessToken(token)
	if err != nil {
		t.Fatalf("ParseAccessToken() error = %v", err)
	}
	if claims.UserID != 123 || claims.Username != "tester" || claims.ProjectID != "demo" {
		t.Fatalf("unexpected claims: %#v", claims)
	}
}

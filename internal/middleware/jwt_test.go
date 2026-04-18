package middleware

// 本文件验证 JWT 中间件的访问令牌状态检查逻辑。

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	authjwt "gotribe/internal/auth/jwt"
)

type fakeAccessTokenChecker struct {
	valid bool
	err   error
}

func (f fakeAccessTokenChecker) IsAccessTokenValid(_ context.Context, _ string, _ int64, _ time.Time) (bool, error) {
	return f.valid, f.err
}

// TestJWTRejectsInvalidatedToken 验证已失效的访问令牌会被中间件拒绝。
func TestJWTRejectsInvalidatedToken(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)
	manager := authjwt.NewManager("secretsecretsecretsecretsecretse", "gotribe", time.Hour)
	token, _, err := manager.GenerateAccessToken(1, "tester", "demo")
	if err != nil {
		t.Fatalf("GenerateAccessToken() error = %v", err)
	}

	recorder := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(recorder)
	req := httptest.NewRequest(http.MethodGet, "/secured", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	ctx.Request = req

	JWT(manager, fakeAccessTokenChecker{valid: false})(ctx)

	if recorder.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusUnauthorized)
	}
}

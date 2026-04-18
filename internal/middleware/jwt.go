package middleware

// 本文件实现 JWT 鉴权中间件和轻量身份透传逻辑。

import (
	"context"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	authjwt "gotribe/internal/auth/jwt"
	"gotribe/internal/errs"
	"gotribe/internal/logger"
	"gotribe/internal/response"
)

// AccessTokenStateChecker 定义访问令牌有效性检查能力。
type AccessTokenStateChecker interface {
	IsAccessTokenValid(ctx context.Context, projectID string, userID int64, issuedAt time.Time) (bool, error)
}

// JWT 创建 JWT 认证中间件。
func JWT(manager *authjwt.Manager, checker AccessTokenStateChecker) gin.HandlerFunc {
	return func(c *gin.Context) {
		header := strings.TrimSpace(c.GetHeader("Authorization"))
		if !strings.HasPrefix(strings.ToLower(header), "bearer ") {
			response.Error(c, errs.Unauthorized("missing bearer token"))
			c.Abort()
			return
		}

		token := strings.TrimSpace(header[7:])
		claims, err := manager.ParseAccessToken(token)
		if err != nil {
			response.Error(c, errs.Unauthorized("invalid or expired token"))
			c.Abort()
			return
		}
		if claims.IssuedAt == nil {
			response.Error(c, errs.Unauthorized("invalid or expired token"))
			c.Abort()
			return
		}
		if checker != nil {
			valid, err := checker.IsAccessTokenValid(c.Request.Context(), claims.ProjectID, claims.UserID, claims.IssuedAt.Time)
			if err != nil {
				response.Error(c, errs.ServiceUnavailable("access token validation unavailable", err))
				c.Abort()
				return
			}
			if !valid {
				response.Error(c, errs.Unauthorized("invalid or expired token"))
				c.Abort()
				return
			}
		}

		auth := &AuthContext{
			UserID:    claims.UserID,
			Username:  claims.Username,
			ProjectID: claims.ProjectID,
		}

		c.Set(ContextKeyAuth, auth)
		c.Set(ContextKeyUserID, claims.UserID)
		c.Set(ContextKeyUsername, claims.Username)
		ctx := logger.WithUserID(c.Request.Context(), claims.UserID)
		ctx = logger.WithUsername(ctx, claims.Username)
		if claims.ProjectID != "" {
			c.Set(ContextKeyProjectID, claims.ProjectID)
			ctx = logger.WithProjectID(ctx, claims.ProjectID)
		}
		c.Request = c.Request.WithContext(ctx)
		c.Next()
	}
}

// GetUserID 从上下文中读取当前用户 ID。
func GetUserID(c *gin.Context) (int64, bool) {
	auth, ok := GetAuthContext(c)
	if ok && auth.UserID > 0 {
		return auth.UserID, true
	}
	value, ok := c.Get(ContextKeyUserID)
	if !ok {
		return 0, false
	}
	userID, ok := value.(int64)
	return userID, ok
}

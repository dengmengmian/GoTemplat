// Package service implements login, token refresh, and logout business logic.
package service

// 本文件实现登录、刷新 token 和登出的业务逻辑。

import (
	"context"
	"errors"
	"strings"
	"time"

	"gorm.io/gorm"
	"gotribe/internal/auth/dto"
	authmodel "gotribe/internal/auth/model"
	"gotribe/internal/auth/password"
	"gotribe/internal/auth/tokenstore"
	"gotribe/internal/errs"
)

type userReader interface {
	FindByIdentity(ctx context.Context, projectID, identity string) (*authmodel.User, error)
	FindByID(ctx context.Context, projectID string, userID int64) (*authmodel.User, error)
}

type refreshTokenStore interface {
	Save(ctx context.Context, token string, session tokenstore.RefreshSession) error
	Get(ctx context.Context, token string) (tokenstore.RefreshSession, bool, error)
	Delete(ctx context.Context, token string) error
	Rotate(ctx context.Context, oldToken string, oldSession tokenstore.RefreshSession, newToken string, newSession tokenstore.RefreshSession) (bool, error)
}

type tokenManager interface {
	GenerateAccessToken(userID int64, username, projectID string) (string, time.Time, error)
	GenerateRefreshToken() (string, error)
	AccessTTLSeconds() int64
}

// Service 负责封装认证相关的业务逻辑。
type Service struct {
	users   userReader
	tokens  refreshTokenStore
	manager tokenManager
}

// NewService 创建认证服务实例。
func NewService(users userReader, tokens refreshTokenStore, manager tokenManager) *Service {
	return &Service{
		users:   users,
		tokens:  tokens,
		manager: manager,
	}
}

// dummyHash 用于时序攻击防护，确保无论用户是否存在，密码验证耗时一致。
const dummyHash = "$2a$10$abcdefghijklmnopqrstuuxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx"

// Login 校验身份信息并签发新的访问令牌和刷新令牌。
func (s *Service) Login(ctx context.Context, projectID string, req dto.LoginRequest) (*dto.AuthResponse, error) {
	user, err := s.users.FindByIdentity(ctx, projectID, strings.TrimSpace(req.Identity))
	if err != nil {
		// 用户不存在时仍执行一次 Verify 以消除时序攻击风险
		_ = password.Verify(dummyHash, req.Password)
		return nil, errs.Unauthorized("invalid identity or password")
	}
	if user.Status == 0 {
		return nil, errs.Forbidden("user is disabled")
	}
	if !password.Verify(user.Password, req.Password) {
		return nil, errs.Unauthorized("invalid identity or password")
	}
	return s.issueTokens(ctx, user)
}

// Refresh 校验刷新令牌并重新签发会话凭证。
func (s *Service) Refresh(ctx context.Context, req dto.RefreshRequest) (*dto.AuthResponse, error) {
	session, ok, err := s.tokens.Get(ctx, req.RefreshToken)
	if err != nil {
		return nil, errs.Internal("read refresh token", err)
	}
	if !ok {
		return nil, errs.Unauthorized("invalid refresh token")
	}

	user, err := s.users.FindByID(ctx, session.ProjectID, session.UserID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errs.Unauthorized("refresh token user not found")
		}
		return nil, errs.Internal("load refresh token user", err)
	}
	if user.Status == 0 {
		return nil, errs.Forbidden("user is disabled")
	}

	accessToken, _, err := s.manager.GenerateAccessToken(user.ID, user.Username, user.ProjectID)
	if err != nil {
		return nil, errs.Internal("generate access token", err)
	}

	refreshToken, err := s.manager.GenerateRefreshToken()
	if err != nil {
		return nil, errs.Internal("generate refresh token", err)
	}

	newSession := tokenstore.RefreshSession{
		UserID:    user.ID,
		Username:  user.Username,
		ProjectID: user.ProjectID,
	}
	rotated, err := s.tokens.Rotate(ctx, req.RefreshToken, session, refreshToken, newSession)
	if err != nil {
		return nil, errs.Internal("rotate refresh token", err)
	}
	if !rotated {
		return nil, errs.Unauthorized("invalid refresh token")
	}

	return &dto.AuthResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		TokenType:    "Bearer",
		ExpiresIn:    s.manager.AccessTTLSeconds(),
		User: dto.UserSummary{
			ID:        user.ID,
			Username:  user.Username,
			Nickname:  user.Nickname,
			Email:     user.Email,
			Phone:     user.Phone,
			AvatarURL: user.AvatarURL,
			ProjectID: user.ProjectID,
		},
	}, nil
}

// Logout 使指定刷新令牌失效。
func (s *Service) Logout(ctx context.Context, currentUserID int64, req dto.LogoutRequest) error {
	session, ok, err := s.tokens.Get(ctx, req.RefreshToken)
	if err != nil {
		return errs.Internal("read refresh token", err)
	}
	if !ok {
		return nil
	}
	if session.UserID != currentUserID {
		return errs.Forbidden("refresh token does not belong to current user")
	}
	if err := s.tokens.Delete(ctx, req.RefreshToken); err != nil {
		return errs.Internal("delete refresh token", err)
	}
	return nil
}

// issueTokens 统一签发访问令牌和刷新令牌并组装响应。
func (s *Service) issueTokens(ctx context.Context, user *authmodel.User) (*dto.AuthResponse, error) {
	accessToken, _, err := s.manager.GenerateAccessToken(user.ID, user.Username, user.ProjectID)
	if err != nil {
		return nil, errs.Internal("generate access token", err)
	}

	refreshToken, err := s.manager.GenerateRefreshToken()
	if err != nil {
		return nil, errs.Internal("generate refresh token", err)
	}

	if err := s.tokens.Save(ctx, refreshToken, tokenstore.RefreshSession{
		UserID:    user.ID,
		Username:  user.Username,
		ProjectID: user.ProjectID,
	}); err != nil {
		return nil, errs.Internal("store refresh token", err)
	}

	return &dto.AuthResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		TokenType:    "Bearer",
		ExpiresIn:    s.manager.AccessTTLSeconds(),
		User: dto.UserSummary{
			ID:        user.ID,
			Username:  user.Username,
			Nickname:  user.Nickname,
			Email:     user.Email,
			Phone:     user.Phone,
			AvatarURL: user.AvatarURL,
			ProjectID: user.ProjectID,
		},
	}, nil
}

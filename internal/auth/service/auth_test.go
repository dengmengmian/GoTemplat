package service

// 本文件验证认证服务中 refresh 相关的安全边界。

import (
	"context"
	"errors"
	"testing"
	"time"

	"gotribe/internal/auth/dto"
	authmodel "gotribe/internal/auth/model"
	"gotribe/internal/auth/tokenstore"
	"gotribe/internal/errs"
	usermodel "gotribe/internal/usermodel"
)

type fakeUserReader struct {
	findByIdentityFunc func(context.Context, string, string) (*authmodel.User, error)
	findByIDFunc       func(context.Context, string, int64) (*authmodel.User, error)
}

func (f fakeUserReader) FindByIdentity(ctx context.Context, projectID, identity string) (*authmodel.User, error) {
	if f.findByIdentityFunc == nil {
		return nil, errors.New("unexpected FindByIdentity call")
	}
	return f.findByIdentityFunc(ctx, projectID, identity)
}

func (f fakeUserReader) FindByID(ctx context.Context, projectID string, userID int64) (*authmodel.User, error) {
	if f.findByIDFunc == nil {
		return nil, errors.New("unexpected FindByID call")
	}
	return f.findByIDFunc(ctx, projectID, userID)
}

type fakeRefreshTokenStore struct {
	session    tokenstore.RefreshSession
	ok         bool
	getErr     error
	rotateOK   bool
	rotateErr  error
	rotateCall int
}

func (f *fakeRefreshTokenStore) Save(context.Context, string, tokenstore.RefreshSession) error {
	return errors.New("unexpected Save call")
}

func (f *fakeRefreshTokenStore) Get(context.Context, string) (tokenstore.RefreshSession, bool, error) {
	return f.session, f.ok, f.getErr
}

func (f *fakeRefreshTokenStore) Delete(context.Context, string) error {
	return errors.New("unexpected Delete call")
}

func (f *fakeRefreshTokenStore) Rotate(context.Context, string, tokenstore.RefreshSession, string, tokenstore.RefreshSession) (bool, error) {
	f.rotateCall++
	return f.rotateOK, f.rotateErr
}

type fakeTokenManager struct{}

func (fakeTokenManager) GenerateAccessToken(int64, string, string) (string, time.Time, error) {
	return "access", time.Now(), nil
}

func (fakeTokenManager) GenerateRefreshToken() (string, error) {
	return "refresh", nil
}

func (fakeTokenManager) AccessTTLSeconds() int64 {
	return 3600
}

// TestRefreshRejectsDisabledUser 验证禁用用户不能通过 refresh token 继续换发会话。
func TestRefreshRejectsDisabledUser(t *testing.T) {
	t.Parallel()

	store := &fakeRefreshTokenStore{
		session: tokenstore.RefreshSession{UserID: 1, ProjectID: "demo"},
		ok:      true,
	}
	svc := NewService(
		fakeUserReader{
			findByIDFunc: func(context.Context, string, int64) (*authmodel.User, error) {
				return &authmodel.User{Core: usermodel.Core{Username: "tester", ProjectID: "demo", Status: 0}}, nil
			},
		},
		store,
		fakeTokenManager{},
	)

	_, err := svc.Refresh(context.Background(), dto.RefreshRequest{RefreshToken: "valid"})
	appErr := errs.As(err)
	if appErr == nil || appErr.Code != errs.CodeForbidden {
		t.Fatalf("error = %#v, want forbidden app error", appErr)
	}
	if store.rotateCall != 0 {
		t.Fatalf("Rotate() called %d times, want 0", store.rotateCall)
	}
}

// TestRefreshKeepsTokenWhenUserLookupFails 验证用户查询失败时不会提前旋转掉旧 refresh token。
func TestRefreshKeepsTokenWhenUserLookupFails(t *testing.T) {
	t.Parallel()

	store := &fakeRefreshTokenStore{
		session: tokenstore.RefreshSession{UserID: 1, ProjectID: "demo"},
		ok:      true,
	}
	svc := NewService(
		fakeUserReader{
			findByIDFunc: func(context.Context, string, int64) (*authmodel.User, error) {
				return nil, errors.New("db unavailable")
			},
		},
		store,
		fakeTokenManager{},
	)

	_, err := svc.Refresh(context.Background(), dto.RefreshRequest{RefreshToken: "valid"})
	appErr := errs.As(err)
	if appErr == nil || appErr.Code != errs.CodeInternal {
		t.Fatalf("error = %#v, want internal app error", appErr)
	}
	if store.rotateCall != 0 {
		t.Fatalf("Rotate() called %d times, want 0", store.rotateCall)
	}
}

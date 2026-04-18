package integration

// 本文件验证认证模块的完整链路：登录、刷新令牌、登出。

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	authdto "gotribe/internal/auth/dto"
)

// TestAuth_LoginSuccess 验证使用正确的身份信息可以登录并获取令牌。
func (s *IntegrationTestSuite) TestAuth_LoginSuccess() {
	body := fmt.Sprintf(`{"identity":"%s","password":"TestPass123"}`, s.TestUsername)
	w := s.doRequest(http.MethodPost, "/api/v1/auth/login", "", []byte(body))

	require.Equal(s.T(), http.StatusOK, w.Code, "login should return 200, body: %s", w.Body.String())

	var resp struct {
		Data authdto.AuthResponse `json:"data"`
	}
	require.NoError(s.T(), json.Unmarshal(w.Body.Bytes(), &resp))
	assert.NotEmpty(s.T(), resp.Data.AccessToken)
	assert.NotEmpty(s.T(), resp.Data.RefreshToken)
	assert.Equal(s.T(), "Bearer", resp.Data.TokenType)
	assert.Equal(s.T(), s.TestUserID, resp.Data.User.ID)
	assert.Equal(s.T(), s.TestUsername, resp.Data.User.Username)
}

// TestAuth_LoginFailure 验证使用错误的密码返回 401。
func (s *IntegrationTestSuite) TestAuth_LoginFailure() {
	body := fmt.Sprintf(`{"identity":"%s","password":"WrongPassword123"}`, s.TestUsername)
	w := s.doRequest(http.MethodPost, "/api/v1/auth/login", "", []byte(body))
	assert.Equal(s.T(), http.StatusUnauthorized, w.Code)
}

// TestAuth_RefreshAndLogout 验证刷新令牌和登出流程。
func (s *IntegrationTestSuite) TestAuth_RefreshAndLogout() {
	// 1. 先登录拿到 refresh_token
	loginBody := fmt.Sprintf(`{"identity":"%s","password":"TestPass123"}`, s.TestUsername)
	w := s.doRequest(http.MethodPost, "/api/v1/auth/login", "", []byte(loginBody))
	require.Equal(s.T(), http.StatusOK, w.Code)

	var loginResp struct {
		Data authdto.AuthResponse `json:"data"`
	}
	require.NoError(s.T(), json.Unmarshal(w.Body.Bytes(), &loginResp))
	refreshToken := loginResp.Data.RefreshToken
	require.NotEmpty(s.T(), refreshToken)

	// 2. 用 refresh_token 刷新
	refreshBody := fmt.Sprintf(`{"refresh_token":"%s"}`, refreshToken)
	w = s.doRequest(http.MethodPost, "/api/v1/auth/refresh", "", []byte(refreshBody))
	require.Equal(s.T(), http.StatusOK, w.Code, "refresh should return 200, body: %s", w.Body.String())

	var refreshResp struct {
		Data authdto.AuthResponse `json:"data"`
	}
	require.NoError(s.T(), json.Unmarshal(w.Body.Bytes(), &refreshResp))
	assert.NotEmpty(s.T(), refreshResp.Data.AccessToken)
	assert.NotEmpty(s.T(), refreshResp.Data.RefreshToken)
	// 刷新后旧 token 应该失效，新 token 不同
	assert.NotEqual(s.T(), refreshToken, refreshResp.Data.RefreshToken)

	// 3. 登出（使用当前 access token + 最新的 refresh token）
	logoutBody := fmt.Sprintf(`{"refresh_token":"%s"}`, refreshResp.Data.RefreshToken)
	w = s.doRequest(http.MethodPost, "/api/v1/auth/logout", refreshResp.Data.AccessToken, []byte(logoutBody))
	assert.Equal(s.T(), http.StatusNoContent, w.Code)

	// 4. 再次用已登出的 refresh token 刷新应该失败
	w = s.doRequest(http.MethodPost, "/api/v1/auth/refresh", "", []byte(logoutBody))
	assert.Equal(s.T(), http.StatusUnauthorized, w.Code)
}

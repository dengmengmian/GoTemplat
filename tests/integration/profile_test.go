package integration

// 本文件验证当前用户资料模块的读取、更新和改密码链路。

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	profiledto "gotribe/internal/profile/dto"
)

// TestProfile_GetMe 验证获取当前用户资料接口。
func (s *IntegrationTestSuite) TestProfile_GetMe() {
	w := s.doRequest(http.MethodGet, "/api/v1/me", s.TestToken, nil)
	require.Equal(s.T(), http.StatusOK, w.Code, "get me should return 200")

	var resp struct {
		Data profiledto.MeResponse `json:"data"`
	}
	require.NoError(s.T(), json.Unmarshal(w.Body.Bytes(), &resp))
	assert.Equal(s.T(), s.TestUserID, resp.Data.ID)
	assert.Equal(s.T(), s.TestUsername, resp.Data.Username)
	assert.Equal(s.T(), "Integration Tester", resp.Data.Nickname)
	assert.Equal(s.T(), "integration@test.com", resp.Data.Email)
}

// TestProfile_UpdateMe 验证更新当前用户资料接口。
func (s *IntegrationTestSuite) TestProfile_UpdateMe() {
	newNickname := "Updated Nickname"
	newEmail := "updated@test.com"
	body := fmt.Sprintf(`{"nickname":"%s","email":"%s"}`, newNickname, newEmail)
	w := s.doRequest(http.MethodPatch, "/api/v1/me", s.TestToken, []byte(body))
	require.Equal(s.T(), http.StatusOK, w.Code, "update me should return 200, body: %s", w.Body.String())

	var resp struct {
		Data profiledto.MeResponse `json:"data"`
	}
	require.NoError(s.T(), json.Unmarshal(w.Body.Bytes(), &resp))
	assert.Equal(s.T(), newNickname, resp.Data.Nickname)
	assert.Equal(s.T(), newEmail, resp.Data.Email)

	// 再次查询确认持久化
	w = s.doRequest(http.MethodGet, "/api/v1/me", s.TestToken, nil)
	require.Equal(s.T(), http.StatusOK, w.Code)
	require.NoError(s.T(), json.Unmarshal(w.Body.Bytes(), &resp))
	assert.Equal(s.T(), newNickname, resp.Data.Nickname)
	assert.Equal(s.T(), newEmail, resp.Data.Email)
}

// TestProfile_ChangePassword 验证修改密码流程。
func (s *IntegrationTestSuite) TestProfile_ChangePassword() {
	// 1. 先用旧密码登录成功
	loginBody := fmt.Sprintf(`{"identity":"%s","password":"TestPass123"}`, s.TestUsername)
	w := s.doRequest(http.MethodPost, "/api/v1/auth/login", "", []byte(loginBody))
	require.Equal(s.T(), http.StatusOK, w.Code)

	// 2. 修改密码
	changeBody := `{"current_password":"TestPass123","new_password":"NewPass456"}`
	w = s.doRequest(http.MethodPost, "/api/v1/me/password", s.TestToken, []byte(changeBody))
	assert.Equal(s.T(), http.StatusNoContent, w.Code)

	// 3. 旧密码登录应该失败
	w = s.doRequest(http.MethodPost, "/api/v1/auth/login", "", []byte(loginBody))
	assert.Equal(s.T(), http.StatusUnauthorized, w.Code)

	// 4. 新密码登录应该成功
	newLoginBody := fmt.Sprintf(`{"identity":"%s","password":"NewPass456"}`, s.TestUsername)
	w = s.doRequest(http.MethodPost, "/api/v1/auth/login", "", []byte(newLoginBody))
	assert.Equal(s.T(), http.StatusOK, w.Code)
}

// TestProfile_ChangePassword_WrongCurrent 验证使用错误的当前密码返回 403。
func (s *IntegrationTestSuite) TestProfile_ChangePassword_WrongCurrent() {
	body := `{"current_password":"WrongPass123","new_password":"NewPass456"}`
	w := s.doRequest(http.MethodPost, "/api/v1/me/password", s.TestToken, []byte(body))
	assert.Equal(s.T(), http.StatusForbidden, w.Code)
}

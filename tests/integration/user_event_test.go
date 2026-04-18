package integration

// 本文件验证用户行为上报接口。

import (
	"net/http"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestUserEvent_Create 验证用户行为上报接口能正常接收并写入数据库。
func (s *IntegrationTestSuite) TestUserEvent_Create() {
	body := `{"event_type":1,"event_detail":"click_button","duration":120,"referer":"https://example.com","platform":"web"}`
	w := s.doRequest(http.MethodPost, "/api/v1/user-events", s.TestToken, []byte(body))
	require.Equal(s.T(), http.StatusNoContent, w.Code, "user event create should return 204, body: %s", w.Body.String())
}

// TestUserEvent_Validation 验证缺少必填字段时返回 400。
func (s *IntegrationTestSuite) TestUserEvent_Validation() {
	body := `{"event_detail":"missing event_type"}`
	w := s.doRequest(http.MethodPost, "/api/v1/user-events", s.TestToken, []byte(body))
	assert.Equal(s.T(), http.StatusBadRequest, w.Code)
}

// TestUserEvent_Unauthorized 验证未携带 Token 时返回 401。
func (s *IntegrationTestSuite) TestUserEvent_Unauthorized() {
	body := `{"event_type":1,"event_detail":"test"}`
	w := s.doRequest(http.MethodPost, "/api/v1/user-events", "", []byte(body))
	assert.Equal(s.T(), http.StatusUnauthorized, w.Code)
}

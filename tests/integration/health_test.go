package integration

// 本文件验证健康检查端点在真实依赖下的行为。

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"gotribe/internal/health/service"
)

func (s *IntegrationTestSuite) TestHealth_Version() {
	gin.SetMode(gin.TestMode)
	engine := s.Router.(*gin.Engine)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodGet, "/version", nil)
	engine.ServeHTTP(w, req)

	assert.Equal(s.T(), http.StatusOK, w.Code)

	var resp struct {
		Data service.VersionInfo `json:"data"`
	}
	require.NoError(s.T(), json.Unmarshal(w.Body.Bytes(), &resp))
	assert.Equal(s.T(), "gotribe-test", resp.Data.Service)
	assert.NotEmpty(s.T(), resp.Data.Version)
	assert.NotEmpty(s.T(), resp.Data.Commit)
	assert.NotEmpty(s.T(), resp.Data.BuildTime)
}

func (s *IntegrationTestSuite) TestHealth_Liveness() {
	gin.SetMode(gin.TestMode)
	engine := s.Router.(*gin.Engine)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodGet, "/livez", nil)
	engine.ServeHTTP(w, req)

	assert.Equal(s.T(), http.StatusOK, w.Code)

	var resp struct {
		Data struct {
			Status  string `json:"status"`
			Service string `json:"service"`
		} `json:"data"`
	}
	require.NoError(s.T(), json.Unmarshal(w.Body.Bytes(), &resp))
	assert.Equal(s.T(), "ok", resp.Data.Status)
	assert.Equal(s.T(), "gotribe-test", resp.Data.Service)
}

func (s *IntegrationTestSuite) TestHealth_Readiness_AllUp() {
	gin.SetMode(gin.TestMode)
	engine := s.Router.(*gin.Engine)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodGet, "/readyz", nil)
	engine.ServeHTTP(w, req)

	assert.Equal(s.T(), http.StatusOK, w.Code)

	var resp struct {
		Data service.Readiness `json:"data"`
	}
	require.NoError(s.T(), json.Unmarshal(w.Body.Bytes(), &resp))
	assert.Equal(s.T(), "ready", resp.Data.Status)
	assert.Equal(s.T(), "up", resp.Data.Dependencies["database"].Status)
	assert.Equal(s.T(), "up", resp.Data.Dependencies["redis"].Status)
}

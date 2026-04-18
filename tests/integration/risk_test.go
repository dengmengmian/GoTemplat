package integration

// 本文件覆盖更贴近线上风险的集成测试场景。

import (
	"net/http"
	"net/http/httptest"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"gotribe/internal/bootstrap"
	healthhandler "gotribe/internal/health/handler"
	healthservice "gotribe/internal/health/service"
	postmodel "gotribe/internal/post/model"
)

func (s *IntegrationTestSuite) TestAuth_MeRequiresJWT() {
	w := s.doRequest(http.MethodGet, "/api/v1/me", "", nil)
	assert.Equal(s.T(), http.StatusUnauthorized, w.Code)
}

func (s *IntegrationTestSuite) TestRateLimit_ApiRouteReturns429AfterThreshold() {
	cfg := s.AppConfig
	cfg.RateLimit.Enabled = true
	cfg.RateLimit.APIForMinute = 1

	router, err := bootstrap.NewRouter(cfg, s.Providers)
	require.NoError(s.T(), err)

	key := s.Providers.Infra.Keys.RateLimitKey("api", "ip:203.0.113.10")
	require.NoError(s.T(), s.Providers.Infra.Redis.Del(s.ctx, key).Err())

	req1 := httptest.NewRequest(http.MethodGet, "/api/v1/posts", nil)
	req1.RemoteAddr = "203.0.113.10:12345"
	w1 := httptest.NewRecorder()
	router.ServeHTTP(w1, req1)
	assert.Equal(s.T(), http.StatusOK, w1.Code)

	req2 := httptest.NewRequest(http.MethodGet, "/api/v1/posts", nil)
	req2.RemoteAddr = "203.0.113.10:12345"
	w2 := httptest.NewRecorder()
	router.ServeHTTP(w2, req2)
	assert.Equal(s.T(), http.StatusTooManyRequests, w2.Code)
}

func (s *IntegrationTestSuite) TestExample_CreateRollsBackWhenAssociationInsertFails() {
	failingPost := postmodel.Post{
		PostID:    "post-fail-tx",
		ProjectID: s.AppConfig.App.DefaultProjectID,
		UserID:    s.TestUserID,
		Author:    s.TestUsername,
		Title:     "Fail Tx Post",
		Content:   "used to force example_post failure",
		Status:    2,
		Type:      1,
	}
	require.NoError(s.T(), s.Providers.Infra.DB.Create(&failingPost).Error)

	require.NoError(s.T(), s.Providers.Infra.DB.Exec(`
		CREATE OR REPLACE FUNCTION fail_example_post_insert() RETURNS trigger AS $$
		BEGIN
			IF NEW.post_id = 'post-fail-tx' THEN
				RAISE EXCEPTION 'forced failure for transaction rollback test';
			END IF;
			RETURN NEW;
		END;
		$$ LANGUAGE plpgsql;
	`).Error)
	require.NoError(s.T(), s.Providers.Infra.DB.Exec(`
		DROP TRIGGER IF EXISTS trg_fail_example_post_insert ON example_post;
		CREATE TRIGGER trg_fail_example_post_insert
		BEFORE INSERT ON example_post
		FOR EACH ROW EXECUTE FUNCTION fail_example_post_insert();
	`).Error)
	defer func() {
		_ = s.Providers.Infra.DB.Exec(`DROP TRIGGER IF EXISTS trg_fail_example_post_insert ON example_post;`).Error
		_ = s.Providers.Infra.DB.Exec(`DROP FUNCTION IF EXISTS fail_example_post_insert();`).Error
	}()

	body := []byte(`{"name":"rollback-case","description":"force tx rollback","primary_post_id":"post-fail-tx","post_ids":["post-fail-tx"]}`)
	w := s.doRequest(http.MethodPost, "/api/v1/examples", s.TestToken, body)
	assert.Equal(s.T(), http.StatusInternalServerError, w.Code)

	var count int64
	require.NoError(s.T(), s.Providers.Infra.DB.Table("example").Where("name = ?", "rollback-case").Count(&count).Error)
	assert.Equal(s.T(), int64(0), count)
}

func (s *IntegrationTestSuite) TestHealth_Readiness_WhenRedisUnavailableReturns503() {
	badRedis := redis.NewClient(&redis.Options{Addr: "127.0.0.1:1"})
	defer badRedis.Close()

	engine := gin.New()
	handler := healthhandler.NewHandler(healthservice.NewService(s.Providers.Infra.DB, badRedis, s.AppConfig.App.Name))
	engine.GET("/readyz", handler.Readiness)

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/readyz", nil)
	engine.ServeHTTP(w, req)

	assert.Equal(s.T(), http.StatusServiceUnavailable, w.Code)
	assert.Contains(s.T(), strings.ToLower(w.Body.String()), "not_ready")
}

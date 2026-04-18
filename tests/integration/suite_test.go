package integration

// 本文件定义集成测试套件基座，负责通过 testcontainers 启动 PostgreSQL 和 Redis，
// 并初始化测试所需的表结构和种子数据。

import (
	"bytes"
	"context"
	"database/sql"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strconv"
	"testing"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"

	"github.com/stretchr/testify/suite"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	rediscontainer "github.com/testcontainers/testcontainers-go/modules/redis"

	"gotribe/internal/auth/password"
	"gotribe/internal/bootstrap"
	"gotribe/internal/config"
	examplemodel "gotribe/internal/example/model"
	postmodel "gotribe/internal/post/model"
	profilemodel "gotribe/internal/profile/model"
	tagmodel "gotribe/internal/tag/model"
	usereventmodel "gotribe/internal/user_event/model"
	usermodel "gotribe/internal/usermodel"
)

// IntegrationTestSuite 是所有集成测试的共享基座。
type IntegrationTestSuite struct {
	suite.Suite
	ctx context.Context

	pgContainer    *postgres.PostgresContainer
	redisContainer *rediscontainer.RedisContainer

	AppConfig config.Config
	Providers *bootstrap.Providers
	Router    interface{}

	// 测试固定身份
	TestUserID   int64
	TestUsername string
	TestToken    string
}

// SetupSuite 启动外部依赖容器并初始化应用。
func (s *IntegrationTestSuite) SetupSuite() {
	s.ctx = context.Background()

	pgContainer, err := postgres.Run(s.ctx,
		"postgres:16-alpine",
		postgres.WithDatabase("testdb"),
		postgres.WithUsername("testuser"),
		postgres.WithPassword("testpass"),
	)
	s.Require().NoError(err)
	s.pgContainer = pgContainer

	redisContainer, err := rediscontainer.Run(s.ctx, "redis:7-alpine")
	s.Require().NoError(err)
	s.redisContainer = redisContainer

	// 使用 ConnectionString 确保 postgres 已真正可连接，再解析出 host/port。
	pgConnStr, err := pgContainer.ConnectionString(s.ctx, "sslmode=disable")
	s.Require().NoError(err)
	pgHost, pgPortStr := parsePostgresConn(pgConnStr)
	s.Require().NotEmpty(pgHost)
	s.Require().NotEmpty(pgPortStr)

	redisHost, err := redisContainer.Host(s.ctx)
	s.Require().NoError(err)
	redisPort, err := redisContainer.MappedPort(s.ctx, "6379")
	s.Require().NoError(err)

	s.AppConfig = config.Config{
		App: config.AppConfig{
			Name:             "gotribe-test",
			Env:              "test",
			DefaultProjectID: "test-project",
		},
		Server: config.ServerConfig{
			Port:                  18080,
			ReadTimeoutSeconds:    5,
			WriteTimeoutSeconds:   5,
			IdleTimeoutSeconds:    60,
			ShutdownTimeoutSecond: 5,
		},
		Database: config.DatabaseConfig{
			Type:                "postgres",
			Host:                pgHost,
			Port:                mustAtoi(pgPortStr),
			Username:            "testuser",
			Password:            "testpass",
			Database:            "testdb",
			SSLMode:             "disable",
			Query:               "connect_timeout=5",
			LogMode:             false,
			MaxIdleConns:        2,
			MaxOpenConns:        5,
			ConnMaxLifetimeMins: 5,
		},
		Redis: config.RedisConfig{
			Addr: fmt.Sprintf("%s:%s", redisHost, redisPort.Port()),
			DB:   0,
		},
		Auth: config.AuthConfig{
			Secret:                "this-is-a-test-secret-that-is-32-characters-long-for-jwt",
			Issuer:                "gotribe-test",
			AccessTokenTTLMinutes: 15,
			RefreshTokenTTLHours:  1,
		},
		RateLimit: config.RateLimitConfig{
			Enabled:       false,
			AuthPerMinute: 100,
			APIForMinute:  100,
			EventPerMin:   100,
		},
	}

	// 显式等待 postgres 完全就绪（testcontainers ConnectionString 返回后仍可能有短暂不可用窗口）。
	s.waitForPostgres(pgConnStr)

	providers, err := bootstrap.NewProviders(s.AppConfig)
	s.Require().NoError(err)
	s.Providers = providers

	// 使用 GORM AutoMigrate 同步测试所需表结构。
	s.Require().NoError(s.autoMigrateTables())

	// 插入测试种子数据并生成认证令牌。
	s.seedTestData()

	engine, err := bootstrap.NewRouter(s.AppConfig, providers)
	s.Require().NoError(err)
	s.Router = engine
}

// autoMigrateTables 使用 GORM AutoMigrate 创建测试所需的空表。
// 注意：此方法仅在测试环境使用，不影响生产环境"本服务不负责 migration"的约定。
func (s *IntegrationTestSuite) autoMigrateTables() error {
	if err := s.Providers.Infra.DB.AutoMigrate(
		&profilemodel.UserProfile{}, // user 表（字段最全的模型）
		&postmodel.Post{},           // post 表
		&examplemodel.Example{},     // example 表
		&examplemodel.ExamplePost{}, // example_post 关联表
		&tagmodel.Tag{},             // tag 表
		&usereventmodel.UserEvent{}, // user_event 表
	); err != nil {
		return err
	}
	// post_tag 关联表没有独立 GORM model，手动创建。
	return s.Providers.Infra.DB.Exec(`
		CREATE TABLE IF NOT EXISTS post_tag (
			post_id BIGINT NOT NULL,
			tag_id BIGINT NOT NULL,
			PRIMARY KEY (post_id, tag_id)
		)
	`).Error
}

// seedTestData 向测试数据库插入固定的用户和文章数据，供全链路测试复用。
func (s *IntegrationTestSuite) seedTestData() {
	hashed, err := password.Hash("TestPass123")
	s.Require().NoError(err)

	user := profilemodel.UserProfile{
		Core: usermodel.Core{
			Username:  "integration_test_user",
			ProjectID: s.AppConfig.App.DefaultProjectID,
			Password:  hashed,
			Nickname:  "Integration Tester",
			Email:     "integration@test.com",
			Phone:     "13800138000",
			Sex:       "M",
			Status:    1,
			AvatarURL: "https://example.com/avatar.png",
		},
		Background: "",
		Ext:        "",
	}
	s.Require().NoError(s.Providers.Infra.DB.Create(&user).Error)
	s.TestUserID = user.ID
	s.TestUsername = user.Username

	// 生成测试用的访问令牌（绕过登录流程，直接构造合法 JWT）。
	token, _, err := s.Providers.Infra.JWT.GenerateAccessToken(
		s.TestUserID,
		s.TestUsername,
		s.AppConfig.App.DefaultProjectID,
	)
	s.Require().NoError(err)
	s.TestToken = token

	// 插入 example 模块依赖的文章数据。
	posts := []postmodel.Post{
		{
			PostID:    "post-test-1",
			ProjectID: s.AppConfig.App.DefaultProjectID,
			UserID:    s.TestUserID,
			Author:    s.TestUsername,
			Title:     "Test Post One",
			Content:   "Content of test post one",
			Status:    2,
			Type:      1,
		},
		{
			PostID:    "post-test-2",
			ProjectID: s.AppConfig.App.DefaultProjectID,
			UserID:    s.TestUserID,
			Author:    s.TestUsername,
			Title:     "Test Post Two",
			Content:   "Content of test post two",
			Status:    2,
			Type:      1,
		},
	}
	for i := range posts {
		s.Require().NoError(s.Providers.Infra.DB.Create(&posts[i]).Error)
	}
}

// TearDownTest 在每个测试方法结束后清理数据并重置认证状态，避免测试间互相污染。
func (s *IntegrationTestSuite) TearDownTest() {
	// 清理 example 数据
	s.Providers.Infra.DB.Exec("DELETE FROM example_post WHERE project_id = ?", s.AppConfig.App.DefaultProjectID)
	s.Providers.Infra.DB.Exec("DELETE FROM example WHERE project_id = ?", s.AppConfig.App.DefaultProjectID)

	// 清理 Redis 中可能因改密码而标记的 access token 失效记录
	invalidKey := s.Providers.Infra.Keys.AccessTokenInvalidBeforeKey(s.AppConfig.App.DefaultProjectID, s.TestUserID)
	_ = s.Providers.Infra.Redis.Del(s.ctx, invalidKey).Err()

	// 重新生成测试令牌，确保后续测试有合法的 access token
	token, _, err := s.Providers.Infra.JWT.GenerateAccessToken(s.TestUserID, s.TestUsername, s.AppConfig.App.DefaultProjectID)
	if err == nil {
		s.TestToken = token
	}
}

// TearDownSuite 清理容器资源。
func (s *IntegrationTestSuite) TearDownSuite() {
	sctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if s.Providers != nil {
		_ = s.Providers.Close()
	}
	if s.pgContainer != nil {
		_ = s.pgContainer.Terminate(sctx)
	}
	if s.redisContainer != nil {
		_ = s.redisContainer.Terminate(sctx)
	}
}

// waitForPostgres 轮询等待数据库可连接，避免 testcontainers 就绪后立即连接失败的竞态。
func (s *IntegrationTestSuite) waitForPostgres(connStr string) {
	db, err := sql.Open("pgx", connStr)
	s.Require().NoError(err)
	defer db.Close()

	for i := 0; i < 30; i++ {
		if err := db.PingContext(s.ctx); err == nil {
			return
		}
		time.Sleep(200 * time.Millisecond)
	}
	s.Require().Fail("postgres did not become ready in time")
}

func TestIntegrationSuite(t *testing.T) {
	if os.Getenv("CI") == "true" && os.Getenv("RUN_INTEGRATION_TESTS") != "1" {
		t.Skip("skipping integration tests in CI without RUN_INTEGRATION_TESTS=1")
	}
	suite.Run(t, new(IntegrationTestSuite))
}

// parsePostgresConn 从 testcontainers 返回的 connection string 中提取 host 和 port。
// 格式示例：postgres://user:pass@localhost:55007/testdb?sslmode=disable
func parsePostgresConn(connStr string) (host, port string) {
	u, err := url.Parse(connStr)
	if err != nil {
		return "", ""
	}
	return u.Hostname(), u.Port()
}

func mustAtoi(s string) int {
	v, _ := strconv.Atoi(s)
	return v
}

// HTTPClient 返回用于集成测试的 HTTP 客户端。
func (s *IntegrationTestSuite) HTTPClient() *http.Client {
	return &http.Client{
		Timeout: 5 * time.Second,
	}
}

// doRequest 发送一个 HTTP 请求到测试路由并返回响应记录器。
// 如果 token 不为空，则自动附加 Authorization: Bearer 请求头。
func (s *IntegrationTestSuite) doRequest(method, path, token string, body []byte) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	var reqBody io.Reader
	if len(body) > 0 {
		reqBody = bytes.NewReader(body)
	}
	req, _ := http.NewRequest(method, path, reqBody)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	if len(body) > 0 {
		req.Header.Set("Content-Type", "application/json")
	}
	s.Router.(http.Handler).ServeHTTP(w, req)
	return w
}

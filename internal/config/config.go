// Package config defines application configuration structures, defaults, and loading logic.
package config

// 本文件定义配置结构、默认值和配置加载逻辑。

import (
	"errors"
	"fmt"
	"net"
	"net/http"
	neturl "net/url"
	"strings"
	"time"

	"github.com/spf13/viper"
)

// Config 汇总应用运行所需的全部配置。
type Config struct {
	App           AppConfig           `mapstructure:"app"`
	Server        ServerConfig        `mapstructure:"server"`
	Database      DatabaseConfig      `mapstructure:"database"`
	Redis         RedisConfig         `mapstructure:"redis"`
	Auth          AuthConfig          `mapstructure:"auth"`
	RateLimit     RateLimitConfig     `mapstructure:"rate_limit"`
	Observability ObservabilityConfig `mapstructure:"observability"`
}

// AppConfig 定义应用标识、运行环境和默认项目等基础配置。
type AppConfig struct {
	Name             string `mapstructure:"name"`
	Env              string `mapstructure:"env"`
	DefaultProjectID string `mapstructure:"default_project_id"`
}

// ServerConfig 定义 HTTP 服务监听与超时配置。
type ServerConfig struct {
	Port                  int        `mapstructure:"port"`
	ReadTimeoutSeconds    int        `mapstructure:"read_timeout_seconds"`
	WriteTimeoutSeconds   int        `mapstructure:"write_timeout_seconds"`
	IdleTimeoutSeconds    int        `mapstructure:"idle_timeout_seconds"`
	ShutdownTimeoutSecond int        `mapstructure:"shutdown_timeout_seconds"`
	MaxHeaderBytes        int        `mapstructure:"max_header_bytes"`
	MaxRequestBodyBytes   int64      `mapstructure:"max_request_body_bytes"`
	CORS                  CORSConfig `mapstructure:"cors"`
}

// DatabaseConfig 定义数据库连接和连接池配置。
type DatabaseConfig struct {
	Type                string `mapstructure:"type"`
	Host                string `mapstructure:"host"`
	Port                int    `mapstructure:"port"`
	Username            string `mapstructure:"username"`
	Password            string `mapstructure:"password"`
	Database            string `mapstructure:"database"`
	Query               string `mapstructure:"query"`
	LogMode             bool   `mapstructure:"log_mode"`
	SSLMode             string `mapstructure:"sslmode"`
	MaxIdleConns        int    `mapstructure:"max_idle_conns"`
	MaxOpenConns        int    `mapstructure:"max_open_conns"`
	ConnMaxIdleTimeMins int    `mapstructure:"conn_max_idle_time_mins"`
	ConnMaxLifetimeMins int    `mapstructure:"conn_max_lifetime_mins"`
}

// RedisConfig 定义 Redis 连接配置。
type RedisConfig struct {
	Addr                string `mapstructure:"addr"`
	Password            string `mapstructure:"password"`
	DB                  int    `mapstructure:"db"`
	PoolSize            int    `mapstructure:"pool_size"`
	DefaultCacheTTLMins int    `mapstructure:"default_cache_ttl_mins"`
}

// AuthConfig 定义 JWT 和刷新令牌相关配置。
type AuthConfig struct {
	Issuer                string `mapstructure:"issuer"`
	Secret                string `mapstructure:"secret"`
	AccessTokenTTLMinutes int    `mapstructure:"access_token_ttl_minutes"`
	RefreshTokenTTLHours  int    `mapstructure:"refresh_token_ttl_hours"`
}

// RateLimitConfig 定义不同接口场景的限流阈值配置。
type RateLimitConfig struct {
	Enabled       bool  `mapstructure:"enabled"`
	AuthPerMinute int64 `mapstructure:"auth_per_minute"`
	APIForMinute  int64 `mapstructure:"api_per_minute"`
	EventPerMin   int64 `mapstructure:"event_per_minute"`
}

// ObservabilityConfig 定义 metrics 与 tracing 的基础配置。
type ObservabilityConfig struct {
	MetricsEnabled bool `mapstructure:"metrics_enabled"`
	TracingEnabled bool `mapstructure:"tracing_enabled"`
}

// CORSConfig 定义跨域资源共享的允许来源和头信息。
type CORSConfig struct {
	AllowedOrigins []string `mapstructure:"allowed_origins"`
	AllowedHeaders []string `mapstructure:"allowed_headers"`
	AllowedMethods []string `mapstructure:"allowed_methods"`
}

// Load 读取并校验应用配置。
func Load() (Config, error) {
	v := viper.New()
	setDefaults(v)

	v.SetConfigName("config")
	v.SetConfigType("yaml")
	v.AddConfigPath(".")
	v.AddConfigPath("./configs")
	v.SetEnvPrefix("GOTRIBE")
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_", "-", "_"))
	v.AutomaticEnv()

	if err := v.ReadInConfig(); err != nil {
		var notFound viper.ConfigFileNotFoundError
		if !errors.As(err, &notFound) {
			return Config{}, err
		}
	}

	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		return Config{}, err
	}
	if err := validate(cfg); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

// setDefaults 为配置项设置默认值。
func setDefaults(v *viper.Viper) {
	v.SetDefault("app.name", "gotribe-api")
	v.SetDefault("app.env", "development")
	v.SetDefault("app.default_project_id", "")

	v.SetDefault("server.port", 8080)
	v.SetDefault("server.read_timeout_seconds", 10)
	v.SetDefault("server.write_timeout_seconds", 15)
	v.SetDefault("server.idle_timeout_seconds", 60)
	v.SetDefault("server.shutdown_timeout_seconds", 10)
	v.SetDefault("server.max_header_bytes", 1048576)
	v.SetDefault("server.max_request_body_bytes", 10485760)
	v.SetDefault("server.cors.allowed_origins", []string{"*"})
	v.SetDefault("server.cors.allowed_headers", []string{"Authorization", "Content-Type", "X-Project-ID", "X-Request-ID"})
	v.SetDefault("server.cors.allowed_methods", []string{"GET", "POST", "PATCH", "OPTIONS"})

	v.SetDefault("database.type", "postgres")
	v.SetDefault("database.host", "localhost")
	v.SetDefault("database.port", 5432)
	v.SetDefault("database.username", "develop")
	v.SetDefault("database.password", "")
	v.SetDefault("database.database", "develop")
	v.SetDefault("database.query", "connect_timeout=10 TimeZone=Asia/Shanghai")
	v.SetDefault("database.log_mode", true)
	v.SetDefault("database.sslmode", "disable")
	v.SetDefault("database.max_idle_conns", 10)
	v.SetDefault("database.max_open_conns", 30)
	v.SetDefault("database.conn_max_idle_time_mins", 10)
	v.SetDefault("database.conn_max_lifetime_mins", 30)

	v.SetDefault("redis.addr", "127.0.0.1:6379")
	v.SetDefault("redis.password", "")
	v.SetDefault("redis.db", 0)
	v.SetDefault("redis.pool_size", 10)
	v.SetDefault("redis.default_cache_ttl_mins", 5)

	v.SetDefault("auth.issuer", "gotribe")
	v.SetDefault("auth.secret", "")
	v.SetDefault("auth.access_token_ttl_minutes", 120)
	v.SetDefault("auth.refresh_token_ttl_hours", 168)

	v.SetDefault("rate_limit.enabled", true)
	v.SetDefault("rate_limit.auth_per_minute", 10)
	v.SetDefault("rate_limit.api_per_minute", 120)
	v.SetDefault("rate_limit.event_per_minute", 60)

	v.SetDefault("observability.metrics_enabled", true)
	v.SetDefault("observability.tracing_enabled", true)
}

// Address 返回 HTTP 服务监听地址。
func (c ServerConfig) Address() string {
	return fmt.Sprintf(":%d", c.Port)
}

// IsDevelopment 判断当前环境是否属于开发环境。
func (c AppConfig) IsDevelopment() bool {
	switch normalizeEnv(c.Env) {
	case "", "development", "dev", "local":
		return true
	default:
		return false
	}
}

// IsProduction 判断当前环境是否属于生产环境。
func (c AppConfig) IsProduction() bool {
	switch normalizeEnv(c.Env) {
	case "production", "prod":
		return true
	default:
		return false
	}
}

// ReadTimeout 返回服务读取请求的超时时间。
func (c ServerConfig) ReadTimeout() time.Duration {
	return time.Duration(c.ReadTimeoutSeconds) * time.Second
}

// WriteTimeout 返回服务写入响应的超时时间。
func (c ServerConfig) WriteTimeout() time.Duration {
	return time.Duration(c.WriteTimeoutSeconds) * time.Second
}

// IdleTimeout 返回长连接空闲超时时间。
func (c ServerConfig) IdleTimeout() time.Duration {
	return time.Duration(c.IdleTimeoutSeconds) * time.Second
}

// ShutdownTimeout 返回优雅停机的等待时间。
func (c ServerConfig) ShutdownTimeout() time.Duration {
	return time.Duration(c.ShutdownTimeoutSecond) * time.Second
}

// DSN 组装数据库连接所需的 DSN 字符串。
func (c DatabaseConfig) DSN() string {
	parts := []string{
		fmt.Sprintf("host=%s", c.Host),
		fmt.Sprintf("port=%d", c.Port),
		fmt.Sprintf("user=%s", c.Username),
		fmt.Sprintf("password=%s", c.Password),
		fmt.Sprintf("dbname=%s", c.Database),
		fmt.Sprintf("sslmode=%s", c.SSLMode),
	}
	if strings.TrimSpace(c.Query) != "" {
		parts = append(parts, strings.TrimSpace(c.Query))
	}
	return strings.Join(parts, " ")
}

// ConnMaxLifetime 返回数据库连接的最大复用时长。
func (c DatabaseConfig) ConnMaxLifetime() time.Duration {
	return time.Duration(c.ConnMaxLifetimeMins) * time.Minute
}

// ConnMaxIdleTime 返回数据库空闲连接最大复用时长。
func (c DatabaseConfig) ConnMaxIdleTime() time.Duration {
	return time.Duration(c.ConnMaxIdleTimeMins) * time.Minute
}

// AccessTokenTTL 返回访问令牌有效期。
func (c AuthConfig) AccessTokenTTL() time.Duration {
	return time.Duration(c.AccessTokenTTLMinutes) * time.Minute
}

// RefreshTokenTTL 返回刷新令牌有效期。
func (c AuthConfig) RefreshTokenTTL() time.Duration {
	return time.Duration(c.RefreshTokenTTLHours) * time.Hour
}

// validate 对配置内容进行启动前校验。
func validate(cfg Config) error {
	secret := strings.TrimSpace(cfg.Auth.Secret)
	if secret == "" {
		return fmt.Errorf("auth.secret is required")
	}
	if len(secret) < 32 {
		return fmt.Errorf("auth.secret must be at least 32 characters")
	}
	weakSecrets := map[string]struct{}{
		"change-me-in-production":                  {},
		"local-dev-secret":                         {},
		"replace-with-your-own-long-random-secret": {},
	}
	if _, found := weakSecrets[secret]; found {
		return fmt.Errorf("auth.secret uses a placeholder value")
	}
	if cfg.Database.Host == "" {
		return fmt.Errorf("database.host is required")
	}
	if cfg.Database.Port <= 0 || cfg.Database.Port > 65535 {
		return fmt.Errorf("database.port must be between 1 and 65535")
	}
	if cfg.Database.Username == "" {
		return fmt.Errorf("database.username is required")
	}
	if cfg.Database.Database == "" {
		return fmt.Errorf("database.database is required")
	}
	if cfg.Database.MaxIdleConns <= 0 || cfg.Database.MaxOpenConns <= 0 {
		return fmt.Errorf("database connection pool values must be positive")
	}
	if cfg.Database.MaxIdleConns > cfg.Database.MaxOpenConns {
		return fmt.Errorf("database.max_idle_conns must not exceed max_open_conns")
	}
	if cfg.Database.ConnMaxIdleTimeMins <= 0 {
		return fmt.Errorf("database.conn_max_idle_time_mins must be positive")
	}
	if cfg.Database.ConnMaxLifetimeMins <= 0 {
		return fmt.Errorf("database.conn_max_lifetime_mins must be positive")
	}
	if strings.TrimSpace(cfg.Redis.Addr) == "" {
		return fmt.Errorf("redis.addr is required")
	}
	if _, _, err := net.SplitHostPort(strings.TrimSpace(cfg.Redis.Addr)); err != nil {
		return fmt.Errorf("redis.addr must use host:port format")
	}
	if cfg.Redis.DB < 0 {
		return fmt.Errorf("redis.db must be non-negative")
	}
	if cfg.Redis.PoolSize <= 0 {
		return fmt.Errorf("redis.pool_size must be positive")
	}
	if cfg.Redis.DefaultCacheTTLMins <= 0 {
		return fmt.Errorf("redis.default_cache_ttl_mins must be positive")
	}
	if len(cfg.Server.CORS.AllowedOrigins) == 0 {
		return fmt.Errorf("server.cors.allowed_origins must not be empty")
	}
	for _, origin := range cfg.Server.CORS.AllowedOrigins {
		origin = strings.TrimSpace(origin)
		if origin == "*" {
			continue
		}
		u, err := neturl.Parse(origin)
		if err != nil || u.Scheme == "" || u.Host == "" {
			return fmt.Errorf("server.cors.allowed_origins contains invalid origin: %s", origin)
		}
	}
	if len(cfg.Server.CORS.AllowedHeaders) == 0 {
		return fmt.Errorf("server.cors.allowed_headers must not be empty")
	}
	if len(cfg.Server.CORS.AllowedMethods) == 0 {
		return fmt.Errorf("server.cors.allowed_methods must not be empty")
	}
	for _, method := range cfg.Server.CORS.AllowedMethods {
		method = strings.ToUpper(strings.TrimSpace(method))
		if _, ok := allowedHTTPMethods[method]; !ok {
			return fmt.Errorf("server.cors.allowed_methods contains invalid method: %s", method)
		}
	}
	if cfg.Server.MaxHeaderBytes <= 0 {
		cfg.Server.MaxHeaderBytes = 1 << 20 // 1 MB default
	}
	return nil
}

var allowedHTTPMethods = map[string]struct{}{
	http.MethodGet:     {},
	http.MethodHead:    {},
	http.MethodPost:    {},
	http.MethodPut:     {},
	http.MethodPatch:   {},
	http.MethodDelete:  {},
	http.MethodOptions: {},
}

// normalizeEnv 统一整理环境名称，避免不同写法造成分支差异。
func normalizeEnv(env string) string {
	return strings.ToLower(strings.TrimSpace(env))
}

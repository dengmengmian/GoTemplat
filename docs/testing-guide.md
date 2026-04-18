# Testing Guide

## 目标

这份文档说明项目中的测试策略、测试分层、以及如何为新功能编写测试。

项目测试分为两层：

- **单元测试**：不依赖外部服务，速度快，验证单模块逻辑
- **集成测试**：基于 Docker 启动真实 PostgreSQL + Redis，验证完整请求链路

## 测试目录结构

```text
gotribe/
├── tests/integration/          # 集成测试
│   ├── suite_test.go           # 测试基座：容器生命周期、种子数据、认证令牌
│   ├── auth_test.go            # 认证模块集成测试
│   ├── example_lifecycle_test.go
│   ├── health_test.go
│   ├── post_test.go
│   ├── profile_test.go
│   ├── risk_test.go            # 鉴权、限流、事务回滚、依赖异常
│   └── user_event_test.go
└── internal/
    ├── example/service/example_test.go   # service 层单元测试（mock）
    ├── health/handler/health_test.go     # handler 层单元测试（httptest）
    └── ...                               # 其他单元测试
```

## 单元测试

### 什么时候写单元测试

- service 层包含业务逻辑分支（如条件判断、错误处理）
- 纯函数或工具函数（如格式化、校验、转换）
- 不需要数据库或 Redis 即可验证的逻辑

### 单元测试标准

| 项目 | 要求 |
|------|------|
| 依赖 | 不允许连接真实数据库或 Redis |
| 外部依赖 | 通过接口 mock（如 `testify/mock`） |
| HTTP 测试 | 使用 `httptest.NewRecorder` + `gin.TestMode` |
| 运行速度 | 单个测试应在 1 秒内完成 |

### 示例：mock 外部服务

参考 `internal/example/service/example_test.go`：

```go
type mockPostReader struct {
    mock.Mock
}

func (m *mockPostReader) GetSummaries(ctx context.Context, projectID string, postIDs []string) (map[string]postview.Summary, error) {
    args := m.Called(ctx, projectID, postIDs)
    return args.Get(0).(map[string]postview.Summary), args.Error(1)
}
```

### 示例：handler HTTP 单元测试

参考 `internal/health/handler/health_test.go`：

```go
w := httptest.NewRecorder()
req, _ := http.NewRequest(http.MethodGet, "/livez", nil)
engine.ServeHTTP(w, req)
assert.Equal(t, http.StatusOK, w.Code)
```

## 集成测试

### 原理

集成测试使用 `testcontainers-go` 在测试运行时自动：

1. 拉取并启动 `postgres:16-alpine` 容器
2. 拉取并启动 `redis:7-alpine` 容器
3. 使用 GORM `AutoMigrate` 创建测试表结构
4. 插入种子数据（测试用户、测试文章）
5. 执行测试用例
6. 测试结束后自动销毁容器

### 运行条件

- **本地**：需要 Docker Desktop 或 Docker Engine 正在运行
- **CI**：GitHub Actions 等自带 Docker 的 runner 可直接运行
- **跳过**：设置环境变量可在 CI 中跳过集成测试（见下方）

### 运行命令

```bash
# 全部集成测试
go test ./tests/integration/... -v

# 只跑某个模块
go test ./tests/integration/... -v -run 'TestAuth'

# 跳过集成测试（只跑单元测试）
go test ./... -short -skip 'TestIntegrationSuite'
```

### 集成测试覆盖范围

当前集成测试已覆盖全部接口：

| 模块 | 接口 | 验证点 |
|------|------|--------|
| health | `/livez`, `/readyz` | 存活状态、DB/Redis 依赖健康 |
| auth | `POST /auth/login` | 成功登录、错误密码 401 |
| auth | `POST /auth/refresh` | 刷新令牌、旧令牌失效 |
| auth | `POST /auth/logout` | 登出后刷新失败 |
| post | `GET /posts` | 列表查询、关键字过滤 |
| post | `GET /posts/{id}` | 详情查询、不存在 404 |
| profile | `GET /me` | 当前用户资料读取 |
| profile | `PATCH /me` | 资料更新持久化 |
| profile | `POST /me/password` | 改密码成功/失败 |
| example | `POST/GET/PATCH/DELETE /examples/*` | 完整 CRUD 生命周期 |
| user_event | `POST /user-events` | 上报成功、参数校验 |

另外还有一组“线上风险导向”测试：

| 场景 | 验证点 |
|------|--------|
| 鉴权缺失 | 未携带 JWT 时返回 401 |
| 限流 | 超过阈值后返回 429 |
| 事务回滚 | 关联写失败时主记录不落库 |
| 依赖异常 | Redis 不可用时 `/readyz` 返回 503 |

### 测试间隔离

集成测试套件在 `TearDownTest` 中自动执行：

1. 清理 `example` 和 `example_post` 表数据
2. 清理 Redis 中可能因改密码而标记的 token 失效记录
3. 重新生成 JWT access token

确保每个测试方法都有干净的执行环境。

## 为新接口编写测试

### 如果新增的是已有模块的接口

**Step 1**：在对应模块的集成测试文件中添加用例

例如在 `tests/integration/example_lifecycle_test.go` 中继续添加 `TestExampleXXX`。

**Step 2**：如果涉及新的数据库表，在 `suite_test.go` 的 `autoMigrateTables` 中注册

```go
return s.Providers.Infra.DB.AutoMigrate(
    &mymodulemodel.MyEntity{},
)
```

**Step 3**：如果新的接口需要前置数据（如关联表数据），在 `seedTestData` 中添加

### 如果新增的是一个全新模块

**Step 1**：创建 `tests/integration/my_module_test.go`

```go
package integration

func (s *IntegrationTestSuite) TestMyModule_FullLifecycle() {
    // 使用 s.doRequest(method, path, token, body) 发送请求
    // 使用 s.TestToken 作为认证令牌
}
```

**Step 2**：复用 `IntegrationTestSuite` 基座，不需要新建 Suite

## Makefile 快捷命令

```bash
# 只跑单元测试（3-5 秒）
make test-unit

# 只跑集成测试（需要 Docker）
make integration-test

# 单元 + 集成全跑
make test

# 上线前检查（格式化 + vet + 全量测试）
make pre-deploy
```

## 性能测试

项目提供三层性能测试方案：

### 1. Go Benchmark（微基准）

用于测量关键路径的纯计算开销，无需外部依赖。

```bash
# 运行全部 benchmark
make bench

# 只跑 HTTP handler 级别
make bench-http

# 带 CPU / 内存分析
make bench-mem

# 一键运行全部性能测试并生成报告
make perf-report
# 输出: tests/perf_report.md
```

测试文件位于 `tests/bench/`：

| 文件 | 测试内容 |
|------|---------|
| `jwt_bench_test.go` | JWT 生成 / 解析 |
| `password_bench_test.go` | bcrypt 哈希 / 比对 |
| `cache_bench_test.go` | Redis 缓存读写（hit/miss） |
| `http_handler_bench_test.go` | 完整 handler 链路（health/post list/auth） |

示例输出解读：

```
BenchmarkJWT_GenerateAccessToken-8    500000    2341 ns/op    512 B/op    8 allocs/op
```

- `2341 ns/op` — 单次操作耗时 2.3 微秒
- `512 B/op` — 单次操作分配 512 字节
- `8 allocs/op` — 单次操作 8 次堆分配

### 2. K6 负载测试（端到端）

用于模拟真实流量，需要服务已启动。

**安装 k6**：

```bash
brew install k6
```

**脚本说明**（`tests/load/k6/`）：

| 脚本 | 类型 | 场景 |
|------|------|------|
| `smoke.js` | Smoke | 1 VU × 10 次，验证基本可用 |
| `load.js` | Load | 阶梯加压到 100 VU，模拟生产负载 |
| `stress.js` | Stress | 逐步加压到 600 VU，测试极限 |
| `spike.js` | Spike | 瞬间突增到 500 VU，测试弹性 |
| `auth_scenario.js` | Scenario | 登录→获取资料→刷新→登出完整流程 |

**运行示例**：

```bash
# 服务先启动
go run ./cmd/api

# 另开终端执行压测
k6 run tests/load/k6/smoke.js

# 指定目标环境
BASE_URL=http://staging-api.example.com k6 run tests/load/k6/load.js

# 认证场景（需提前创建测试用户）
BASE_URL=http://localhost:8080 TEST_USER=myuser TEST_PASS=mypass \
  k6 run tests/load/k6/auth_scenario.js
```

### 3. pprof 性能分析

生成 CPU / 内存 profile：

```bash
# 运行 benchmark 同时生成 profile
make bench-mem

# 交互式查看热点
go tool pprof tests/bench/profiles/cpu.out
# (pprof) top10
# (pprof) list YourFunction
# (pprof) web          # 生成 SVG 火焰图

# 内存分配分析
go tool pprof tests/bench/profiles/mem.out
```

也可对运行中的服务实时采集：

```bash
# 开启 pprof 端口（在 main.go 中添加 _ "net/http/pprof"）
curl http://localhost:8080/debug/pprof/profile?seconds=30 > cpu.prof
go tool pprof cpu.prof
```

### 已有基准

如果修改了中间件、日志、限流或可观测性，建议跑一次对比：

```bash
go test ./internal/observability -bench BenchmarkHTTP_ -benchmem -run '^$'
```

对比 `NoObservability` vs `WithObservability` 的 ns/op 和 allocs/op，评估中间件额外开销。

## CI/CD 集成

### GitHub Actions 示例

```yaml
name: Test
on: [push, pull_request]
jobs:
  test:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-go@v5
        with:
          go-version: '1.25'
      - name: Unit Tests
        run: go test ./... -short -count=1 -skip 'TestIntegrationSuite'
      - name: Integration Tests
        run: go test ./tests/integration/... -v -count=1
```

### CI 中跳过集成测试

如果 runner 没有 Docker，集成测试会自动跳过：

```yaml
- name: Unit Tests Only
  run: go test ./... -short -count=1
```

> 注意：`suite_test.go` 中已内置 `CI=true` 检测逻辑。

# gotribe

一个面向用户端的 Go REST API 工程模板，基于：

- `Gin`
- `GORM`
- `Viper`
- `Redis`
- `JWT`

这套工程默认按生产环境可维护性来设计，适合继续扩展用户端业务模块，比如 `profile`、`post`、`user_event`，以及后续的 `order` 等领域。

## 项目定位

这个项目不是后台管理系统，也不是重型微服务框架，而是一个：

- 面向用户端的单体 API 服务
- 支持云原生部署的 REST API 工程
- 适合作为后续项目模板继续复制和扩展的基础工程

当前已经落地的能力包括：

- 认证：登录、刷新 token、登出
- 当前用户：查看资料、修改资料、修改密码
- 内容：帖子列表、帖子详情
- 用户行为：`user_event` 提交
- 示例模块：`example` 完整展示 CRUD、当前用户、跨模块 service 调用和事务写法
- 基础能力：`/version`、`/livez`、`/readyz`、`/metrics`、JWT、限流、日志、trace id、Redis、Docker、K8s 模板

## 文档入口

- 架构设计：`docs/architecture.md`
- 新人开发手册：`docs/development-guide.md`
- 业务参考模块：`docs/example-module.md`
- 测试说明：`docs/testing-guide.md`
- 部署说明：`docs/deployment-guide.md`
- 提交检查清单：`docs/checklist.md`
- 接口契约：`api/openapi.yaml`

如果你是第一次进入项目，建议按这个顺序阅读：

1. `README.md`
2. `docs/architecture.md`
3. `docs/development-guide.md`
4. `internal/bootstrap/router.go`
5. `internal/bootstrap/provider.go`
6. `internal/bootstrap/module_builders.go`
7. `internal/middleware/jwt.go`
8. `internal/profile/`

## 快速开始

### 依赖

- PostgreSQL
- Redis
- Go `1.25.x`

### 本地配置

优先使用环境变量，也可以在本地使用配置文件。

默认开发配置假设：

- PostgreSQL: `localhost:5432`
- Database: `develop`
- Redis: `127.0.0.1:6379`

运行前至少确认这些配置项：

- `GOTRIBE_APP_DEFAULT_PROJECT_ID`
- `GOTRIBE_AUTH_SECRET`
- `GOTRIBE_DATABASE_*`
- `GOTRIBE_REDIS_*`
- `GOTRIBE_OBSERVABILITY_*`

注意：

- `auth.secret` 不能使用占位值
- 所有 `/api/v1/*` 请求都要求有效的项目隔离信息，除非服务配置了默认项目 ID

### 启动

```bash
make run
```

### 常用命令

```bash
make tidy
make fmt
make test
make build
make run
```

## 当前数据来源

项目直接映射现有 PostgreSQL 表结构，本服务**不负责 migration**，只维护 GORM model 映射。

当前主要使用这些表：

- `user`
- `post`
- `post_tag`
- `tag`
- `user_event`

已预留但当前未完整启用：

- `third_party_accounts`

## 核心目录

```text
gotribe/
├── api/
├── cmd/
├── configs/
├── deployments/
├── docs/
├── internal/
├── pkg/
└── tests/
```

最常用的目录说明：

- `cmd/api`
  程序入口

- `internal/bootstrap`
  应用装配和总路由

- `internal/auth`
  认证模块

- `internal/profile`
  当前用户模块

- `internal/post`
  帖子读取模块

- `internal/tag`
  标签实体与标签查询能力

- `internal/user_event`
  用户行为上报模块

- `internal/example`
  标准业务参考模块，展示 CRUD、当前用户、跨模块 service 调用和事务

- `internal/middleware`
  JWT、限流、日志、recover、当前用户加载等中间件

- `internal/cache`
  Redis、缓存 key、缓存存储

- `internal/database`
  GORM 和事务封装

- `api/openapi.yaml`
  当前接口契约

更完整的设计说明请看：

- `docs/architecture.md`
- `docs/development-guide.md`
- `docs/example-module.md`

## 路由分层

项目里的 API 路由按三层组织：

- `public`
  公开接口，不需要登录

- `secured`
  需要 JWT，只透传轻量身份信息

- `currentUser`
  在 `secured` 基础上进一步加载完整当前用户对象

这样设计的目的是：

- 大多数登录后接口只依赖 `user_id`
- 不把“每个登录请求都查用户表”变成默认行为
- 只有真正依赖完整当前用户资料的接口，才额外挂载 `CurrentUser` 中间件

## 当前主要接口

- `GET /livez`
- `GET /readyz`
- `GET /version`
- `POST /api/v1/auth/login`
- `POST /api/v1/auth/refresh`
- `POST /api/v1/auth/logout`
- `GET /api/v1/me`
- `PATCH /api/v1/me`
- `POST /api/v1/me/password`
- `GET /api/v1/posts`
- `GET /api/v1/posts/{postID}`
- `POST /api/v1/user-events`

### API 使用示例

```bash
# 健康检查
curl http://localhost:8080/livez

# 登录
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -H "X-Project-ID: default" \
  -d '{"identity":"user","password":"pass"}'

# 获取当前用户资料（使用登录返回的 access_token）
curl http://localhost:8080/api/v1/me \
  -H "Authorization: Bearer <access_token>"

# 帖子列表
curl "http://localhost:8080/api/v1/posts?project_id=default&page=1&per_page=10"

# 帖子详情
curl http://localhost:8080/api/v1/posts/post-123 \
  -H "X-Project-ID: default"
```

## 开发约定

开发时请遵守这些规则：

- `handler` 只处理 HTTP 输入输出，不直接操作 GORM 或 Redis
- `service` 负责业务逻辑、缓存策略、事务边界
- `repository` 只负责数据访问
- 参数绑定统一通过 `internal/request`
- 业务日志统一通过 `internal/logger`
- 配置统一通过 `internal/config`
- 新增路由时，把注册逻辑写到模块自己的 `handler/routes.go`
- 需要完整当前用户资料时才挂 `CurrentUser`

## 日志和环境行为

环境行为已经做了区分：

- `development`
  打印完整请求日志、完整 SQL 日志、业务 `Debug/Info/Warn/Error`

- `production`
  只记录错误请求、error 级 SQL、业务 `Error`

## 接下来怎么扩展

如果以后要新增业务模块，建议直接按业务域新增，例如：

```text
internal/order/
├── dto/
├── handler/
├── model/
├── repository/
└── service/
```

具体开发步骤、提交流程和自测清单，请直接看：

- `docs/development-guide.md`

## 其他入口

- 部署文件：`deployments/`

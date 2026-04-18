# K6 负载测试

本目录包含使用 [k6](https://k6.io/) 的负载测试脚本。

## 安装 k6

```bash
# macOS
brew install k6

# Docker
docker pull grafana/k6
```

## 脚本说明

| 脚本 | 类型 | 目的 |
|------|------|------|
| `smoke.js` | Smoke | 最小负载验证系统基本可用 |
| `load.js` | Load | 模拟生产持续负载 |
| `stress.js` | Stress | 压测系统极限 |
| `spike.js` | Spike | 瞬间流量突增测试 |
| `auth_scenario.js` | Scenario | 完整认证流程场景 |

## 环境变量

| 变量 | 默认值 | 说明 |
|------|--------|------|
| `BASE_URL` | `http://localhost:8080` | 目标服务地址 |
| `PROJECT_ID` | `default` | 项目 ID |
| `TEST_USER` | `testuser` | 测试用户名（auth_scenario） |
| `TEST_PASS` | `TestPass123` | 测试密码（auth_scenario） |

## 运行示例

```bash
# 基础可用性验证
k6 run tests/load/k6/smoke.js

# 指定目标环境
BASE_URL=http://staging-api.example.com k6 run tests/load/k6/load.js

# 认证场景（需提前创建测试用户）
BASE_URL=http://localhost:8080 TEST_USER=myuser TEST_PASS=mypass k6 run tests/load/k6/auth_scenario.js

# Docker 方式
k6 run --env BASE_URL=http://host.docker.internal:8080 tests/load/k6/load.js
```

## 结果解读

k6 输出关键指标：

- `http_req_duration` - 请求耗时分布（p50/p95/p99）
- `http_req_failed` - 失败率
- `http_reqs` - 总请求数
- `iterations` - 完成的迭代次数
- `vus` - 虚拟用户数

阈值（thresholds）未通过时会标记为失败状态。

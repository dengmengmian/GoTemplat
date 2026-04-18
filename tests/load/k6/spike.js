// Spike test: 模拟瞬间流量突增，验证系统弹性。
// 运行: k6 run spike.js

import http from 'k6/http';
import { check, sleep } from 'k6';

export const options = {
  stages: [
    { duration: '30s', target: 10 },    // 基础
    { duration: '10s', target: 500 },   // 瞬间突增到 500 VU
    { duration: '30s', target: 500 },   // 维持
    { duration: '10s', target: 10 },    // 快速回落
    { duration: '30s', target: 10 },    // 观察恢复
    { duration: '10s', target: 0 },     // 结束
  ],
  thresholds: {
    http_req_failed: ['rate<0.10'],
  },
};

const BASE_URL = __ENV.BASE_URL || 'http://localhost:8080';

export default function () {
  let res = http.get(`${BASE_URL}/api/v1/posts?project_id=default&page=1&per_page=10`);
  check(res, {
    'post list returns ok or rate limited': (r) =>
      r.status === 200 || r.status === 429 || r.status === 503,
  });

  sleep(0.1);
}

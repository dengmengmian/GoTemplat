// Smoke test: 验证系统在最小负载下是否正常工作。
// 运行: k6 run smoke.js

import http from 'k6/http';
import { check, sleep } from 'k6';

export const options = {
  vus: 1,
  iterations: 10,
  thresholds: {
    http_req_duration: ['p(95)<500'],
    http_req_failed: ['rate<0.1'],
  },
};

const BASE_URL = __ENV.BASE_URL || 'http://localhost:8080';

export default function () {
  // Health checks
  let res = http.get(`${BASE_URL}/livez`);
  check(res, {
    'livez status is 200': (r) => r.status === 200,
  });

  res = http.get(`${BASE_URL}/readyz`);
  check(res, {
    'readyz status is 200': (r) => r.status === 200,
  });

  // Post list (public endpoint)
  res = http.get(`${BASE_URL}/api/v1/posts?project_id=default&page=1&per_page=10`);
  check(res, {
    'post list status is 200': (r) => r.status === 200,
  });

  sleep(1);
}

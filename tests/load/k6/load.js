// Load test: 模拟正常生产负载，持续施压。
// 运行: k6 run load.js

import http from 'k6/http';
import { check, sleep, group } from 'k6';

export const options = {
  stages: [
    { duration: '2m', target: 50 },   // 缓慢 ramp up 到 50 VU
    { duration: '5m', target: 50 },   // 维持 50 VU
    { duration: '2m', target: 100 },  // ramp up 到 100 VU
    { duration: '5m', target: 100 },  // 维持 100 VU
    { duration: '2m', target: 0 },    // ramp down
  ],
  thresholds: {
    http_req_duration: ['p(50)<100', 'p(95)<300', 'p(99)<500'],
    http_req_failed: ['rate<0.01'],
  },
};

const BASE_URL = __ENV.BASE_URL || 'http://localhost:8080';

export default function () {
  group('Health', () => {
    let res = http.get(`${BASE_URL}/livez`);
    check(res, { 'livez 200': (r) => r.status === 200 });

    res = http.get(`${BASE_URL}/readyz`);
    check(res, { 'readyz 200': (r) => r.status === 200 });
  });

  group('Public API', () => {
    let res = http.get(`${BASE_URL}/api/v1/posts?project_id=default&page=1&per_page=20`);
    check(res, { 'post list 200': (r) => r.status === 200 });
  });

  sleep(1);
}

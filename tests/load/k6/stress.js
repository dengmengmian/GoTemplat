// Stress test: 压测系统极限，观察何时开始失败及如何恢复。
// 运行: k6 run stress.js

import http from 'k6/http';
import { check, sleep, group } from 'k6';

export const options = {
  stages: [
    { duration: '2m', target: 100 },   // 基础负载
    { duration: '5m', target: 200 },   // 正常峰值
    { duration: '5m', target: 400 },   // 接近极限
    { duration: '5m', target: 600 },   // 超过极限
    { duration: '5m', target: 400 },   // 观察恢复
    { duration: '5m', target: 200 },   // 回到正常
    { duration: '2m', target: 0 },     // 停止
  ],
  thresholds: {
    http_req_duration: ['p(95)<1000'],
    http_req_failed: ['rate<0.05'],
  },
};

const BASE_URL = __ENV.BASE_URL || 'http://localhost:8080';

export default function () {
  group('Health', () => {
    let res = http.get(`${BASE_URL}/readyz`);
    check(res, { 'readyz ok': (r) => r.status === 200 });
  });

  group('Public API', () => {
    let res = http.get(`${BASE_URL}/api/v1/posts?project_id=default&page=1&per_page=20`);
    check(res, {
      'post list ok': (r) => r.status === 200 || r.status === 429 || r.status === 503,
    });
  });

  sleep(0.5);
}

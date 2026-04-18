// Auth scenario: 登录 → 获取资料 → 刷新 token，模拟真实用户会话。
// 运行: k6 run auth_scenario.js

import http from 'k6/http';
import { check, sleep, group } from 'k6';

export const options = {
  stages: [
    { duration: '1m', target: 20 },
    { duration: '3m', target: 20 },
    { duration: '1m', target: 0 },
  ],
  thresholds: {
    http_req_duration: ['p(95)<500'],
    http_req_failed: ['rate<0.01'],
  },
};

const BASE_URL = __ENV.BASE_URL || 'http://localhost:8080';
const PROJECT_ID = __ENV.PROJECT_ID || 'default';

export default function () {
  let accessToken = '';
  let refreshToken = '';

  group('Login', () => {
    const payload = JSON.stringify({
      identity: __ENV.TEST_USER || 'testuser',
      password: __ENV.TEST_PASS || 'TestPass123',
    });
    const res = http.post(`${BASE_URL}/api/v1/auth/login`, payload, {
      headers: {
        'Content-Type': 'application/json',
        'X-Project-ID': PROJECT_ID,
      },
    });
    check(res, {
      'login success': (r) => r.status === 200,
    });
    if (res.status === 200) {
      const body = res.json();
      accessToken = body.data.access_token;
      refreshToken = body.data.refresh_token;
    }
  });

  if (!accessToken) {
    sleep(1);
    return;
  }

  group('Get Profile', () => {
    const res = http.get(`${BASE_URL}/api/v1/me`, {
      headers: {
        Authorization: `Bearer ${accessToken}`,
        'X-Project-ID': PROJECT_ID,
      },
    });
    check(res, {
      'get profile success': (r) => r.status === 200,
    });
  });

  group('Refresh Token', () => {
    const payload = JSON.stringify({ refresh_token: refreshToken });
    const res = http.post(`${BASE_URL}/api/v1/auth/refresh`, payload, {
      headers: {
        'Content-Type': 'application/json',
        'X-Project-ID': PROJECT_ID,
      },
    });
    check(res, {
      'refresh success': (r) => r.status === 200,
    });
  });

  group('Logout', () => {
    const payload = JSON.stringify({ refresh_token: refreshToken });
    const res = http.post(`${BASE_URL}/api/v1/auth/logout`, payload, {
      headers: {
        'Content-Type': 'application/json',
        Authorization: `Bearer ${accessToken}`,
        'X-Project-ID': PROJECT_ID,
      },
    });
    check(res, {
      'logout success': (r) => r.status === 200,
    });
  });

  sleep(1);
}

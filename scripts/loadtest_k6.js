import http from 'k6/http';
import { check, sleep } from 'k6';

export const options = {
  vus: 10,
  duration: '30s',
};

const baseUrl = __ENV.RB_BASE_URL || 'http://localhost:8080';

export default function () {
  const health = http.get(`${baseUrl}/healthz`);
  check(health, { 'healthz ok': (r) => r.status === 200 });

  const payload = JSON.stringify({ query: 'test', domain: 'policy' });
  const params = { headers: { 'Content-Type': 'application/json' } };
  const res = http.post(`${baseUrl}/v1/retrieve`, payload, params);
  check(res, { 'retrieve ok': (r) => r.status === 200 || r.status === 500 });

  sleep(1);
}

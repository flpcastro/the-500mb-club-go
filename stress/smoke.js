import http from 'k6/http';
import { check } from 'k6';
import {
  BASE_URL,
  getAnomaly,
  getRange,
  point,
  postBatch,
  postTelemetry,
} from './helpers.js';

http.setResponseCallback(http.expectedStatuses({ min: 200, max: 399 }, 400));

export const options = {
  vus: 1,
  iterations: 1,
  thresholds: {
    checks: ['rate==1'],
    http_req_failed: ['rate<0.01'],
  },
};

export default function () {
  const health = http.get(`${BASE_URL}/healthz`, { tags: { op: 'healthz' } });
  check(health, {
    'healthz is ok': (r) => r.status === 200 && r.body === 'ok\n',
  });

  const ready = http.get(`${BASE_URL}/readyz`, { tags: { op: 'readyz' } });
  check(ready, {
    'readyz is ok': (r) => r.status === 200,
  });

  const metrics = http.get(`${BASE_URL}/metrics`, { tags: { op: 'metrics' } });
  check(metrics, {
    'metrics is ok': (r) => r.status === 200 && r.body.includes('http_requests_total'),
  });

  const device = `smoke-${Date.now()}`;
  postTelemetry(device, point(0));
  postBatch(device, 10);

  const now = Date.now();
  const range = getRange(device, now - 60_000, now + 60_000, 20);
  check(range, {
    'range returns points array': (r) => {
      try {
        return r.status === 200 && Array.isArray(r.json('points'));
      } catch (_) {
        return false;
      }
    },
  });

  const anomaly = getAnomaly(device);
  check(anomaly, {
    'anomaly returns samples': (r) => {
      try {
        return r.status === 200 && r.json('samples') >= 8;
      } catch (_) {
        return false;
      }
    },
  });

  const invalid = http.post(
    `${BASE_URL}/devices/${device}/telemetry`,
    JSON.stringify({ ts: -1, lat: 999, lon: 999, ax: 0, ay: 0, az: 0 }),
    { headers: { 'Content-Type': 'application/json' }, tags: { op: 'invalid' } },
  );
  check(invalid, {
    'invalid telemetry rejected': (r) => r.status === 400,
  });

  const instances = {};
  for (let i = 0; i < 30; i += 1) {
    const res = http.get(`${BASE_URL}/healthz`, { tags: { op: 'lb' } });
    const id = res.headers['X-Instance-Id'];
    if (id) {
      instances[id] = (instances[id] || 0) + 1;
    }
  }

  check(instances, {
    'load balancer reaches all replicas': (ids) => Object.keys(ids).length >= 3,
  });
}

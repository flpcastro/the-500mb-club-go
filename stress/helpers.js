import http from 'k6/http';
import { check } from 'k6';

export const BASE_URL = (__ENV.BASE_URL || 'http://localhost:8080').replace(/\/$/, '');

export function jsonHeaders() {
  return { headers: { 'Content-Type': 'application/json' } };
}

export function deviceID(prefix = 'dev') {
  return `${prefix}-${(__VU || 0)}-${(__ITER || 0) % 50}`;
}

export function point(offset = 0, anomalous = false) {
  const ts = Date.now() + offset;
  const az = anomalous ? 35.0 : 9.8 + ((offset % 7) * 0.01);

  return {
    ts,
    lat: -23.5505,
    lon: -46.6333,
    battery: 0.82,
    ax: 0.1,
    ay: 0.2,
    az,
  };
}

export function postTelemetry(device, p = point(), tags = {}) {
  const res = http.post(
    `${BASE_URL}/devices/${device}/telemetry`,
    JSON.stringify(p),
    { ...jsonHeaders(), tags: { op: 'post', ...tags } },
  );
  check(res, {
    'post telemetry accepted': (r) => r.status === 202,
  });
  return res;
}

export function postBatch(device, count = 10, tags = {}) {
  const points = [];
  for (let i = 0; i < count; i += 1) {
    points.push(point(i));
  }

  const res = http.post(
    `${BASE_URL}/devices/${device}/telemetry/batch`,
    JSON.stringify({ points }),
    { ...jsonHeaders(), tags: { op: 'batch', ...tags } },
  );
  check(res, {
    'batch telemetry accepted': (r) => r.status === 202,
    'batch accepted count returned': (r) => {
      try {
        return r.json('accepted') === count;
      } catch (_) {
        return false;
      }
    },
  });
  return res;
}

export function getRange(device, from, to, limit = 100, tags = {}) {
  const res = http.get(
    `${BASE_URL}/devices/${device}/telemetry?from=${from}&to=${to}&limit=${limit}`,
    { tags: { op: 'range', ...tags } },
  );
  check(res, {
    'range query ok': (r) => r.status === 200,
  });
  return res;
}

export function getAnomaly(device, tags = {}) {
  const res = http.get(
    `${BASE_URL}/devices/${device}/anomaly`,
    { tags: { op: 'anomaly', ...tags } },
  );
  check(res, {
    'anomaly query ok': (r) => r.status === 200,
  });
  return res;
}

export function seedDevices(prefix = 'seed', devices = 20, pointsPerDevice = 20) {
  for (let d = 0; d < devices; d += 1) {
    const device = `${prefix}-${d}`;
    postBatch(device, pointsPerDevice, { phase: 'setup' });
  }
}

export function mixedWorkload(prefix = 'load') {
  const n = Math.random();
  const device = `${prefix}-${Math.floor(Math.random() * 20)}`;

  if (n < 0.45) {
    postTelemetry(device);
    return;
  }

  if (n < 0.70) {
    postBatch(device, 10);
    return;
  }

  if (n < 0.90) {
    const now = Date.now();
    getRange(device, now - 10 * 60 * 1000, now + 10 * 60 * 1000, 100);
    return;
  }

  getAnomaly(device);
}

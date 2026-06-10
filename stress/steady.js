import { mixedWorkload, seedDevices } from './helpers.js';

const rate = Number(__ENV.RATE || 200);
const duration = __ENV.DURATION || '1m';
const preAllocatedVUs = Number(__ENV.VUS || 80);
const maxVUs = Number(__ENV.MAX_VUS || 300);

export const options = {
  scenarios: {
    steady: {
      executor: 'constant-arrival-rate',
      rate,
      timeUnit: '1s',
      duration,
      preAllocatedVUs,
      maxVUs,
    },
  },
  thresholds: {
    checks: ['rate>0.99'],
    http_req_failed: ['rate<0.005'],
    'http_req_duration{op:post}': ['p(99)<8'],
    'http_req_duration{op:batch}': ['p(99)<25'],
    'http_req_duration{op:range}': ['p(99)<15'],
    'http_req_duration{op:anomaly}': ['p(99)<25'],
  },
};

export function setup() {
  seedDevices('load', 20, 20);
}

export default function () {
  mixedWorkload('load');
}

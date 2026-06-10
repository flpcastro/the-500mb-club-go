import { mixedWorkload, seedDevices } from './helpers.js';

const rate = Number(__ENV.RATE || 200);
const duration = __ENV.DURATION || '10m';
const preAllocatedVUs = Number(__ENV.VUS || 120);
const maxVUs = Number(__ENV.MAX_VUS || 500);

export const options = {
  scenarios: {
    endurance: {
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
    http_req_duration: ['p(99)<150'],
  },
};

export function setup() {
  seedDevices('load', 20, 20);
}

export default function () {
  mixedWorkload('load');
}

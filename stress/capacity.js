import { mixedWorkload, seedDevices } from './helpers.js';

const maxRPS = Number(__ENV.MAX_RPS || 1200);
const stepRPS = Number(__ENV.STEP_RPS || 200);
const rampDuration = __ENV.RAMP_DURATION || '10s';
const stepDuration = __ENV.STEP_DURATION || '45s';
const preAllocatedVUs = Number(__ENV.VUS || 200);
const maxVUs = Number(__ENV.MAX_VUS || 1500);

function stages() {
  const result = [];
  for (let rps = stepRPS; rps <= maxRPS; rps += stepRPS) {
    result.push({ target: rps, duration: rampDuration });
    result.push({ target: rps, duration: stepDuration });
  }
  result.push({ target: 0, duration: '5s' });
  return result;
}

export const options = {
  scenarios: {
    capacity: {
      executor: 'ramping-arrival-rate',
      startRate: 0,
      timeUnit: '1s',
      stages: stages(),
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

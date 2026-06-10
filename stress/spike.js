import { mixedWorkload, seedDevices } from './helpers.js';

const baselineRPS = Number(__ENV.BASELINE_RPS || 200);
const spikeRPS = Number(__ENV.SPIKE_RPS || 1200);
const preAllocatedVUs = Number(__ENV.VUS || 200);
const maxVUs = Number(__ENV.MAX_VUS || 1500);

export const options = {
  scenarios: {
    spike: {
      executor: 'ramping-arrival-rate',
      startRate: baselineRPS,
      timeUnit: '1s',
      stages: [
        { target: baselineRPS, duration: __ENV.BASELINE_DURATION || '30s' },
        { target: spikeRPS, duration: __ENV.SPIKE_RAMP || '5s' },
        { target: spikeRPS, duration: __ENV.SPIKE_DURATION || '30s' },
        { target: baselineRPS, duration: __ENV.RECOVERY_RAMP || '5s' },
        { target: baselineRPS, duration: __ENV.RECOVERY_DURATION || '30s' },
        { target: 0, duration: '5s' },
      ],
      preAllocatedVUs,
      maxVUs,
    },
  },
  thresholds: {
    checks: ['rate>0.99'],
    http_req_failed: ['rate<0.01'],
    http_req_duration: ['p(99)<150'],
  },
};

export function setup() {
  seedDevices('load', 20, 20);
}

export default function () {
  mixedWorkload('load');
}

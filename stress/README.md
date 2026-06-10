# Stress Tests

Local k6 scenarios for validating this submission before opening or updating the challenge PR.

The scripts are intentionally shell/k6 based so they stay close to the official benchmark model and remain easy to run on a Raspberry Pi.

## Requirements

- Docker Compose stack running locally.
- `k6` available in `PATH`.
- Load balancer reachable at `http://localhost:8080` by default.

## Scenarios

| File | Make target | Purpose |
| --- | --- | --- |
| `smoke.js` | `make smoke` | Contract checks, basic writes/reads, anomaly, invalid payload, and load-balancer distribution |
| `steady.js` | `make steady` | Constant 200 RPS by default; close to the challenge steady scenario |
| `capacity.js` | `make capacity` | Ramping arrival rate up to `MAX_RPS`, default `1200` |
| `spike.js` | `make spike` | Baseline load, sudden spike, and recovery |
| `endurance.js` | `make endurance` | Longer steady run for memory and latency drift checks |

## Common Commands

```bash
make compose-up
make health
make smoke
make steady
make capacity
make spike
make endurance
```

Run the full local suite:

```bash
make stress
```

Override parameters:

```bash
make steady RATE=300 DURATION=2m
make capacity MAX_RPS=1600 STEP_RPS=200 STEP_DURATION=45s
make spike SPIKE_RPS=1600
make endurance RATE=200 ENDURANCE_DURATION=30m
```

All k6 summary JSON files are written to:

```text
stress/results/
```

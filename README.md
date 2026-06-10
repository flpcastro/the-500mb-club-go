# The 500MB Club Go Implementation

Go implementation for [The 500MB Club Challenge](https://github.com/The-500MB-Club/the_500mb_club_challenge), focused on predictable memory usage, low request overhead, and a simple Docker Compose topology that fits within the challenge budget.

Published image:

```text
ghcr.io/flpcastro/the-500mb-club-go:0.2
```

## Project Goals

| Goal | Implementation choice |
| --- | --- |
| Stay under the `2 CPU / 500 MB` aggregate budget | Explicit CPU and memory limits in `docker-compose.yml` |
| Keep request handling cheap | Small Go HTTP API using the standard library |
| Support horizontal API replicas | Stateless API instances behind Nginx |
| Support timestamp range queries | Redis sorted sets keyed by device id |
| Avoid unbounded memory growth | Per-device retention capped at the latest `2048` points |
| Keep the deployment easy to inspect | One API image, Nginx, Redis, and plain Compose files |

## Architecture

```text
k6 / client
    |
    v
Nginx load balancer :8080
    |
    +-- api-1 :8000
    +-- api-2 :8000
    +-- api-3 :8000
    |
    v
Redis storage
```

| Component | Image | Role | Notes |
| --- | --- | --- | --- |
| `lb` | `nginx:1.27-alpine` | Public entrypoint and round-robin load balancer | Exposes `8080:80`, disables access logs, keeps upstream connections alive |
| `api-1` | `ghcr.io/flpcastro/the-500mb-club-go:0.2` | API replica | Go binary, non-root user, read-only container |
| `api-2` | `ghcr.io/flpcastro/the-500mb-club-go:0.2` | API replica | Same binary and config pattern as `api-1` |
| `api-3` | `ghcr.io/flpcastro/the-500mb-club-go:0.2` | API replica | Same binary and config pattern as `api-1` |
| `storage` | `redis:7-alpine` | Shared storage | Sorted sets for time-series data |

The API replicas and Redis run on an internal backend network. Only Nginx is attached to the public-facing frontend network and exposes port `8080`.

## Resource Budget

Current Compose limits:

| Service | Memory limit | CPU limit |
| --- | ---: | ---: |
| `api-1` | `80m` | `0.5` |
| `api-2` | `80m` | `0.5` |
| `api-3` | `80m` | `0.5` |
| `lb` | `40m` | `0.2` |
| `storage` | `160m` | `0.3` |
| **Total** | **440 MB** | **2.0 CPU** |

Redis is configured with:

```text
--save ""
--appendonly no
--maxmemory 128mb
--maxmemory-policy noeviction
```

The Redis container has a `160m` memory limit, while Redis itself is capped at `128mb` to leave headroom for process overhead.

## HTTP API

| Method | Path | Purpose |
| --- | --- | --- |
| `GET` | `/healthz` | Basic liveness endpoint |
| `GET` | `/readyz` | Checks Redis connectivity |
| `GET` | `/metrics` | Exposes simple Prometheus-style counters |
| `POST` | `/devices/{device_id}/telemetry` | Inserts one telemetry point |
| `POST` | `/devices/{device_id}/telemetry/batch` | Inserts up to 100 telemetry points |
| `GET` | `/devices/{device_id}/telemetry?from=&to=&limit=&cursor=` | Reads points by timestamp range |
| `GET` | `/devices/{device_id}/anomaly` | Computes anomaly information from recent points |

Example telemetry point:

```json
{
  "ts": 1710000000000,
  "lat": -23.55,
  "lon": -46.63,
  "battery": 0.82,
  "ax": 0.1,
  "ay": 0.2,
  "az": 9.8
}
```

## Validation Rules

| Field | Rule |
| --- | --- |
| `device_id` | 1 to 64 chars, letters, numbers, `_`, and `-` |
| `ts` | Required, positive integer |
| `lat` | Required, finite number between `-90` and `90` |
| `lon` | Required, finite number between `-180` and `180` |
| `battery` | Optional, finite number between `0` and `1` |
| `ax`, `ay`, `az` | Required finite numbers |
| batch size | 1 to 100 points |
| range `limit` | 1 to 500 points |

The JSON decoder uses `http.MaxBytesReader` with a default request body limit of `65536` bytes.

## Storage Design

Telemetry is stored in Redis sorted sets. Each device gets one key:

```text
tel:{device_id}
```

The sorted-set score is the timestamp (`ts`). The member is a compact pipe-separated encoding of the telemetry point:

```text
ts|lat|lon|battery|ax|ay|az|seq
```

This was chosen instead of storing JSON in Redis to reduce allocation and storage overhead.

### Why Redis Sorted Sets?

| Requirement | Redis operation |
| --- | --- |
| Insert by timestamp | `ZADD` |
| Query by time range | `ZRANGEBYSCORE` |
| Read latest points for anomaly detection | `ZREVRANGE` |
| Bound per-device memory usage | `ZREMRANGEBYRANK` |

### Retention Policy

Each device keeps only its latest `2048` points:

```go
const maxPointsPerDevice = 2048
```

After every single insert or batch insert, the API pipelines:

1. `ZADD` for the new point or points.
2. `ZREMRANGEBYRANK` to remove points older than the latest `2048`.

This was the main benchmark stabilization change. Without retention, Redis memory grew until it reached `128mb`, then started returning write errors under sustained load.

## Range Query Pagination

Range queries use `ZRANGEBYSCORE` with:

| Parameter | Behavior |
| --- | --- |
| `from` | Required minimum timestamp |
| `to` | Required maximum timestamp |
| `limit` | Optional, defaults to `100`, maximum `500` |
| `cursor` | Optional offset cursor |

The API fetches `limit + 1` items. If the extra item exists, the response includes `next_cursor`; otherwise `next_cursor` is `null`.

The cursor is intentionally simple because the challenge workload primarily exercises bounded reads. For a production system with concurrent writes during long pagination flows, a cursor based on score plus a unique member id would be more robust.

## Anomaly Detection

The anomaly endpoint reads the latest `256` points for a device and computes acceleration magnitude:

```text
sqrt(ax^2 + ay^2 + az^2)
```

It then calculates mean, standard deviation, and the z-score of the latest sample.

| Condition | Result |
| --- | --- |
| Fewer than `8` samples | `404 Not Found` |
| `z_score > 3` | `anomalous: true` |
| `z_score <= 3` | `anomalous: false` |

Response shape:

```json
{
  "z_score": 0.42,
  "samples": 256,
  "anomalous": false,
  "mean": 9.81,
  "stddev": 0.13
}
```

## Why This Implementation

| Decision | Reason |
| --- | --- |
| Go standard `net/http` | Low overhead, no framework dependency, predictable behavior |
| Stateless API replicas | Makes load balancing simple and avoids per-container coordination |
| Three API replicas | Matches the challenge requirement and exposes horizontalization overhead |
| Nginx as load balancer | Small, stable, easy to configure for round-robin proxying |
| Redis as storage | Allowed by the challenge and efficient for timestamp-indexed data |
| Sorted sets | Natural fit for time-series range queries and latest-point lookup |
| Compact Redis member encoding | Lower memory overhead than nested JSON payloads |
| Per-device retention | Prevents Redis OOM and keeps memory predictable |
| Redis write pipeline | Combines insert and cleanup into one round trip |
| `GOMEMLIMIT=64MiB` | Keeps each Go replica inside its memory envelope |
| `GOMAXPROCS=1` | Reduces scheduler contention inside small CPU quotas |
| Read-only containers and non-root API user | Keeps the runtime posture aligned with the challenge gate |

## Local Development

Run unit tests:

```bash
go test ./...
```

Build the image:

```bash
docker build -t ghcr.io/flpcastro/the-500mb-club-go:0.2 .
```

Start the stack:

```bash
docker compose up -d
```

Check health:

```bash
curl -i http://localhost:8080/healthz
```

Stop the stack:

```bash
docker compose down
```

## Local Test and Benchmark Commands

Smoke test:

```bash
make smoke
```

Steady test:

```bash
make steady
```

Capacity test up to 1200 RPS:

```bash
make capacity MAX_RPS=1200
```

Spike test:

```bash
make spike SPIKE_RPS=1200
```

Endurance test:

```bash
make endurance RATE=200 ENDURANCE_DURATION=10m
```

## Observed Local Results

These numbers were collected locally on the Raspberry Pi setup used during development. They are useful as a sanity check, but the official challenge score is produced by the challenge benchmark after the submission is merged.

### Correctness and Smoke Test

| Test | Result |
| --- | ---: |
| Go unit tests | Passed |
| k6 smoke checks | `45/45` |
| k6 smoke `http_req_failed` | `0.00%` |
| Load balancer distribution | Requests reached all three API replicas |

Observed load balancer distribution in the smoke run:

```text
{"api-3":10,"api-1":10,"api-2":10}
```

### Capacity Test

The local capacity run completed all steps from `200` to `1200` RPS.

| Metric | Result |
| --- | ---: |
| Maximum local target tested | `1200 RPS` |
| `http_req_failed` | `0.00%` |
| Interrupted iterations | None reported |
| Redis memory after run | About `25 MB` used out of `128 MB` |
| Redis peak memory after run | About `26 MB` |

### Latency by Operation

| Operation | Average | p95 | p99 | Max |
| --- | ---: | ---: | ---: | ---: |
| `POST /telemetry` | `0.81 ms` | `1.60 ms` | `7.21 ms` | `39.83 ms` |
| `POST /telemetry/batch` | `2.03 ms` | `3.71 ms` | `10.10 ms` | `40.81 ms` |
| `GET /telemetry` range | `1.33 ms` | `2.34 ms` | `8.53 ms` | `43.55 ms` |
| `GET /anomaly` | `1.31 ms` | `2.30 ms` | `7.98 ms` | `38.22 ms` |

### Before and After the Retention Fix

| Version | Behavior |
| --- | --- |
| Before retention | Redis grew to `128 MB`, hit `maxmemory`, and produced many error replies under capacity load |
| After retention | Redis stayed around `25 MB`, writes remained stable, and local capacity reached `1200 RPS` with `0.00%` request failures |

## Image Publication

The current image was built on ARM64 and pushed to GHCR:

```bash
docker push ghcr.io/flpcastro/the-500mb-club-go:0.2
```

Published digest:

```text
sha256:d038d2cdfbecd7324c567958c769ef8a53a12376e9914167c670bf84b21e403a
```

Manifest inspection:

```text
Name:      ghcr.io/flpcastro/the-500mb-club-go:0.2
MediaType: application/vnd.docker.distribution.manifest.v2+json
Digest:    sha256:d038d2cdfbecd7324c567958c769ef8a53a12376e9914167c670bf84b21e403a
```

## Trade-offs and Limitations

| Trade-off | Impact |
| --- | --- |
| Per-device retention at `2048` points | Keeps memory bounded, but does not preserve unlimited history |
| Offset-based range cursor | Simple and adequate for the benchmark, but less robust than score-based cursors under heavy concurrent writes |
| Redis `noeviction` policy | Makes memory issues explicit instead of silently dropping data |
| In-memory Redis without AOF/RDB | Faster and smaller for benchmark purposes, but not durable across restarts |

The design favors throughput, predictable memory, and benchmark stability over long-term historical retention.

## Repository Layout

| Path | Purpose |
| --- | --- |
| `cmd/api/main.go` | Process entrypoint, HTTP server setup, Redis wait loop, graceful shutdown |
| `internal/httpapi/server.go` | Routing, request validation, handlers, response status logic |
| `internal/telemetry/telemetry.go` | Telemetry model, validation, anomaly calculation |
| `internal/storage/storage.go` | Storage interface |
| `internal/storage/redis/store.go` | Redis-backed storage implementation |
| `internal/metrics/metrics.go` | Simple Prometheus-style counters |
| `internal/config/config.go` | Environment-based runtime configuration |
| `Dockerfile` | Multi-stage API image build |
| `docker-compose.yml` | Challenge runtime topology and resource limits |
| `nginx.conf` | Load balancer configuration |
| `me.json` | Challenge participant metadata |

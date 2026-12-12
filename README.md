# Monster

Monster is a multi-service SMS platform built for learning and for production
shape: users register and log in, create templates with rate-limit policies, and
send notification or verification messages through pluggable providers.

The project deliberately keeps the full operational surface: HTTP and gRPC,
MySQL, Redis, Kafka, MongoDB, JWT, Casbin, idempotent consumption, rate limiting,
tracing, metrics, structured logging and generated protobuf code.

![architecture](docs/high_level.png)

## Services

| Service | Responsibility |
| --- | --- |
| `monster-usercenter` | Registration, login, JWT issuing and verification, Casbin policies |
| `monster-sms` | Templates, rate limits, verification codes, provider dispatch |
| `monster-pump` | Kafka to MongoDB ETL for analytics events |
| `monster-nightwatch` | Distributed async tasks (history cleanup, user state) |

A send request travels: HTTP controller → service → biz → rate-limit checker →
Kafka → consumer → idempotency check → provider (retry + circuit breaker) →
`sms_history`.

## Quick start

Everything runs with Docker:

```bash
docker compose up --build -d
# usercenter  http://localhost:9090
# sms         http://localhost:9093
# Jaeger UI   http://localhost:16686
# Prometheus  http://localhost:9091
# Grafana     http://localhost:3000  (admin/admin)
```

The database is initialized from `configs/monster.sql` and `configs/seed.sql`;
the seed template `100001` uses the `dummy` provider, so the send path works
without vendor credentials.

Run locally instead:

```bash
mysql -uroot -p monster < configs/monster.sql
mysql -uroot -p monster < configs/seed.sql
make build
./bin/monster-usercenter -c configs/appconfig/monster-usercenter.config.tmpl.yaml
./bin/monster-sms -c configs/appconfig/monster-sms.config.tmpl.yaml
```

`MONSTER_JWT_KEY` overrides the JWT signing key; the value in the config
template is for local development only.

## API sketch

```bash
# Register
curl -X POST localhost:9090/v1/user -H 'Content-Type: application/json' \
  -d '{"username":"alice","password":"secret123","nickname":"Alice",
       "email":"alice@example.com","phone":"13800138000"}'

# Login
TOKEN=$(curl -s -X POST localhost:9090/login -H 'Content-Type: application/json' \
  -d '{"username":"alice","password":"secret123"}' | jq -r .token)

# Send a verification message (template 100001 is seeded)
curl -X POST localhost:9093/v1/message/send -H 'Content-Type: application/json' \
  -d '{"templateCode":"100001","mobile":"13800138000","brand":"Monster"}'

# Verify the code
curl -X POST localhost:9093/v1/message/verify -H 'Content-Type: application/json' \
  -d '{"templateCode":"100001","mobile":"13800138000","code":"123456"}'
```

Template management endpoints under `/v1/template` require
`Authorization: Bearer <token>`; the SMS service verifies the token through the
user center gRPC API.

## Observability

- **Tracing**: OTLP/gRPC export (Jaeger in compose). HTTP, gRPC and Kafka
  producer/consumer spans share one trace; trace context travels in W3C
  `traceparent` headers. `OTEL_EXPORTER_OTLP_ENDPOINT=stdout` prints spans as
  JSON for local debugging.
- **Metrics** (`/metrics`, Prometheus):
  `monster_http_requests_total`, `monster_http_request_duration_seconds`,
  `monster_sms_requests_total`, `monster_rate_limit_rejected_total`,
  `monster_provider_requests_total`,
  `monster_provider_request_duration_seconds`,
  `monster_consumer_messages_total`, plus Go runtime metrics.
- **Health**: `/healthz` (liveness) and `/readyz` (MySQL and Redis probes).
- **Grafana**: `configs/grafana/dashboards/monster.json` is provisioned
  automatically (request rate, p95 latency, SMS results, rate-limit rejections,
  provider latency, consumer outcomes).

## Engineering

```bash
make check             # gofmt + go vet + go test -race
make lint              # golangci-lint
make test-integration  # real MySQL/Redis via testcontainers (separate module)
make bench             # micro-benchmarks
make proto             # buf lint + buf generate
make proto-check       # generated protobuf is up to date
make build             # all four services into ./bin
./bin/loadtest ...     # go run ./cmd/loadtest -h
```

Protobuf sources live in `api/proto` and are generated with
[buf](https://buf.build); standard `.proto` files are pulled from the Buf Schema
Registry instead of being vendored. Logging uses the standard library's
`log/slog` through `pkg/log`.

## Reliability

- **Provider retry and circuit breaker**: every provider call retries once with
  backoff; five consecutive failures open the circuit for 30 seconds, so a dead
  vendor stops consuming consumer capacity instead of timing out every message.
- **Idempotent consumers**: a token is issued before enqueue and consumed
  atomically on delivery; failed attempts release it so a retry can proceed.
  Duplicates are acknowledged and counted separately.
- **Single history owner**: providers are pure I/O; consumers persist exactly one
  `sms_history` row per attempt.
- **Rate limits are data**: rules are rows attached to a template. The interval
  check is one Redis Lua script, so concurrent requests cannot both pass and
  rejected requests do not move the window.
- **Passwords are hashed once** with bcrypt; **JWT is configured, not
  hard-coded** (explicit key, lifetime, HS256, `exp` required).

## Measured baseline

Apple Silicon, Go 1.27 (`make bench`):

| Benchmark | Result |
| --- | --- |
| `CheckRules` (3 rules) | 154 ns/op, 3 allocs |
| `Token.Sign` | 1.77 µs/op, 48 allocs |
| `Token.Parse` | 2.17 µs/op, 50 allocs |
| `id.RandomNumeric(6)` (crypto/rand) | 662 ns/op, 19 allocs |

End-to-end login (`loadtest`, 2000 requests, concurrency 32, bcrypt + MySQL +
JWT): **148 req/s**, p50 207 ms, p95 295 ms, p99 404 ms, 0 errors.

## License

MIT. See [LICENSE](LICENSE).

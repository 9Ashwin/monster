# Monster

[English](README.md) | [简体中文](README.zh-CN.md)

Monster is a small, production-shaped SMS platform for learning backend
engineering. Four Go services share one MySQL database, Redis, Kafka and
MongoDB, and the whole stack starts with one command.

It is meant to be **read and changed**, not deployed as a SaaS.

![Container architecture](docs/assets/architecture.svg)

## What you can learn here

- How an HTTP request becomes a queued job, and why the two halves have
  different failure modes.
- Atomic rate limiting with one Redis Lua script.
- Idempotent consumers with a single-use token lifecycle.
- Provider adapters with retry, backoff and a circuit breaker.
- Cache-aside reads with explicit invalidation.
- W3C trace propagation across HTTP, Kafka and a consumer.
- Daily and monthly billing aggregates derived from an audit table.
- Docker Compose and a Helm chart for the same topology.

## Quick start

```bash
cp .env.example .env      # change the development credentials
docker compose up --build -d
```

| Service | Address |
| --- | --- |
| usercenter | http://localhost:9090 |
| sms | http://localhost:9093 |
| Jaeger | http://localhost:16686 |
| Prometheus | http://localhost:9091 |
| Grafana | http://localhost:3000 |

The database is initialized from `configs/monster.sql` and `configs/seed.sql`.
The seeded template `100001` uses the `dummy` provider, so the send path works
without vendor credentials:

```bash
curl -s localhost:9093/v1/message/send -H 'Content-Type: application/json' \
  -d '{"templateCode":"100001","mobile":"13800138000","brand":"Monster"}'
```

## Guided tour

The docs are a sequence, not a reference dump:

1. [Architecture](docs/architecture.md) — services and storage.
2. [Send flow](docs/send-flow.md) — one request, end to end.
3. [Data model](docs/data-model.md) — tables and invariants.
4. [Billing and scenes](docs/billing.md) — ext codes, reports, cost.
5. [Deployment](docs/deployment.md) — Compose and Kubernetes.
6. [Security and privacy](docs/security.md) — masking and secrets.

Start at [docs/README.md](docs/README.md) for a suggested learning path.

## Development

```bash
make check             # gofmt, sanitization gate, go vet, go test -race
make lint              # golangci-lint
make test-integration  # MySQL/Redis via testcontainers (integration tag)
make bench             # micro-benchmarks
make proto             # buf lint + buf generate
make helm-sync         # mirror SQL and dashboards into the chart
make helm-lint         # validate the chart
```

Tests live next to the code. Tests that need Docker carry
`//go:build integration` and run only through `make test-integration`.

## Deployment

- **Local:** `make up`, `make ps`, `make down`.
- **Kubernetes:** `helm install monster ./helm -n monster --create-namespace`.

See [docs/deployment.md](docs/deployment.md) and
[helm/README.md](helm/README.md).

## Security and open source

The repository is sanitized for publication: internal company names, an
internal Git host, the internal Redis namespace and the original gateway
identifier are removed, and `make sanitize` fails if they return.

Runtime masking is part of the product:

- `pkg/log` masks credentials, phone numbers and verification codes in logs,
  including numbers inside SQL statements and error text.
- `GET /v1/message/history` masks mobile numbers and code content by default;
  `reveal=true` only works when `historyReveal: true` is configured.
- Credentials in the repository are development placeholders. Inject real ones
  through `.env` or a Kubernetes Secret.

See [docs/security.md](docs/security.md) and [SECURITY.md](SECURITY.md).

## Project layout

```
cmd/                 process entry points
internal/usercenter  users, JWT, Casbin
internal/sms         templates, scenes, limits, providers, billing
internal/pump        Kafka to MongoDB ETL
internal/nightwatch  scheduled cleanup
pkg/                 reusable packages (log, token, idempotent, observability)
configs/             schema, seed data, service config
docs/                guided tour and diagrams
helm/                Kubernetes chart
```

## Scope

Monster is not a commercial SMS SaaS. It has no tenant isolation, quota
billing, template review workflow, vendor account rotation, or 24x7 operations
story. Those are intentional omissions; the code is shaped so they can be
added one at a time.

## License

MIT. See [LICENSE](LICENSE).

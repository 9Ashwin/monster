# Monster documentation

Monster is a teaching-grade, production-shaped SMS platform. The docs are
organized as a guided tour: read them in order, run the stack, then change one
piece at a time.

## Read in this order

1. [Architecture](architecture.md) — what the services are and how they fit
   together.
2. [Send flow](send-flow.md) — one request from HTTP to a stored delivery
   result.
3. [Data model](data-model.md) — templates, scenes, history, and billing
   tables.
4. [Billing and scenes](billing.md) — ext codes, delivery reports, daily and
   monthly reports.
5. [Deployment](deployment.md) — Docker Compose and Kubernetes.
6. [Security and privacy](security.md) — masking, secrets, and open-source
   hygiene.

## A suggested learning path

Each step is small enough for one sitting and leaves the project runnable.

| Step | What to do | What you learn |
| --- | --- | --- |
| 1 | `docker compose up --build -d`, then send a message with the seeded template `100001` | HTTP, Kafka, consumer, provider, MySQL in one path |
| 2 | Open Jaeger and follow one trace across the HTTP and consumer spans | W3C trace propagation |
| 3 | Read `internal/sms/checker` and send six messages quickly | Redis Lua and atomic rate-limit windows |
| 4 | Create a template and a scene through the API | ext-code allocation and template routing |
| 5 | Post a delivery report and rebuild billing | receipt normalization and derived data |
| 6 | Change the dummy provider's log line and rebuild one service | Docker image build and service isolation |
| 7 | Run `make test-integration` | testcontainers-backed tests with a build tag |
| 8 | `helm template monster ./helm` and read the output | how the same topology becomes Kubernetes objects |

## Map of the repository

```
cmd/                     process entry points (flags, config, run)
internal/usercenter      users, login, JWT, Casbin
internal/sms             templates, scenes, rate limits, providers, billing
internal/pump            Kafka to MongoDB ETL
internal/nightwatch      scheduled cleanup and state tasks
internal/pkg             shared adapters (clients, errno, middleware)
pkg                      reusable packages (log, observability, token, idempotent)
api/proto                protobuf sources, generated with buf
configs                  schema, seed data, service config templates
test files               *_test.go next to the code, integration ones behind a tag
docker-compose.yml       full local stack
helm/                    Kubernetes chart
docs/                    this tour and the diagrams
```

## Conventions used in the docs

- Commands assume the repository root.
- `make` targets are the supported entry points; raw `go test` variants are
  shown only when they explain a build tag.
- Diagrams are SVG under `docs/assets/` and are referenced with relative paths.

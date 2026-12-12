# AGENTS.md

## Purpose

Monster is a multi-service SMS platform: user center, SMS API, Kafka consumers
and an async task runner. It is also a reference codebase, so examples of
patterns are kept, but product code must stay production-shaped.

This file is the contract for humans and coding agents working in this
repository. Read it before changing code.

## Architecture map

```
cmd/<service>            process wiring only (flags, config, Run)
internal/usercenter      users, login, JWT issuing/verification, Casbin authz
internal/sms             templates, rate limits, verification codes, providers
internal/pump            Kafka -> Mongo ETL
internal/nightwatch      async watchers (history cleanup, user state)
internal/pkg             shared internal adapters (clients, errno, middleware)
pkg                      reusable packages (log, observability, token, idempotent)
api/proto                protobuf sources, generated with buf into pkg/api
configs/appconfig        service config templates (+ docker/ overrides)
*_integration_test.go    testcontainers-backed tests, gated by the integration tag
docker-compose.yml       full stack: MySQL, Redis, Kafka, Mongo, Jaeger, monitoring
```

Request flow for the core path:

```
HTTP -> controller -> service -> biz -> store / redis / kafka
                                   \-> checker (rate limits)
consumer -> idempotency -> provider factory -> sms_history
```

## Invariants

- `internal/sms/checker` owns all rate-limit semantics. A rule receives the
  actual `Mobile` and `TemplateCode`; never key limits from template config.
- Verification codes are single use, stored under
  `WrapperCode(templateCode, mobile)`, and burn after `types.MaxVerifyAttempts`.
- Passwords are hashed exactly once, in the business layer. Model hooks must not
  transform credentials.
- `pkg/idempotent`: `Check` consumes the token atomically. Release it only when
  the attempt failed and should be retried.
- Provider adapters are pure I/O. History rows are written once, by consumers.
- Middleware must be registered before routes (`gin.Engine.Use` only affects
  routes added afterwards). Telemetry middleware goes first so it observes
  panics recovered further down.
- Every request path must keep its `context.Context`. HTTP, gRPC and Kafka all
  propagate W3C trace context; producer spans inject headers at the writer,
  consumer spans extract them in `Consume`.
- Provider calls go through `ProviderFactory.Send` (retry + circuit breaker);
  never call a provider directly from a consumer.
- Metrics come from `pkg/observability`; do not register collectors ad hoc.
  Keep route labels from `c.FullPath()` (no raw IDs).

## Build and quality gates

```bash
make check             # gofmt, go vet, go test -race
make lint              # golangci-lint (see .golangci.yml)
make test-integration  # testcontainers MySQL/Redis (integration build tag)
make bench             # micro-benchmarks
make proto             # buf lint + buf generate
make proto-check       # fail when generated code is stale
make build             # ./bin/<service>
```

CI runs `make check`, `make lint`, `make proto-check` and the integration
module. A change is done only when all of them pass.

## Protobuf

- Sources live in `api/proto/<package>/<version>/*.proto`.
- Generate with `buf generate`; do not hand-edit `pkg/api/**/*.pb.go`.
- Standard protos (google/api, validate) come from the Buf Schema Registry. Do
  not vendor `.proto` files under `third_party/`.
- `buf breaking` compares against the previous commit; breaking wire changes
  need an explicit decision.

## Conventions

- Go 1.27+, stdlib first. Use `log/slog` through `pkg/log`; do not add a new
  logging dependency.
- Comments, log messages and commit messages are English.
- Errors: return `*errno.Errno` for user-facing failures, wrap with `%w`.
  Never mutate the shared `errno` singletons; use `WithMessage`.
- Contexts: propagate the request context; do not substitute
  `context.Background()` inside a request path.
- Tests: table-driven, standard library only unless a dependency buys real
  fidelity. Business rules belong in tests, not only utility code.

## Common tasks

- New rate-limit rule: implement `checker.Rule`, register it in
  `internal/sms/sms.go`, add a table test.
- New provider: implement `provider.Provider`, register it in the factory; it
  must not write history.
- New endpoint: controller -> service -> biz; validate input with govalidator
  (`valid:` tags), return errno values.

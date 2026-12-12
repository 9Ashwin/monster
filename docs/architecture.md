# Architecture

![Container architecture](assets/architecture.svg)

Monster is four Go services around one MySQL database, Redis, Kafka and
MongoDB. The services are deliberately separate processes so the deployment
surface stays realistic: HTTP, gRPC, message queues, scheduled work and
observability all have to be wired, not simulated.

## Services

| Service | Responsibility | Talks to |
| --- | --- | --- |
| `monster-usercenter` | Registration, login, JWT issuing and verification, Casbin policies | MySQL, Redis |
| `monster-sms` | Templates, scenes, rate limits, verification codes, provider dispatch, delivery reports, billing | MySQL, Redis, Kafka, usercenter (gRPC) |
| `monster-pump` | Kafka to MongoDB ETL for analytics events | Kafka, MongoDB, Redis |
| `monster-nightwatch` | Scheduled cleanup and state tasks | MySQL, Redis |

## Two paths

The core send path is split in two on purpose.

**Synchronous** (request latency matters):

```
HTTP -> controller -> service -> biz
     -> scene/template lookup (Redis, then MySQL)
     -> rate-limit checks (one Redis Lua script)
     -> verification code (Redis, TTL)
     -> idempotency token
     -> publish to Kafka
     -> 200 Accepted
```

**Asynchronous** (vendor latency must not block the caller):

```
Kafka -> consumer
      -> consume idempotency token
      -> provider (retry, circuit breaker, fallback order)
      -> sms_history (exactly one row per attempt)
      -> delivery report -> report_status
      -> billing roll-up
```

The split is what makes the failure modes interesting: the HTTP call can
succeed while the vendor call later fails, and the history row is the record
that reconciles both.

## Storage responsibilities

| Store | Owns | Why |
| --- | --- | --- |
| MySQL | Templates, rate-limit rules, scenes, history, billing reports | Durable source of truth |
| Redis | Cache-aside templates, rate-limit windows, verification codes, idempotency tokens | Atomic operations and short TTLs |
| Kafka | Send intents and monitor events | Decouples the request from vendor latency |
| MongoDB | Analytics events consumed by the pump | Flexible event documents |

## Design decisions worth reading

- **Rate limits are data, not code.** Rules are rows attached to a template.
  The interval check runs as one Lua script so concurrent requests cannot both
  pass, and a rejected request does not advance the window.
- **One history owner.** Providers are pure I/O. The consumer writes exactly
  one `sms_history` row per attempt, so a retry does not create duplicate
  history.
- **Idempotency is a token lifecycle.** A token is issued before publish and
  consumed atomically on delivery. A failed attempt releases it; a duplicate is
  acknowledged and counted.
- **Cache-aside with explicit invalidation.** Template and rule updates delete
  both cache keys; a stale template would otherwise keep routing to the old
  brand or cost center for the TTL.
- **Trace context is carried, not reconstructed.** The HTTP middleware extracts
  W3C `traceparent`; the Kafka writer injects it; the consumer extracts it. One
  trace spans both columns of the send-flow diagram.
- **PII is masked by default.** Logs mask credentials and phone numbers; the
  history API masks mobile numbers and verification codes unless the service is
  explicitly configured to reveal them.

## Performance notes

Measured on Apple Silicon with Go 1.27 (`make bench`):

| Benchmark | Result |
| --- | --- |
| `CheckRules` (3 rules) | 154 ns/op, 3 allocs |
| `Token.Sign` | 1.77 µs/op, 48 allocs |
| `Token.Parse` | 2.17 µs/op, 50 allocs |
| `id.RandomNumeric(6)` (crypto/rand) | 662 ns/op, 19 allocs |

End-to-end login load (`cmd/loadtest`, 2000 requests, concurrency 32, bcrypt +
MySQL + JWT): about 148 req/s, p50 207 ms, p95 295 ms, p99 404 ms, zero errors.
These numbers are a baseline for experiments, not a capacity claim.

## What is intentionally out of scope

Monster is not a SaaS: there is no tenant isolation, quota billing, template
review workflow, vendor account rotation, or 24x7 operations story. The code is
shaped so those can be added, but the repository stays small enough to read.

Next: [Send flow](send-flow.md).

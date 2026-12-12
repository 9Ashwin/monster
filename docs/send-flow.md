# Send flow

![One send request, end to end](assets/send-flow.svg)

This page follows `POST /v1/message/send` and `POST /v1/message/scene` through
the code. The numbers match the diagram.

## Synchronous half

| Step | Where | What happens |
| --- | --- | --- |
| 1 | `internal/sms/controller/v1/message/` | Bind JSON or query, call the service, map errors to `errno` |
| 2 | `internal/sms/service/message.go` | Thin service layer; keeps the HTTP layer free of business rules |
| 3 | `internal/sms/biz/message/send.go` | Load scene and template, validate status, choose the template |
| 4 | `internal/sms/biz/message/send.go` | Read the template and rules with cache-aside; a cache failure degrades to MySQL |
| 5 | `internal/sms/checker/` | Run the per-mobile and per-template rules; the interval rule is one Redis Lua script |
| 6 | `internal/sms/biz/message/send.go` | For verification templates, generate a code with `crypto/rand` and store it under `WrapperCode(templateCode, mobile)` |
| 7 | `pkg/idempotent` | Issue a one-use token before the message is enqueued |
| 8 | `internal/sms/writer` | Publish a `TemplateMsgRequest` to the topic for the template type |

The request returns success once the message is accepted by the queue, not when
the vendor accepts it.

## Asynchronous half

| Step | Where | What happens |
| --- | --- | --- |
| 9 | `internal/sms/mqs/` | Each topic has its own consumer group and processors |
| 10 | `pkg/idempotent` | Consume the token atomically; a duplicate is acknowledged and counted |
| 11 | `internal/sms/provider` | Send through the provider factory: one retry with backoff, a per-vendor circuit breaker, and the configured fallback order |
| 12 | `internal/sms/mqs/dispatch.go` | Write one history row per attempt, including failures |
| 13 | `internal/sms/biz/message/report.go` | Normalize provider callbacks and update `report_status` / `report_time` |
| 14 | `internal/sms/billing/service.go` | Aggregate history into daily details, then monthly reports |

## Failure modes

| Situation | Result |
| --- | --- |
| Template missing or disabled | `404` / validation error before anything is queued |
| Rate limit exceeded | `429`-style `errno`, one `ERROR` history row, no provider call |
| Redis unavailable during rate limiting | The request fails rather than silently skipping the limit |
| Kafka publish fails | The request fails; the idempotency token stays unconsumed |
| Provider fails after retries | History row `FAILED`; the consumer acknowledges the message |
| Duplicate Kafka delivery | Token already consumed; duplicate is counted, no second provider call |
| Callback for an unknown message id | Logged and ignored; the callback endpoint still returns success |

## What to watch while it runs

- **Trace**: one `traceparent` should connect the HTTP span, the Kafka publish
  span, the consume span and the provider span.
- **Metrics**: `monster_sms_requests_total`, `monster_rate_limit_rejected_total`,
  `monster_provider_requests_total`, `monster_consumer_messages_total`.
- **History**: every accepted or rejected attempt has a row; the successful
  row is created by the consumer, not the HTTP handler.

## Try it

```bash
# seeded template, dummy provider
curl -s localhost:9093/v1/message/send -H 'Content-Type: application/json' \
  -d '{"templateCode":"100001","mobile":"13800138000","brand":"Monster"}'

# send six times to see the interval rule
for i in 1 2 3 4 5 6; do
  curl -s -o /dev/null -w "%{http_code}\n" localhost:9093/v1/message/send \
    -H 'Content-Type: application/json' \
    -d '{"templateCode":"100001","mobile":"13800138001","brand":"Monster"}'
  sleep 1
done
```

Next: [Data model](data-model.md).

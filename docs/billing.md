# Billing and scenes

![From delivery report to billing report](assets/billing-flow.svg)

The gateway layer adds three business concepts on top of the send path:
scenes, delivery reports, and billing reports. This page explains how they fit
together and how to exercise them locally.

## Scenes and ext codes

A **scene** is the routing unit a batch or business caller uses. It carries the
ext code, application, brand, sign, provider, token and marketing program.

- Template scenes use the range `1..99999` and set `prolonged = true`.
- Campaign scenes start at `100000` and are not prolonged.
- The unique key is `(ext_code, app)`. Allocation retries on a duplicate key,
  so two concurrent callers cannot take the same code.
- Creating a template also creates its scene in the same transaction.

Create a template, then allocate its scene:

```bash
TOKEN=$(curl -s -X POST localhost:9090/login -H 'Content-Type: application/json' \
  -d '{"username":"alice","password":"secret123"}' | jq -r .token)

curl -s -X POST localhost:9093/v1/template \
  -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' \
  -d '{"templateName":"Order update","content":"Your order {order} shipped",
       "templateType":"COMMON_MESSAGE","brand":"Monster","providers":"dummy",
       "provider":"dummy","templateCode":"200001","sign":"Monster"}'

curl -s -X POST localhost:9093/v1/scene \
  -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' \
  -d '{"app":"MONSTER_GATEWAY","sign":"Monster","templateCode":"200001",
       "brand":"Monster","provider":"dummy"}'
```

Send through the scene:

```bash
curl -s -X POST localhost:9093/v1/message/scene \
  -H 'Content-Type: application/json' \
  -d '{"extCode":1,"templateCode":"200001","mobile":"13800138000","brand":"Monster"}'
```

## Delivery reports

Provider callbacks are normalized before they touch history:

```bash
curl -s -X POST localhost:9093/v1/message/report/dummy \
  -H 'Content-Type: application/json' \
  -d '{"reports":[{"messageId":"<id from sms_history>","status":"DELIVRD",
       "doneTime":"2026-01-01 12:00:00"}]}'
```

`DELIVRD`, `DELIVERED` and `1000` are treated as reached by default. The list is
configurable through `billing.reach-status`. A callback for an unknown message
id is logged and ignored; the endpoint still acknowledges it so a provider does
not retry forever.

## Daily and monthly reports

`internal/sms/billing` rebuilds aggregates in two stages:

1. **Daily detail**: group `sms_history` by
   `(ext_code, provider, message_type, demander_id)` for one day, join
   `sms_demander` for IO and fiscal year, price the billable parts, and upsert
   `sms_report_detail`.
2. **Monthly report**: sum the daily details by
   `(month, brand, io, demander_id, provider, message_type)` into `sms_report`.

The rebuild is idempotent: it deletes the day's details, re-aggregates, then
rolls up the month. A background loop rebuilds yesterday and today every ten
minutes so late callbacks are picked up.

Unit prices default to:

| Type | Price per part |
| --- | --- |
| `SMS` | 0.035 |
| `MMS` | 0.15 |
| `AIM` | 0.0802 |

`cost = billable parts x unit price`; parts are derived from the content length
(70 characters for one segment, then 67 per extra segment).

## Query the reports

```bash
curl -s "localhost:9093/v1/billing/report?month=2026-01" \
  -H "Authorization: Bearer $TOKEN"

curl -s "localhost:9093/v1/billing/report/detail?month=2026-01" \
  -H "Authorization: Bearer $TOKEN"

# recompute a day and its month
curl -s -X POST localhost:9093/v1/billing/report/rebuild \
  -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' \
  -d '{"date":"2026-01-01"}'
```

## Privacy

- History rows keep the full mobile number because billing and support need it.
- The history API masks the mobile number and verification-code content by
  default. Unmasked values require `reveal=true` **and**
  `historyReveal: true` in the service configuration.
- Logs mask phone numbers and verification codes through `pkg/log`, including
  numbers that appear in SQL statements and error text.

Next: [Deployment](deployment.md).

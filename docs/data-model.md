# Data model

![Data model](assets/data-model.svg)

The schema is one MySQL database, `monster`. The diagram shows the tables on
the core send and billing paths; the full definition is in
[`configs/monster.sql`](../configs/monster.sql) and the demo rows are in
[`configs/seed.sql`](../configs/seed.sql).

## Tables

| Table | Purpose | Key constraints |
| --- | --- | --- |
| `sms_template` | Message template, routing and cost-center fields | `template_code` unique, `ext_code` indexed |
| `sms_configuration` | Rate-limit rules attached to a template | index on `template_code` |
| `sms_scene` | ext-code scene used by the batch/API caller | `(ext_code, app)` unique |
| `sms_history` | One row per send attempt, including failures | indexes on `(mobile, send_time)`, `message_id`, `(ext_code, send_time)` |
| `sms_demander` | Cost center: IO, brand, fiscal year | `io` unique |
| `sms_mp_brand` | Brand to marketing-program lookup | `marketing_program_id` unique |
| `sms_report_detail` | Daily billing aggregate | `(date, ext_code, provider, message_type, demander_id)` unique |
| `sms_report` | Monthly billing aggregate | `(month, brand, io, demander_id, provider, message_type)` unique |

`created_at` / `updated_at` exist on every table. `sms_history.report_time` is
nullable because a delivery report may arrive much later than the send.

## Invariants

- **One history row per attempt.** The consumer owns the write; providers do
  not write history. This is what makes retries auditable without duplicates.
- **A scene is the routing unit.** `ext_code` identifies the scene, and the
  scene carries brand, sign, provider, token and marketing program. A template
  can exist without a scene, but a scene always points at a template or a
  campaign.
- **Reports are derived data.** `sms_report_detail` is rebuilt from
  `sms_history` for one day; `sms_report` is rolled up from the details. Both
  can be deleted and rebuilt.
- **Billing dimensions are fixed.** The daily unique key is
  `(date, ext_code, provider, message_type, demander_id)`. Changing the key is a
  schema change, not a code change.
- **PII is not a query dimension.** The history API filters by mobile but
  returns a masked number by default.

## Queries to try

```sql
-- recent attempts
SELECT id, mobile, status, ext_code, brand, provider, report_status
FROM sms_history ORDER BY id DESC LIMIT 10;

-- what one day will bill
SELECT ext_code, provider, message_type, demander_id,
       SUM(msg_parts) AS parts, SUM(cost) AS cost
FROM sms_report_detail
WHERE date = CURDATE()
GROUP BY ext_code, provider, message_type, demander_id;

-- one template and its rules
SELECT t.template_code, t.brand, c.config_key, c.config_value
FROM sms_template t
JOIN sms_configuration c ON c.template_code = t.template_code
WHERE t.template_code = '100001';
```

## Why the timestamps are named `created_at`

One legacy table used `create_at` / `update_at`. It was renamed to the standard
`created_at` / `updated_at` so GORM's automatic timestamp handling and every
other table agree. If you are upgrading an existing database, rename the two
columns before starting the new binary.

Next: [Billing and scenes](billing.md).

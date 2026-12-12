# Security and privacy

Monster is published as a learning project. This page states what the
repository does to avoid leaking credentials and personal data, and what it
deliberately leaves to the deployer.

## Open-source hygiene

The repository was sanitized before publication:

- internal company names, an internal Git host, an internal Redis namespace and
  the original gateway identifier were removed;
- credentials in the repository are obvious development placeholders;
- `make sanitize` fails if any of the removed artifacts reappear in a tracked
  file. The gate runs locally and in CI.

The sanitization gate is a regression guard, not a secret scanner. Run a real
scanner before publishing a fork.

## Secrets

| Environment | How secrets arrive |
| --- | --- |
| Local process | Config YAML or environment variables |
| Docker Compose | `.env`, injected as environment variables |
| Kubernetes | A Secret mounted as config plus environment variables |

The application binds `MYSQL_PASSWORD`, `REDIS_PASSWORD`, `MONGO_PASSWORD`,
`JWT_KEY`, `ALIYUN_ACCESS_KEY_ID` and `ALIYUN_ACCESS_KEY_SECRET` through viper,
so the same values work with every deployment shape. The Aliyun options default
to empty strings; nothing ships with working vendor keys.

`PrintConfig` masks sensitive keys before printing configuration at debug
level.

## Log masking

`pkg/log` wraps the standard library's `slog` handler:

- keys containing `password`, `passwd`, `secret`, `token`, `authorization`,
  `cookie`, `apikey`, `accesskey`, `credential`, `jwt` or `session` become
  `****`;
- keys containing `mobile`, `phone`, `phonenumber`, `msisdn` or `tel` are masked
  as `138****8000`;
- free-form text masks mainland mobile numbers and `"code":"123456"` values, so
  SQL statements and error messages do not leak them.

Masking applies to records emitted through `WithAttrs` and groups as well.

## API masking

`GET /v1/message/history` returns a masked mobile number and masked
verification-code content by default. Unmasked values require both:

- the caller passes `reveal=true`, and
- the service is configured with `historyReveal: true`.

The default is `false`; shared environments should leave it off. The full
mobile number stays in MySQL because support and billing need it.

## Data at rest

- Passwords are hashed once, with bcrypt, in the business layer.
- JWTs use an explicit key, lifetime and signing method; `exp` is required.
- The history table is the audit record. Treat database access as access to
  personal data and restrict it accordingly.

## Publishing a fork

`git log -S` can still find sensitive values in early history. Rewriting
history is destructive and must be a deliberate decision: if you publish a fork
with the original history, review every commit first, or start from a fresh
initial commit of the sanitized tree.

To report a vulnerability, see [SECURITY.md](../SECURITY.md).

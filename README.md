# Monster

Monster is a multi-service SMS platform built for learning and for production
shape: users register and log in, create templates with rate-limit policies,
and send notification or verification messages through pluggable providers.

The project deliberately keeps the full operational surface: HTTP and gRPC,
MySQL, Redis, Kafka, MongoDB, JWT, Casbin, idempotent consumption, structured
logging, and generated protobuf code.

![architecture](docs/high_level.png)

## Services

| Service | Responsibility |
| --- | --- |
| `monster-usercenter` | Registration, login, JWT issuing and verification, Casbin policies |
| `monster-sms` | Templates, rate limits, verification codes, provider dispatch |
| `monster-pump` | Kafka to MongoDB ETL for analytics events |
| `monster-nightwatch` | Distributed async tasks (history cleanup, user state) |

A send request travels: HTTP controller → service → biz → rate-limit checker →
Kafka → consumer → idempotency check → provider → `sms_history`.

## Quick start

Requirements: Go 1.27+, MySQL 8, Redis 7, Kafka (ZooKeeper/KRaft), MongoDB (pump
only).

```bash
# 1. Schema
mysql -uroot -p monster < configs/monster.sql

# 2. Configure
cp configs/appconfig/monster-usercenter.config.tmpl.yaml /tmp/usercenter.yaml
# edit mysql/redis/jwt sections (or start with the defaults)

# 3. Run
make build
./bin/monster-usercenter -c /tmp/usercenter.yaml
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

# Send a verification message (template must exist)
curl -X POST localhost:9093/v1/message/send -H 'Content-Type: application/json' \
  -d '{"templateCode":"100001","mobile":"13800138000","brand":"Monster"}'

# Verify the code
curl -X POST localhost:9093/v1/message/verify -H 'Content-Type: application/json' \
  -d '{"templateCode":"100001","mobile":"13800138000","code":"123456"}'
```

Template management endpoints under `/v1/template` require
`Authorization: Bearer <token>`; the SMS service verifies the token through the
user center gRPC API.

## Engineering

```bash
make check        # gofmt + go vet + go test -race
make lint         # golangci-lint
make proto        # buf lint + buf generate
make proto-check  # generated protobuf is up to date
make build        # all four services into ./bin
```

Protobuf sources live in `api/proto` and are generated with
[buf](https://buf.build); standard `.proto` files are pulled from the Buf Schema
Registry instead of being vendored.

Logging uses the standard library's `log/slog` through `pkg/log`. Configuration
comes from YAML plus flags; secrets should come from the environment.

## Design notes

- **Rate limits are data.** Rules (`MESSAGE_COUNT_FOR_MOBILE_PER_DAY`,
  `TIME_INTERVAL_FOR_MOBILE_PER_DAY`, `MESSAGE_COUNT_FOR_TEMPLATE_PER_DAY`) are
  rows attached to a template and enforced by `internal/sms/checker`. The
  interval check is a single Redis Lua script, so concurrent requests cannot
  both pass and rejected requests do not move the window.
- **Consumers are idempotent.** A token is issued before enqueue and consumed
  atomically on delivery; failed attempts release it so a retry can proceed.
- **History has one owner.** Providers return results; consumers persist exactly
  one `sms_history` row per attempt.
- **Passwords are hashed once**, in the business layer, with bcrypt.
- **JWT is configured, not hard-coded**: explicit key, explicit lifetime, HS256
  only, `exp` required.

## License

MIT. See [LICENSE](LICENSE).

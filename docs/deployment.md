# Deployment

![Docker Compose and Kubernetes](assets/deployment.svg)

The repository ships two supported ways to run the whole stack. Both start the
same four services and the same dependencies; only the orchestration differs.

## Docker Compose (local development)

```bash
cp .env.example .env      # change the default credentials first
make up                   # docker compose up --build -d
make ps
```

What starts:

| Container | Port | Notes |
| --- | --- | --- |
| `usercenter` | 9090 HTTP, 3380 gRPC | JWT and Casbin |
| `sms` | 9093 HTTP | API, consumers, billing |
| `pump` | health only | Kafka to MongoDB |
| `nightwatch` | health only | scheduled tasks |
| `mysql` | 3306 | schema and seed applied on first boot |
| `redis` | 6379 | password from `.env` |
| `kafka` | 9092 | KRaft, single broker |
| `mongo` | 27017 | root user in `admin` |
| `jaeger` | 16686, 4317 | OTLP and UI |
| `prometheus` | 9091 | scrapes both HTTP services |
| `grafana` | 3000 | dashboard provisioned |

The one non-obvious dependency is `kafka-init`: `kafka-go` does not retry
metadata after an unknown-topic error, so the init container creates
`q_sms_common`, `q_sms_verify`, `q_sms_uplink` and `q_monitor` once Kafka is
healthy. `sms` waits for that job to complete before starting.

### Credentials

`.env` is the single source for infrastructure and application secrets. The
services read it through `pkg/app`'s viper `BindEnv`, so the values override the
mounted YAML config:

```bash
MYSQL_PASSWORD / REDIS_PASSWORD / MONGO_PASSWORD / JWT_KEY
ALIYUN_ACCESS_KEY_ID / ALIYUN_ACCESS_KEY_SECRET
```

Never commit `.env`; it is ignored by git and by the Docker build context.

### Reset

```bash
make down
docker compose down -v    # also removes MySQL and MongoDB volumes
make up
```

## Kubernetes (Helm)

The chart lives in [`helm/`](../helm) and is documented in
[`helm/README.md`](../helm/README.md).

```bash
helm install monster ./helm -n monster --create-namespace \
  --set images.usercenter.repository=ghcr.io/you/monster-usercenter \
  --set images.sms.repository=ghcr.io/you/monster-sms \
  --set images.pump.repository=ghcr.io/you/monster-pump \
  --set images.nightwatch.repository=ghcr.io/you/monster-nightwatch \
  --set credentials.jwtKey='change-me'
```

What the chart renders:

- four application Deployments, one Service per HTTP/gRPC service;
- MySQL, Redis, Kafka and MongoDB Deployments with Services;
- PVCs for MySQL and MongoDB (Redis and Kafka are ephemeral by default);
- a Secret with the four service config files and a Secret with credentials;
- a `kafka-init` Job as a post-install/post-upgrade hook;
- optional Jaeger, Prometheus and Grafana, including the dashboard;
- an optional Ingress.

Every application container mounts `/config` from the config Secret and reads
credentials from environment variables backed by the credentials Secret. Pods
use `/healthz` and `/readyz` for probes.

To use a managed database, disable the in-cluster one and set its external
host:

```bash
helm install monster ./helm -n monster \
  --set mysql.enabled=false --set mysql.host=db.example.com \
  --set credentials.mysqlPassword='...'
```

## Troubleshooting

| Symptom | Cause | Fix |
| --- | --- | --- |
| `Unknown Topic Or Partition` | topics were not created before the first publish | keep `kafka-init`; restart `sms` after changing topics |
| `Authentication failed` from the pump | MongoDB root user lives in `admin` | keep `mongo.auth-source: admin` (default) |
| `Incorrect datetime value: '0000-00-00'` | an old schema still has `create_at` / `update_at` | recreate the database or rename the columns to `created_at` / `updated_at` |
| `sms` restarts on startup | MySQL, Redis or Kafka not healthy yet | check `docker compose ps` and the dependency healthchecks |
| Template update has no effect | a stale Redis cache entry | restart `sms` after a schema change; updates invalidate the cache |
| Port already in use | another stack on 3306/6379/9090 | change the matching value in `.env` |

## Production notes

The Compose stack is development-shaped: single-node Kafka, no TLS, no external
load balancer, and credentials in `.env`. The Helm chart is a better starting
point, but it still runs stateful dependencies in-cluster. For production, use
managed MySQL/Redis/Kafka/MongoDB, put the service config in a Secret, terminate
TLS at the Ingress, and replace the default credentials before the first
install.

Next: [Security and privacy](security.md).

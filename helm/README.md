# Monster Helm chart

Deploys Monster and its dependencies into Kubernetes:

- `monster-usercenter`, `monster-sms`, `monster-pump`, `monster-nightwatch`
- MySQL, Redis (with password), Kafka (KRaft), MongoDB
- optional Jaeger, Prometheus and Grafana

All application services run from the same image entrypoint and read their
configuration from a Secret mounted at `/config`. Credentials never live in a
ConfigMap.

## Install

```bash
# Build and push the four images first, then point the chart at them.
helm install monster ./helm \
  --namespace monster --create-namespace \
  --set images.usercenter.repository=ghcr.io/you/monster-usercenter \
  --set images.sms.repository=ghcr.io/you/monster-sms \
  --set images.pump.repository=ghcr.io/you/monster-pump \
  --set images.nightwatch.repository=ghcr.io/you/monster-nightwatch \
  --set credentials.mysqlRootPassword='change-me' \
  --set credentials.mysqlPassword='change-me' \
  --set credentials.redisPassword='change-me' \
  --set credentials.mongoPassword='change-me' \
  --set credentials.jwtKey='change-me'
```

For anything shared, keep the credentials in a values file you do not commit:

```bash
helm install monster ./helm -n monster --create-namespace -f my-values.yaml
```

## Values

| Key | Default | Purpose |
| --- | --- | --- |
| `images.<service>.repository` | `monster-<service>` | Application image |
| `credentials.*` | development placeholders | Database, Redis, Mongo, JWT, Aliyun, Grafana |
| `mysql.enabled` | `true` | Deploy MySQL in-cluster |
| `mysql.initSchema` | `true` | Run `configs/monster.sql` + `configs/seed.sql` on first boot |
| `redis.enabled` | `true` | Deploy Redis with a password |
| `kafka.enabled` | `true` | Deploy single-node KRaft Kafka |
| `mongo.enabled` | `true` | Deploy MongoDB for the pump |
| `jaeger.enabled` | `true` | Deploy Jaeger all-in-one (OTLP) |
| `prometheus.enabled` | `true` | Scrape `/metrics` from usercenter and sms |
| `grafana.enabled` | `true` | Provision the Prometheus datasource and dashboard |
| `services.<name>.enabled` | `true` | Toggle an application service |
| `services.<name>.replicas` | `1` | Replica count |
| `ingress.enabled` | `false` | Expose a service through an Ingress |

Disable an in-cluster dependency when you use a managed service, then override
the matching host in the config Secret through a values file. The chart does
not guess connection strings.

## Files embedded from the repository

Helm can only read files under the chart directory, so the schema, seed data
and Grafana dashboard are mirrored into `helm/files`. After changing any of
them run:

```bash
make helm-sync
make helm-sync-check   # fails when the copies drift
```

## Validate

```bash
make helm-lint
make k8s-template
```

The CI job runs `helm lint` and `helm template` on every change.

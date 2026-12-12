# Monster

[English](README.md) | 简体中文

Monster 是一个小而完整、生产形态的短信平台，用来学习后端工程。四个 Go 服务
共享一套 MySQL、Redis、Kafka 与 MongoDB，整栈一条命令启动。

它的目标是**被阅读和修改**，不是直接当 SaaS 上线。

![容器架构](docs/assets/architecture.svg)

## 可以学到什么

- 一个 HTTP 请求如何变成队列任务，以及同步/异步两段为什么有不同失败模式。
- 用一条 Redis Lua 脚本实现原子限流。
- 一次性 token 的幂等消费。
- 带重试、退避和熔断的供应商适配器。
- cache-aside 读取与显式缓存失效。
- HTTP → Kafka → consumer 的 W3C 链路透传。
- 从审计表派生日账、月账。
- 同一套拓扑的 Docker Compose 与 Helm 部署。

## 快速开始

```bash
cp .env.example .env      # 先改掉开发默认凭据
docker compose up --build -d
```

| 服务 | 地址 |
| --- | --- |
| usercenter | http://localhost:9090 |
| sms | http://localhost:9093 |
| Jaeger | http://localhost:16686 |
| Prometheus | http://localhost:9091 |
| Grafana | http://localhost:3000 |

数据库首次启动会执行 `configs/monster.sql` 与 `configs/seed.sql`。种子模板
`100001` 使用 `dummy` 供应商，无需真实厂商凭据即可跑通发送：

```bash
curl -s localhost:9093/v1/message/send -H 'Content-Type: application/json' \
  -d '{"templateCode":"100001","mobile":"13800138000","brand":"Monster"}'
```

## 学习路径

文档是一条线，不是参考手册：

1. [架构](docs/architecture.md) — 服务与存储的职责。
2. [发送链路](docs/send-flow.md) — 一条请求从 HTTP 到落库。
3. [数据模型](docs/data-model.md) — 表结构与不变量。
4. [计费与场景](docs/billing.md) — ext code、回执、成本。
5. [部署](docs/deployment.md) — Compose 与 Kubernetes。
6. [安全与脱敏](docs/security.md) — 日志脱敏、凭据与开源清理。

建议从 [docs/README.md](docs/README.md) 的学习路径开始。

## 开发

```bash
make check             # gofmt、脱敏门禁、go vet、go test -race
make lint              # golangci-lint
make test-integration  # testcontainers 启动 MySQL/Redis（integration tag）
make bench             # 微基准
make proto             # buf lint + buf generate
make helm-sync         # 把 SQL 与面板同步进 Chart
make helm-lint         # 校验 Chart
```

测试文件与被测代码同目录；需要 Docker 的测试带 `//go:build integration`，
只会由 `make test-integration` 执行。

## 部署

- **本地**：`make up`、`make ps`、`make down`。
- **Kubernetes**：`helm install monster ./helm -n monster --create-namespace`。

详见 [docs/deployment.md](docs/deployment.md) 与
[helm/README.md](helm/README.md)。

## 安全与开源

仓库在发布前做过清理：内部公司名、内部 Git 主机、内部 Redis 命名空间与原始
网关标识都已移除；`make sanitize` 会在它们回归时失败。

运行期脱敏是产品的一部分：

- `pkg/log` 在日志里遮蔽凭据、手机号和验证码，包括 SQL 与错误文本中的号码。
- `GET /v1/message/history` 默认返回脱敏手机号与验证码内容；只有配置
  `historyReveal: true` 时，`reveal=true` 才会返回原值。
- 仓库中的凭据都是开发占位符，真实值通过 `.env` 或 Kubernetes Secret 注入。

详见 [docs/security.md](docs/security.md) 与 [SECURITY.md](SECURITY.md)。

## 目录

```
cmd/                 进程入口
internal/usercenter  用户、JWT、Casbin
internal/sms         模板、场景、限流、供应商、计费
internal/pump        Kafka 到 MongoDB 的 ETL
internal/nightwatch  定时清理
pkg/                 可复用包（日志、token、幂等、可观测性）
configs/             表结构、种子数据、服务配置
docs/                学习路径与图
helm/                Kubernetes Chart
```

## 范围

Monster 不是商业短信 SaaS：没有租户隔离、配额计费、模板审核流、厂商账号轮换
和 7×24 运维体系。这些是刻意留白；代码结构允许你一次加一块。

## 许可

MIT，见 [LICENSE](LICENSE)。

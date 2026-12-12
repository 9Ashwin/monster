# Contributing

Thanks for taking the time to improve Monster. This project is a learning
codebase, so changes should stay readable: prefer the small, explicit version
over the clever one.

## Set up

```bash
git clone <your-fork-url> monster
cd monster
cp .env.example .env
make up
```

The stack is ready when `curl localhost:9090/readyz` and
`curl localhost:9093/readyz` both return `200`.

## Before you open a pull request

```bash
make check             # gofmt, sanitization gate, go vet, go test -race
make lint              # golangci-lint
make test-integration  # Docker-backed MySQL/Redis tests (integration tag)
make helm-sync-check   # chart file mirrors are current
make helm-lint         # chart lints
```

`make check` and `make lint` must both pass. If you changed SQL or the Grafana
dashboard, run `make helm-sync` and commit the updated `helm/files`.

## Code conventions

- Go 1.27+, standard library first. Use `log/slog` through `pkg/log`.
- Comments, log messages and commit messages are English.
- Return `*errno.Errno` for user-facing failures and wrap internal errors with
  `%w`.
- Keep `context.Context` on every request path. Do not substitute
  `context.Background()` inside a handler.
- Tests live next to the code as `*_test.go`. Tests that need Docker use
  `//go:build integration` and run only under `make test-integration`.
- Business rules belong in table-driven tests, not only in utility helpers.

## Adding a provider

1. Implement `provider.Provider` in `internal/sms/provider`.
2. Register it in `internal/sms/sms.go` with a `types.ProviderType`.
3. Keep it pure I/O: the consumer owns history writes.
4. Add a table test and, if it has retry semantics, cover the failure path.

## Changing the schema

1. Update `configs/monster.sql` (and `configs/seed.sql` if the demo data
   changes).
2. Update the generated model under `internal/sms/model` or
   `internal/usercenter/model`.
3. Run `make helm-sync` so the chart copy matches.
4. Add or update the queries that use the columns; check the daily and monthly
   billing keys before changing them.

## Documentation and diagrams

- User-facing docs live in `docs/`; start at [docs/README.md](docs/README.md).
- Diagrams are SVG under `docs/assets/` and are referenced with relative paths.
- When a diagram's data changes, update the SVG in the same pull request.
- Keep the root README an entry point, not a duplicate of the docs.

## Commit messages

Use a short imperative subject and a body only when the reason is not obvious:

```
fix(queue): stop the consumer channel race

The producer goroutine could still be starting when Wait() returned,
so the channel was closed before the first publish.
```

Do not put task numbers, internal project names, or confidential context in a
commit message.

## Security

Do not commit real credentials or personal data. `make sanitize` catches the
known artifacts from this repository's history, but it is not a secret scanner.
See [docs/security.md](docs/security.md) for the masking rules and
[SECURITY.md](SECURITY.md) for reporting a vulnerability.

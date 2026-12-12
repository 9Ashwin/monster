# Security policy

## Reporting a vulnerability

Please do not open a public issue for a security problem. Report it privately to
the maintainers with:

- the affected component and version or commit;
- reproduction steps or a proof of concept;
- the impact you observed.

You will get an acknowledgement as soon as possible, and credit in the fix
unless you prefer to stay anonymous.

## Handling credentials

- Never commit real credentials. `make sanitize` blocks the known development
  placeholders that must not appear in a published repository, but it is not a
  secret scanner.
- Docker Compose reads credentials from `.env`; Kubernetes reads them from the
  chart's Secret. Both are development defaults until you change them.
- `pkg/log` masks credentials and phone numbers before they reach log storage.
  Do not bypass it with `fmt.Print` for request data.

## Supported versions

The project is pre-1.0. Security fixes land on `master`; use the latest commit.

# Security Policy

## Supported versions

`redq` is under active development. Only the latest published minor version
receives security fixes.

| Version | Supported |
|---------|-----------|
| latest `v0.x` | yes |
| earlier | no |

## Reporting a vulnerability

Please do **not** open a public issue for a security flaw.

- Use the repository's **Security > Report a vulnerability** tab (GitHub Private
  Vulnerability Reporting).
- Describe the problem, the reproduction steps, and the estimated impact.
- Target first-response time: 72 hours.

## `redq` security model

- **Read-only**: no writes to Reddit, no password, no persistent refresh token.
  The only authenticated mode is OAuth *app-only* (`client_credentials`), which
  is optional.
- **Secrets**: `REDDIT_CLIENT_ID` / `REDDIT_CLIENT_SECRET` via environment
  variables or a config file with `0600` permissions. Never hardcoded, never
  logged (even in `--verbose` mode), never included in an error message.
- **Network**: HTTPS only, explicit timeouts, retry/backoff, respect for
  Reddit's rate-limit headers.
- **Reddit content**: treated as untrusted data. Never interpolated into a shell
  command; explicitly delimited (blockquotes) in Markdown output.
- **User input**: validated and clamped (`--limit` <= 100, `--depth` <= 10).

## CI chain

Every PR runs through: `gofmt`, `go vet`, tests with `-race`, `gosec`,
`govulncheck`, `gitleaks`, and CodeQL analysis.

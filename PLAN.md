# Plan - Reddit CLI in Go (`redq`)

> Project inspired by `adhikasp/mcp-reddit` (a Python MCP server, audited and
> judged sound but abandoned/broken).
> Here: start from scratch in **Go**, as a well-built, secure, publishable
> **standalone CLI**.
> This file is the reference plan. Development happens in a dedicated Claude Code
> session on this folder.

## Context

The reference project exposed 2 Reddit read tools through the `redditwarp`
library. We want a real, direct CLI to query Reddit, not an MCP server.
Validated decisions:

- **Auth**: optional OAuth (app-only / `client_credentials`) with an
  **anonymous fallback** when no credentials are present.
- **Scope**: extended + **live feed (`watch`)**.
- **Output**: **readable table by default** + `--json` / `--output {table,json,md}` flags.
- **Distribution**: **GoReleaser** (Windows/macOS/Linux binaries on GitHub Releases) + `go install`.

> Binary name: **`redq`** (reddit query). Possible alternatives: `snoo`, `rdt`, `goreddit`.
> If we change it, everything depends on it (module path, README, GoReleaser, CLAUDE.md).

---

## 1. Functional specs (commands)

Global flags (all commands):
`--output/-o {table,json,md}` (default `table`), `--json` (= `-o json`), `--limit/-l N`,
`--no-color`, `--config <path>`, `--timeout <dur>`, `-v/--verbose`.

| Command | Description | Specific flags |
|---|---|---|
| `redq sub <subreddit>` | List a subreddit's posts | `--sort {hot,new,top,rising}` (default hot), `--time {hour,day,week,month,year,all}` |
| `redq hot/new/top/rising <subreddit>` | Shorthand aliases of `sub --sort=...` | same |
| `redq post <id\|url>` | A post's content + comment tree | `--comments N` (default 20), `--depth D` (default 3) |
| `redq search <query>` | Search for posts | `--subreddit/-r`, `--sort {relevance,hot,top,new,comments}`, `--time` |
| `redq subreddit <name>` | Subreddit info (title, subscribers, description) | - |
| `redq user <username>` | A user's posts/comments | `--type {posts,comments}` (default posts) |
| `redq watch <subreddit>` | **Live feed**: poll for new posts/comments | `--type {posts,comments}`, `--interval` (default 30s) |
| `redq version` | Version, commit, build date | - |

Cross-cutting behaviors:
- Validation + **clamping** of inputs (`--limit` <= 100, `--depth` <= 10) - fixes a weakness of the Python project.
- **Clean** error messages (never a raw exception dump), non-zero exit codes on failure.
- Respect for Reddit's **rate-limit headers** (`X-Ratelimit-*`) + retry with exponential backoff.
- `User-Agent` compliant with Reddit's requirements (mandatory): `redq/<version> (+https://github.com/<user>/redq)`.

---

## 2. Code architecture

```
redq/
├── cmd/redq/main.go              # entrypoint: calls cli.Execute()
├── internal/
│   ├── cli/                      # command layer (cobra)
│   │   ├── root.go               # rootCmd, global flags, config init
│   │   ├── sub.go                # sub + aliases hot/new/top/rising
│   │   ├── post.go  search.go  subreddit.go  user.go  watch.go  version.go
│   ├── reddit/                   # Reddit API client (reusable, testable core)
│   │   ├── client.go             # wrapped http.Client: base URL, User-Agent, rate-limit, retry
│   │   ├── auth.go               # app-only token (client_credentials) OR anonymous mode
│   │   ├── types.go              # Post, Comment, Subreddit, User, Listing structs
│   │   ├── listings.go           # Sub(sort,time,limit)
│   │   ├── post.go               # PostWithComments(id, limit, depth) + recursive tree parse
│   │   ├── search.go subreddit.go user.go stream.go
│   ├── render/                   # output formats (Renderer interface)
│   │   ├── render.go             # interface + table/json/md selection
│   │   ├── table.go json.go markdown.go
│   └── config/config.go          # env + file (~/.config/redq/config.yml, perms 0600)
├── .github/workflows/{ci.yml,release.yml,codeql.yml}
├── .goreleaser.yaml  .gitignore  .env.example
├── CLAUDE.md  README.md  SECURITY.md  LICENSE  Makefile  go.mod
```

Dependencies (minimal, mainstream):
- `github.com/spf13/cobra` (CLI), `github.com/spf13/viper` (config/env).
- `github.com/olekukonko/tablewriter` + `github.com/fatih/color` (colored table).
- **HTTP**: `net/http` stdlib only (no third-party Reddit wrapper, so less supply-chain surface).
- `golang.org/x/term` (TTY detection to disable color when piped).

### `reddit` layer (the core)
- `client.go`: base URL depending on auth -> `https://oauth.reddit.com` with a token, otherwise `https://www.reddit.com`
  (public `.json` endpoints). HTTPS enforced everywhere.
- `auth.go`: if `REDDIT_CLIENT_ID`+`REDDIT_CLIENT_SECRET` are present -> OAuth **app-only**
  (`grant_type=client_credentials` on `https://www.reddit.com/api/v1/access_token`), token kept in **memory**
  with expiry + auto refresh. Otherwise -> silent anonymous mode. Read-only: no username/password,
  no persistent refresh token, so minimal risk surface.
- Parsing: typed structs (`encoding/json`), comment tree built recursively (replicates the
  Python `_format_comment_tree` logic, in idiomatic Go, with a depth guard).

---

## 3. Security (to be put in place from the start)

Code & secrets:
- **No hardcoded secret**: credentials via env (`REDDIT_CLIENT_ID/SECRET`) or a config file in **0600**.
- `.env` in `.gitignore` **from the initial commit**; only `.env.example` is versioned.
- OAuth tokens **never logged**, never in errors; verbose mode masks secrets.
- Complete `.gitignore`: `redq`, `dist/`, `.env`, `*.out`, `coverage.*`.

Network & robustness:
- HTTPS only, explicit HTTP timeouts, retry/backoff, respect for Reddit's rate-limit.
- Validation/clamping of all user input (limits, depth).
- Reddit content (third-party, untrusted) is treated as **data**, never interpolated into commands;
  the `md` output clearly delimits external content.

CI/CD & GitHub repo:
- **`govulncheck`** + **`gosec`** + **`gitleaks`** in CI.
- **CodeQL** (GitHub workflow) + **Dependabot** (Go modules + Actions).
- `SECURITY.md`, `LICENSE` (MIT), Conventional Commits.
- On repo creation: branch protection on `main`, secret scanning, green CI required.

---

## 4. Distribution & publishing

- `go.mod`: `module github.com/<user>/redq`, Go 1.23+.
- `.goreleaser.yaml`: linux/darwin/windows builds (amd64+arm64), archives, checksums, GitHub Release.
- `.github/workflows/release.yml`: triggered on `v*` tags, runs GoReleaser.
- `.github/workflows/ci.yml`: `go test ./...`, `go vet`, `gofmt -l`, gosec, govulncheck, gitleaks (push/PR).
- `README.md`: install (`go install .../cmd/redq@latest` + binaries), per-command examples, badges, auth section.
- Version injected at build time via ldflags (`-X main.version=...`), exposed by `redq version`.
- Optional post-v1: Homebrew/Scoop taps (GoReleaser handles them).

---

## 5. Implementation order

1. Scaffold: `go.mod`, structure, `.gitignore`, `LICENSE`, `Makefile`, `CLAUDE.md`, initial `README`.
2. `reddit` package: `client.go` + `auth.go` + `types.go` (anonymous first), test on `sub hot`.
3. `render` package (table/json/md) + `cli/root.go` + `cli/sub.go` -> first working binary.
4. Remaining commands: `post`, `search`, `subreddit`, `user`, then `watch` (live feed).
5. App-only OAuth in `auth.go` (auto switch when credentials are present).
6. Tests (httptest mock), CI workflows, GoReleaser, SECURITY.md, final README.
7. **GitHub repo creation** (after the code is validated locally): `gh repo create`, push branch,
   branch protection, first `v0.1.0` tag -> release.

## Verification (end-to-end)

- `make build && ./redq hot golang --limit 5` -> readable table listing (anonymous, no config).
- `./redq post <id> --comments 5` -> post + clamped comment tree.
- `./redq search "go generics" -r golang -o json | jq '.[].title'` -> pipeable JSON.
- With `REDDIT_CLIENT_ID`/`SECRET` exported: switch to `oauth.reddit.com` (verbose mode) and higher quota;
  without them -> silent anonymous fallback.
- `./redq watch golang --interval 15s` -> new posts as they come.
- `make test` (httptest mocks), `make lint` (gofmt+vet+gosec), `govulncheck ./...` -> all green.
- Green GitHub CI on the PR; `git tag v0.1.0 && git push --tags` -> GoReleaser release with binaries.

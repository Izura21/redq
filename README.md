# redq

[![CI](https://github.com/Izura21/redq/actions/workflows/ci.yml/badge.svg)](https://github.com/Izura21/redq/actions/workflows/ci.yml)
[![CodeQL](https://github.com/Izura21/redq/actions/workflows/codeql.yml/badge.svg)](https://github.com/Izura21/redq/actions/workflows/codeql.yml)
[![Go Report Card](https://goreportcard.com/badge/github.com/Izura21/redq)](https://goreportcard.com/report/github.com/Izura21/redq)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)

`redq` (reddit query) is a **read-only Go CLI** for Reddit: posts from a
subreddit, a post's comment tree, search, subreddit info, a user's content, and
a **live feed**. Human-readable output by default, or `json` / `md` for piping
and documentation.

Works **anonymously with no configuration at all**. Providing Reddit
credentials (OAuth *app-only*) simply raises the quota.

## Installation

### `go install`

```sh
go install github.com/Izura21/redq/cmd/redq@latest
```

### Prebuilt binaries

Download the archive matching your OS/arch from the
[Releases](https://github.com/Izura21/redq/releases) page, extract it, and place
`redq` on your `PATH`.

### From source

```sh
git clone https://github.com/Izura21/redq
cd redq
make build      # produces ./redq
```

## Usage

```text
redq sub <subreddit>          List a subreddit's posts
redq hot|new|top|rising <sub> Aliases for `sub --sort=...`
redq post <id|url>            Post + comment tree
redq search <query>           Search for posts
redq subreddit <name>         Subreddit info
redq user <username>          A user's posts/comments
redq watch <subreddit>        Live feed of new posts/comments
redq version                  Version, commit, build date
```

### Global flags

| Flag | Description |
|------|-------------|
| `-o, --output {table,json,md}` | Output format (default `table`) |
| `--json` | Shortcut for `-o json` |
| `-l, --limit N` | Max number of results (clamped to 100) |
| `--no-color` | Disable color |
| `--config <path>` | Alternate config file |
| `--timeout <duration>` | Global HTTP timeout (default `30s`) |
| `-v, --verbose` | Detailed logs on stderr (secrets masked) |

### Examples

```sh
# Top of the week on r/golang, as a table
redq sub golang --sort top --time week --limit 10

# Shorthand alias
redq hot rust -l 5

# A post and its comments (ID, t3_ fullname, or URL accepted)
redq post 1abcde --comments 10 --depth 2
redq post https://www.reddit.com/r/golang/comments/1abcde/title/

# Search restricted to a subreddit, as pipeable JSON
redq search "go generics" -r golang -o json | jq '.[].title'

# Subreddit info as Markdown
redq subreddit golang -o md

# A user's comments
redq user spez --type comments

# Live feed: new posts every 15s (Ctrl-C to stop)
redq watch golang --interval 15s
```

## Authentication (optional)

Without credentials, `redq` queries `www.reddit.com` anonymously (low quota,
~10 req/min). With credentials, it switches to `oauth.reddit.com` in *app-only*
mode (~100 req/min).

1. Create an app at <https://www.reddit.com/prefs/apps> (type *script* or
   *installed app*). Only the **ID** and the **secret** are used.
2. Provide them through environment variables:

   ```sh
   export REDDIT_CLIENT_ID=xxxxxxxx
   export REDDIT_CLIENT_SECRET=yyyyyyyy
   ```

   or via a `~/.config/redq/config.yml` file (permissions `0600`):

   ```yaml
   client_id: xxxxxxxx
   client_secret: yyyyyyyy
   ```

`redq` **never** asks for a password, stores no refresh token, and never logs
secrets (verifiable with `-v`). See [`.env.example`](.env.example).

## Output formats

- **table** (default): readable in a terminal, color when on a TTY (disabled
  when piped or via `NO_COLOR` / `--no-color`).
- **json**: structured and pipeable (`jq`, scripts).
- **md**: Markdown; Reddit content (untrusted) is delimited in blockquotes and
  escaped.

## Development

```sh
make build      # builds ./redq
make test       # go test -race -cover ./...
make lint       # gofmt + go vet
make run ARGS="hot golang --limit 5"
```

Architecture: `cmd/redq` (entrypoint) -> `internal/cli` (cobra) ->
`internal/reddit` (API core, testable, no cobra) -> `internal/render`
(table/json/md). See [`PLAN.md`](PLAN.md) and [`CLAUDE.md`](CLAUDE.md).

## Security

Read-only, HTTPS only, secrets never logged, inputs clamped, external content
treated as data. Details and vulnerability reporting in
[`SECURITY.md`](SECURITY.md).

## License

[MIT](LICENSE).

# slacker

Zero-config Slack CLI for Mac, using your local Slack Desktop session tokens.

Automatically extracts the `xoxc-` token and `d=` cookie from the Slack Desktop app cache on macOS — no Slack App creation needed.

## Features

- **Zero config** — reads credentials from Slack Desktop's local cache
- **macOS Keychain integration** — decrypts Chromium v10 cookies automatically
- **7 commands** — auth, channels, history, thread, search, dms, users
- **Human-readable tables or JSON** — default output is tabular; pass `--json` for piping
- **Channel name resolution** — pass channel names instead of IDs
- **DM name resolution** — shows display names instead of user IDs

## Installation

```bash
go install github.com/alexismanuel/slacker@latest
```

Requires Go 1.25+ and macOS (the auto-detect feature reads from the macOS Slack Desktop cache and Keychain).

## Quick start

```bash
# Verify your Slack Desktop session works
slacker auth

# List channels you're in
slacker channels

# Include private channels and everything
slacker channels --private --all

# Fetch last 20 messages from a channel (by name or ID)
slacker history general --limit 20

# Fetch messages from a DM by username
slacker history @jsmith --limit 10

# Show channel or DM info
slacker info general
slacker info @jsmith

# Fetch thread replies (channel name now supported)
slacker thread general 1234567890.123456

# Search messages
slacker search "data quality"

# List DMs with display names
slacker dms

# Include group DMs
slacker dms --all

# Resolve user IDs to names
slacker users

# Get JSON output for piping
slacker history general --json | jq '.[] | {user, text}'
```

## How it works

Slacker authenticates to the Slack Web API using credentials extracted from the local Slack Desktop cache:

1. **xoxc token** — read from LevelDB in `~/Library/Application Support/Slack/Local Storage/leveldb/`
2. **d cookie** — decrypted from Chromium's encrypted Cookies SQLite database using the macOS Keychain (`Slack Safe Storage` entry → PBKDF2 → AES-128-CBC)

Both are sent on every API request: `Authorization: Bearer xoxc-...` + `Cookie: d=xoxd-...`.

See [CONTEXT.md](CONTEXT.md) for the domain language and [ADR-0001](docs/adr/0001-xoxc-d-cookie-auth.md) for why this approach over OAuth.

## CLI reference

See [docs/cli.md](docs/cli.md) for full command documentation.

## Architecture

```
main.go
cmd/                    # Cobra CLI commands
  auth.go               #   slacker auth
  channels.go           #   slacker channels
  dms.go                #   slacker dms
  history.go            #   slacker history (channels + @username DMs)
  info.go               #   slacker info
  resolve.go            #   shared channel/DM name resolution logic
  root.go               #   cobra root + --json flag
  search.go             #   slacker search
  thread.go             #   slacker thread
  users.go              #   slacker users
internal/
  auth/                 # Credential extraction
    auth.go             #   Keychain + LevelDB + cookie decryption + FormatDCookie
    cookies.go          #   SQLite cookie DB reader (copies to temp, decrypts v10)
    leveldb.go          #   LevelDB scan for xoxc token + metadata
  slackclient/          # Slack API client
    client.go           #   HTTP client with xoxc+d-cookie auth, all endpoints
```

Key decisions documented in [docs/adr/](docs/adr/):

- [ADR-0001](docs/adr/0001-xoxc-d-cookie-auth.md) — xoxc+d-cookie auth over OAuth
- [ADR-0002](docs/adr/0002-minimal-deps-over-slack-go.md) — stdlib+cobra over slack-go/slack
- [ADR-0003](docs/adr/0003-auto-detect-credentials.md) — auto-detect over env vars/config

## Limitations

- **macOS only** — credential extraction reads from macOS-specific paths and the macOS Keychain
- **Session-bound** — tokens rotate when you log out of Slack Desktop; re-run `slacker auth` to refresh
- **Read-only** — no message posting, no reactions, no file uploads. Query only. See [docs/features-vs-slack-go.md](docs/features-vs-slack-go.md) for the read-only roadmap.

## License

MIT

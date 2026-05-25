# CLI reference

## Global flags

| Flag | Description |
|------|-------------|
| `--json` | Output as JSON (default: tabular) |
| `-h`, `--help` | Show help for any command |

## `slacker auth`

Verify Slack Desktop session credentials. Extracts the xoxc token and d cookie from the local cache and tests them against the Slack API.

```bash
slacker auth
slacker auth --json
```

**Output (table):**

```
TEAM        TEAM_ID    USER           USER_ID      URL
AcmeCorp    T12345678  jsmith         U12345678    https://acme.slack.com/
```

**Output (JSON):** Returns the `auth.test` API response with `url`, `team`, `user`, `team_id`, `user_id`.

## `slacker channels`

List channels visible to your Slack session.

```bash
slacker channels                  # public channels you're in
slacker channels --private        # include private channels
slacker channels --all            # all channels, including non-member
slacker channels --private --all # everything
slacker channels --json           # JSON output
```

| Flag | Default | Description |
|------|---------|-------------|
| `--private` | off | Include private channels |
| `--all` | off | Show channels you haven't joined |

## `slacker history`

Fetch messages from a channel or DM. Accepts a channel ID (e.g. `C12345678`), a channel name (e.g. `general`), or a `@username` to read DM history.

```bash
slacker history general                  # last 10 messages
slacker history general --limit 50       # last 50 messages
slacker history @jsmith --limit 10      # last 10 DM messages
slacker history C12345678 --json        # JSON output
```

| Flag | Default | Description |
|------|---------|-------------|
| `--limit` | 10 | Number of messages to fetch |

**Arguments:** `<channel-id-or-name | @username>` (required)

Output shows timestamp, username (when resolvable), and text (truncated to 80 chars in table mode). Full text in JSON mode.

## `slacker info`

Show detailed metadata for a channel or DM conversation: type, member count, topic, purpose, creation date.

```bash
slacker info general                # channel info by name
slacker info C12345678              # channel info by ID
slacker info @jsmith                # DM info by username
slacker info @jsmith --json         # JSON output
```

**Arguments:** `<channel-id-or-name | @username>` (required)

**Output (table):**

```
ID:          C12345678
Name:        general
Type:        Public channel
Archived:    false
Member:      true
Members:     42
Created by:  U12345678
Created at:  2024-01-15T10:30:00Z
Topic:       Company-wide announcements
```

## `slacker thread`

Fetch all replies in a thread. Accepts a channel (ID, name, or `@username`) and the parent message timestamp.

```bash
slacker thread general 1234567890.123456
slacker thread @jsmith 1234567890.123456
slacker thread C12345678 1234567890.123456 --limit 50
slacker thread C12345678 1234567890.123456 --json
```

| Flag | Default | Description |
|------|---------|-------------|
| `--limit` | 100 | Maximum replies to fetch |

**Arguments:** `<channel-id-or-name | @username> <thread-ts>` (required)

## `slacker search`

Search messages across all channels and DMs. Uses Slack's search API (same as the search box in the Slack UI).

```bash
slacker search "data quality"
slacker search "MCP slack" --count 10
slacker search "incident" --page 2 --json
```

| Flag | Default | Description |
|------|---------|-------------|
| `--count` | 20 | Results per page |
| `--page` | 1 | Page number |

**Arguments:** `<query>` (required)

## `slacker dms`

List your direct message conversations. Resolves user IDs to display names automatically.

```bash
slacker dms               # IM conversations only
slacker dms --all          # include group DMs (MPIMs)
slacker dms --json         # JSON output
```

| Flag | Default | Description |
|------|---------|-------------|
| `--all` | off | Include MPIMs (group DMs) |

## `slacker users`

List all users in the workspace with their IDs and display names. Useful for resolving user IDs from `history` or `thread` output.

```bash
slacker users
slacker users --json
```

## Credential auto-detection

All commands automatically extract credentials from the Slack Desktop cache:

| Component | Source |
|-----------|--------|
| xoxc token | `~/Library/Application Support/Slack/Local Storage/leveldb/` |
| d cookie | `~/Library/Application Support/Slack/Cookies` (Chromium v10 encrypted) |
| Decryption key | macOS Keychain → `Slack Safe Storage` |

No environment variables or config files are needed. If Slack Desktop is running with an active session, slacker works immediately.

If credentials can't be found, the command fails with a descriptive error. Make sure Slack Desktop is installed and you've logged in at least once.

## JSON output

All commands support `--json` for machine-readable output. The JSON schema mirrors the Slack API response types:

- `auth`: `{"url": "...", "team": "...", "user": "...", "team_id": "...", "user_id": "..."}`
- `channels`: array of `{"id": "...", "name": "...", "is_private": bool, "is_archived": bool, ...}`
- `history`: array of `{"type": "...", "user": "...", "text": "...", "ts": "...", ...}`
- `thread`: same schema as `history`
- `search`: `{"total": int, "messages": [...]}`
- `dms`: array of `{"id": "...", "type": "im|mpim", "user_id": "...", "user_name": "..."}`
- `users`: array of `{"id": "...", "name": "..."}`
- `info`: `{"id": "...", "name": "...", "is_private": bool, "num_members": int, "topic": {...}, "purpose": {...}, ...}`
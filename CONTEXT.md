# Slacker

A zero-config CLI that extracts Slack Desktop session credentials (xoxc token + d cookie) from the local macOS cache and uses them to query the Slack Web API — no Slack App creation needed.

## Language

**xoxc token**: A Slack client token (starting with `xoxc-`) stored in the Desktop app's LevelDB Local Storage. Grants full user-level API access but requires the **d cookie** for authentication.
_Avoid_: client token, session token, auth token

**d cookie**: A Slack authentication cookie (starting with `xoxd-`) stored in the Desktop app's encrypted Cookies SQLite database. Sent alongside the **xoxc token** in the `Cookie` header. Decrypted via the macOS Keychain using PBKDF2 with the "Slack Safe Storage" password.

**Desktop cache**: The collection of local files Slack Desktop stores on macOS under `~/Library/Application Support/Slack/` — LevelDB for tokens, SQLite for cookies, Keychain for encryption keys.

**Keychain password**: The macOS Keychain entry "Slack Safe Storage" used as the master key to decrypt Chromium v10-encrypted cookie values via PBKDF2-HMAC-SHA1 with the salt `saltysalt`, 1003 iterations.

**Workspace**: A Slack workspace identified by a `T`-prefixed ID (e.g. `T12345678`). The CLI supports multi-workspace configurations but auto-detects the active workspace from the Desktop cache.

**Channel resolution**: The process of converting a human-readable identifier to a Slack channel ID. Three input forms are supported: a channel ID (e.g. `C12345678`) passed through directly, a channel name (e.g. `general`) resolved by paginating `conversations.list`, or a `@username` (e.g. `@jsmith`) resolved by looking up the user ID then opening a DM via `conversations.open`.

**DM resolution**: The process of converting a `@username` into a DM channel ID. Looks up the user's display name in `users.list`, retrieves their user ID, then calls `conversations.open` with `return_im=true` to get or create the DM channel. Used by `history`, `info`, and `thread` when an `@`-prefixed argument is provided.

**Read-only scope**: Slacker intentionally only implements read endpoints (list, history, search, info). Write operations (post, update, delete, upload, react) are out of scope. This is a design decision, not a technical limitation — the xoxc token has full write access, but slacker chooses not to use it.

## Relationships

- An **xoxc token** requires a **d cookie** — neither works alone against the Slack API.
- The **Desktop cache** contains exactly one **xoxc token** and one **d cookie** per active workspace session.
- The **d cookie** is decrypted using the **Keychain password** via Chromium v10 AES-128-CBC encryption.
- A **Workspace** is identified by its `T`-prefixed ID, extracted from the LevelDB data alongside the xoxc token.
- **DM resolution** uses **channel resolution** internally — it opens a DM channel first, then passes the resulting `D`-prefixed ID to the same history/info/thread commands.
- The `@` prefix convention distinguishes **DM resolution** from **channel resolution** in CLI arguments.

## Example dialogue

> **Dev:** "Can I just use the xoxc token with a normal Bearer header?"
> **Domain expert:** "No — the xoxc token alone gets a `missing_scope` error. You must also send `Cookie: d=xoxd-...` alongside the `Authorization: Bearer xoxc-...` header. That's why slacrawl's `slack.New(token)` approach doesn't work."

> **Dev:** "How does slacker find the credentials?"
> **Domain expert:** "It reads the LevelDB files in the Slack Desktop Local Storage for the xoxc token, copies the Cookies SQLite database to a temp file, queries the encrypted `d` cookie value, then decrypts it using the macOS Keychain's 'Slack Safe Storage' password with PBKDF2-based key derivation."

## Flagged ambiguities

- The d cookie often has garbage bytes before the `xoxd-` prefix after AES-CBC decryption due to the IV/padding scheme. These must be stripped before sending the cookie value. Without this, the HTTP client rejects the header with "invalid header field value."
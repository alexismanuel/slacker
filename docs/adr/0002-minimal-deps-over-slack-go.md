# Minimal deps: stdlib + cobra over slack-go/slack

Slacker depends only on cobra (CLI framework) and modernc.org/sqlite (for reading the Chromium Cookies database). It does NOT use the `slack-go/slack` client library. This was chosen because `slack-go/slack`'s `slack.New(token)` only accepts a single Bearer token — it has no way to inject a Cookie header alongside it, which is required for xoxc authentication. Building a thin HTTP client from stdlib (`net/http`, `net/url`, `encoding/json`) keeps the dependency surface small and makes it straightforward to send both `Authorization` and `Cookie` headers on every request.

## Status

accepted

## Considered Options

1. **Stdlib HTTP + cobra** — full control over headers, tiny dependency tree, no upstream API to fight
2. **Fork slack-go/slack with cookie support** — reuse conversation/history/replies logic, but heavy maint负担 and the client's higher-level abstractions don't map cleanly to the xoxc+cookie model
3. **HTTP proxy wrapping slack-go/slack** — use the upstream client unmodified, proxy injects Cookie header; adds runtime complexity

## Consequences

- Every Slack API method (conversations.list, conversations.history, etc.) is implemented manually in `internal/slackclient/client.go`. New endpoints require adding request/response types by hand.
- No websocket/Socket Mode support — slacker is a read-only query tool, not a real-time event consumer.
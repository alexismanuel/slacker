# xoxc+d-cookie auth over OAuth or bot tokens

Slacker authenticates to the Slack API by extracting the xoxc- token and d= cookie from the local Slack Desktop cache and sending them together in HTTP headers (Authorization + Cookie). This was chosen over two alternatives: (1) creating a Slack App with OAuth to obtain xoxb-/xoxp- tokens, which requires workspace admin approval and App configuration; (2) using an HTTP proxy to inject headers, which adds operational complexity. The xoxc+cookie approach trades session fragility (tokens rotate on logout) for zero-configuration — the user doesn't need to create anything, just have Slack Desktop running.

## Status

accepted

## Considered Options

1. **xoxc + d cookie from Desktop cache** — zero config, auto-detected, session-bound
2. **Slack App OAuth flow** — requires App creation, admin approval, callback server; yields stable xoxb/xoxp tokens
3. **HTTP proxy injecting Cookie header** — works with slacrawl's slack-go client unchanged, but adds a runtime dependency

## Consequences

- Tokens expire when the user logs out of Slack Desktop or the session rotates — the CLI must re-read the cache on each invocation or accept that sessions are time-limited.
- The xoxc token's d cookie must be URL-encoded (+, /, = → %2B, %2F, %3D) and stripped of non-printable bytes before sending as an HTTP header value.
- This auth mode is not supported by `slack-go/slack` — slacker implements its own HTTP client rather than wrapping the upstream library.
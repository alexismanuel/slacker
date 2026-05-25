# Auto-detect credentials from Desktop cache over manual env vars

Slacker auto-detects Slack Desktop credentials by scanning LevelDB for the xoxc token, copying the Cookies DB to a temp file, decrypting the d cookie via the macOS Keychain, and stripping garbage prefix bytes. This was chosen over env vars (`SLACK_XOXC_TOKEN` + `SLACK_D_COOKIE`) or config files because the target user is someone who already has Slack Desktop open and wants immediate access without any setup. The auto-detect approach trades implementation complexity (Keychain access, Chromium v10 decryption, LevelDB scanning) for a zero-config user experience.

## Status

accepted

## Considered Options

1. **Auto-detect from Desktop cache** — zero config, just run the CLI; requires macOS Keychain access and fragile binary format parsing
2. **Environment variables** — simple to implement, but the user must manually extract tokens from browser devtools or cache files
3. **Config file (~/.slacker.toml)** — persistent, but still requires manual token extraction; stale tokens silently fail

## Consequences

- macOS-only for now — the Keychain decryption and Desktop cache paths are macOS-specific. Linux/Windows would need different implementations.
- The d cookie decryption must handle the Chromium v10 scheme (PBKDF2 + AES-128-CBC with `saltysalt` salt) and strip non-printable prefix bytes that appear after decryption.
- If Slack Desktop is not installed or has no active session, slacker fails with a clear error rather than falling back to env vars.
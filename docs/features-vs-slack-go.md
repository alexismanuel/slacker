# slacker vs slack-go/slack — feature gap analysis

Sorted by impact for a CLI tool built on user session tokens.

## Already implemented

| Command | API | Notes |
|---------|-----|-------|
| `auth` | `auth.test` | Verify credentials, show team/user |
| `channels` | `conversations.list` | List public/private channels with name, members, archived status |
| `history` | `conversations.history` | Paginated message fetch, channel name resolution |
| `thread` | `conversations.replies` | Thread replies by channel ID + timestamp |
| `search` | `search.messages` | Full-text search across all channels/DMs |
| `dms` | `conversations.list` (im,mpim) | DM list with user name resolution |
| `users` | `users.list` | Full workspace user directory, ID→name mapping |

## High impact — should add next

| Priority | Feature | API endpoint | Why |
|----------|---------|--------------|-----|
| 1 | **Channel info** | `conversations.info` | Get single-channel metadata (topic, purpose, member count) without listing everything. Needed for `slacker info ai-tools`. |
| 2 | **DM history** | `conversations.history` on IM channels | Fetch messages from a DM conversation by user name. Currently `dms` only lists DMs — can't read them. |
| 3 | **Tail (live stream)** | Socket Mode (`apps.connections.open` + WebSocket) | Real-time message stream. Equivalent to `tail -f` for Slack. Pairs perfectly with pipe-to-LLM workflows. Note: requires the xoxc token + d cookie to work with Socket Mode — untested. |

## Medium impact — useful additions

| Priority | Feature | API endpoint | Why |
|----------|---------|--------------|-----|
| 4 | **File download/list** | `files.info`, `files.list` | Fetch shared files. Pairs with the `Files` field already present in channel history messages. |
| 5 | **Join channels** | `conversations.join` | Join public channels to read them (some channels require membership to view history). |
| 6 | **Reactions list** | `reactions.list` | See who reacted to a message. Already present in history JSON but not displayed in table output. |
| 7 | **Open IM** | `conversations.open` | Open a DM channel by user name to then read its history. Read-only use of what's normally a write endpoint. |

## Low impact — only if needed

| Priority | Feature | API endpoint | Why |
|----------|---------|--------------|-----|
| 8 | **Pin/star** | `pins.*`, `stars.*` | Bookmark messages. Niche. |
| 9 | **Bookmarks** | `bookmarks.*` | Channel-level link bookmarks. New API, low demand. |
| 10 | **Emoji** | `emoji.list` | Custom emoji catalog. Rarely needed. |
| 11 | **User profile** | `users.profile.get` | Read profile fields (email, timezone). Niche but sometimes useful for resolution. |
| 12 | **User presence** | `users.getPresence` | See if someone is online. Niche. |
| 13 | **Team info** | `team.info` | Already returned by `auth.test`. |
| 14 | **Admin API** | `admin.*` | Org-level admin. Requires admin scopes user tokens rarely have. |

## Intentionally excluded (write operations)

These are out of scope — slacker is read-only by design:

- `chat.postMessage` / `chat.update` / `chat.delete` — sending or modifying messages
- `chat.postEphemeral` — ephemeral messages
- `files.upload` — uploading files
- `reactions.add` / `reactions.remove` — adding/removing reactions
- `conversations.create` — creating channels
- `conversations.leave` — leaving channels
- `conversations.setTopic` / `conversations.setPurpose` — modifying channel metadata
- Any `admin.*` write endpoints |

## Implementation priority (recommended)

```
1. conversations.info       → slacker info <channel>
2. DM history                → slacker history @username (open DM + conversations.history)
3. tail (Socket Mode)         → slacker tail <channel>
4. files.list / files.info    → slacker files <channel> (list attachments)
5. conversations.join         → slacker join <channel> (read-only: join to read history)
6. reactions.list             → reactions shown in json, add table column
```

The first two close the biggest gaps: `info` gives single-channel metadata without paginating everything, and DM history is the most requested read capability that's currently missing.
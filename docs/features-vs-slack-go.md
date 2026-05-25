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
| 1 | **Post messages** | `chat.postMessage` | Turns slacker from read-only to interactive. ChatGPT pipelines, cron alerts, automated replies. This is the single biggest unlock. |
| 2 | **Tail (live stream)** | Socket Mode (`apps.connections.open` + WebSocket) | Real-time message stream. Equivalent to `tail -f` for Slack. Pairs perfectly with pipe-to-LLM workflows. Note: requires the xoxc token + d cookie to work with Socket Mode — untested. |
| 3 | **Channel info** | `conversations.info` | Get single-channel metadata (topic, purpose, member count) without listing everything. Needed for `slacker info ai-tools`. |
| 4 | **DM history** | `conversations.history` on IM channels | Fetch messages from a DM conversation by user name. Currently `dms` only lists DMs — can't read them. |

## Medium impact — useful additions

| Priority | Feature | API endpoint | Why |
|----------|---------|--------------|-----|
| 5 | **Open IM** | `conversations.open` | Start a DM with a user by name/ID, then post or read. Currently can't initiate new DMs. |
| 6 | **Update/delete messages** | `chat.update`, `chat.delete` | Edit your own messages, delete typos. Useful for bot-like correction flows. |
| 7 | **Reactions** | `reactions.add`, `reactions.remove`, `reactions.list` | Acknowledge messages with emoji. Low complexity, nice for scripting (e.g., react ✅ when a cron job completes). |
| 8 | **File upload** | `files.upload` | Attach files to messages. Critical for sending screenshots, reports, logs. |
| 9 | **File download/list** | `files.info`, `files.list` | Fetch shared files. Pairs with the `Files` field already present in channel history messages. |
| 10 | **Join/leave channels** | `conversations.join`, `conversations.leave` | Join channels programmatically before reading them. Some private channels require invite. |
| 11 | **Create channels** | `conversations.create` | Scripted channel creation for onboarding or project setup. |
| 12 | **Send blocks/Ephemeral** | `chat.postEphemeral`, block kit in `chat.postMessage` | Rich-formatted messages (tables, buttons, sections). Ephemeral = visible only to one user. |

## Low impact — only if needed

| Priority | Feature | API endpoint | Why |
|----------|---------|--------------|-----|
| 13 | **Pin/star** | `pins.*`, `stars.*` | Bookmark messages. Niche. |
| 14 | **Bookmarks** | `bookmarks.*` | Channel-level link bookmarks. New API, low demand. |
| 15 | **Emoji** | `emoji.list` | Custom emoji catalog. Rarely needed. |
| 16 | **User profile** | `users.profile.get/set` | Read/write profile fields. Very niche for a CLI. |
| 17 | **User presence** | `users.getPresence` | See if someone is online. Niche. |
| 18 | **Team info** | `team.info` | Already returned by `auth.test`. |
| 19 | **Admin API** | `admin.*` | Org-level admin. Requires admin scopes user tokens rarely have. |
| 20 | **Calls** | `calls.*` | Slack Calls API. Irrelevant for CLI. |
| 21 | **Workflows** | `workflows.*` | Step completions for Workflow Builder. Irrelevant. |

## Implementation priority (recommended)

```
1. chat.postMessage        → slacker send <channel> <text>
2. conversations.info      → slacker info <channel>
3. DM history              → slacker history @username (reuse conversations.history)
4. conversations.open      → slacker dm <user> <text> (open + send)
5. tail (Socket Mode)      → slacker tail <channel>
6. reactions.add            → slacker react <channel> <ts> :emoji:
7. files.upload            → slacker upload <channel> <file>
```

The first two are the highest-value adds. `send` makes slacker a two-way tool, and `info` fills a gap where you need channel metadata without paginating the full list.
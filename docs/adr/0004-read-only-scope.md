# Read-only scope

Slacker is a read-only Slack CLI. It queries channels, messages, DMs, and search, but never posts, reacts, uploads, or modifies anything. This is a deliberate design decision, not a technical limitation — the xoxc token grants full write access.

The read-only boundary was chosen because: (1) slacker's primary use case is information retrieval (investigating bugs, analyzing response times, searching history), not interaction; (2) a CLI that can silently post messages or modify channels on behalf of a user session is a footgun, especially when credentials are auto-extracted; (3) it keeps the scope focused and the risk model simple — you can pipe slacker output into anything without side effects.

The `conversations.open` endpoint is the only exception — it creates a DM channel if one doesn't exist. This is necessary because reading DM history requires a channel ID, and the DM may not have been opened yet. It's still read-only in intent (you're opening a DM to read it, not to send into it).
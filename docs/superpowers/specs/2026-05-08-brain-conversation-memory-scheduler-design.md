# Brain Conversation Memory and Scheduler Design

Date: 2026-05-08

## Goal

Make the Brain panel feel like an ongoing conversation with a person, not a stateless command box. The system should remember daily dialogue locally, provide useful memory to AI generation, proactively send weather and music messages at planned times, and show those messages in the frontend conversation thread without requiring the user to trigger them.

## User-Approved Scope

- Store Brain conversation history locally by day.
- Let AI generation read today's full conversation plus recent 7-day summaries and key preferences.
- Generate proactive song recommendations for these daily slots:
  - 07:00 morning clarity
  - 11:30 late-morning lift
  - 14:00 afternoon focus
  - 18:30 evening transition
  - 21:30 night wind-down
- Generate weather messages:
  - 07:00 today's weather
  - 21:00 tomorrow's weather
- Backend must generate and persist scheduled messages even when the frontend is not the source of the trigger.
- The frontend Brain panel should automatically receive persisted messages through loading and polling.
- Brain replies should become more human: continuous, warm, context-aware, less template-like, and able to naturally refer to prior conversation.

## Architecture

The state service becomes the local memory center and scheduler owner.

It owns:

- Daily conversation storage.
- Recent memory context assembly.
- Scheduled slot idempotency.
- Background ticking for proactive message generation.
- Lightweight fallbacks when weather, music, or AI services are unavailable.

The gateway remains the public frontend-facing API. It proxies conversation reads to state, writes user and Brain messages to state, and asks planner/Brain for replies with memory context attached.

The planner service remains responsible for AI-shaped conversational and musical text. It should receive a memory context payload from gateway or state so replies can refer to today's thread and recent preferences.

## Data Model

Daily files live under:

```text
server/data/conversations/YYYY-MM-DD.json
```

Each file stores:

```json
{
  "date": "2026-05-08",
  "messages": [],
  "summaries": [],
  "slots": {},
  "updatedAt": "2026-05-08T09:30:00+08:00"
}
```

Each message has:

```json
{
  "id": "2026-05-08T07:00:00+08:00-weather-today",
  "date": "2026-05-08",
  "time": "2026-05-08T07:00:00+08:00",
  "role": "brain",
  "kind": "weather_today",
  "text": "早上好。今天上海多云，22 度左右，风不大。出门不用急，但带一把伞会安心一点。",
  "meta": {
    "slot": "07:00",
    "location": "101020100",
    "status": "sent"
  }
}
```

Roles:

- `user`: user-authored chat messages.
- `brain`: AI or scheduler-authored messages.
- `system`: local notes, failures, or maintenance records that should usually be hidden from the main UI.

Kinds:

- `chat`
- `song`
- `weather_today`
- `weather_tomorrow`
- `system`

Slot idempotency uses:

```text
YYYY-MM-DD:<kind>:<slot>
```

Examples:

- `2026-05-08:song:14:00`
- `2026-05-08:weather_today:07:00`

## Storage API

State service exposes:

- `GET /conversations/today`
  - Returns today's visible messages.
- `GET /conversations/day?date=YYYY-MM-DD`
  - Returns one day's conversation.
- `POST /conversations/messages`
  - Appends one message.
- `POST /conversations/messages/batch`
  - Appends user and Brain messages from a single chat transaction.
- `GET /memory/context?days=7`
  - Returns today's full visible messages plus recent summaries and extracted preferences.

The older `/messages` endpoint can remain as a compatibility wrapper, but new code should use the structured conversation endpoints.

## Scheduler

State service starts a background scheduler when `STATE_SCHEDULER_ENABLED` is not set to `false`.

Configuration:

- `APP_TIMEZONE`, default `Asia/Shanghai`
- `STATE_SCHEDULER_INTERVAL`, default `1m`
- `QWEATHER_DEFAULT_LOCATION`, default existing value
- Existing weather, music, profile, and Brain environment variables are read by state service using the same names as gateway and planner where possible.

On each tick:

1. Resolve local time in `APP_TIMEZONE`.
2. Check whether any slot is due. A slot is due when current local time is at or after the slot time on the same date and the idempotency key is absent.
3. Generate the message.
4. Persist the message and mark the slot status.
5. Never emit the same slot twice for the same date.

Due slot matching should tolerate service restarts. If the service starts at 07:03, the 07:00 weather and song slots are still due and should be generated once. It does not backfill old slots from prior dates.

## Scheduled Message Generation

Weather messages:

- 07:00 uses current weather and describes today.
- 21:00 uses forecast data for tomorrow. If only current weather is available at first implementation, the endpoint contract should still name this as tomorrow weather and use a fallback text that admits forecast data is unavailable.

Song messages:

- Use user profile, playlists, mood rules, routines, current time slot, today's conversation, and recent 7-day memory context.
- Prefer QQ Music resolution when available.
- Fall back to local playlist tracks when QQ Music or AI is unavailable.
- Persist song metadata with every song message:
  - title
  - artist
  - source URL
  - preview URL
  - slot
  - reason

## Human Conversation Behavior

Brain should behave like a consistent companion, not a form response system.

Guidelines for generated chat:

- Refer to specific recent user language when helpful.
- Use today's thread to avoid repeating greetings or repeating already-sent recommendations.
- Keep most replies short: one to three compact paragraphs.
- Ask at most one follow-up question.
- Prefer natural acknowledgements over mirrored restatements.
- Use memory softly: "你之前说下午容易散，我把这首放在轻一点的位置" instead of "根据你的历史数据".
- Scheduled messages should feel like a thoughtful check-in, not an alert.
- Weather messages should be practical and conversational.
- Song messages should explain the emotional or functional reason for the pick.
- Do not over-personify or pretend to know facts not present in memory.

Gateway chat should pass memory context into planner/Brain. The prompt should include:

- Today's visible conversation, ordered oldest to newest.
- Recent 7-day summaries.
- Extracted key preferences from `user/taste.md`, `user/mood-rules.md`, and `user/routines.md`.
- Current time and active track/episode context.

## Frontend Behavior

The Brain panel becomes history-backed.

On app load:

1. Call `GET /api/chat/today`.
2. Render returned messages.
3. If no messages exist, show a local unsaved welcome line.
4. Start a 30-second polling loop.

Polling:

- Fetch today's messages.
- Replace local history if server history is newer.
- Preserve a pending local send state while a user message is in flight.
- Scroll to bottom only when the user is already near the bottom or when the newest message is authored by the user.

Sending:

- Optimistically append the user message.
- POST to `/api/chat`.
- Gateway persists both the user message and Brain reply.
- Frontend refreshes from server response or the next poll.

Rendering:

- `chat` messages render as current speech bubbles.
- `weather_today` and `weather_tomorrow` render as subtle Brain messages with weather metadata available for future styling.
- `song` messages render as Brain messages and keep title/artist/source metadata in the message object.

## Error Handling

- Failed weather generation writes a visible, gentle fallback Brain message once for that slot.
- Failed song generation chooses a local playlist fallback once for that slot.
- If storage write fails, the service logs the error and does not report the slot as sent.
- If AI generation fails during normal chat, gateway persists the user message and a fallback Brain reply so the conversation remains continuous.
- Malformed daily JSON should return an error rather than silently replacing user history.

## Testing Strategy

Use test-first implementation.

State store tests:

- Appends structured messages to today's file.
- Reads today's messages in order.
- Reads recent 7-day summaries and preferences into memory context.
- Marks a scheduled slot once and prevents duplicate emission.
- Preserves existing day files when appending new messages.

Scheduler tests:

- At 07:00, generates today's weather and morning song.
- At 21:00, generates tomorrow weather.
- At 21:30, generates night song.
- Restart after a slot time generates missed same-day unsent slots once.
- Repeated ticks do not duplicate messages.

Gateway tests:

- `/api/chat/today` proxies today's conversation.
- `/api/chat` persists both user and Brain reply.
- Chat generation receives memory context.
- Fallback Brain reply is persisted if planner fails.

Frontend tests:

- Loads and renders history from `/api/chat/today`.
- Polling adds scheduled messages without losing existing chat.
- Sending a message preserves history and displays the persisted reply.
- Empty history shows a local welcome line.

## Non-Goals

- Push notifications outside the web app.
- Multi-user accounts.
- Cloud sync.
- Full vector database memory.
- Rich weather or song card redesign beyond metadata support.
- Backfilling scheduled messages for prior dates.

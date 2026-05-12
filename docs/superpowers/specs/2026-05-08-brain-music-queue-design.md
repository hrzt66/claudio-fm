# Brain Music Queue Design

Date: 2026-05-08

## Goal

Turn the Music tab into a persistent Brain-curated radio queue. Brain recommends ten tracks for the current fixed listening slot from the user's local playlists, the backend stores the queue locally, and playback loops through the queue until the next fixed slot refreshes it. When the user asks for a specific song, that song starts immediately and is added to the saved queue.

## Current Gap

The Music tab currently renders a playlist or current signal, but it does not represent the active playback state. The player can load a requested song, but requested songs are not persisted into a queue. Playback ends at the end of a track instead of advancing through a server-owned list. Brain can recommend or switch tracks through chat actions, but it does not produce a fixed-slot queue.

## Approved Approach

Use backend-owned queue state with local persistence.

Brain remains responsible for taste: it chooses ten tracks from `user/playlists.json` using the current time, `user/routines.md`, `user/mood-rules.md`, profile summary, and memory context. The state service stores the selected queue and current index in the local state file. The gateway coordinates profile, planner, state, and QQ Music playable URL resolution. The frontend renders the queue and asks the backend for queue changes instead of owning the list.

## Listening Slots

Queue refreshes happen only when the active slot changes.

- `morning`: 07:00-11:59, based on Morning Focus.
- `afternoon`: 12:00-17:59, based on Work-Block Reset.
- `night`: 18:00-23:59, based on Wind-Down.
- `default`: all other times, based on quiet warmth and the user's latest message/memory when available.

Each slot queue has exactly ten tracks unless the profile has fewer unique candidate tracks. If fewer than ten unique candidates exist, the queue can repeat candidates to reach ten, but it should preserve a stable order for that generated queue.

## Queue Contract

Add this shared contract:

```go
type MusicQueue struct {
    Slot         string        `json:"slot"`
    GeneratedAt string        `json:"generatedAt"`
    UpdatedAt   string        `json:"updatedAt"`
    CurrentIndex int          `json:"currentIndex"`
    Tracks       []StaticTrack `json:"tracks"`
    Reason       string        `json:"reason,omitempty"`
}
```

The queue is saved under the existing local state snapshot, for example:

```json
{
  "musicQueue": {
    "slot": "afternoon",
    "currentIndex": 0,
    "tracks": [{ "title": "一程山路", "artist": "毛不易" }],
    "reason": "soft reset for a scattered afternoon"
  }
}
```

The state service must read and write this data atomically with its existing file lock.

## Brain Recommendation

Planner gains a queue recommendation capability. Input:

- Current time and derived slot.
- Profile summary.
- Routines and mood rules.
- Playlists and candidate tracks from `user/playlists.json`.
- Memory context.
- Desired count: 10.

Output:

- A JSON response containing ten selected tracks and a short queue reason.
- Selected tracks must match candidate title and artist pairs from the input playlists.
- If Brain returns unknown or duplicate-heavy results, planner sanitizes by matching against candidates, dropping unknown tracks, preserving order, and filling missing slots from candidates with deterministic fallback selection.

Brain should not invent tracks or use tracks outside the local playlists for fixed-slot queues.

## Gateway API

Expose queue operations through the gateway:

- `GET /api/music/queue`
  - Loads the saved queue from state.
  - Computes the current slot.
  - If no queue exists or the saved slot differs from the current slot, asks planner/Brain for a new ten-track queue, saves it, and returns it.
  - Resolves playable QQ Music metadata for the current track where possible.

- `POST /api/music/queue/next`
  - Advances `currentIndex`.
  - Wraps from the final track back to index `0`.
  - Saves and returns the updated queue and current track.

- `POST /api/music/queue/request`
  - Accepts a requested track already resolved from search/play-url, or enough identity fields to resolve it.
  - Inserts the track into the saved queue and makes it current immediately.
  - Saves and returns the updated queue and current track.

The gateway should keep existing requested-song chat behavior working. When Brain returns a requested song action, the frontend may still resolve the requested track, but it must also persist it through the queue request endpoint.

## Frontend Behavior

On page load, the frontend asks `GET /api/music/queue` for the active queue. The Music tab renders this queue, not the first available profile playlist. The current queue track becomes the active player track when available.

When playback ends:

1. Frontend calls `POST /api/music/queue/next`.
2. Frontend loads the returned current track into the player.
3. Playback starts automatically.
4. Music tab updates the highlighted current track.

When the user asks for a song:

1. Brain emits `recommend_song` with request parameters.
2. Frontend resolves search results and playable URL using the existing music service path.
3. Frontend calls `POST /api/music/queue/request` with the resolved track.
4. Frontend immediately loads and autoplays the returned current track.
5. Music tab shows the requested song inside the saved queue.

Refreshing the page should show the same saved queue and current index.

## Requested Song Insertion

Requested songs are inserted at the current index and become current immediately. If the requested track already exists in the queue, the backend moves `currentIndex` to that existing track instead of adding a duplicate. If it is new, insert it at `currentIndex`; the previous current track and following tracks shift one position later. If this makes the queue longer than ten tracks, drop the final track so the queue stays at ten tracks.

The queue does not refresh after a requested song. It refreshes only when the fixed listening slot changes.

## Error Handling

- If Brain queue generation fails, use deterministic fallback selection from local playlists for the current slot and save that queue with a fallback reason.
- If state persistence fails, return an error from queue endpoints and leave frontend playback unchanged.
- If QQ Music playable URL resolution fails for a queue track, keep the track in the queue and allow simulated playback or metadata-only display, matching current fallback behavior.
- If requested song resolution fails, keep the existing queue and current player untouched.
- If the saved queue is malformed or empty, regenerate for the current slot.

## Test Coverage

Backend:

- State store saves and loads `MusicQueue`.
- Queue next operation advances and wraps at the end.
- Queue request operation makes the requested track current and avoids duplicate insertion.
- Gateway returns saved queue when slot matches.
- Gateway regenerates queue when slot changes.
- Planner asks Brain for ten local-playlist tracks and sanitizes unknown output.
- Planner falls back to deterministic local selection when Brain fails.

Frontend:

- Music tab renders the queue returned by `/api/music/queue`.
- Player ended event requests the next queue track and autoplays it.
- Requested-song action persists the resolved song through `/api/music/queue/request`.
- Refresh path uses saved queue data instead of rebuilding from profile playlists.

## Non-Goals

- No cloud database.
- No cross-device queue sync.
- No account system.
- No precise resume of playback seconds after refresh.
- No shuffle mode.
- No external song recommendations for fixed-slot queues.
- No UI redesign beyond showing the queue and current item correctly.

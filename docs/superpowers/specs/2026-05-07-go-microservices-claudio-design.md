# Go Microservices Claudio Design

## Goal

Build the backend half of Claudio as a local Go microservices prototype while keeping the current Memory FM frontend visual style.

The finished app should feel like the construction diagram: a player UI talks to a local gateway, the gateway coordinates a small set of services, and those services assemble a personal AI radio episode from local user profile files, state, and adapter results.

## Scope

This phase implements a working local prototype, not production infrastructure.

Included:

- A Go multi-service backend with separate gateway, profile, planner, and state services.
- Local file-backed user profile and state data.
- Mock music, voice, and weather adapter data behind stable interfaces.
- Frontend API integration that prefers the Go gateway and falls back to the existing static episode.
- Scripts and documentation to start services locally.

Not included:

- Real Claude, NetEase Cloud Music, Fish Audio, calendar, UPnP, or weather credentials.
- Kubernetes, service discovery, databases, queues, or distributed tracing.
- A redesign of the existing frontend style.

## Architecture

The repository becomes a single workspace that contains a static frontend and a Go backend under `server/`.

Services communicate over HTTP:

- `gateway-service` on `:8080` is the only service the frontend calls.
- `profile-service` on `:8081` reads local user profile files.
- `planner-service` on `:8082` builds current episode and daily plan responses.
- `state-service` on `:8083` reads and writes local state.

The gateway fans out to profile, planner, and state services, then normalizes responses into frontend-friendly JSON.

## Service Responsibilities

### Gateway Service

The gateway exposes the public API:

- `GET /api/health`
- `GET /api/now`
- `GET /api/taste`
- `GET /api/plan/today`
- `POST /api/chat`

It also adds permissive local CORS headers so the existing frontend dev server can call it from another port.

### Profile Service

The profile service reads:

- `user/taste.md`
- `user/routines.md`
- `user/mood-rules.md`
- `user/playlists.json`

It returns a structured profile summary and keeps the raw local files private to the machine.

### Planner Service

The planner service turns profile, time of day, and adapter output into:

- a current episode for the player;
- a daily listening plan;
- chat suggestions for the local brain.

The first version uses deterministic local logic so tests can assert exact output.

### State Service

The state service owns `server/data/state.json`.

It stores:

- recent messages;
- recent plays;
- the most recent plan;
- lightweight preferences used by future planning.

Writes are simple JSON file writes protected by one process-local mutex. That is enough for this prototype because each service runs as one local process.

## API Shape

`GET /api/now` returns:

```json
{
  "station": "Memory FM",
  "frequency": "FM 87.6",
  "title": "Morning Signal",
  "tagline": "A small broadcast for focused work.",
  "host": { "name": "Mira", "initials": "M" },
  "music": {
    "source": "local",
    "static": {
      "title": "Soft Static",
      "artist": "Local Adapter",
      "previewUrl": "",
      "sourceUrl": ""
    }
  },
  "duration": 38,
  "turns": [
    { "who": "Mira", "start": 0, "end": 5, "text": "Good morning. The signal is tuned for steady work." }
  ],
  "plan": []
}
```

`GET /api/taste` returns a profile summary:

```json
{
  "summary": "Quiet electronic, folk texture, late-night radio.",
  "routines": "07:00 morning focus, 21:30 wind-down.",
  "moodRules": "Tired means softer vocals and fewer sharp transients.",
  "playlists": [{ "name": "Focus", "source": "local", "tracks": [] }]
}
```

`GET /api/plan/today` returns:

```json
{
  "date": "2026-05-07",
  "items": [
    { "time": "07:00", "title": "Morning Signal", "reason": "Start focused and low-friction." }
  ]
}
```

`POST /api/chat` accepts:

```json
{ "message": "I need something calm for writing." }
```

and returns:

```json
{
  "reply": "I will keep the next signal quiet and lyric-light.",
  "episode": { "...": "same shape as /api/now" }
}
```

## Frontend Integration

The frontend keeps the existing UI and styling.

Startup flow:

1. Load the static `episode` fallback.
2. Request `http://localhost:8080/api/now`.
3. If the request succeeds, render the API episode.
4. If the request fails or returns invalid data, continue with the static fallback.

The player, transcript, scrubber, and waveform components remain responsible for rendering and playback behavior.

## Data Files

Initial local data files are created with safe demo content:

- `user/taste.md`
- `user/routines.md`
- `user/mood-rules.md`
- `user/playlists.json`
- `server/data/state.json`

The repo should not require private credentials to boot.

## Developer Workflow

Commands:

- `npm test` runs existing frontend tests.
- `go test ./server/...` runs Go service tests when Go is available in PATH.
- `./scripts/dev-services.sh` starts the four Go services.
- `npm run serve` starts the frontend dev server.

## Acceptance Criteria

- `GET http://localhost:8080/api/health` returns all service statuses.
- `GET http://localhost:8080/api/now` returns an episode that the frontend can render.
- The frontend still works when the Go services are off.
- The frontend uses gateway data when the Go services are on.
- Profile, planner, gateway, and state logic have focused tests.
- Existing Node tests still pass.
